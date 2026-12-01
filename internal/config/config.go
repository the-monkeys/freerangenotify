package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/filestore"
	"github.com/the-monkeys/freerangenotify/internal/version"
)

// Config holds all configuration for the application
type Config struct {
	Messaging         MessagingConfig         `mapstructure:"messaging"`
	PhoneVerification PhoneVerificationConfig `mapstructure:"phone_verification"`
	Connection        ConnectionConfig        `mapstructure:"connection"`
	App               AppConfig               `mapstructure:"app"`
	Server            ServerConfig            `mapstructure:"server"`
	Database          DatabaseConfig          `mapstructure:"database"`
	Redis             RedisConfig             `mapstructure:"redis"`
	Queue             QueueConfig             `mapstructure:"queue"`
	Providers         ProvidersConfig         `mapstructure:"providers"`
	Monitoring        MonitoringConfig        `mapstructure:"monitoring"`
	Security          SecurityConfig          `mapstructure:"security"`
	OIDC              OIDCConfig              `mapstructure:"oidc"`
	Features          FeaturesConfig          `mapstructure:"features"`
	Billing           BillingConfig           `mapstructure:"billing"`
	Payment           PaymentConfig           `mapstructure:"payment"`
	Licensing         LicensingConfig         `mapstructure:"licensing"`
	Filestore         FilestoreConfig         `mapstructure:"filestore"`
	BizBilling        BizBillingConfig        `mapstructure:"biz_billing"`
}

// MetaEnabled is optional: an absent switch preserves independent legacy gates.
type MessagingConfig struct {
	MetaEnabled        *bool  `mapstructure:"meta_enabled"`
	MetaAppID          string `mapstructure:"meta_app_id"`
	MetaSignupConfigID string `mapstructure:"meta_signup_config_id"`
	MetaGraphVersion   string `mapstructure:"meta_graph_version"`
	MetaAppSecret      string `mapstructure:"meta_app_secret"`
	TwilioAccountSID   string `mapstructure:"twilio_account_sid"`
	TwilioAuthToken    string `mapstructure:"twilio_auth_token"`
}

type PhoneVerificationConfig struct {
	AllowedPrefixes     []string `mapstructure:"allowed_prefixes"`
	DailyBudgetMinor    int64    `mapstructure:"daily_budget_minor"`
	CostMinorPerSegment int64    `mapstructure:"cost_minor_per_segment"`
	Currency            string   `mapstructure:"currency"`
}

type ConnectionConfig struct {
	EncryptionKeys string `mapstructure:"encryption_keys"`
	WritesEnabled  bool   `mapstructure:"writes_enabled"`
}

// FilestoreConfig configures the file-attachments subsystem (POST /v1/files).
//
// Backend selects the storage backend (currently "local"). LocalRoot is the
// on-disk root for the local backend, structured as <root>/<appID>/<fileID>.
// SigningKeys are HMAC-SHA256 keys for signed download URLs; the first key
// signs new URLs and all keys are accepted on verification (rotation).
// SignedURLTTLSeconds is the validity window for freshly minted URLs.
// MaxBytes is the per-file size cap. RetentionDays is the GC window; 0 keeps
// the 30-day default, negative pins files forever. AllowedMIMETypes overrides
// the conservative default allowlist (wildcards like "image/*" are supported).
type FilestoreConfig struct {
	Backend             string   `mapstructure:"backend"`
	LocalRoot           string   `mapstructure:"local_root"`
	SigningKeys         []string `mapstructure:"signing_keys"`
	SignedURLTTLSeconds int      `mapstructure:"signed_url_ttl_seconds"`
	MaxBytes            int64    `mapstructure:"max_bytes"`
	RetentionDays       int      `mapstructure:"retention_days"`
	AllowedMIMETypes    []string `mapstructure:"allowed_mime_types"`
}

// LicensingConfig contains licensing controls for hosted and self-hosted deployments.
type LicensingConfig struct {
	Enabled            bool                    `mapstructure:"enabled"`
	DeploymentMode     string                  `mapstructure:"deployment_mode"` // hosted | self_hosted
	FailMode           string                  `mapstructure:"fail_mode"`       // fail_closed | fail_open
	CacheTTLSeconds    int                     `mapstructure:"cache_ttl_seconds"`
	GraceWindowSeconds int                     `mapstructure:"grace_window_seconds"`
	Hosted             HostedLicensingConfig   `mapstructure:"hosted"`
	SelfHosted         SelfHostedLicenseConfig `mapstructure:"self_hosted"`
}

