package sellers

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/zolido/backend/internal/shipping"
	"log/slog"
	"net/mail"
	"regexp"
	"strings"

	"github.com/zolido/backend/internal/httpx"
)

// LifecycleHook is called after a seller status change so other modules
// (audit, notifications) can react without the sellers package depending on them.
type LifecycleHook func(ctx context.Context, sellerID, event, actorID string)

// ContractVersion identifies the commission-agreement text a seller signed.
// Bump this when the agreement wording changes.
const ContractVersion = "2024-01"

// Service holds seller business logic.
type Service struct {
	repo              *Repository
	hook              LifecycleHook
	defaultCommission float64
	bcryptCost        int
	pickupProvider    shipping.Provider
}

// NewService builds a seller Service. hook may be nil.
func NewService(repo *Repository, hook LifecycleHook) *Service {
	if hook == nil {
		hook = func(context.Context, string, string, string) {}
	}
	return &Service{repo: repo, hook: hook, defaultCommission: 12.0, bcryptCost: 10}
}

// WithPickupProvider attaches the courier used to register pickup points.
func (s *Service) WithPickupProvider(p shipping.Provider) *Service { s.pickupProvider = p; return s }

// WithBcryptCost sets the cost used when hashing a changed password.
func (s *Service) WithBcryptCost(cost int) *Service {
	if cost > 0 {
		s.bcryptCost = cost
	}
	return s
}

// WithDefaultCommission sets the marketplace default commission percent shown
// in (and stored with) the seller contract.
func (s *Service) WithDefaultCommission(pct float64) *Service {
	if pct > 0 {
		s.defaultCommission = pct
	}
	return s
}

// DefaultCommission returns the marketplace default commission percent.
func (s *Service) DefaultCommission() float64 { return s.defaultCommission }

// Repo exposes the repository for lookups used by other modules.
func (s *Service) Repo() *Repository { return s.repo }

// GetByUser returns the seller profile for a user.
func (s *Service) GetByUser(ctx context.Context, userID string) (*Seller, error) {
	seller, err := s.repo.FindByUserID(ctx, userID)
	if err == ErrNotFound {
		return nil, httpx.NotFound("seller_not_found", "Seller profile not found")
	}
	return seller, err
}

// GetOnboarding returns onboarding progress.
func (s *Service) GetOnboarding(ctx context.Context, sellerID string) (*Onboarding, error) {
	o, err := s.repo.GetOnboarding(ctx, sellerID)
	if err == ErrNotFound {
		return nil, httpx.NotFound("onboarding_not_found", "Onboarding not started")
	}
	return o, err
}

// SaveBusinessInfo updates business info and marks the business step complete.
func (s *Service) SaveBusinessInfo(ctx context.Context, sellerID string, in Seller) error {
	if in.LegalBusinessName == "" || in.OwnerName == "" {
		return httpx.BadRequest("validation_failed", "Business name and owner name are required")
	}
	if err := s.repo.UpdateBusinessInfo(ctx, sellerID, in); err != nil {
		return err
	}
	return s.repo.MarkOnboardingStep(ctx, sellerID, "business")
}

// CompleteStep marks an onboarding step complete.
func (s *Service) CompleteStep(ctx context.Context, sellerID, step string) error {
	// Locked once submitted/approved, same as the other onboarding writes.
	if err := s.ensureOnboardingEditable(ctx, sellerID); err != nil {
		return err
	}
	return s.repo.MarkOnboardingStep(ctx, sellerID, step)
}

// GetBundle returns the seller profile + onboarding + saved bank & pickup so the
// UI can prefill and never re-ask data the seller already provided.
func (s *Service) GetBundle(ctx context.Context, sellerID string) (*OnboardingBundle, error) {
	seller, err := s.repo.FindByID(ctx, sellerID)
	if err == ErrNotFound {
		return nil, httpx.NotFound("seller_not_found", "Seller not found")
	} else if err != nil {
		return nil, err
	}
	onb, err := s.repo.GetOnboarding(ctx, sellerID)
	if err != nil && err != ErrNotFound {
		return nil, err
	}
	bank, err := s.repo.GetBankAccount(ctx, sellerID)
	if err != nil {
		return nil, err
	}
	pickup, err := s.repo.GetPickupAddress(ctx, sellerID)
	if err != nil {
		return nil, err
	}
	return &OnboardingBundle{Seller: seller, Onboarding: onb, Bank: bank, Pickup: pickup}, nil
}

