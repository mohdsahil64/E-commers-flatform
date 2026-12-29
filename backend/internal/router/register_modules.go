package router

import (
	"context"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/zolido/backend/internal/app"
	"github.com/zolido/backend/internal/audit"
	"github.com/zolido/backend/internal/auth"
	"github.com/zolido/backend/internal/cart"
	"github.com/zolido/backend/internal/catalog"
	"github.com/zolido/backend/internal/coupons"
	"github.com/zolido/backend/internal/customers"
	"github.com/zolido/backend/internal/emailtpl"
	"github.com/zolido/backend/internal/fulfillment"
	"github.com/zolido/backend/internal/httpx"
	"github.com/zolido/backend/internal/idempotency"
	"github.com/zolido/backend/internal/inventory"
	"github.com/zolido/backend/internal/merchandising"
	"github.com/zolido/backend/internal/notifications"
	"github.com/zolido/backend/internal/notify"
	"github.com/zolido/backend/internal/ordernotify"
	"github.com/zolido/backend/internal/orders"
	"github.com/zolido/backend/internal/packaging"
	"github.com/zolido/backend/internal/payments"
	"github.com/zolido/backend/internal/platformsettings"
	"github.com/zolido/backend/internal/queue"
	"github.com/zolido/backend/internal/returns"
	"github.com/zolido/backend/internal/reviews"
	"github.com/zolido/backend/internal/sellers"
	"github.com/zolido/backend/internal/sentryx"
	"github.com/zolido/backend/internal/settlements"
	"github.com/zolido/backend/internal/shipping"
	"github.com/zolido/backend/internal/staff"
	"github.com/zolido/backend/internal/storage"
	"github.com/zolido/backend/internal/support"
	"github.com/zolido/backend/internal/team"
	"github.com/zolido/backend/internal/uploads"
)