// HostedLicensingConfig contains hosted subscription source settings.
type HostedLicensingConfig struct {
	Source string `mapstructure:"source"` // internal_es | webhook_sync
}

// SelfHostedLicenseConfig contains on-prem license settings.
type SelfHostedLicenseConfig struct {
	LicenseKey               string `mapstructure:"license_key"`
	PublicKeyPEM             string `mapstructure:"public_key_pem"`
	LicenseServerURL         string `mapstructure:"license_server_url"`
	VerifyIntervalSeconds    int    `mapstructure:"verify_interval_seconds"`
	HeartbeatURL             string `mapstructure:"heartbeat_url"`
	HeartbeatIntervalSeconds int    `mapstructure:"heartbeat_interval_seconds"`
}

type BillingConfig struct {
	ReservationJournalEnabled bool   `mapstructure:"reservation_journal_enabled" yaml:"reservation_journal_enabled"`
	RateCardRefreshSeconds    int    `mapstructure:"rate_card_refresh_seconds" yaml:"rate_card_refresh_seconds"`
	RateCardPubSubChannel     string `mapstructure:"rate_card_pubsub_channel" yaml:"rate_card_pubsub_channel"`
	EnforceCreditChecks       bool   `mapstructure:"enforce_credit_checks" yaml:"enforce_credit_checks"`
	EnforceFreeTierDailyCap   bool   `mapstructure:"enforce_free_tier_daily_cap" yaml:"enforce_free_tier_daily_cap"`
}

// PaymentConfig selects the payment gateway and holds provider-specific credentials.
// All secrets MUST come from environment variables — never hardcode.
type PaymentConfig struct {
	Provider string         `mapstructure:"provider"` // "mock" | "razorpay"
	Razorpay RazorpayConfig `mapstructure:"razorpay"`
}

// RazorpayConfig holds Razorpay API credentials.
// Get keys from https://dashboard.razorpay.com/app/keys
type RazorpayConfig struct {
	KeyID         string `mapstructure:"key_id"`
	KeySecret     string `mapstructure:"key_secret"`
	WebhookSecret string `mapstructure:"webhook_secret"`
	Currency      string `mapstructure:"currency"`
}

// BizBillingConfig configures the business billing module.
// The module is feature-gated via features.biz_billing_enabled.
type BizBillingConfig struct {
	NewCollectionEnabled bool   `mapstructure:"new_collection_enabled" yaml:"new_collection_enabled"`
	DefaultCurrency      string `mapstructure:"default_currency" yaml:"default_currency"` // Default: "INR"
	InvoicePrefix        string `mapstructure:"invoice_prefix" yaml:"invoice_prefix"`     // Default: "INV"
	EstimatePrefix       string `mapstructure:"estimate_prefix" yaml:"estimate_prefix"`   // Default: "EST"
	PortalBaseURL        string `mapstructure:"portal_base_url" yaml:"portal_base_url"`   // Public URL for customer portal
}

// FeaturesConfig contains feature flags for Phase 1 features.
// All default to false — when disabled, the system behaves identically to pre-Phase-1.
type FeaturesConfig struct {
	// Phase 1
	WorkflowEnabled bool `mapstructure:"workflow_enabled" yaml:"workflow_enabled"`
	DigestEnabled   bool `mapstructure:"digest_enabled" yaml:"digest_enabled"`
	SSEHMACEnforced bool `mapstructure:"sse_hmac_enforced" yaml:"sse_hmac_enforced"`
	// Registration/Billing UX
	TrialWelcomeEnabled bool `mapstructure:"trial_welcome_enabled" yaml:"trial_welcome_enabled"`
	BillingEnabled      bool `mapstructure:"billing_enabled" yaml:"billing_enabled"`
	// Phase 2
	TopicsEnabled   bool `mapstructure:"topics_enabled" yaml:"topics_enabled"`
	ThrottleEnabled bool `mapstructure:"throttle_enabled" yaml:"throttle_enabled"`
	AuditEnabled    bool `mapstructure:"audit_enabled" yaml:"audit_enabled"`
	RBACEnabled     bool `mapstructure:"rbac_enabled" yaml:"rbac_enabled"`
	// Phase 4
	TemplateVersioningEnabled bool `mapstructure:"template_versioning_enabled" yaml:"template_versioning_enabled"`
	SnoozeEnabled             bool `mapstructure:"snooze_enabled" yaml:"snooze_enabled"`
	// Phase 6
	MultiEnvironmentEnabled bool `mapstructure:"multi_environment_enabled" yaml:"multi_environment_enabled"`
	// WhatsApp Meta Cloud API (Tech Provider)
	WhatsAppMetaEnabled bool `mapstructure:"whatsapp_meta_enabled" yaml:"whatsapp_meta_enabled"`
	// Business Billing Module
	BizBillingEnabled bool `mapstructure:"biz_billing_enabled" yaml:"biz_billing_enabled"`
}