// storeNameEditable reports whether a seller may still change their store name.
// Once the store is submitted for review or approved, the name is locked (it is
// customer-facing and tied to the public store slug).
func storeNameEditable(status string) bool {
	return status == "pending" || status == "rejected"
}

// UpdateProfile lets a seller edit their own store description and notification
// preferences. The store name is only accepted while the store is still
// editable (pending/rejected); for approved/under_review stores it is ignored,
// so an approved store name can never be changed.
func (s *Service) UpdateProfile(ctx context.Context, sellerID string, in ProfileUpdate) (*Seller, error) {
	seller, err := s.repo.FindByID(ctx, sellerID)
	if err == ErrNotFound {
		return nil, httpx.NotFound("seller_not_found", "Seller not found")
	} else if err != nil {
		return nil, err
	}
	if !storeNameEditable(seller.Status) {
		// Lock the name to its current value regardless of what was sent.
		in.StoreName = seller.StoreName
	} else if strings.TrimSpace(in.StoreName) == "" {
		return nil, httpx.BadRequest("validation_failed", "Store name is required")
	} else {
		in.StoreName = strings.TrimSpace(in.StoreName)
	}
	// Resolve the COD flag: honour an explicit value from the client, otherwise
	// keep the seller's current setting unchanged.
	if in.CODEnabledPtr != nil {
		in.CODEnabled = *in.CODEnabledPtr
	} else {
		in.CODEnabled = seller.CODEnabled
	}
	if err := s.repo.UpdateProfile(ctx, sellerID, in); err != nil {
		if err == ErrNotFound {
			return nil, httpx.NotFound("seller_not_found", "Seller not found")
		}
		return nil, err
	}
	return s.repo.FindByID(ctx, sellerID)
}

// ChangePassword verifies the current password and sets a new strong one for
// the seller's user account, revoking other sessions.
func (s *Service) ChangePassword(ctx context.Context, userID, current, next string) error {
	current = strings.TrimSpace(current)
	if current == "" {
		return httpx.BadRequest("validation_failed", "Current password is required")
	}
	if msg := StrongPasswordError(next); msg != "" {
		return httpx.BadRequest("weak_password", msg)
	}
	hash, err := s.repo.PasswordHashForUser(ctx, userID)
	if err == ErrNotFound {
		return httpx.NotFound("user_not_found", "User not found")
	} else if err != nil {
		return err
	}
	if !checkPassword(hash, current) {
		return httpx.Unauthorized("invalid_password", "Your current password is incorrect")
	}
	newHash, err := hashPassword(next, s.bcryptCost)
	if err != nil {
		return httpx.Internal("failed to hash password")
	}
	return s.repo.SetPassword(ctx, userID, newHash)
}

// onboardingEditable reports whether the seller may still change onboarding
// data (owner, bank, pickup, contract). Once the application is submitted
// (under_review) or decided (approved/suspended/blocked), these are LOCKED so
// important details like the pickup address can't be changed afterwards. A
// rejected seller may edit again while resubmitting.
func onboardingEditable(status string) bool {
	return status == "pending" || status == "rejected"
}

// ensureOnboardingEditable returns a 403 if the seller's onboarding data is
// locked (already submitted/approved).
func (s *Service) ensureOnboardingEditable(ctx context.Context, sellerID string) error {
	seller, err := s.repo.FindByID(ctx, sellerID)
	if err == ErrNotFound {
		return httpx.NotFound("seller_not_found", "Seller not found")
	} else if err != nil {
		return err
	}
	if !onboardingEditable(seller.Status) {
		return httpx.Forbidden("onboarding_locked", "Your details are locked after submission. Contact support to change them.")
	}
	return nil
}