func registerModules(a *app.App, v1, public, seller, admin, authGroup fiber.Router) {
	pool := a.DB.Pool
	cfg := a.Config
	ctx := context.Background()

	storageProvider, err := storage.New(cfg.Storage)
	if err != nil {
		a.Logger.Error("storage init failed; falling back", "error", err)
	}
	paymentProvider := payments.NewProvider(cfg.Payment)
	courierProvider := shipping.NewProvider(cfg.Shipping)
	dispatcher := notify.NewDispatcher(cfg, a.Logger)

	// E-mail queue: every Email.Send below now pushes a job to Redis and
	// returns at once; worker goroutines (here and/or in cmd/worker) send it
	// with retries. Without Redis it sends directly, as before.
	var rdb = a.Redis.Raw()
	realEmail := dispatcher.Email
	dispatcher.Email = queue.NewEmailSender(rdb, realEmail, a.Logger)
	queue.NewWorkers(rdb, realEmail, a.Logger).Start(ctx, cfg.Redis.QueueWorkers)

	// Shared rate-limit counters across all API servers (Redis). Must be set
	// before any limiter below is built.
	if ls := a.Redis.LimiterStorage(); ls != nil {
		httpx.SetLimiterStorage(ls)
	}

	// Retry-safe checkout / payment start (Idempotency-Key header).
	idempotency.SetPool(pool)

	auditLog := audit.New(pool)
	notifStore := notifications.NewStore(pool)

	// Make sure every permission, built-in role and default role->permission
	// link exists (adds only; never removes). This is what lets a newly added
	// permission show up on an already-seeded database.
	if err := auth.SyncRBAC(ctx, pool); err != nil {
		a.Logger.Error("rbac sync failed", "error", err)
	}
	// When e-mail is not really delivered (dev "log" provider) the first-login
	// credentials are written to the server log so a developer can finish the
	// flow locally. Never enabled when a real mail provider is configured.
	var devCredLogger *slog.Logger
	if dispatcher.Email.Name() == "log" {
		devCredLogger = a.Logger
	}

	tokenManager := auth.NewManager(cfg.JWT.AccessSecret, cfg.JWT.RefreshSecret,
		cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	authRepo := auth.NewRepository(pool)
	// Mobile-OTP (seller registration + customer login): in-memory challenge
	// store + a sender selected by config. Default "log" is the dev/test mode —
	// OTPs are logged and the fixed test code 123456 is accepted (no real SMS).
	// Set SMS_PROVIDER=apihome with SMS_API_KEY to send real OTP SMS via the
	// apihome.in bulksms gateway; the rest of the flow is unchanged.
	// OTP codes live in Redis so any API server can verify them.
	otpStore := auth.NewOTPStore(5 * time.Minute).UseRedis(rdb)
	var otpSender auth.OTPSender
	// OTP_TEST_MODE (or SMS_PROVIDER=log) keeps customer login in test mode:
	// no real SMS, fixed code 123456. Real apihome SMS only when test mode is off.
	useTestOTP := cfg.SMS.TestMode || !strings.EqualFold(cfg.SMS.Provider, "apihome") || cfg.SMS.APIKey == ""
	if useTestOTP {
		otpSender = auth.NewLogOTPSender(a.Logger)
		otpStore.AllowDevCode(true)
		a.Logger.Info("otp sender: log (test mode)", "dev_otp_123456", true, "otp_test_mode", cfg.SMS.TestMode)
	} else {
		otpSender = auth.NewAPIHomeOTPSender(cfg.SMS.APIKey, cfg.SMS.BaseURL, a.Logger)
		otpStore.AllowDevCode(false)
		a.Logger.Info("otp sender: apihome (real SMS)")
	}
	authService := auth.NewService(authRepo, tokenManager, cfg.JWT.BcryptCost).
		WithOTP(otpStore, otpSender).
		WithDevCredentialLogging(devCredLogger).
		WithStaffHook(func(ctx context.Context, userID, event string) {
			auditLog.Action(ctx, userID, "admin", event, "staff", userID)
		}).
		WithEmailVerifySender(func(ctx context.Context, to, subject, html string) error {
			return dispatcher.Email.Send(ctx, notify.EmailMessage{To: to, Subject: subject, Body: html, IsHTML: true})
		}).
		WithPasswordResetSender(func(ctx context.Context, e auth.PasswordResetEmail) {
			// Build the reset link into the relevant portal's web app. Both the
			// seller and admin SPAs read the token from the ?token= query param
			// on their /reset-password route.
			var resetURL string
			if e.Portal == "admin" {
				resetURL = cfg.App.AdminURL("reset-password") + "?token=" + url.QueryEscape(e.Token)
			} else {
				resetURL = strings.TrimRight(cfg.App.BaseURL, "/") + "/seller/reset-password?token=" + url.QueryEscape(e.Token)
			}
			html := emailtpl.PasswordReset(emailtpl.PasswordResetData{
				Name:       e.Name,
				Portal:     e.Portal,
				ResetURL:   resetURL,
				ExpiryMins: e.ExpiryMins,
			})
			// Best-effort send on a background context so a slow SMTP send never
			// delays the (already-generic) HTTP response.
			go func() {
				_ = dispatcher.Email.Send(context.Background(), notify.EmailMessage{
					To:      e.To,
					Subject: "Reset your ZOLIDO password",
					Body:    html,
					IsHTML:  true,
				})
			}()
		})

	customerAuth := auth.Middleware(tokenManager, "customer")
	sellerAuth := auth.Middleware(tokenManager, "seller")
	adminAuth := auth.Middleware(tokenManager, "admin")
	anyAuth := auth.Middleware(tokenManager, "")

	sellerRepo := sellers.NewRepository(pool)
	sellerHook := func(ctx context.Context, sellerID, event, actorID string) {
		a.Logger.Info("seller lifecycle", "seller", sellerID, "event", event)
		auditLog.Record(ctx, actorID, "admin", event, "seller", sellerID, nil, nil, "", "")
		s, err := sellerRepo.FindByID(ctx, sellerID)
		if err != nil {
			return
		}
		title, plainBody := sellerEventMessage(event)
		_ = notifStore.Create(ctx, s.UserID, event, title, plainBody, map[string]any{"seller_id": sellerID})
		htmlBody, subject := sellerEventHTML(event, s.OwnerName, s.StoreName, cfg.App.BaseURL)
		if htmlBody == "" {
			_ = dispatcher.Email.Send(ctx, notify.EmailMessage{To: s.ContactEmail, Subject: title, Body: plainBody})
			return
		}
		_ = dispatcher.Email.Send(ctx, notify.EmailMessage{To: s.ContactEmail, Subject: subject, Body: htmlBody, IsHTML: true})
	}
	sellerService := sellers.NewService(sellerRepo, sellerHook).
		WithDefaultCommission(cfg.DefaultCommissionPercent).
		WithBcryptCost(cfg.JWT.BcryptCost).
		WithPickupProvider(courierProvider)

	invRepo := inventory.NewRepository(pool)

	taxRepo := catalog.NewTaxonomyRepository(pool)
	prodRepo := catalog.NewProductRepository(pool)
	storeRepo := catalog.NewStorefrontRepository(pool)
	catalogService := catalog.NewService(taxRepo, prodRepo, storeRepo, invRepo).
		WithAuditHook(func(ctx context.Context, actorID, action, productID string) {
			auditLog.Action(ctx, actorID, "admin", action, "product", productID)
		}).
		WithStorage(storageProvider).
		WithReader(a.DB.Reader)

	cartRepo := cart.NewRepository(pool)

	// Order notifications (email now; WhatsApp deferred). Best-effort, off the
	// request path — the hook fires goroutines with a background context so a
	// slow SMTP send never delays the order response.
	orderNotifier := ordernotify.New(pool, dispatcher, a.Logger, cfg.App.BaseURL)

	orderRepo := orders.NewRepository(pool)
	orderHook := func(ctx context.Context, orderID, event, actorID string) {
		a.Logger.Info("order lifecycle", "order", orderID, "event", event)
		// Record consequential lifecycle events (status changes, cancellations)
		// to the audit log. Order creation/confirmation are high-volume and
		// already captured in order_status_history, so we focus on admin/seller
		// driven transitions and cancellations here.
		switch event {
		case "order.cancelled", "order.refunded", "order.confirmed":
			role := "system"
			if actorID != "" {
				role = "actor"
			}
			auditLog.Action(ctx, actorID, role, event, "order", orderID)
		}
		// Send lifecycle emails off the request path (background context so a
		// cancelled request context never aborts the send).
		switch event {
		case "order.created":
			go orderNotifier.OrderPlaced(context.Background(), orderID)
		case "order.processing":
			go orderNotifier.OrderProcessing(context.Background(), orderID)
		case "order.seller_cancelled":
			go orderNotifier.OrderCancelledBySeller(context.Background(), orderID)
		}
	}
	couponRepo := coupons.NewRepository(pool)
	couponService := coupons.NewService(couponRepo)

	orderService := orders.NewService(orderRepo, cartRepo, invRepo, cfg.DefaultCommissionPercent, orderHook).
		WithCoupons(couponService)

	// Periodically release inventory held by abandoned unpaid online orders so
	// stock cannot be drained by placing orders and never paying.
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			// Only one API server runs this per tick (load-balanced setup).
			if !a.Redis.TryLock(context.Background(), "expire-pending-orders", 100*time.Second) {
				continue
			}
			n, err := orderService.ExpireStalePendingOrders(context.Background(), 30*time.Minute)
			if err != nil {
				a.Logger.Warn("expire pending orders failed", "error", err)
				sentryx.CaptureJobError("expire_pending_orders", err)
				continue
			}
			if n > 0 {
				a.Logger.Info("expired stale pending_payment orders", "count", n)
			}
		}
	}()

	paymentService := payments.NewService(pool, paymentProvider, orderService, cfg.Payment.Currency)

	shipRepo := fulfillment.NewRepository(pool)
	shipService := fulfillment.NewService(shipRepo, courierProvider).
		WithBaseURL(cfg.App.BaseURL).
		WithNotifier(func(ctx context.Context, orderID, headline, message, courier, awb string) {
			orderNotifier.StatusUpdate(ctx, orderID, headline, message, courier, awb)
		})

	returnRepo := returns.NewRepository(pool)
	returnService := returns.NewService(returnRepo).
		WithNotifier(func(ctx context.Context, returnID string) {
			go orderNotifier.ReturnRequested(context.Background(), returnID)
		})

	// Help & Support ticketing. On create/resolve we email the customer off the
	// request path (background context so a slow SMTP send never blocks the API).
	supportRepo := support.NewRepository(pool)
	supportService := support.NewService(supportRepo).
		WithNotifier(func(ctx context.Context, ticketID, event string) {
			switch event {
			case "created":
				go orderNotifier.SupportTicketOpened(context.Background(), ticketID)
			case "resolved":
				go orderNotifier.SupportTicketResolved(context.Background(), ticketID)
			}
		})
	// Live chat across all API servers behind the load balancer.
	supportService.Hub().UseRedis(ctx, rdb, a.Logger)

	reviewRepo := reviews.NewRepository(pool)
	reviewService := reviews.NewService(reviewRepo)

	merchRepo := merchandising.NewRepository(pool)
	teamRepo := team.NewRepository(pool)

	packRepo := packaging.NewRepository(pool)
	packService := packaging.NewService(packRepo)

	settleRepo := settlements.NewRepository(pool)
	settleService := settlements.NewService(settleRepo).
		WithAuditHook(func(ctx context.Context, actorID, action, settlementID string) {
			if actorID == "" { // scheduled job: no admin actor to attribute
				return
			}
			auditLog.Action(ctx, actorID, "admin", action, "settlement", settlementID)
		}).
		WithPayoutHook(func(ctx context.Context, settlementID string) {
			go orderNotifier.PayoutProcessed(context.Background(), settlementID)
		})

	// Auto-create settlements so admin only has to send the money. Items become
	// payable 7 days after delivery; an item can only be settled once, so
	// running this repeatedly (or on several servers) is harmless.
	go func() {
		time.Sleep(time.Minute) // let the app finish starting up
		run := func() {
			if !a.Redis.TryLock(context.Background(), "auto-settlements", 5*time.Hour) {
				return
			}
			res, err := settleService.AutoGenerate(context.Background())
			if err != nil {
				a.Logger.Warn("auto settlement generation failed", "error", err)
				sentryx.CaptureJobError("auto_settlements", err)
				return
			}
			created := 0
			for _, r := range res {
				if r.SettlementID != "" {
					created++
				}
			}
			if created > 0 {
				a.Logger.Info("auto-generated seller settlements", "count", created)
			}
		}
		run()
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			run()
		}
	}()

	custRepo := customers.NewRepository(pool)
	custService := customers.NewService(custRepo).
		WithEmailVerification(
			otpStore, // reuse the auth OTP store (dev 123456 only when AllowDevCode)
			func(ctx context.Context, to, subject, html string) error {
				return dispatcher.Email.Send(ctx, notify.EmailMessage{To: to, Subject: subject, Body: html, IsHTML: true})
			},
			auth.GenerateOTPCode,
		)

	uploadHandler := uploads.NewHandler(storageProvider)

	sellerLoginURL := cfg.App.BaseURL + "/seller/login"
	authHandler := auth.NewHandler(authService, tokenManager).
		WithLoginGuard(auth.NewLoginGuard(rdb, a.Logger)).
		WithSellerRegisteredHook(func(ownerName, email, storeName string) {
			htmlBody := emailtpl.SellerWelcome(emailtpl.SellerWelcomeData{
				OwnerName: ownerName,
				StoreName: storeName,
				LoginURL:  sellerLoginURL,
			})
			_ = dispatcher.Email.Send(ctx, notify.EmailMessage{
				To:      email,
				Subject: "Welcome to ZOLIDO — let's start selling!",
				Body:    htmlBody,
				IsHTML:  true,
			})
		})
	// Rate-limit authentication endpoints (login/refresh/register/OTP) to blunt
	// brute-force, credential-stuffing, and SMS bombing. Keyed by client IP.
	//
	// Limits are per IP but generous: many real users share one IP (mobile
	// networks, offices). Password guessing is stopped by the LoginGuard
	// (per account + per IP failure counters, see auth/guard.go), not here.
	// Token refresh / me / logout are normal app traffic and get their own,
	// looser bucket so an open tab never trips the sign-in limit.
	isSession := func(c *fiber.Ctx) bool {
		p := c.Path()
		return strings.HasSuffix(p, "/auth/refresh") || strings.HasSuffix(p, "/auth/me") || strings.HasSuffix(p, "/auth/logout")
	}
	authGroup.Use(httpx.IPLimiterSkip(30, time.Minute,
		"Too many attempts. Please try again in a minute.", isSession))
	authGroup.Use(httpx.IPLimiterSkip(120, time.Minute,
		"Too many requests. Please try again in a minute.",
		func(c *fiber.Ctx) bool { return !isSession(c) }))
	authHandler.Register(authGroup)

	// Soft global cap on public storefront traffic (catalogue, banners, etc.).
	// nginx limit_req is the primary VPS shield; this is defence-in-depth.
	// Shared-IP friendly: a product page makes ~10 API calls, so 300/min is
	// about 30 pages a minute per IP. nginx limit_req sits in front.
	public.Use(httpx.IPLimiter(300, time.Minute,
		"Too many requests. Please slow down."))

	fulfillmentHandler := fulfillment.NewHandler(shipService, sellerRepo)

	platformsettings.NewHandler(pool).RegisterPublic(public)
	catalog.NewHandler(catalogService, sellerRepo).RegisterPublic(public)
	merchandising.NewHandler(merchRepo).RegisterPublic(public)
	team.NewHandler(teamRepo).RegisterPublic(public)
	reviews.NewHandler(reviewService).RegisterPublic(public)
	payments.NewHandler(paymentService).RegisterPublic(public)
	fulfillmentHandler.RegisterPublic(public, cfg.Shipping.WebhookToken)
	// Real-time support chat socket (token passed in the query string).
	support.NewHandler(supportService, sellerRepo).RegisterWS(public, tokenManager, cfg.CORS.AllowedOrigins, authRepo)

	public.Get("/sellers/:slug", func(c *fiber.Ctx) error {
		return publicSellerStore(c, sellerRepo)
	})

	couponHandler := coupons.NewHandler(couponService)

	customerGrp := v1.Group("/customer",
		// Bot/flood shield on every authenticated portal (JWT still required
		// by customerAuth below; this only caps request volume).
		// Counted per signed-in session, not per IP (see httpx.SessionKey).
		httpx.KeyLimiter(300, time.Minute, httpx.SessionKey, "Too many requests. Please slow down."),
		customerAuth, auth.AccountStatusGuard(authRepo))
	customers.NewHandler(custService).RegisterCustomer(customerGrp)
	cart.NewHandler(cartRepo).Register(customerGrp)
	couponHandler.RegisterCustomer(customerGrp, func(c *fiber.Ctx) (string, error) {
		return cartRepo.CustomerID(c.Context(), auth.From(c).UserID)
	})
	orders.NewHandler(orderService, sellerRepo).RegisterCustomer(customerGrp)
	fulfillmentHandler.RegisterCustomer(customerGrp)
	payments.NewHandler(paymentService).RegisterCustomer(customerGrp)
	returns.NewHandler(returnService, sellerRepo).RegisterCustomer(customerGrp)
	reviews.NewHandler(reviewService).RegisterCustomer(customerGrp)
	support.NewHandler(supportService, sellerRepo).RegisterCustomer(customerGrp)
	notifications.NewHandler(notifStore).Register(customerGrp)
	uploadHandler.Register(customerGrp)

	seller.Use(
		httpx.KeyLimiter(400, time.Minute, httpx.SessionKey, "Too many requests. Please slow down."),
		sellerAuth, auth.AccountStatusGuard(authRepo))
	sellers.NewHandler(sellerService).RegisterSeller(seller)
	catalog.NewHandler(catalogService, sellerRepo).RegisterSeller(seller)
	orders.NewHandler(orderService, sellerRepo).RegisterSeller(seller)
	fulfillmentHandler.RegisterSeller(seller)
	returns.NewHandler(returnService, sellerRepo).RegisterSeller(seller)
	support.NewHandler(supportService, sellerRepo).RegisterSeller(seller)
	packaging.NewHandler(packService, sellerRepo).RegisterSeller(seller)
	settlements.NewHandler(settleService, sellerRepo).RegisterSeller(seller)
	notifications.NewHandler(notifStore).Register(seller)
	uploadHandler.Register(seller)

	admin.Use(
		httpx.KeyLimiter(400, time.Minute, httpx.SessionKey, "Too many requests."),
		adminAuth)
	// Server-side authority for every admin call: re-checks the account is
	// still active and swaps in its LIVE roles/permissions (never trusts the
	// client-held token's copy). Individual routes then require a permission.
	admin.Use(auth.AdminGuard(authRepo))
	staffService := staff.NewService(
		staff.NewRepository(pool), cfg.JWT.BcryptCost, cfg.App.AdminURL("login"),
		func(ctx context.Context, to, subject, html string) error {
			return dispatcher.Email.Send(ctx, notify.EmailMessage{To: to, Subject: subject, Body: html, IsHTML: true})
		},
		func(ctx context.Context, actorID, action, entityType, entityID string) {
			auditLog.Action(ctx, actorID, "admin", action, entityType, entityID)
		},
		a.Logger, devCredLogger,
	)
	staff.NewHandler(staffService).RegisterAdmin(admin)
	platformsettings.NewHandler(pool).RegisterAdmin(admin)
	sellers.NewHandler(sellerService).RegisterAdmin(admin)
	catalog.NewHandler(catalogService, sellerRepo).RegisterAdmin(admin, tokenManager)
	orders.NewHandler(orderService, sellerRepo).RegisterAdmin(admin)
	fulfillmentHandler.RegisterAdmin(admin)
	merchandising.NewHandler(merchRepo).RegisterAdmin(admin)
	team.NewHandler(teamRepo).RegisterAdmin(admin)
	couponHandler.RegisterAdmin(admin)
	returns.NewHandler(returnService, sellerRepo).RegisterAdmin(admin)
	support.NewHandler(supportService, sellerRepo).RegisterAdmin(admin)
	customers.NewHandler(custService).RegisterAdmin(admin, auditLog)
	reviews.NewHandler(reviewService).RegisterAdmin(admin)
	packaging.NewHandler(packService, sellerRepo).RegisterAdmin(admin)
	settlements.NewHandler(settleService, sellerRepo).RegisterAdmin(admin)
	audit.NewHandler(auditLog).RegisterAdmin(admin)
	notifications.NewHandler(notifStore).Register(admin)
	uploadHandler.Register(admin) // admin image uploads (banners, etc.)

	v1.Get("/me/notifications", anyAuth, func(c *fiber.Ctx) error {
		return notificationsPassthrough(c, notifStore)
	})

	_ = ctx
}