// AppConfig contains application-level configuration
type AppConfig struct {
	Name        string `mapstructure:"name"`
	Version     string `mapstructure:"version"`
	Environment string `mapstructure:"environment"`
	Debug       bool   `mapstructure:"debug"`
	LogLevel    string `mapstructure:"log_level"`
}

// ServerConfig contains HTTP server configuration
type ServerConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	PublicURL    string `mapstructure:"public_url"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
	IdleTimeout  int    `mapstructure:"idle_timeout"`
}

// DatabaseConfig contains Elasticsearch configuration
type DatabaseConfig struct {
	URLs        []string `mapstructure:"urls"`
	Username    string   `mapstructure:"username"`
	Password    string   `mapstructure:"password"`
	MaxRetries  int      `mapstructure:"max_retries"`
	Timeout     int      `mapstructure:"timeout"`
	IndexPrefix string   `mapstructure:"index_prefix"`
}

// RedisConfig contains Redis configuration
type RedisConfig struct {
	Host        string `mapstructure:"host"`
	Port        int    `mapstructure:"port"`
	Password    string `mapstructure:"password"`
	DB          int    `mapstructure:"db"`
	PoolSize    int    `mapstructure:"pool_size"`
	MaxRetries  int    `mapstructure:"max_retries"`
	MinIdleConn int    `mapstructure:"min_idle_conn"`
}

// QueueConfig contains queue configuration
type QueueConfig struct {
	Type          string `mapstructure:"type"` // redis or kafka
	Workers       int    `mapstructure:"workers"`
	Concurrency   int    `mapstructure:"concurrency"` // legacy setting; worker parallelism is controlled by workers
	MaxRetries    int    `mapstructure:"max_retries"`
	RetryDelay    int    `mapstructure:"retry_delay"`
	MaxRetryDelay int    `mapstructure:"max_retry_delay"`

	// Scheduler / catch-up controls
	SchedulerBatchSize            int `mapstructure:"scheduler_batch_size" yaml:"scheduler_batch_size"`                           // notifications pulled per tick from scheduled queue
	SchedulerLateThresholdMs      int `mapstructure:"scheduler_late_threshold_ms" yaml:"scheduler_late_threshold_ms"`             // log as late when exceeded
	ScheduleCatchupWindowMinutes  int `mapstructure:"schedule_catchup_window_minutes" yaml:"schedule_catchup_window_minutes"`     // workflow cron catch-up window
	ScheduleCatchupMaxRuns        int `mapstructure:"schedule_catchup_max_runs" yaml:"schedule_catchup_max_runs"`                 // safety cap per poll
	WorkflowDelayCatchupBatchSize int `mapstructure:"workflow_delay_catchup_batch_size" yaml:"workflow_delay_catchup_batch_size"` // delayed workflow steps drained per poll
}

// ProvidersConfig contains external provider configurations
type ProvidersConfig struct {
	MSG91  MSG91ProviderConfig `mapstructure:"msg91"`
	Exotel struct {
		Enabled bool `mapstructure:"enabled"`
	} `mapstructure:"exotel"`
	FCM      FCMConfig      `mapstructure:"fcm"`
	APNS     APNSConfig     `mapstructure:"apns"`
	SendGrid SendGridConfig `mapstructure:"sendgrid"`
	Twilio   TwilioConfig   `mapstructure:"twilio"`
	SMTP     SMTPConfig     `mapstructure:"smtp"`
	Webhook  WebhookConfig  `mapstructure:"webhook"`
	// Phase 3
	Slack        SlackProviderConfig        `mapstructure:"slack"`
	Discord      DiscordProviderConfig      `mapstructure:"discord"`
	WhatsApp     WhatsAppProviderConfig     `mapstructure:"whatsapp"`
	MetaWhatsApp MetaWhatsAppProviderConfig `mapstructure:"meta_whatsapp"`
	Resend       ResendProviderConfig       `mapstructure:"resend"`
	Postmark     PostmarkProviderConfig     `mapstructure:"postmark"`
	Mailgun      MailgunProviderConfig      `mapstructure:"mailgun"`
	SES          SESProviderConfig          `mapstructure:"ses"`
	Vonage       VonageProviderConfig       `mapstructure:"vonage"`
	Teams        TeamsProviderConfig        `mapstructure:"teams"`
}

// Disabled until the operator supplies registered templates and a spend policy.
type MSG91ProviderConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	AuthKey  string `mapstructure:"authkey"`
	SenderID string `mapstructure:"sender_id"`
	// Raw JSON preserves case-sensitive provider variable names through Viper.
	TemplatesJSON string                           `mapstructure:"templates_json"`
	Limits        channelconnection.DeliveryLimits `mapstructure:"limits"`
}

// SESProviderConfig contains AWS Simple Email Service provider configuration.
type SESProviderConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Region          string `mapstructure:"region"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	FromEmail       string `mapstructure:"from_email"`
	FromName        string `mapstructure:"from_name"`
}