var (
	panRe   = regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]$`)
	gstRe   = regexp.MustCompile(`^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$`)
	phoneRe = regexp.MustCompile(`^[0-9]{10}$`)
)

// FillBusinessInfo lets a seller add business details that are still missing
// (GST, PAN, legal name, business type, contact email/phone). Values already on
// file are NEVER changed — this works even after approval, when the rest of the
// profile is locked. Returns the updated seller.
func (s *Service) FillBusinessInfo(ctx context.Context, sellerID string, in Seller) (*Seller, error) {
	in.LegalBusinessName = strings.TrimSpace(in.LegalBusinessName)
	in.BusinessType = strings.TrimSpace(in.BusinessType)
	in.OwnerName = strings.TrimSpace(in.OwnerName)
	in.ContactEmail = strings.TrimSpace(in.ContactEmail)
	in.ContactPhone = strings.TrimSpace(in.ContactPhone)
	in.GSTNumber = strings.ToUpper(strings.TrimSpace(in.GSTNumber))
	in.PANNumber = strings.ToUpper(strings.TrimSpace(in.PANNumber))

	if in.PANNumber != "" && !panRe.MatchString(in.PANNumber) {
		return nil, httpx.BadRequest("validation_failed", "Enter a valid 10-character PAN (e.g. ABCDE1234F)")
	}
	if in.GSTNumber != "" && !gstRe.MatchString(in.GSTNumber) {
		return nil, httpx.BadRequest("validation_failed", "Enter a valid 15-character GSTIN (e.g. 22ABCDE1234F1Z5)")
	}
	if in.ContactEmail != "" {
		if _, err := mail.ParseAddress(in.ContactEmail); err != nil {
			return nil, httpx.BadRequest("validation_failed", "Enter a valid contact email")
		}
	}
	if in.ContactPhone != "" {
		digits := strings.NewReplacer(" ", "", "-", "", "+91", "").Replace(in.ContactPhone)
		if !phoneRe.MatchString(digits) {
			return nil, httpx.BadRequest("validation_failed", "Enter a valid 10-digit contact phone")
		}
		in.ContactPhone = digits
	}

	if err := s.repo.FillMissingBusinessInfo(ctx, sellerID, in); err != nil {
		if err == ErrNotFound {
			return nil, httpx.NotFound("seller_not_found", "Seller not found")
		}
		return nil, err
	}
	return s.repo.FindByID(ctx, sellerID)
}

// onboardingLocked reports whether the seller's onboarding data is locked.
func (s *Service) onboardingLocked(ctx context.Context, sellerID string) (bool, error) {
	seller, err := s.repo.FindByID(ctx, sellerID)
	if err == ErrNotFound {
		return false, httpx.NotFound("seller_not_found", "Seller not found")
	} else if err != nil {
		return false, err
	}
	return !onboardingEditable(seller.Status), nil
}

// SaveOwnerInfo persists owner/business/tax details for the onboarding.
func (s *Service) SaveOwnerInfo(ctx context.Context, sellerID string, in Seller) error {
	if err := s.ensureOnboardingEditable(ctx, sellerID); err != nil {
		return err
	}
	if in.OwnerName == "" {
		return httpx.BadRequest("validation_failed", "Owner name is required")
	}
	return s.repo.UpdateOwnerInfo(ctx, sellerID, in)
}

// SaveBank validates and persists the seller payout bank account.
func (s *Service) SaveBank(ctx context.Context, sellerID string, b BankAccount) error {
	locked, err := s.onboardingLocked(ctx, sellerID)
	if err != nil {
		return err
	}
	if locked {
		// Locked after submission/approval — but a seller with NO bank account on
		// file may still add one (an existing account is never replaced).
		existing, err := s.repo.GetBankAccount(ctx, sellerID)
		if err != nil {
			return err
		}
		if existing != nil {
			return httpx.Forbidden("onboarding_locked", "Your details are locked after submission. Contact support to change them.")
		}
	}
	if b.AccountHolder == "" || len(b.AccountNumber) < 8 || b.IFSC == "" {
		return httpx.BadRequest("validation_failed", "Account holder, a valid account number and IFSC are required")
	}
	return s.repo.SaveBankAccount(ctx, sellerID, b)
}

// SavePickup validates and persists the seller pickup / store location.
func (s *Service) SavePickup(ctx context.Context, sellerID string, a PickupAddress) error {
	locked, err := s.onboardingLocked(ctx, sellerID)
	if err != nil {
		return err
	}
	if locked {
		existing, err := s.repo.GetPickupAddress(ctx, sellerID)
		if err != nil {
			return err
		}
		if existing != nil {
			return httpx.Forbidden("onboarding_locked", "Your details are locked after submission. Contact support to change them.")
		}
	}
	if s.pickupProvider == nil {
		return httpx.Internal("pickup provider is unavailable")
	}
	if a.ContactName == "" || a.ContactPhone == "" || strings.TrimSpace(a.Line1) == "" || a.City == "" || a.State == "" || a.Pincode == "" {
		return httpx.BadRequest("validation_failed", "Contact, address, city, state and pincode are required")
	}
	pickupAddressIdentifier := regexp.MustCompile(`(?i)(house\s*(no\.?|number)|h\.?\s*no\.?|flat\s*(no\.?|number)|shop\s*(no\.?|number)|road\s*(no\.?|number)|plot\s*(no\.?|number)|door\s*(no\.?|number))\s*[:#.-]?\s*[a-z0-9-]+`)
	if !pickupAddressIdentifier.MatchString(a.Line1) {
		return httpx.BadRequest("pickup_address_number_required", "House / Flat Number, Shop Number or Road Number is required in Address Line 1.")
	}
	id := strings.ReplaceAll(sellerID, "-", "")
	if len(id) > 10 {
		id = id[:10]
	}
	a.ProviderNickname = fmt.Sprintf("seller_%s_%s", id, strings.ReplaceAll(uuid.NewString()[:8], "-", ""))
	var sellerEmail, vendorName string
	_ = s.repo.pool.QueryRow(ctx, `SELECT coalesce(contact_email::text,''),coalesce(store_name,'') FROM sellers WHERE id=$1`, sellerID).Scan(&sellerEmail, &vendorName)
	registered, regErr := s.pickupProvider.RegisterPickupLocation(ctx, shipping.PickupLocationInput{Nickname: a.ProviderNickname, Address: shipping.Address{Name: a.ContactName, Phone: a.ContactPhone, Line1: a.Line1, Line2: a.Line2, City: a.City, State: a.State, Pincode: a.Pincode, Country: a.Country}, Email: sellerEmail, VendorName: vendorName})
	if regErr != nil {
		// Log the courier's validation response for diagnosis; never log the submitted address payload.
		slog.Error("seller pickup registration failed", "seller_id", sellerID, "provider", s.pickupProvider.Name(), "error", regErr)
		msg := "Pickup address could not be registered. Check the address details and try again. Your existing pickup address is unchanged."
		if strings.Contains(strings.ToLower(regErr.Error()), "address line 1") {
			msg = "House / Flat number or Road number is missing. Please enter it in Address line 1 and save again. Your existing pickup address is unchanged."
		}
		return httpx.Conflict("pickup_registration_failed", msg)
	}
	if strings.TrimSpace(registered) != "" {
		a.ProviderNickname = registered
	}
	return s.repo.SavePickupAddress(ctx, sellerID, a)
}