func sellerEventMessage(event string) (title, body string) {
	switch event {
	case "seller.approved":
		return "Seller account approved", "Congratulations! Your ZOLIDO seller account has been approved. You can now start listing products."
	case "seller.rejected":
		return "Seller application rejected", "Your seller application was not approved. Please review the notes and re-apply."
	case "seller.suspended":
		return "Seller account suspended", "Your seller account has been suspended. Please contact support."
	case "seller.blocked":
		return "Seller account blocked", "Your seller account has been blocked."
	case "seller.activated", "seller.unsuspended", "seller.unblocked":
		return "Seller account reactivated", "Your seller account is active again."
	case "seller.submitted":
		return "Application submitted", "Your onboarding application has been submitted and is under review."
	default:
		return "Account update", "There is an update on your seller account."
	}
}

func sellerEventHTML(event, ownerName, storeName, baseURL string) (string, string) {
	supportURL := "mailto:seller-support@zolido.in"
	dashURL := baseURL + "/seller/dashboard"
	reApplyURL := baseURL + "/seller/onboarding"

	switch event {
	case "seller.approved":
		return emailtpl.SellerApproved(emailtpl.SellerApprovedData{
			OwnerName: ownerName, StoreName: storeName,
			DashURL: dashURL, ListingURL: dashURL + "/products/new",
		}), "Your ZOLIDO seller account is approved — start selling today!"
	case "seller.rejected":
		return emailtpl.SellerRejected(emailtpl.SellerRejectedData{
			OwnerName: ownerName, StoreName: storeName, ReApplyURL: reApplyURL,
		}), "ZOLIDO — Update on your seller application"
	case "seller.suspended":
		return emailtpl.SellerSuspended(emailtpl.SellerSuspendedData{
			OwnerName: ownerName, StoreName: storeName, SupportURL: supportURL,
		}), "Your ZOLIDO seller account has been suspended"
	case "seller.submitted":
		return emailtpl.SellerSubmitted(emailtpl.SellerSubmittedData{
			OwnerName: ownerName, StoreName: storeName,
		}), "ZOLIDO — Your seller application is under review"
	default:
		return "", ""
	}
}