// SlackProviderConfig contains Slack provider configuration (Phase 3)
type SlackProviderConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	DefaultWebhookURL string `mapstructure:"default_webhook_url"`
	BotToken          string `mapstructure:"bot_token"`
	Timeout           int    `mapstructure:"timeout"`
	MaxRetries        int    `mapstructure:"max_retries"`
}

// DiscordProviderConfig contains Discord provider configuration (Phase 3)
type DiscordProviderConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	DefaultWebhookURL string `mapstructure:"default_webhook_url"`
	Timeout           int    `mapstructure:"timeout"`
	MaxRetries        int    `mapstructure:"max_retries"`
}

// WhatsAppProviderConfig contains WhatsApp provider configuration (Phase 3, Twilio-backed)
type WhatsAppProviderConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	AccountSID string `mapstructure:"account_sid"`
	AuthToken  string `mapstructure:"auth_token"`
	FromNumber string `mapstructure:"from_number"`
	Timeout    int    `mapstructure:"timeout"`
	MaxRetries int    `mapstructure:"max_retries"`
}

// MetaWhatsAppProviderConfig contains Meta Cloud API WhatsApp provider configuration.
type MetaWhatsAppProviderConfig struct {
	Enabled       bool   `mapstructure:"enabled"`
	PhoneNumberID string `mapstructure:"phone_number_id"`
	WABAID        string `mapstructure:"waba_id"`
	AccessToken   string `mapstructure:"access_token"`
	APIVersion    string `mapstructure:"api_version"`
	AppSecret     string `mapstructure:"app_secret"`     // For webhook X-Hub-Signature-256 verification
	WebhookVerify string `mapstructure:"webhook_verify"` // hub.verify_token for webhook registration
	Timeout       int    `mapstructure:"timeout"`
	MaxRetries    int    `mapstructure:"max_retries"`

	// Embedded Signup OAuth credentials (our FRN Meta App)
	MetaAppID     string `mapstructure:"meta_app_id"`     // Facebook App ID (Embedded Signup)
	MetaAppSecret string `mapstructure:"meta_app_secret"` // Facebook App Secret (token exchange)
}

// ResendProviderConfig contains Resend email provider configuration
type ResendProviderConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	APIKey    string `mapstructure:"api_key"`
	FromEmail string `mapstructure:"from_email"`
	FromName  string `mapstructure:"from_name"`
}

// PostmarkProviderConfig contains Postmark email provider configuration
type PostmarkProviderConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	ServerToken string `mapstructure:"server_token"`
	FromEmail   string `mapstructure:"from_email"`
	FromName    string `mapstructure:"from_name"`
}