// SignContract records the seller's acceptance of the commission agreement at
// the marketplace default rate.
func (s *Service) SignContract(ctx context.Context, sellerID, signedName string) error {
	if err := s.ensureOnboardingEditable(ctx, sellerID); err != nil {
		return err
	}
	if signedName == "" {
		return httpx.BadRequest("validation_failed", "Please type your full legal name to sign")
	}
	return s.repo.SignContract(ctx, sellerID, signedName, ContractVersion, s.defaultCommission)
}

// SubmitApplication submits onboarding for admin review. It enforces that the
// required steps (owner details, bank, pickup, signed contract) are done, and
// applies the resubmit cap: after MaxResubmits rejected attempts the account is
// permanently blocked instead of going back under review.
func (s *Service) SubmitApplication(ctx context.Context, sellerID string) error {
	seller, err := s.repo.FindByID(ctx, sellerID)
	if err == ErrNotFound {
		return httpx.NotFound("seller_not_found", "Seller not found")
	} else if err != nil {
		return err
	}
	if seller.Status == "blocked" {
		return httpx.Forbidden("seller_blocked", "Your account is blocked and cannot be resubmitted")
	}
	if seller.Status != "pending" && seller.Status != "rejected" {
		return httpx.BadRequest("not_submittable", "Your application cannot be submitted in its current state")
	}
	// A rejected seller who has already used all attempts is permanently blocked.
	if seller.Status == "rejected" && seller.ResubmitCount >= MaxResubmits {
		_ = s.repo.SetStatus(ctx, sellerID, "blocked",
			"Application rejected after the maximum number of attempts.", "")
		s.hook(ctx, sellerID, "seller.blocked", "")
		return httpx.Forbidden("resubmit_limit", "You have reached the maximum number of resubmissions. Your account is now blocked.")
	}
	onb, err := s.repo.GetOnboarding(ctx, sellerID)
	if err != nil {
		return httpx.BadRequest("onboarding_incomplete", "Please complete onboarding before submitting")
	}
	if !onb.BusinessCompleted || !onb.BankCompleted || !onb.PickupCompleted || !onb.ContractCompleted {
		return httpx.BadRequest("onboarding_incomplete", "Complete owner details, bank, pickup location and the contract before submitting")
	}
	if _, err := s.repo.SubmitOnboarding(ctx, sellerID); err != nil {
		if err == ErrNotFound {
			return httpx.BadRequest("not_submittable", "Your application cannot be submitted in its current state")
		}
		return err
	}
	s.hook(ctx, sellerID, "seller.submitted", "")
	return nil
}

