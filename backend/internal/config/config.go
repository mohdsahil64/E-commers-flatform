// Package config loads all application configuration from environment
// variables. It is the single source of truth for runtime configuration and
// keeps the rest of the codebase free of direct os.Getenv calls.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config is the fully-resolved application configuration.
type Config struct {
	App      AppConfig
	DB       DBConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Storage  StorageConfig
	Payment  PaymentConfig
	Shipping ShippingConfig
	Email    EmailConfig
	SMS      SMSConfig
	CORS     CORSConfig
	Sentry   SentryConfig

	// Marketplace defaults
	DefaultCommissionPercent float64
	// PlatformFee is the flat per-order fee charged to the customer (INR).
	PlatformFee float64
	DefaultCurrency          string
}

type AppConfig struct {
	Name     string
	Env      string
	Port     string
	BaseURL  string
	LogLevel string
	// AdminDeskPath is the secret SPA URL prefix (e.g. /z-ops-k7m2). Not the API /admin group.
	AdminDeskPath string
}

func (a AppConfig) IsProduction() bool { return a.Env == "production" }

// AdminURL builds a public Admin Desk link under the secret path
// (e.g. https://zolido.in/z-ops-k7m2/login). APP_BASE_URL must be the
// public site origin used in emails, not the internal API listen address.
func (a AppConfig) AdminURL(subpath string) string {
	desk := strings.TrimSpace(a.AdminDeskPath)
	if desk == "" {
		desk = "/z-ops-k7m2"
	}
	if !strings.HasPrefix(desk, "/") {
		desk = "/" + desk
	}
	desk = strings.TrimRight(desk, "/")
	base := strings.TrimRight(a.BaseURL, "/")
	sub := strings.TrimLeft(subpath, "/")
	if sub == "" {
		return base + desk + "/"
	}
	return base + desk + "/" + sub
}

type DBConfig struct {
	URL string
	// ReadURLs is a comma-separated list of read-replica DSNs (optional).
	// Public catalogue reads go there; everything else uses URL.
	ReadURLs string
	// ReadMaxLagSeconds takes a replica out of rotation when it is further
	// behind the primary than this.
	ReadMaxLagSeconds int
}

type RedisConfig struct {
	URL string
	// QueueWorkers is how many background e-mail workers this process runs.
	// Set 0 on API servers when a dedicated cmd/worker process handles jobs.
	QueueWorkers int
}

type JWTConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	BcryptCost    int
}

// StorageConfig configures media storage. The active backend is chosen by
// Provider ("local" or "cloudinary").
//
// local:      files are written under LocalRoot and served by the API's /media
//
//	static route. PublicBaseURL is the URL prefix the frontends use.
//
// cloudinary: files are uploaded to Cloudinary; objects are delivered straight
//
//	from Cloudinary's global CDN (fast loads). The stored object key
//	is reused verbatim as the Cloudinary public_id, so existing DB
//	image keys keep resolving after the one-time migration.
type StorageConfig struct {
	Provider      string // "local" (default) | "cloudinary"
	LocalRoot     string
	PublicBaseURL string

	// Cloudinary credentials (only used when Provider == "cloudinary").
	CloudinaryCloudName string
	CloudinaryAPIKey    string
	CloudinaryAPISecret string
	// Optional folder prefix applied to Cloudinary public_ids. Empty by default
	// so keys map 1:1 with the local layout (admin/..., seller/..., etc.).
	CloudinaryFolder string
}

type PaymentConfig struct {
	Provider      string // mock | razorpay | stripe
	KeyID         string
	KeySecret     string
	WebhookSecret string
	Currency      string
}

type ShippingConfig struct {
	Provider     string // mock | shiprocket | delhivery | bluedart
	APIKey       string
	APISecret    string
	BaseURL      string
	WebhookToken string // shared token validated on the courier tracking webhook
}

type EmailConfig struct {
	Provider string // log | smtp | ses
	From     string
	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
}

type SMSConfig struct {
	Provider string // log (dev/test OTP) | apihome (real SMS)
	SenderID string
	APIKey   string
	BaseURL  string // SMS gateway endpoint (apihome bulksms API)
	// TestMode forces the log OTP sender + fixed code 123456 (customer login
	// testing). Ignored when App.Env is production.
	TestMode bool
}

type CORSConfig struct {
	AllowedOrigins []string
}

// SentryConfig configures crash / error reporting. Empty DSN disables Sentry.
type SentryConfig struct {
	DSN              string
	TracesSampleRate float64
}