// MailgunProviderConfig contains Mailgun email provider configuration
type MailgunProviderConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	APIKey    string `mapstructure:"api_key"`
	Domain    string `mapstructure:"domain"`
	FromEmail string `mapstructure:"from_email"`
	FromName  string `mapstructure:"from_name"`
}

// VonageProviderConfig contains Vonage/Nexmo SMS provider configuration
type VonageProviderConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	APIKey     string `mapstructure:"api_key"`
	APISecret  string `mapstructure:"api_secret"`
	FromNumber string `mapstructure:"from_number"`
}

// TeamsProviderConfig contains Microsoft Teams provider configuration
type TeamsProviderConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	DefaultWebhookURL string `mapstructure:"default_webhook_url"`
}

// FCMConfig contains Firebase Cloud Messaging configuration
type FCMConfig struct {
	ServerKey       string `mapstructure:"server_key"`
	ProjectID       string `mapstructure:"project_id"`
	CredentialsPath string `mapstructure:"credentials_path"`
	Timeout         int    `mapstructure:"timeout"`
	MaxRetries      int    `mapstructure:"max_retries"`
}

// APNSConfig contains Apple Push Notification Service configuration
type APNSConfig struct {
	KeyID      string `mapstructure:"key_id"`
	TeamID     string `mapstructure:"team_id"`
	BundleID   string `mapstructure:"bundle_id"`
	KeyPath    string `mapstructure:"key_path"`
	Production bool   `mapstructure:"production"`
}

// SendGridConfig contains SendGrid configuration
type SendGridConfig struct {
	APIKey     string `mapstructure:"api_key"`
	FromEmail  string `mapstructure:"from_email"`
	FromName   string `mapstructure:"from_name"`
	Timeout    int    `mapstructure:"timeout"`
	MaxRetries int    `mapstructure:"max_retries"`
}

// TwilioConfig contains Twilio configuration
type TwilioConfig struct {
	AccountSID string `mapstructure:"account_sid"`
	AuthToken  string `mapstructure:"auth_token"`
	FromNumber string `mapstructure:"from_number"`
	Timeout    int    `mapstructure:"timeout"`
	MaxRetries int    `mapstructure:"max_retries"`
}

// SMTPConfig contains SMTP configuration
type SMTPConfig struct {
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	Username   string `mapstructure:"username"`
	Password   string `mapstructure:"password"`
	FromEmail  string `mapstructure:"from_email"`
	FromName   string `mapstructure:"from_name"`
	Timeout    int    `mapstructure:"timeout"`
	MaxRetries int    `mapstructure:"max_retries"`
}

// WebhookConfig contains Webhook configuration
type WebhookConfig struct {
	Timeout    int    `mapstructure:"timeout"`
	MaxRetries int    `mapstructure:"max_retries"`
	Secret     string `mapstructure:"secret"` // For signing payloads
}

// MonitoringConfig contains monitoring configuration
type MonitoringConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	Port      int    `mapstructure:"port"`
	Path      string `mapstructure:"path"`
	Namespace string `mapstructure:"namespace"`
}

// SecurityConfig contains security-related configuration
type SecurityConfig struct {
	JWTSecret                    string     `mapstructure:"jwt_secret"`
	JWTAccessExpiration          int        `mapstructure:"jwt_access_expiration"`  // in minutes
	JWTRefreshExpiration         int        `mapstructure:"jwt_refresh_expiration"` // in minutes
	APIKeyHeader                 string     `mapstructure:"api_key_header"`
	RateLimit                    int        `mapstructure:"rate_limit"`
	RateLimitWindow              int        `mapstructure:"rate_limit_window"`
	RateLimitEnabled             bool       `mapstructure:"rate_limit_enabled"`
	AppRateLimitEnabled          bool       `mapstructure:"app_rate_limit_enabled"`
	OpsEnabled                   bool       `mapstructure:"ops_enabled"`
	OpsSecret                    string     `mapstructure:"ops_secret"`
	OpsTimestampToleranceSeconds int        `mapstructure:"ops_timestamp_tolerance_seconds"`
	OpsRateLimit                 int        `mapstructure:"ops_rate_limit"`
	OpsRateLimitWindowSeconds    int        `mapstructure:"ops_rate_limit_window_seconds"`
	SubscriberHMAC               bool       `mapstructure:"subscriber_hmac"`
	CORS                         CORSConfig `mapstructure:"cors"`
}