// ---- admin ----

// List returns sellers for admin management.
func (s *Service) List(ctx context.Context, status string, limit, offset int) ([]Seller, int64, error) {
	return s.repo.List(ctx, status, limit, offset)
}

// Get returns a seller by id (admin).
func (s *Service) Get(ctx context.Context, id string) (*Seller, error) {
	seller, err := s.repo.FindByID(ctx, id)
	if err == ErrNotFound {
		return nil, httpx.NotFound("seller_not_found", "Seller not found")
	}
	return seller, err
}

// transition applies an admin status change and fires the lifecycle hook.
func (s *Service) transition(ctx context.Context, sellerID, status, reason, event, adminID string) error {
	if err := s.repo.SetStatus(ctx, sellerID, status, reason, adminID); err == ErrNotFound {
		return httpx.NotFound("seller_not_found", "Seller not found")
	} else if err != nil {
		return err
	}
	s.hook(ctx, sellerID, event, adminID)
	return nil
}

func (s *Service) Approve(ctx context.Context, sellerID, adminID string) error {
	return s.transition(ctx, sellerID, "approved", "", "seller.approved", adminID)
}
func (s *Service) Reject(ctx context.Context, sellerID, reason, adminID string) error {
	if reason == "" {
		return httpx.BadRequest("validation_failed", "Rejection reason is required")
	}
	return s.transition(ctx, sellerID, "rejected", reason, "seller.rejected", adminID)
}
func (s *Service) Suspend(ctx context.Context, sellerID, reason, adminID string) error {
	return s.transition(ctx, sellerID, "suspended", reason, "seller.suspended", adminID)
}
func (s *Service) Activate(ctx context.Context, sellerID, adminID string) error {
	return s.transition(ctx, sellerID, "approved", "", "seller.activated", adminID)
}
func (s *Service) Block(ctx context.Context, sellerID, reason, adminID string) error {
	return s.transition(ctx, sellerID, "blocked", reason, "seller.blocked", adminID)
}

// Unsuspend lifts a suspension, returning the seller to approved (active).
func (s *Service) Unsuspend(ctx context.Context, sellerID, adminID string) error {
	return s.transition(ctx, sellerID, "approved", "", "seller.unsuspended", adminID)
}

// Unblock lifts a block. The seller returns to approved standing (admin's call).
func (s *Service) Unblock(ctx context.Context, sellerID, adminID string) error {
	return s.transition(ctx, sellerID, "approved", "", "seller.unblocked", adminID)
}