// Load reads configuration from the environment. It attempts to load `.env`
// files first (ignored if absent) so local development is friction-free.
//
// Environment-aware loading, so the SAME checkout runs correctly on a laptop
// and on the server with no manual edits:
//
//  1. Real OS environment variables always win (nothing below overrides them).
//  2. APP_ENV decides which override file is layered on top of the base .env:
//     - APP_ENV=production            -> .env.production
//     - APP_ENV=development (default) -> .env.local  (then .env.development)
//     These override files hold machine-specific values (DB URL, secrets,
//     domain, provider keys). The override is loaded BEFORE the base .env so,
//     with godotenv's "first-writer-wins" semantics, its values take priority.
//  3. .env is the shared base (committed-safe defaults / common settings).
//
// So on your Mac you keep a `.env.local`; on the VPS you keep a
// `.env.production`; both can share a plain `.env`. Whichever machine you run
// on picks up its own file automatically based on APP_ENV. If no override file
// exists, it falls back to plain `.env` exactly as before (backward compatible).
func Load() (*Config, error) {
	loadDotenvFiles()

	cfg := &Config{
		App: AppConfig{
			Name:          getEnv("APP_NAME", "ZOLIDO"),
			Env:           getEnv("APP_ENV", "development"),
			Port:          getEnv("APP_PORT", "8080"),
			BaseURL:       getEnv("APP_BASE_URL", "http://localhost:8080"),
			LogLevel:      getEnv("LOG_LEVEL", "debug"),
			AdminDeskPath: getEnv("ADMIN_DESK_PATH", "/z-ops-k7m2"),
		},
		DB: DBConfig{
			URL:               resolveDatabaseURL(),
			ReadURLs:          getEnv("DATABASE_READ_URLS", ""),
			ReadMaxLagSeconds: getEnvInt("DB_READ_MAX_LAG_SECONDS", 10),
		},
		Redis: RedisConfig{
			URL:          getEnv("REDIS_URL", "redis://localhost:6379/0"),
			QueueWorkers: getEnvInt("QUEUE_WORKERS", 2),
		},
		JWT: JWTConfig{
			AccessSecret:  getEnv("JWT_ACCESS_SECRET", "dev-access-secret"),
			RefreshSecret: getEnv("JWT_REFRESH_SECRET", "dev-refresh-secret"),
			AccessTTL:     time.Duration(getEnvInt("JWT_ACCESS_TTL_MINUTES", 30)) * time.Minute,
			RefreshTTL:    time.Duration(getEnvInt("JWT_REFRESH_TTL_HOURS", 168)) * time.Hour,
			BcryptCost:    getEnvInt("BCRYPT_COST", 12),
		},
		Storage: resolveStorageConfig(),
		Payment: PaymentConfig{
			Provider:      getEnv("PAYMENT_PROVIDER", "mock"),
			KeyID:         getEnv("PAYMENT_KEY_ID", ""),
			KeySecret:     getEnv("PAYMENT_KEY_SECRET", ""),
			WebhookSecret: getEnv("PAYMENT_WEBHOOK_SECRET", ""),
			Currency:      getEnv("PAYMENT_CURRENCY", "INR"),
		},
		Shipping: ShippingConfig{
			Provider:     getEnv("SHIPPING_PROVIDER", "mock"),
			APIKey:       getEnv("SHIPPING_API_KEY", ""),
			APISecret:    getEnv("SHIPPING_API_SECRET", ""),
			BaseURL:      getEnv("SHIPPING_BASE_URL", ""),
			WebhookToken: strings.TrimSpace(getEnv("SHIPPING_WEBHOOK_TOKEN", "")),
		},
		Email: EmailConfig{
			Provider: getEnv("EMAIL_PROVIDER", "log"),
			From:     getEnv("EMAIL_FROM", "no-reply@zolido.local"),
			SMTPHost: getEnv("SMTP_HOST", ""),
			SMTPPort: getEnvInt("SMTP_PORT", 587),
			SMTPUser: getEnv("SMTP_USER", ""),
			SMTPPass: getEnv("SMTP_PASSWORD", ""),
		},
		SMS: SMSConfig{
			// "log" (default) = development: OTPs are logged and the fixed test
			// code 123456 is accepted (no real SMS). Set SMS_PROVIDER=apihome
			// with SMS_API_KEY to send real OTP SMS via the apihome bulksms API.
			Provider: getEnv("SMS_PROVIDER", "log"),
			SenderID: getEnv("SMS_SENDER_ID", "CRLTOS"),
			APIKey:   getEnv("SMS_API_KEY", ""),
			BaseURL:  getEnv("SMS_BASE_URL", "https://apihome.in/panel/api/bulksms/"),
			// OTP_TEST_MODE=true keeps customer login on fixed code 123456
			// (no real SMS). Forced off in production via validateProduction.
			TestMode: getEnvBool("OTP_TEST_MODE", true),
		},
		CORS: CORSConfig{
			AllowedOrigins: splitAndTrim(getEnv("CORS_ALLOWED_ORIGINS",
				"http://localhost:5173,http://localhost:5174,http://localhost:5175")),
		},
		Sentry: SentryConfig{
			DSN:              getEnv("SENTRY_DSN", ""),
			TracesSampleRate: getEnvFloat("SENTRY_TRACES_SAMPLE_RATE", 0.1),
		},
		DefaultCommissionPercent: getEnvFloat("DEFAULT_COMMISSION_PERCENT", 12.0),
		PlatformFee:              getEnvFloat("PLATFORM_FEE", 23.0),
		DefaultCurrency:          getEnv("DEFAULT_CURRENCY", "INR"),
	}

	if err := cfg.validateProduction(); err != nil {
		return nil, err
	}
	// Never accept the fixed OTP bypass on a production box.
	if cfg.App.IsProduction() {
		cfg.SMS.TestMode = false
	}

	return cfg, nil
}