// CORSConfig contains CORS configuration
type CORSConfig struct {
	AllowedOrigins   []string `mapstructure:"allowed_origins"`
	AllowedMethods   []string `mapstructure:"allowed_methods"`
	AllowedHeaders   []string `mapstructure:"allowed_headers"`
	ExposedHeaders   []string `mapstructure:"exposed_headers"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
	MaxAge           int      `mapstructure:"max_age"`
}

// OIDCConfig contains OpenID Connect configuration for SSO
type OIDCConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	Issuer       string `mapstructure:"issuer"`
	ClientID     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
	RedirectURL  string `mapstructure:"redirect_url"`
	FrontendURL  string `mapstructure:"frontend_url"`
}

// Load loads configuration from various sources
func Load() (*Config, error) {
	bindMessagingEnvironment()
	viper.SetDefault("phone_verification.allowed_prefixes", []string{})
	viper.SetDefault("phone_verification.daily_budget_minor", 0)
	viper.SetDefault("phone_verification.cost_minor_per_segment", 0)
	viper.SetDefault("phone_verification.currency", "INR")
	_ = viper.BindEnv("phone_verification.allowed_prefixes", "FREERANGE_AUTH_PHONE_OTP_ALLOWED_PREFIXES")
	_ = viper.BindEnv("phone_verification.daily_budget_minor", "FREERANGE_AUTH_PHONE_OTP_DAILY_BUDGET_MINOR")
	_ = viper.BindEnv("phone_verification.cost_minor_per_segment", "FREERANGE_AUTH_PHONE_OTP_COST_MINOR_PER_SEGMENT")
	_ = viper.BindEnv("phone_verification.currency", "FREERANGE_AUTH_PHONE_OTP_CURRENCY")
	viper.SetDefault("connection.encryption_keys", "")
	viper.SetDefault("connection.writes_enabled", false)
	_ = viper.BindEnv("connection.encryption_keys", "FREERANGE_CONNECTION_ENCRYPTION_KEYS")
	// Set default values
	viper.SetDefault("app.name", "FreeRangeNotify")
	viper.SetDefault("app.version", version.Get())
	viper.SetDefault("app.environment", "development")
	viper.SetDefault("app.debug", true)
	viper.SetDefault("app.log_level", "info")

	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.public_url", "")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("server.idle_timeout", 120)

	viper.SetDefault("database.urls", []string{"http://localhost:9200"})
	viper.SetDefault("database.max_retries", 3)
	viper.SetDefault("database.timeout", 30)
	viper.SetDefault("database.index_prefix", "freerange")

	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 100)
	viper.SetDefault("redis.max_retries", 3)
	viper.SetDefault("redis.min_idle_conn", 10)

	viper.SetDefault("queue.type", "redis")
	viper.SetDefault("queue.workers", 20)
	viper.SetDefault("queue.concurrency", 5)
	viper.SetDefault("queue.max_retries", 3)
	viper.SetDefault("queue.retry_delay", 5)
	viper.SetDefault("queue.max_retry_delay", 300) // 5 minutes
	viper.SetDefault("queue.scheduler_batch_size", 200)
	viper.SetDefault("queue.scheduler_late_threshold_ms", 60000)
	viper.SetDefault("queue.schedule_catchup_window_minutes", 1440) // 24h
	viper.SetDefault("queue.schedule_catchup_max_runs", 100)
	viper.SetDefault("queue.workflow_delay_catchup_batch_size", 500)

	viper.SetDefault("monitoring.enabled", true)
	viper.SetDefault("monitoring.port", 9090)
	viper.SetDefault("monitoring.path", "/metrics")
	viper.SetDefault("monitoring.namespace", "freerange")

	viper.SetDefault("security.api_key_header", "X-API-Key")
	viper.SetDefault("security.jwt_secret", "your-secret-key-change-in-production")
	viper.SetDefault("security.jwt_access_expiration", 15)     // 15 minutes
	viper.SetDefault("security.jwt_refresh_expiration", 10080) // 7 days
	viper.SetDefault("security.rate_limit", 1000)
	viper.SetDefault("security.rate_limit_window", 3600)
	viper.SetDefault("security.app_rate_limit_enabled", false)
	viper.SetDefault("security.rate_limit_enabled", false)
	viper.SetDefault("security.ops_enabled", false)
	viper.SetDefault("security.ops_secret", "")
	viper.SetDefault("security.ops_timestamp_tolerance_seconds", 300)
	viper.SetDefault("security.ops_rate_limit", 30)
	viper.SetDefault("security.ops_rate_limit_window_seconds", 60)

	viper.SetDefault("providers.smtp.host", "")
	viper.SetDefault("providers.smtp.port", 587)
	viper.SetDefault("providers.sendgrid.api_key", "")

	viper.SetDefault("features.workflow_enabled", false)
	viper.SetDefault("features.digest_enabled", false)
	viper.SetDefault("features.sse_hmac_enforced", false)
	viper.SetDefault("features.trial_welcome_enabled", true)
	viper.SetDefault("features.billing_enabled", false)
	viper.SetDefault("features.whatsapp_meta_enabled", false)
	viper.SetDefault("features.biz_billing_enabled", false)
	viper.SetDefault("billing.rate_card_refresh_seconds", 45)
	viper.SetDefault("billing.rate_card_pubsub_channel", "billing:ratecard:updated")
	viper.SetDefault("billing.enforce_credit_checks", true)
	viper.SetDefault("billing.reservation_journal_enabled", false)
	viper.SetDefault("billing.enforce_free_tier_daily_cap", true)

	viper.SetDefault("biz_billing.new_collection_enabled", false)
	_ = viper.BindEnv("biz_billing.new_collection_enabled", "FREERANGE_BIZ_BILLING_NEW_COLLECTION_ENABLED")
	viper.SetDefault("biz_billing.default_currency", "INR")
	viper.SetDefault("biz_billing.invoice_prefix", "INV")
	viper.SetDefault("biz_billing.estimate_prefix", "EST")
	viper.SetDefault("biz_billing.portal_base_url", "")

	viper.SetDefault("providers.exotel.enabled", false)
	viper.SetDefault("providers.meta_whatsapp.enabled", false)
	viper.SetDefault("providers.meta_whatsapp.api_version", "v23.0")
	viper.SetDefault("providers.meta_whatsapp.timeout", 15)
	viper.SetDefault("providers.meta_whatsapp.max_retries", 3)

	viper.SetDefault("payment.provider", "mock")
	viper.SetDefault("payment.razorpay.key_id", "")
	viper.SetDefault("payment.razorpay.key_secret", "")
	viper.SetDefault("payment.razorpay.webhook_secret", "")
	viper.SetDefault("payment.razorpay.currency", "INR")

	viper.SetDefault("oidc.enabled", false)
	viper.SetDefault("oidc.issuer", "https://identity.monkeys.support")
	viper.SetDefault("oidc.client_id", "")
	viper.SetDefault("oidc.client_secret", "")
	viper.SetDefault("oidc.redirect_url", "http://localhost:8080/v1/auth/sso/callback")
	viper.SetDefault("oidc.frontend_url", "http://localhost:3000")

	viper.SetDefault("licensing.enabled", false)
	viper.SetDefault("licensing.deployment_mode", "hosted")
	viper.SetDefault("licensing.fail_mode", "fail_closed")
	viper.SetDefault("licensing.cache_ttl_seconds", 300)
	viper.SetDefault("licensing.grace_window_seconds", 900)
	viper.SetDefault("licensing.hosted.source", "internal_es")
	viper.SetDefault("licensing.self_hosted.license_key", "")
	viper.SetDefault("licensing.self_hosted.public_key_pem", "")
	viper.SetDefault("licensing.self_hosted.license_server_url", "")
	viper.SetDefault("licensing.self_hosted.verify_interval_seconds", 300)
	viper.SetDefault("licensing.self_hosted.heartbeat_url", "")
	viper.SetDefault("licensing.self_hosted.heartbeat_interval_seconds", 21600)

	viper.SetDefault("filestore.backend", "local")
	viper.SetDefault("filestore.local_root", "./data/files")
	viper.SetDefault("filestore.signing_keys", []string{})
	viper.SetDefault("filestore.signed_url_ttl_seconds", 900)
	viper.SetDefault("filestore.max_bytes", 50*1024*1024)
	viper.SetDefault("filestore.retention_days", 30)
	viper.SetDefault("filestore.allowed_mime_types", []string{})

	// Configure viper
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")
	viper.AddConfigPath("/etc/freerange/")

	// Enable environment variable override
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.SetEnvPrefix("FREERANGE")

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Unmarshal config
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if overrides := LicensingOverrides(); overrides != nil {
		config.Licensing.Enabled = overrides.Enabled
		if overrides.DeploymentMode != "" {
			config.Licensing.DeploymentMode = overrides.DeploymentMode
		}
		if overrides.FailMode != "" {
			config.Licensing.FailMode = overrides.FailMode
		}
	}
	if err := config.resolveMessaging(); err != nil {
		return nil, err
	}

	return &config, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if err := filestore.ValidatePublicURL(c.Server.PublicURL); err != nil {
		return err
	}
	if c.App.Name == "" {
		return fmt.Errorf("app.name is required")
	}

	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535")
	}

	if len(c.Database.URLs) == 0 {
		return fmt.Errorf("database.urls cannot be empty")
	}

	if c.Redis.Host == "" {
		return fmt.Errorf("redis.host is required")
	}

	if c.Licensing.DeploymentMode != "" && c.Licensing.DeploymentMode != "hosted" && c.Licensing.DeploymentMode != "self_hosted" {
		return fmt.Errorf("licensing.deployment_mode must be one of: hosted, self_hosted")
	}

	if c.Licensing.FailMode != "" && c.Licensing.FailMode != "fail_closed" && c.Licensing.FailMode != "fail_open" {
		return fmt.Errorf("licensing.fail_mode must be one of: fail_closed, fail_open")
	}

	if c.Licensing.CacheTTLSeconds < 0 {
		return fmt.Errorf("licensing.cache_ttl_seconds must be >= 0")
	}

	if c.Licensing.GraceWindowSeconds < 0 {
		return fmt.Errorf("licensing.grace_window_seconds must be >= 0")
	}

	if c.Licensing.SelfHosted.VerifyIntervalSeconds < 0 {
		return fmt.Errorf("licensing.self_hosted.verify_interval_seconds must be >= 0")
	}

	if c.Licensing.SelfHosted.HeartbeatIntervalSeconds < 0 {
		return fmt.Errorf("licensing.self_hosted.heartbeat_interval_seconds must be >= 0")
	}

	if c.Licensing.Enabled && c.Licensing.DeploymentMode == "self_hosted" {
		if strings.TrimSpace(c.Licensing.SelfHosted.LicenseServerURL) == "" && strings.TrimSpace(c.Licensing.SelfHosted.PublicKeyPEM) == "" {
			return fmt.Errorf("self-hosted licensing requires licensing.self_hosted.license_server_url or licensing.self_hosted.public_key_pem")
		}
	}

	if c.Security.OpsEnabled && strings.TrimSpace(c.Security.OpsSecret) == "" {
		return fmt.Errorf("security.ops_secret is required when security.ops_enabled=true")
	}

	if c.Security.OpsTimestampToleranceSeconds < 0 {
		return fmt.Errorf("security.ops_timestamp_tolerance_seconds must be >= 0")
	}

	if c.Security.RateLimitEnabled && (c.Security.RateLimit <= 0 || c.Security.RateLimitWindow <= 0) {
		return fmt.Errorf("security.rate_limit and rate_limit_window must be positive when rate_limit_enabled=true")
	}
	if c.Security.OpsRateLimit < 0 {
		return fmt.Errorf("security.ops_rate_limit must be >= 0")
	}

	if c.Security.OpsRateLimitWindowSeconds < 0 {
		return fmt.Errorf("security.ops_rate_limit_window_seconds must be >= 0")
	}

	if c.Payment.Provider != "" && c.Payment.Provider != "mock" && c.Payment.Provider != "razorpay" {
		return fmt.Errorf("payment.provider must be one of: mock, razorpay")
	}

	if c.Payment.Provider == "razorpay" {
		if strings.TrimSpace(c.Payment.Razorpay.KeyID) == "" {
			return fmt.Errorf("payment.razorpay.key_id is required when payment.provider=razorpay")
		}
		if strings.TrimSpace(c.Payment.Razorpay.KeySecret) == "" {
			return fmt.Errorf("payment.razorpay.key_secret is required when payment.provider=razorpay")
		}
	}

	return nil
}