// validateProduction refuses to start with insecure defaults when running in a
// production environment. In development these checks are skipped so the app
// stays friction-free.
func (c *Config) validateProduction() error {
	if !c.App.IsProduction() {
		return nil
	}
	var problems []string
	if c.JWT.AccessSecret == "" || c.JWT.AccessSecret == "dev-access-secret" {
		problems = append(problems, "JWT_ACCESS_SECRET must be set to a strong secret")
	}
	if c.JWT.RefreshSecret == "" || c.JWT.RefreshSecret == "dev-refresh-secret" {
		problems = append(problems, "JWT_REFRESH_SECRET must be set to a strong secret")
	}
	if c.JWT.AccessSecret == c.JWT.RefreshSecret {
		problems = append(problems, "JWT access and refresh secrets must differ")
	}
	if strings.EqualFold(c.Payment.Provider, "mock") || c.Payment.Provider == "" {
		problems = append(problems, "PAYMENT_PROVIDER must be a real gateway (not 'mock') in production")
	}
	if strings.EqualFold(c.Payment.Provider, "razorpay") {
		if c.Payment.KeyID == "" || c.Payment.KeySecret == "" {
			problems = append(problems, "PAYMENT_KEY_ID and PAYMENT_KEY_SECRET are required for razorpay")
		}
		if c.Payment.WebhookSecret == "" {
			problems = append(problems, "PAYMENT_WEBHOOK_SECRET is required for razorpay webhooks")
		}
		if !strings.HasPrefix(c.Payment.KeyID, "rzp_") {
			problems = append(problems, "PAYMENT_KEY_ID must be a Razorpay key (rzp_test_* or rzp_live_*)")
		}
	}
	if c.Payment.Provider != "" &&
		!strings.EqualFold(c.Payment.Provider, "mock") &&
		!strings.EqualFold(c.Payment.Provider, "razorpay") {
		problems = append(problems, "PAYMENT_PROVIDER must be 'razorpay' in production (got '"+c.Payment.Provider+"')")
	}
	if len(c.CORS.AllowedOrigins) == 0 {
		problems = append(problems, "CORS_ALLOWED_ORIGINS must list explicit origins in production")
	}
	// If a real courier is configured, require its credentials + webhook token so
	// shipments and tracking callbacks are authenticated. The mock courier is
	// still allowed in production for self-ship-only deployments.
	if !strings.EqualFold(c.Shipping.Provider, "mock") && c.Shipping.Provider != "" {
		if c.Shipping.APIKey == "" || c.Shipping.APISecret == "" {
			problems = append(problems, "SHIPPING_API_KEY and SHIPPING_API_SECRET are required for the configured courier")
		}
		if c.Shipping.WebhookToken == "" {
			problems = append(problems, "SHIPPING_WEBHOOK_TOKEN must be set to authenticate courier tracking webhooks")
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("insecure production configuration: %s", strings.Join(problems, "; "))
	}
	return nil
}

// resolveStorageConfig builds the media StorageConfig from the environment.
//
// Cloudinary credentials are read from this project's existing .env variable
// names first (NAME_CLOUDINARY / API_KEY_CLOUDINART / SECRET_KEY), falling back
// to the conventional CLOUDINARY_* names. When a cloud name + api key + secret
// are all present the provider defaults to "cloudinary" (unless STORAGE_PROVIDER
// explicitly overrides); otherwise it stays on local-disk storage.
func resolveStorageConfig() StorageConfig {
	cloudName := firstNonEmpty(
		os.Getenv("NAME_CLOUDINARY"),
		os.Getenv("CLOUDINARY_CLOUD_NAME"),
	)
	apiKey := firstNonEmpty(
		os.Getenv("API_KEY_CLOUDINART"), // note: existing .env has this spelling
		os.Getenv("API_KEY_CLOUDINARY"),
		os.Getenv("CLOUDINARY_API_KEY"),
	)
	apiSecret := firstNonEmpty(
		os.Getenv("CLOUDINARY_API_SECRET"),
		os.Getenv("SECRET_KEY_CLOUDINARY"),
		os.Getenv("SECRET_KEY"),
	)

	haveCloudinary := cloudName != "" && apiKey != "" && apiSecret != ""

	// Provider selection: explicit STORAGE_PROVIDER wins; otherwise auto-pick
	// cloudinary when credentials are present, else local.
	provider := strings.ToLower(getEnv("STORAGE_PROVIDER", ""))
	if provider == "" {
		if haveCloudinary {
			provider = "cloudinary"
		} else {
			provider = "local"
		}
	}

	// For Cloudinary the public base URL defaults to the account's CDN delivery
	// prefix, so the frontends' existing resolveMediaUrl(base, key) keeps
	// working with no change: base + "/" + key → a valid Cloudinary URL.
	defaultPublicBase := "http://localhost:8080/media"
	if provider == "cloudinary" && cloudName != "" {
		defaultPublicBase = "https://res.cloudinary.com/" + cloudName + "/image/upload"
	}

	return StorageConfig{
		Provider:            provider,
		LocalRoot:           getEnv("STORAGE_LOCAL_ROOT", "./.data/storage"),
		PublicBaseURL:       getEnv("STORAGE_PUBLIC_BASE_URL", defaultPublicBase),
		CloudinaryCloudName: cloudName,
		CloudinaryAPIKey:    apiKey,
		CloudinaryAPISecret: apiSecret,
		CloudinaryFolder:    getEnv("CLOUDINARY_FOLDER", ""),
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// resolveDatabaseURL prefers an explicit DATABASE_URL, otherwise assembles one
// from the discrete POSTGRES_* variables.
func resolveDatabaseURL() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		getEnv("POSTGRES_USER", "zolido"),
		getEnv("POSTGRES_PASSWORD", "zolido_secret"),
		getEnv("POSTGRES_HOST", "localhost"),
		getEnv("POSTGRES_PORT", "5432"),
		getEnv("POSTGRES_DB", "zolido"),
		getEnv("POSTGRES_SSLMODE", "disable"),
	)
}

// ---- helpers ----

// loadDotenvFiles layers .env files based on APP_ENV, searching the working
// dir and up to two parents (so it works whether the binary runs from repo
// root, backend/, or backend/cmd/api/). godotenv does NOT overwrite a variable
// that is already set, so the first file to define a key wins. We therefore
// load the most specific (environment override) file first, then the shared
// base .env, and real OS env vars — read before any of this — always win.
func loadDotenvFiles() {
	// APP_ENV may itself come from an OS env var or the base .env. Peek at the
	// OS value first; if unset we treat it as development.
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))

	// Candidate override files, most-specific first. For production we only
	// layer .env.production; for anything else (development/local) we layer
	// .env.local then .env.development.
	var overrides []string
	if env == "production" {
		overrides = []string{".env.production"}
	} else {
		overrides = []string{".env.local", ".env.development"}
	}

	// Directory prefixes to try, so the lookup works from several run locations.
	prefixes := []string{"", "../", "../../"}

	// Load override files first (they win), then the shared base .env.
	for _, name := range overrides {
		for _, p := range prefixes {
			_ = godotenv.Load(p + name)
		}
	}
	for _, p := range prefixes {
		_ = godotenv.Load(p + ".env")
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v, ok := os.LookupEnv(key); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
