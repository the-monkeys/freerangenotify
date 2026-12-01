package container

import (
	"fmt"
	"time"

	"context"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-redis/redis/v8"
	"github.com/the-monkeys/freerangenotify/internal/config"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/audit"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"github.com/the-monkeys/freerangenotify/internal/domain/billing"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/digest"
	"github.com/the-monkeys/freerangenotify/internal/domain/environment"
	domainfile "github.com/the-monkeys/freerangenotify/internal/domain/file"
	"github.com/the-monkeys/freerangenotify/internal/domain/license"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	"github.com/the-monkeys/freerangenotify/internal/domain/schedule"
	"github.com/the-monkeys/freerangenotify/internal/domain/tenant"
	"github.com/the-monkeys/freerangenotify/internal/domain/topic"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/domain/whatsapp"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/billingrepo"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/bizbillingrepo"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/database"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/filestore"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/idempotency"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/limiter"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/metrics"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/payment"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/providers"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/repository"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/secrets"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/sse"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/handlers"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	"github.com/the-monkeys/freerangenotify/pkg/jwt"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

// Container holds all dependencies for the application
type Container struct {
	ChannelConnections       *services.ChannelConnectionService
	ChannelDispatch          *services.ChannelDispatchService
	ChannelConnectionHandler *handlers.ChannelConnectionHandler
	channelEventCancel       context.CancelFunc
	exotelEventCancel        context.CancelFunc
	ExotelWebhookHandler     *handlers.ExotelWebhookHandler
	// Configuration
	Config *config.Config
	Logger *zap.Logger

	// Database
	DatabaseManager *database.DatabaseManager

	// Queue
	RedisClient *redis.Client
	Queue       queue.Queue

	// Idempotency (Redis-backed for Idempotency-Key header)
	IdempotencyStore *idempotency.Store

	// Metrics
	Metrics *metrics.NotificationMetrics

	// Validator
	Validator *validator.Validator
	Limiter   limiter.Limiter

	// Services
	UserService         usecases.UserService
	ApplicationService  usecases.ApplicationService
	NotificationService notification.Service
	TemplateService     *usecases.TemplateService
	PresenceService     usecases.PresenceService
	PresenceRepository  user.PresenceRepository
	LicensingChecker    license.Checker
	AuthService         auth.Service

	// JWT
	JWTManager *jwt.Manager

	// Handlers
	UserHandler                      *handlers.UserHandler
	ApplicationHandler               *handlers.ApplicationHandler
	NotificationHandler              *handlers.NotificationHandler
	TemplateHandler                  *handlers.TemplateHandler
	PresenceHandler                  *handlers.PresenceHandler
	AdminHandler                     *handlers.AdminHandler
	DashboardNotificationHandler     *handlers.DashboardNotificationHandler
	HealthHandler                    *handlers.HealthHandler
	SSEHandler                       *handlers.SSEHandler
	AuthHandler                      *handlers.AuthHandler
	QuickSendHandler                 *handlers.QuickSendHandler
	OTPHandler                       *handlers.OTPHandler
	PlaygroundHandler                *handlers.PlaygroundHandler
	AnalyticsHandler                 *handlers.AnalyticsHandler
	LicensingHandler                 *handlers.LicensingHandler
	OpsHandler                       *handlers.OpsHandler
	BillingHandler                   *handlers.BillingHandler
	PaymentHandler                   *handlers.PaymentHandler
	RenewalHandler                   *handlers.RenewalHandler
	BizBillingHandler                *handlers.BizBillingHandler
	BizOperationService              *services.BizOperationService
	BizGatewayConnections            *services.BizGatewayConnectionService
	BizCheckoutService               *services.BizCheckoutService
	BizRefundService                 *services.BizRefundService
	BizRecurringService              *services.BizRecurringService
	BizGatewayEventService           *services.BizGatewayEventService
	BizBillingGatewayCallbackHandler *handlers.BizBillingGatewayCallbackHandler
	BizPortalHandler                 *handlers.BizPortalHandler
	bizSchedulerCancel               context.CancelFunc

	// Billing Metering and Payment
	UsageRepo         billing.UsageRepository
	PaymentProvider   billing.Provider
	RateCardService   *services.RateCardService
	CreditService     *services.CreditService
	rateCardSvcCancel context.CancelFunc

	// Quick-Send
	QuickSendService *usecases.QuickSendService

	// OTP-as-a-service (public API for customers to send/verify OTPs)
	OTPService *services.OTPService

	// Workflow Engine (Phase 1 — feature-gated)
	WorkflowService workflow.Service
	WorkflowHandler *handlers.WorkflowHandler

	// Phase 6: Schedules (feature-gated with Workflow)
	ScheduleService schedule.Service
	ScheduleHandler *handlers.ScheduleHandler

	// Digest Engine (Phase 1 — feature-gated)
	DigestService digest.Service
	DigestHandler *handlers.DigestHandler

	// Topics (Phase 2 — feature-gated)
	TopicService topic.Service
	TopicHandler *handlers.TopicHandler

	// Audit Logs (Phase 2 — feature-gated)
	AuditService  audit.Service
	AuditHandler  *handlers.AuditHandler
	PublicHandler *handlers.PublicHandler

	// RBAC / Team Management (Phase 2 — feature-gated)
	TeamService    auth.TeamService
	TeamHandler    *handlers.TeamHandler
	MembershipRepo auth.MembershipRepository
	AppRepo        application.Repository

	// Media upload
	MediaHandler *handlers.MediaHandler

	// File attachments (P0)
	FileStore   domainfile.FileStore
	FileRepo    domainfile.Repository
	FileService *services.FileService
	FileSigner  *filestore.Signer
	FileHandler *handlers.FileHandler

	// AttachmentResolver materialises notification.Attachment specs
	// (URL / inline base64 / file_id) into byte-ready attachment.Resolved
	// values for provider adapters. Always constructed — even when no
	// filestore backend is configured — so url/base64 sources keep working.
	AttachmentResolver *services.AttachmentResolver

	// Custom Providers (Phase 3)
	CustomProviderHandler *handlers.CustomProviderHandler

	// Cross-App Resource Linking
	ResourceLinkRepo resourcelink.Repository
	ImportHandler    *handlers.ImportHandler

	// Multi-Environment (Phase 6 — feature-gated)
	EnvironmentService environment.Service
	EnvironmentHandler *handlers.EnvironmentHandler

	// Phase 7: Inbound Webhooks (feature-gated with Workflow)
	InboundWebhookHandler *handlers.InboundWebhookHandler

	// WhatsApp Meta Tech Provider (feature-gated)
	WhatsAppService             whatsapp.Service
	MetaWebhookHandler          *handlers.MetaWebhookHandler
	WhatsAppAdminHandler        *handlers.WhatsAppAdminHandler
	WhatsAppTemplateHandler     *handlers.WhatsAppTemplateHandler
	WhatsAppConversationHandler *handlers.WhatsAppConversationHandler
	// Phase 1 of WHATSAPP_RICH_INTERACTIVE_PLAN.md — typed rich templates.
	WhatsAppRichTemplateService services.WhatsAppRichTemplateService
	WhatsAppRichTemplateHandler *handlers.WhatsAppRichTemplateHandler
	// Phase 2 — Twilio Content API approval webhook.
	TwilioContentStatusHandler *handlers.TwilioContentStatusHandler
	// Phase 6 — Twilio inbound WhatsApp (replies / button taps) webhook.
	TwilioInboundWebhookHandler *handlers.TwilioInboundWebhookHandler
	// Phase 3 — click attribution.
	ClickSigner          *whatsapp.ClickSigner
	ClickRedirectHandler *handlers.ClickRedirectHandler

	// Twilio Content Templates
	TwilioTemplateHandler *handlers.TwilioTemplateHandler

	// Tenant/Organization (Phase C1)
	TenantService tenant.Service
	TenantHandler *handlers.TenantHandler

	// SSE
	SSEBroadcaster *sse.Broadcaster

	// OIDC
	OIDCProvider *oidc.Provider
	OAuth2Config *oauth2.Config
	OIDCVerifier *oidc.IDTokenVerifier
}

// NewContainer creates a new dependency injection container
func NewContainer(cfg *config.Config, logger *zap.Logger) (*Container, error) {
	container := &Container{
		Config:           cfg,
		Logger:           logger,
		Validator:        validator.New(),
		LicensingChecker: license.NewNoopChecker(),
	}

	// Initialize database
	dbManager, err := database.NewDatabaseManager(cfg, logger)
	if err != nil {
		return nil, err
	}
	container.DatabaseManager = dbManager

	// Initialize Redis client
	redisAddr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	redisClient := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		PoolSize:     cfg.Redis.PoolSize,
		MaxRetries:   cfg.Redis.MaxRetries,
		MinIdleConns: cfg.Redis.MinIdleConn,
	})
	container.RedisClient = redisClient

	// Initialize queue
	container.Queue = queue.NewRedisQueue(redisClient, logger)

	// Initialize metrics
	container.Metrics = metrics.NewNotificationMetrics()

	// Initialize limiter
	container.Limiter = limiter.NewRedisLimiter(redisClient, logger)

	// Initialize idempotency store
	container.IdempotencyStore = idempotency.NewStore(redisClient, logger)

	// Get repositories from database manager
	repos := dbManager.GetRepositories()
	connectionCodec, err := secrets.NewConnectionCodec(cfg.Connection.EncryptionKeys)
	if err != nil {
		return nil, err
	}
	container.ChannelConnections = &services.ChannelConnectionService{MetaEnabled: &cfg.Features.WhatsAppMetaEnabled, Apps: repos.Application, Repo: repository.NewChannelConnectionRepository(dbManager.Client.GetClient()), Environments: repository.NewEnvironmentRepository(dbManager.Client.GetClient(), logger), Codec: connectionCodec, WritesEnabled: cfg.Connection.WritesEnabled, ExotelEnabled: cfg.Providers.Exotel.Enabled, System: map[notification.Channel]*channelconnection.Snapshot{
		notification.ChannelWhatsApp: {Provider: "twilio", AccountID: cfg.Providers.WhatsApp.AccountSID, SenderID: cfg.Providers.WhatsApp.FromNumber, Credentials: map[string]string{"auth_token": cfg.Providers.WhatsApp.AuthToken}},
		notification.ChannelSMS:      {Provider: "twilio", AccountID: cfg.Providers.Twilio.AccountSID, SenderID: cfg.Providers.Twilio.FromNumber, Credentials: map[string]string{"auth_token": cfg.Providers.Twilio.AuthToken}},
	}}

	{ // Keep original platform credentials readable independently of admissions.
		account := cfg.Providers.MetaWhatsApp.WABAID
		if account == "" && cfg.Providers.MetaWhatsApp.PhoneNumberID != "" {
			account = "phone:" + cfg.Providers.MetaWhatsApp.PhoneNumberID
		}
		container.ChannelConnections.System[notification.Channel("meta_whatsapp")] = &channelconnection.Snapshot{Provider: "meta", AccountID: account, SenderID: cfg.Providers.MetaWhatsApp.PhoneNumberID, Credentials: map[string]string{"access_token": cfg.Providers.MetaWhatsApp.AccessToken, "app_secret": cfg.Providers.MetaWhatsApp.AppSecret}}
	}
	// Initialize licensing checker
	container.ChannelDispatch = &services.ChannelDispatchService{MetaEnabled: &cfg.Providers.MetaWhatsApp.Enabled, ExotelEnabled: cfg.Providers.Exotel.Enabled, PublicURL: cfg.Server.PublicURL, Budget: &services.ChannelDeliveryBudget{Redis: container.RedisClient}, Connections: container.ChannelConnections, Redis: container.RedisClient, Logger: logger, GraphVersion: cfg.Providers.MetaWhatsApp.APIVersion}
	if cfg.Providers.Twilio.AccountSID == "" && cfg.Providers.Vonage.Enabled {
		container.ChannelConnections.System[notification.ChannelSMS] = &channelconnection.Snapshot{Provider: "vonage", AccountID: cfg.Providers.Vonage.APIKey, SenderID: cfg.Providers.Vonage.FromNumber, Credentials: map[string]string{"api_secret": cfg.Providers.Vonage.APISecret}}
	}
	if cfg.Providers.MSG91.Enabled {
		bindings, err := cfg.Providers.MSG91.ConnectionConfig()
		if err != nil {
			return nil, err
		}
		container.ChannelConnections.System[notification.Channel("msg91_sms")] = &channelconnection.Snapshot{Provider: "msg91", AccountID: channelconnection.MSG91AccountID(cfg.Providers.MSG91.AuthKey), SenderID: cfg.Providers.MSG91.SenderID, MSG91: bindings, Credentials: map[string]string{"authkey": cfg.Providers.MSG91.AuthKey}}
	}
	if cfg.Licensing.Enabled {
		cacheTTL := time.Duration(cfg.Licensing.CacheTTLSeconds) * time.Second
		grace := time.Duration(cfg.Licensing.GraceWindowSeconds) * time.Second

		switch cfg.Licensing.DeploymentMode {
		case string(license.ModeSelfHosted):
			checker, checkerErr := license.NewSelfHostedChecker(license.SelfHostedOptions{
				CacheTTL:         cacheTTL,
				GraceWindow:      grace,
				FailMode:         cfg.Licensing.FailMode,
				LicenseKey:       cfg.Licensing.SelfHosted.LicenseKey,
				PublicKeyPEM:     cfg.Licensing.SelfHosted.PublicKeyPEM,
				LicenseServerURL: cfg.Licensing.SelfHosted.LicenseServerURL,
				VerifyInterval:   time.Duration(cfg.Licensing.SelfHosted.VerifyIntervalSeconds) * time.Second,
			})
			if checkerErr != nil {
				return nil, fmt.Errorf("failed to initialize self-hosted licensing checker: %w", checkerErr)
			}
			container.LicensingChecker = checker
			logger.Info("Self-hosted licensing checker initialized")

		case string(license.ModeHosted):
			checker, checkerErr := license.NewHostedChecker(repos.Subscription, license.HostedOptions{
				CacheTTL:    cacheTTL,
				GraceWindow: grace,
				FailMode:    cfg.Licensing.FailMode,
			})
			if checkerErr != nil {
				return nil, fmt.Errorf("failed to initialize hosted licensing checker: %w", checkerErr)
			}
			container.LicensingChecker = checker
			logger.Info("Hosted licensing checker initialized")

		default:
			return nil, fmt.Errorf("unsupported licensing deployment mode: %s", cfg.Licensing.DeploymentMode)
		}
	}

	// Initialize SSE broadcaster
	container.SSEBroadcaster = sse.NewBroadcaster(repos.Notification, logger)
	// Inbox authorizer is installed after tenant/membership services initialize.

	// Initialize services
	container.AppRepo = repos.Application
	container.ApplicationService = services.NewApplicationService(repos.Application, logger)
	container.UserService = services.NewUserService(repos.User, logger)
	container.NotificationService = usecases.NewNotificationService(
		repos.Notification,
		repos.User,
		repos.Application,
		repos.Template,
		container.Queue,
		logger,
		usecases.NotificationServiceConfig{
			MaxRetries: 3,
		},
		container.Metrics,
		container.Limiter,
	)

	// Initialize template service
	container.NotificationService.(*usecases.NotificationService).SetChannelDispatch(container.ChannelDispatch)
	container.TemplateService = usecases.NewTemplateService(
		repos.Template,
		logger,
	)

	// Initialize presence repository
	container.PresenceRepository = repository.NewRedisPresenceRepository(redisClient)

	// Initialize presence service
	container.PresenceService = services.NewPresenceService(
		container.PresenceRepository,
		container.NotificationService,
		logger,
	)

	// Initialize JWT manager
	accessTokenDuration := time.Duration(cfg.Security.JWTAccessExpiration) * time.Minute
	refreshTokenDuration := time.Duration(cfg.Security.JWTRefreshExpiration) * time.Minute
	container.JWTManager = jwt.NewManager(cfg.Security.JWTSecret, accessTokenDuration, refreshTokenDuration)

	// Initialize membership repo early — needed by AuthService to claim
	// pending team invitations on login/register regardless of RBAC toggle.
	container.MembershipRepo = repository.NewMembershipRepository(dbManager.Client.GetClient(), logger)
	tenantRepo := repository.NewTenantRepository(dbManager.Client.GetClient(), logger)
	tenantMemberRepo := repository.NewTenantMemberRepository(dbManager.Client.GetClient(), logger)

	// Initialize auth repository and service
	authRepo := repository.NewAuthRepository(dbManager.Client.GetClient(), redisClient, logger)
	otpRepo := repository.NewOTPRepository(redisClient)
	otpSender := services.NewOTPEmailSender(cfg.Providers.SMTP, logger)
	dashboardNotifier := infrastructure.NewDashboardNotifier(
		repos.DashboardNotification,
		container.SSEBroadcaster,
		redisClient,
		logger,
	)
	container.AuthService = services.NewAuthService(
		authRepo,
		container.MembershipRepo,
		container.JWTManager,
		container.NotificationService,
		otpRepo,
		otpSender,
		dashboardNotifier,
		repos.Subscription,
		repos.Application,
		tenantRepo,
		tenantMemberRepo,
		dbManager.Client.GetClient(),
		logger,
	)

	platformSMS := *container.ChannelConnections.System[notification.ChannelSMS]
	if msg91 := container.ChannelConnections.System[notification.Channel("msg91_sms")]; msg91 != nil {
		platformSMS = *msg91
	}
	platformSMS.AppID = "__platform_auth"
	platformSMS.EnvironmentID = cfg.App.Environment
	platformSMS.Channel = notification.ChannelSMS
	platformSMS.CredentialSource = "system"
	phoneDispatch := &services.PhoneOTPDispatcher{Dispatch: container.ChannelDispatch, Redis: redisClient, Pending: otpRepo, Snapshot: &platformSMS, Policy: services.PhoneOTPPolicy{AllowedPrefixes: cfg.PhoneVerification.AllowedPrefixes, DailyBudgetMinor: cfg.PhoneVerification.DailyBudgetMinor, CostMinorPerSegment: cfg.PhoneVerification.CostMinorPerSegment, Currency: cfg.PhoneVerification.Currency}}
	container.AuthService.(interface {
		SetPhoneOTPDispatcher(interface {
			DispatchPhoneVerificationOTP(context.Context, string, string, string) error
		})
	}).SetPhoneOTPDispatcher(phoneDispatch)
	container.ChannelDispatch.VerifySystemOwner = func(ctx context.Context, appID string) error {
		app, err := repos.Application.GetByID(ctx, appID)
		if err != nil || app == nil {
			return fmt.Errorf("application unavailable")
		}
		owner, err := container.AuthService.GetCurrentUser(ctx, app.AdminUserID)
		if err != nil || owner == nil || !owner.PhoneVerified {
			return fmt.Errorf("phone_verification_required")
		}
		return nil
	}
	// Initialize tenant/organization support (C1)
	container.TenantService = services.NewTenantService(tenantRepo, tenantMemberRepo, authRepo, repos.Subscription, dashboardNotifier, logger)
	smsStatus := &services.ExotelStatusService{APIBudget: container.ChannelDispatch.Budget, Connections: container.ChannelConnections, Notifications: repos.Notification, Events: repository.NewChannelEventRepository(dbManager.Client.GetClient())}
	container.ExotelWebhookHandler = &handlers.ExotelWebhookHandler{Service: smsStatus}
	smsCtx, smsCancel := context.WithCancel(context.Background())
	container.exotelEventCancel = smsCancel
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-smsCtx.Done():
				return
			case <-ticker.C:
				run, finish := context.WithTimeout(smsCtx, 30*time.Second)
				if e := smsStatus.Recover(run); e != nil {
					logger.Warn("SMS callback recovery scan deferred")
				}
				finish()
			}
		}
	}()
	container.ChannelConnectionHandler = &handlers.ChannelConnectionHandler{Service: container.ChannelConnections, Validator: &services.ConnectionValidator{MetaEnabled: &cfg.Features.WhatsAppMetaEnabled, APIBudget: container.ChannelDispatch.Budget, ExotelEnabled: cfg.Providers.Exotel.Enabled, GraphVersion: cfg.Providers.MetaWhatsApp.APIVersion, PublicURL: cfg.Server.PublicURL}, Members: container.MembershipRepo, Tenants: container.TenantService, SenderBindings: repository.NewChannelSenderBindingRepository(dbManager.Client.GetClient())}
	container.TenantHandler = handlers.NewTenantHandler(container.TenantService, container.Validator, logger)
	container.DashboardNotificationHandler = handlers.NewDashboardNotificationHandler(repos.DashboardNotification, logger)

	// Initialize OIDC
	if cfg.OIDC.Enabled {
		if cfg.OIDC.ClientID == "" {
			logger.Warn("OIDC is enabled but client_id is empty. SSO routes will not be registered. " +
				"Register a client in Monkeys Identity and set FREERANGE_OIDC_CLIENT_ID and FREERANGE_OIDC_CLIENT_SECRET.")
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			provider, err := oidc.NewProvider(ctx, cfg.OIDC.Issuer)
			if err != nil {
				logger.Error("Failed to initialize OIDC provider — SSO routes will not be registered. "+
					"Verify that the issuer URL is reachable and has a valid /.well-known/openid-configuration",
					zap.String("issuer", cfg.OIDC.Issuer),
					zap.Error(err),
				)
			} else {
				container.OIDCProvider = provider
				container.OAuth2Config = &oauth2.Config{
					ClientID:     cfg.OIDC.ClientID,
					ClientSecret: cfg.OIDC.ClientSecret,
					RedirectURL:  cfg.OIDC.RedirectURL,
					Endpoint:     provider.Endpoint(),
					Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
				}
				container.OIDCVerifier = provider.Verifier(&oidc.Config{ClientID: cfg.OIDC.ClientID})
				logger.Info("OIDC provider initialized successfully",
					zap.String("issuer", cfg.OIDC.Issuer),
					zap.String("client_id", cfg.OIDC.ClientID),
					zap.String("redirect_url", cfg.OIDC.RedirectURL),
				)
			}
		}
	}

	// Initialize handlers
	container.ApplicationHandler = handlers.NewApplicationHandler(
		container.ApplicationService,
		container.MembershipRepo,
		container.TenantService,
		repos.Application,
		container.Validator,
		logger,
	)
	if err := container.ApplicationHandler.SetCodeSampleBaseURL(cfg.Server.PublicURL); err != nil {
		return nil, err
	}
	container.UserHandler = handlers.NewUserHandler(
		container.UserService,
		container.Validator,
		logger,
	)
	// LinkRepo wired after import handler init (below)
	container.NotificationHandler = handlers.NewNotificationHandler(
		container.NotificationService,
		logger,
	)
	container.NotificationHandler.SetIdempotencyStore(container.IdempotencyStore)
	container.NotificationHandler.SetUserRepo(repos.User)
	// Create SMTP provider for template test-send (best-effort — nil if not configured)
	var smtpProvider providers.Provider
	if cfg.Providers.SMTP.Host != "" {
		sp, err := providers.NewSMTPProvider(providers.SMTPConfig{
			Host:      cfg.Providers.SMTP.Host,
			Port:      cfg.Providers.SMTP.Port,
			Username:  cfg.Providers.SMTP.Username,
			Password:  cfg.Providers.SMTP.Password,
			FromEmail: cfg.Providers.SMTP.FromEmail,
			FromName:  cfg.Providers.SMTP.FromName,
		}, logger)
		if err != nil {
			logger.Warn("SMTP provider not available for template test-send", zap.Error(err))
		} else {
			smtpProvider = sp
		}
	}
	container.TemplateHandler = handlers.NewTemplateHandler(
		container.TemplateService,
		smtpProvider,
		logger,
	)
	container.PresenceHandler = handlers.NewPresenceHandler(
		container.PresenceService,
		logger,
	)
	container.AdminHandler = handlers.NewAdminHandler(
		container.Queue,
		nil, // Provider manager is only available in worker process
		repos.Application,
		repos.Notification,
		logger,
	)
	container.AuthHandler = handlers.NewAuthHandler(
		container.AuthService,
		container.Validator,
		cfg,
		logger,
	)
	container.HealthHandler = handlers.NewHealthHandler(
		container.DatabaseManager,
		container.RedisClient,
		logger,
	)
	container.LicensingHandler = handlers.NewLicensingHandler(
		container.LicensingChecker,
		repos.Subscription,
		logger,
	)
	rateCard := billing.DefaultRates()
	container.BillingHandler = handlers.NewBillingHandler(repos.Subscription, repos.Application, rateCard, logger)

	// Initialize Payment Provider
	if cfg.Payment.Provider == "razorpay" {
		container.PaymentProvider = payment.NewRazorpayProvider(
			cfg.Payment.Razorpay.KeyID,
			cfg.Payment.Razorpay.KeySecret,
			cfg.Payment.Razorpay.WebhookSecret,
			cfg.Payment.Razorpay.Currency,
			logger,
		)
		logger.Info("Razorpay payment provider initialized")
	} else {
		container.PaymentProvider = payment.NewMockProvider()
		logger.Info("Mock payment provider initialized (set FREERANGE_PAYMENT_PROVIDER=razorpay for production)")
	}

	container.PaymentHandler = handlers.NewPaymentHandler(
		container.PaymentProvider,
		repos.Subscription,
		repos.Application,
		rateCard,
		cfg.Features.BillingEnabled,
		logger,
	)

	container.RenewalHandler = handlers.NewRenewalHandler(repos.Subscription, repos.Application, rateCard, logger)

	container.SSEHandler = handlers.NewSSEHandler(
		container.SSEBroadcaster,
		container.ApplicationService,
		container.NotificationService,
		repos.User,
		container.MembershipRepo,
		container.RedisClient,
		logger,
	)

	// Quick-Send service and handler
	container.QuickSendService = usecases.NewQuickSendService(
		container.NotificationService,
		repos.User,
		repos.Template,
		container.TemplateService,
		logger,
	)
	container.QuickSendHandler = handlers.NewQuickSendHandler(
		container.QuickSendService,
		container.Validator,
		logger,
	)
	container.QuickSendHandler.SetIdempotencyStore(container.IdempotencyStore)

	// OTP-as-a-service: customer-facing API to send and verify codes via
	// SMS, WhatsApp, or email. Code dispatch flows through the standard
	// NotificationService so credit metering, audit, and retries all apply.
	otpAPIRepo := repository.NewOTPAPIRepository(container.RedisClient)
	container.OTPService = services.NewOTPService(
		otpAPIRepo,
		container.NotificationService,
		repos.User,
		container.TemplateService,
		logger,
	)
	container.OTPHandler = handlers.NewOTPHandler(
		container.OTPService,
		container.Validator,
		logger,
	)

	// Playground handler
	var playgroundBaseURL string
	if cfg.Server.PublicURL != "" {
		playgroundBaseURL = cfg.Server.PublicURL
	} else {
		host := cfg.Server.Host
		if host == "0.0.0.0" || host == "" {
			host = "localhost"
		}
		playgroundBaseURL = fmt.Sprintf("http://%s:%d", host, cfg.Server.Port)
	}
	container.PlaygroundHandler = handlers.NewPlaygroundHandler(
		container.RedisClient,
		playgroundBaseURL,
		logger,
	)
	container.PlaygroundHandler.SetBroadcaster(container.SSEBroadcaster)

	// Media upload handler
	container.MediaHandler = handlers.NewMediaHandler(playgroundBaseURL, logger)

	// ── File attachments (P0) ──
	// Local backend by default; signed URLs are optional (when no signing
	// keys are configured the /download-url endpoint returns 503).
	{
		fsCfg := cfg.Filestore
		root := fsCfg.LocalRoot
		if root == "" {
			root = "./data/files"
		}
		fileStore, fsErr := filestore.NewLocalStore(root, logger)
		if fsErr != nil {
			return nil, fmt.Errorf("failed to initialize file store: %w", fsErr)
		}
		container.FileStore = fileStore
		container.FileRepo = repository.NewFileRepository(dbManager.Client.GetClient(), logger)

		retention := time.Duration(fsCfg.RetentionDays) * 24 * time.Hour
		if fsCfg.RetentionDays < 0 {
			retention = -1 // negative sentinel = never expire
		}
		container.FileService = services.NewFileService(
			container.FileStore,
			container.FileRepo,
			services.FileServiceConfig{
				MaxBytes:         fsCfg.MaxBytes,
				Retention:        retention,
				AllowedMIMETypes: fsCfg.AllowedMIMETypes,
			},
			logger,
		)

		if len(fsCfg.SigningKeys) > 0 {
			ttl := time.Duration(fsCfg.SignedURLTTLSeconds) * time.Second
			signer, sErr := filestore.NewSigner(ttl, fsCfg.SigningKeys...)
			if sErr != nil {
				logger.Warn("file attachments: signed-URL downloads disabled", zap.Error(sErr))
			} else {
				container.FileSigner = signer
			}
		} else {
			logger.Info("file attachments: no signing keys configured; signed-URL downloads disabled")
		}

		container.FileHandler = handlers.NewFileHandler(
			container.FileService,
			container.FileSigner,
			cfg.Server.PublicURL,
			logger,
		)
		logger.Info("file attachments enabled",
			zap.String("backend", "local"),
			zap.String("root", root),
		)
	}

	// AttachmentResolver is constructed unconditionally so URL and inline
	// base64 attachments work even when the file-store backend is disabled.
	// The resolver tolerates a nil FileService and will fail file_id sources
	// with a clear error at resolve time instead of panicking at send time.
	container.AttachmentResolver = services.NewAttachmentResolver(
		container.FileService,
		services.AttachmentResolverConfig{},
		logger,
	)

	// Analytics handler (workflow repo wired below after feature-gate check)
	container.AnalyticsHandler = handlers.NewAnalyticsHandler(
		repos.Notification,
		repos.User,
		repos.Template,
		nil, // workflow repo set below if enabled
		repos.Application,
		logger,
	)

	// ── Phase 3: Custom Provider Handler ──
	container.CustomProviderHandler = handlers.NewCustomProviderHandler(
		container.ApplicationService,
		container.MembershipRepo,
		logger,
	)

	container.CustomProviderHandler.SetTenantService(container.TenantService)
	// ── Phase 1: Workflow Engine (feature-gated) ──
	if cfg.Features.WorkflowEnabled {
		wfQueue, ok := container.Queue.(queue.WorkflowQueue)
		if !ok {
			logger.Error("Queue does not implement WorkflowQueue — workflow engine disabled")
		} else {
			wfRepo := repository.NewWorkflowRepository(dbManager.Client.GetClient(), logger)
			container.WorkflowService = services.NewWorkflowService(wfRepo, wfQueue, logger)
			container.WorkflowHandler = handlers.NewWorkflowHandler(
				container.WorkflowService,
				container.Validator,
				logger,
			)
			// Wire workflow repo into analytics handler for dashboard counts
			container.AnalyticsHandler.SetWorkflowRepo(wfRepo)
			// Wire workflow service into notification service for broadcast→workflow
			if ns, ok := container.NotificationService.(*usecases.NotificationService); ok {
				ns.SetWorkflowService(container.WorkflowService)
			}
			// Wire app repo + workflow service into user service for on-user-created trigger
			if us, ok := container.UserService.(*services.UserServiceImpl); ok {
				us.SetAppRepo(repos.Application)
				us.SetWorkflowService(container.WorkflowService)
			}
			// Phase 6: Schedule service + handler (workflow schedules)
			scheduleRepo := repository.NewScheduleRepository(dbManager.Client.GetClient(), logger)
			container.ScheduleService = services.NewScheduleService(
				scheduleRepo,
				container.WorkflowService,
				repos.User,
				logger,
			)
			container.ScheduleHandler = handlers.NewScheduleHandler(container.ScheduleService, container.Validator, logger)
			container.InboundWebhookHandler = handlers.NewInboundWebhookHandler(
				container.ApplicationService,
				container.UserService,
				container.WorkflowService,
				logger,
			)
			logger.Info("Workflow engine enabled")
		}
	}

	// ── Phase 1: Digest Engine (feature-gated) ──
	if cfg.Features.DigestEnabled {
		digestRepo := repository.NewDigestRepository(dbManager.Client.GetClient(), logger)
		container.DigestService = services.NewDigestService(digestRepo, logger)
		container.DigestHandler = handlers.NewDigestHandler(
			container.DigestService,
			container.Validator,
			logger,
		)
		logger.Info("Digest engine enabled")
	}

	// ── Phase 1: SSE HMAC enforcement (feature-gated) ──
	if cfg.Features.SSEHMACEnforced {
		container.SSEHandler.SetHMACEnforced(true)
		logger.Info("SSE HMAC subscriber authentication enforced")
	}

	// ── Phase 2: Topics (feature-gated) ──
	if cfg.Features.TopicsEnabled {
		topicRepo := repository.NewTopicRepository(dbManager.Client.GetClient(), logger)
		container.TopicService = services.NewTopicService(topicRepo, logger)
		container.TopicHandler = handlers.NewTopicHandler(container.TopicService, container.Validator, logger)
		container.TopicHandler.SetUserRepo(repos.User)

		// Wire topic service into notification service for fan-out
		if ns, ok := container.NotificationService.(*usecases.NotificationService); ok {
			ns.SetTopicService(container.TopicService)
		}
		// Wire topic service into workflow service for trigger-by-topic
		if ws, ok := container.WorkflowService.(interface{ SetTopicService(topic.Service) }); ok {
			ws.SetTopicService(container.TopicService)
		}
		// Wire workflow service into topic service for on-subscribe trigger
		if ts, ok := container.TopicService.(interface{ SetWorkflowService(workflow.Service) }); ok && container.WorkflowService != nil {
			ts.SetWorkflowService(container.WorkflowService)
		}
		// Wire topic service into schedule service for target_type=topic
		if ss, ok := container.ScheduleService.(interface{ SetTopicService(topic.Service) }); ok {
			ss.SetTopicService(container.TopicService)
		}
		logger.Info("Topics feature enabled")
	}

	// ── Phase 2: Audit Logs (feature-gated) ──
	if cfg.Features.AuditEnabled {
		auditRepo := repository.NewAuditRepository(dbManager.Client.GetClient(), logger)
		container.AuditService = services.NewAuditService(auditRepo, logger)
		container.AuditHandler = handlers.NewAuditHandler(container.AuditService, repos.Application, logger)
		logger.Info("Audit logging enabled")
	}

	// Public handler (aggregate, no auth)
	container.PublicHandler = handlers.NewPublicHandler(authRepo)

	// ── Phase 2: RBAC (feature-gated) ──
	if cfg.Features.RBACEnabled {
		container.TeamService = services.NewTeamService(container.MembershipRepo, authRepo, logger)
		container.TeamHandler = handlers.NewTeamHandler(container.TeamService, repos.Application, logger)
		logger.Info("RBAC / Team management enabled")
	}

	// ── Billing: Usage Metering (feature-gated) ──
	if cfg.Features.BillingEnabled {
		usageRepo := billingrepo.NewESUsageRepo(dbManager.Client.GetClient(), logger)
		if err := usageRepo.EnsureIndex(context.Background()); err != nil {
			logger.Warn("billing: failed to ensure usage index — metering may not work", zap.Error(err))
		}

		rateCardRepo := billingrepo.NewESRateCardRepo(dbManager.Client.GetClient(), logger)
		rateCardService := services.NewRateCardService(
			rateCardRepo,
			redisClient,
			logger,
			services.RateCardServiceConfig{
				RefreshInterval: time.Duration(cfg.Billing.RateCardRefreshSeconds) * time.Second,
				PubSubChannel:   cfg.Billing.RateCardPubSubChannel,
			},
		)
		rcCtx, rcCancel := context.WithCancel(context.Background())
		rateCardService.Start(rcCtx)
		container.rateCardSvcCancel = rcCancel
		container.RateCardService = rateCardService
		container.ChannelDispatch.Quotes = &services.ChannelQuoteService{Rates: rateCardService, GraphVersion: cfg.Providers.MetaWhatsApp.APIVersion}

		if mode, ok := repos.Subscription.(interface{ SetCreditJournalModeEnabled(bool) }); ok {
			mode.SetCreditJournalModeEnabled(cfg.Billing.ReservationJournalEnabled)
		}
		creditBalanceRepo := billingrepo.NewSubscriptionCreditBalanceRepo(repos.Subscription, logger)
		creditLedgerRepo := billingrepo.NewESCreditLedgerRepo(dbManager.Client.GetClient(), logger)
		container.CreditService = services.NewCreditService(
			creditBalanceRepo,
			creditLedgerRepo,
			repos.Subscription,
			usageRepo,
			repos.Application,
			rateCardService,
			redisClient,
			logger,
			cfg.Billing.EnforceCreditChecks,
		)
		container.CreditService.EnableReservationJournal(cfg.Billing.ReservationJournalEnabled)
		container.CreditService.SetEnforceFreeTierDailyCap(cfg.Billing.EnforceFreeTierDailyCap)
		container.CreditService.SetReservationNotificationRepository(repos.Notification)

		container.BillingHandler.SetUsageRepo(usageRepo, true)
		container.BillingHandler.SetRateCardManager(rateCardService)
		container.PaymentHandler.SetUsageRepo(usageRepo, true)
		container.PaymentHandler.SetRateCardManager(rateCardService)
		container.RenewalHandler.SetUsageRepo(usageRepo, true)
		container.UsageRepo = usageRepo
		logger.Info("Billing metering enabled", zap.String("index", "usage_events"))
	} else {
		logger.Warn("Billing metering is DISABLED. Set FREERANGE_FEATURES_BILLING_ENABLED=true for production.")
	}

	// ── Business Billing Module (feature-gated) ──
	if cfg.Features.BizBillingEnabled {
		esClient := dbManager.Client.GetClient()

		// Repositories
		productRepo := bizbillingrepo.NewProductRepo(esClient, logger)
		planRepo := bizbillingrepo.NewPlanRepo(esClient, logger)
		addonRepo := bizbillingrepo.NewPlanAddonRepo(esClient, logger)
		configRepo := bizbillingrepo.NewConfigRepo(esClient, logger)
		lifecycleRepo := bizbillingrepo.NewLifecycleRepo(esClient, logger)
		bizStores := bizbillingrepo.NewStores(esClient, logger)

		// Services
		productSvc := services.NewBizProductService(productRepo, logger)
		planSvc := services.NewBizPlanService(planRepo, addonRepo, productRepo, logger)
		configSvc := services.NewBizConfigService(configRepo, logger)
		bizNotifier := services.NewBizNotifier(container.NotificationService, repos.Template, logger)
		portalSvc := services.NewBizPortalService(bizStores, cfg.BizBilling.PortalBaseURL, logger)
		creditSvc := services.NewBizCreditService(bizStores, configSvc, repos.User, bizNotifier, logger)
		lifecycleSvc := services.NewBizLifecycleService(
			lifecycleRepo,
			bizStores,
			planSvc,
			configSvc,
			creditSvc,
			portalSvc,
			bizNotifier,
			container.PaymentProvider,
			repos.User,
			cfg.BizBilling.DefaultCurrency,
			logger,
		)
		lifecycleGate := services.NewBizLifecycleGate(bizbillingrepo.NewLifecycleStateRepo(esClient))
		container.BizOperationService = services.NewBizOperationService(esClient, logger)
		container.BizOperationService.SetLifecycleGate(lifecycleGate)
		creditSvc.SetOperationService(container.BizOperationService)
		lifecycleSvc.SetOperationService(container.BizOperationService)
		if guardedUsers, ok := repos.User.(interface {
			SetBillingWriteGuard(repository.UserBillingWriteGuard)
		}); ok {
			guardedUsers.SetBillingWriteGuard(func(ctx context.Context, appID string) (bool, func(), error) {
				ctx, done, err := services.BeginBizMutation(ctx, lifecycleGate, appID)
				if err != nil {
					return false, func() {}, err
				}
				state, stateErr := lifecycleGate.State(ctx, appID)
				finish := func() {
					if err := done(); err != nil {
						logger.Warn("Customer writer permit needs reconciliation", zap.String("failure_code", "writer_release_pending"))
					}
				}
				if stateErr != nil {
					finish()
					return false, func() {}, stateErr
				}
				return state.LifecycleVersion == 2, finish, nil
			})
		}
		if authorizedUsers, ok := repos.User.(interface {
			SetBillingBalanceAuthorizer(func(context.Context, *user.User) error)
		}); ok {
			authorizedUsers.SetBillingBalanceAuthorizer(creditSvc.VerifyUserBalanceReceipt)
		}
		lifecycleSvc.SetLifecycleGate(lifecycleGate)
		creditSvc.SetLifecycleGate(lifecycleGate)
		container.UserHandler.SetBillingBalanceReader(creditSvc.ReadUserBalance)
		container.UserHandler.SetBillingBalanceWriter(creditSvc.SetUserBalance)
		estimateSvc := services.NewBizEstimateService(bizStores, configSvc, lifecycleSvc, portalSvc, bizNotifier, logger)
		couponSvc := services.NewBizCouponService(bizStores, logger)
		contractSvc := services.NewBizContractService(bizStores, configSvc, portalSvc, bizNotifier, logger)
		usageSvc := services.NewBizUsageService(bizStores, logger)
		expenseSvc := services.NewBizExpenseService(bizStores, lifecycleSvc, logger)

		analyticsSvc := services.NewBizAnalyticsService(bizStores, planSvc, logger, container.BizOperationService)
		connectorSvc := services.NewBizConnectorService(bizStores, bizNotifier, logger)

		// Handlers
		bizSvcs := handlers.BizBillingServices{
			Product:   productSvc,
			Plan:      planSvc,
			Config:    configSvc,
			Lifecycle: lifecycleSvc,
			Estimate:  estimateSvc,
			Coupon:    couponSvc,
			Credit:    creditSvc,
			Contract:  contractSvc,
			Usage:     usageSvc,
			Expense:   expenseSvc,
			Portal:    portalSvc,
		}
		container.BizBillingHandler = handlers.NewBizBillingHandler(bizSvcs, logger)
		container.BizBillingHandler.SetLifecycleGate(lifecycleGate)
		container.BizBillingHandler.SetOperationService(container.BizOperationService)
		migrationSvc := services.NewBizMigrationService(esClient, lifecycleGate, container.BizOperationService, logger)
		migrationSvc.SetNewCollectionEnabled(container.Config.BizBilling.NewCollectionEnabled)
		container.BizBillingHandler.SetMigrationService(migrationSvc)
		merchantAuthenticator := payment.NewBizRazorpayAuthenticator(nil)
		container.BizGatewayConnections = services.NewBizGatewayConnectionService(esClient, lifecycleGate, connectionCodec, merchantAuthenticator.Authenticate, logger)
		container.BizBillingHandler.SetMerchantService(container.BizGatewayConnections)
		container.BizBillingHandler.SetAnalyticsService(analyticsSvc)
		container.BizBillingHandler.SetConnectorService(connectorSvc)
		container.BizPortalHandler = handlers.NewBizPortalHandler(bizSvcs, logger)
		container.BizPortalHandler.SetOperationService(container.BizOperationService)
		merchantGatewayFactory := payment.NewBizRazorpayFactory(container.BizGatewayConnections.Resolve, nil)
		merchantGatewayFactory.SetAPIResolver(container.BizGatewayConnections.ResolveAPI)
		container.BizCheckoutService = services.NewBizCheckoutService(esClient, lifecycleSvc, container.BizGatewayConnections, merchantGatewayFactory, logger)
		container.BizCheckoutService.SetNewCollectionEnabled(container.Config.BizBilling.NewCollectionEnabled)
		container.BizPortalHandler.SetCheckoutService(container.BizCheckoutService)
		container.BizBillingHandler.SetCheckoutService(container.BizCheckoutService)
		container.BizGatewayEventService = services.NewBizGatewayEventService(esClient, container.BizGatewayConnections, container.BizCheckoutService, logger)
		container.BizRefundService = services.NewBizRefundService(esClient, lifecycleSvc, container.BizGatewayConnections, merchantGatewayFactory, logger)
		lifecycleSvc.SetRefundService(container.BizRefundService)
		container.BizGatewayEventService.SetRefundProcessor(container.BizRefundService)
		container.BizRecurringService = services.NewBizRecurringService(esClient, lifecycleSvc, container.BizGatewayConnections, merchantGatewayFactory, logger)
		container.BizRecurringService.SetNewCollectionEnabled(container.Config.BizBilling.NewCollectionEnabled)
		lifecycleSvc.SetPeriodService(services.NewBizPeriodService(esClient, lifecycleSvc, container.BizRecurringService, logger))
		container.BizGatewayEventService.SetRecurringProcessor(container.BizRecurringService)
		container.BizBillingHandler.SetRecurringService(container.BizRecurringService)
		container.BizPortalHandler.SetRecurringService(container.BizRecurringService)
		container.BizBillingHandler.SetGatewayEventService(container.BizGatewayEventService)
		container.BizBillingGatewayCallbackHandler = handlers.NewBizBillingGatewayCallbackHandler(container.BizGatewayEventService, logger)
		outboxSvc := services.NewBizOutboxService(esClient, container.BizOperationService, bizNotifier, portalSvc, connectionCodec, logger)
		container.BizBillingHandler.SetOutboxService(outboxSvc)

		// Route biz-invoice gateway payments from the Razorpay webhook.
		if container.PaymentHandler != nil {
			container.PaymentHandler.SetBizGatewayRecorder(lifecycleSvc)
		}

		// Periodic jobs: renewals, trials, dunning, expiries, revenue recognition.
		scheduler := services.NewBizBillingScheduler(
			lifecycleSvc, estimateSvc, contractSvc, configSvc, bizStores, bizNotifier,
			time.Hour, logger,
		)
		schedCtx, schedCancel := context.WithCancel(context.Background())
		scheduler.Start(schedCtx)
		container.BizOperationService.Start(schedCtx)
		container.BizGatewayEventService.Start(schedCtx)
		container.BizRefundService.Start(schedCtx)
		container.BizRecurringService.Start(schedCtx)
		outboxSvc.Start(schedCtx)
		container.bizSchedulerCancel = schedCancel

		logger.Info("Business Billing module enabled")
	}

	container.OpsHandler = handlers.NewOpsHandler(
		container.AuthService,
		repos.Subscription,
		repos.Application,
		container.CreditService,
		dashboardNotifier,
		cfg.Providers.SMTP,
		logger,
	)
	if container.RateCardService != nil {
		container.OpsHandler.SetRateCardManager(container.RateCardService)
	}

	container.SSEBroadcaster.SetInboxAuthorizer(func(ctx context.Context, appID, userID string) bool {
		app, err := repos.Application.GetByID(ctx, appID)
		return err == nil && auth.ApplicationRole(ctx, app, userID, container.MembershipRepo, container.TenantService) != ""
	})
	container.SSEBroadcaster.SetRedis(redisClient)
	// ── WhatsApp Meta Tech Provider (feature-gated) ──
	{ // Readers/recovery remain available independently of new onboarding.
		senderResolver := services.NewChannelSenderResolver(repos.Application, repository.NewChannelSenderBindingRepository(dbManager.Client.GetClient()))
		senderResolver.MetaSecret = cfg.Providers.MetaWhatsApp.AppSecret
		senderResolver.Connections = container.ChannelConnections
		senderResolver.Notifications = repos.Notification
		senderResolver.TwilioAccount = cfg.Providers.WhatsApp.AccountSID
		senderResolver.TwilioSecret = cfg.Providers.WhatsApp.AuthToken
		waRepo := repository.NewWhatsAppRepository(dbManager.Client.GetClient(), logger)
		container.WhatsAppService = services.NewWhatsAppService(
			waRepo,
			repos.Application,
			repos.Notification,
			container.SSEBroadcaster,
			container.WorkflowService,
			redisClient,
			logger,
		)
		container.WhatsAppService.(interface {
			SetReplyDispatcher(*services.ChannelInboxReplyService)
		}).SetReplyDispatcher(&services.ChannelInboxReplyService{Dispatch: container.ChannelDispatch, Notifications: repos.Notification, Queue: container.Queue, Inbox: waRepo})
		container.MetaWebhookHandler = handlers.NewMetaWebhookHandler(
			container.WhatsAppService,
			repos.Application,
			cfg.Providers.MetaWhatsApp.AppSecret,
			cfg.Providers.MetaWhatsApp.WebhookVerify,
			logger,
		)

		webhookURL := ""
		if cfg.Server.PublicURL != "" {
			webhookURL = cfg.Server.PublicURL + "/v1/webhooks/meta/whatsapp"
		}
		container.MetaWebhookHandler.SetSenderResolver(senderResolver)
		container.WhatsAppAdminHandler = handlers.NewWhatsAppAdminHandler(
			container.ApplicationService,
			container.MembershipRepo,
			repos.Application,
			cfg.Providers.MetaWhatsApp.MetaAppID,
			cfg.Providers.MetaWhatsApp.MetaAppSecret,
			cfg.Providers.MetaWhatsApp.APIVersion,
			webhookURL,
			logger,
		)
		container.WhatsAppAdminHandler.SetTenantService(container.TenantService)
		container.WhatsAppAdminHandler.Connections = container.ChannelConnections
		container.WhatsAppTemplateHandler = handlers.NewWhatsAppTemplateHandler(
			repos.Application,
			container.SSEBroadcaster,
			cfg.Providers.MetaWhatsApp.APIVersion,
			cfg.Providers.MetaWhatsApp.WABAID,
			cfg.Providers.MetaWhatsApp.AccessToken,
			cfg.Providers.MetaWhatsApp.PhoneNumberID,
			logger,
		)
		container.MetaWebhookHandler.SetTemplateHandler(container.WhatsAppTemplateHandler)
		container.WhatsAppTemplateHandler.Connections = container.ChannelConnections
		container.WhatsAppConversationHandler = handlers.NewWhatsAppConversationHandler(
			container.WhatsAppService,
			logger,
		)
		// Rich-template authoring (carousel, coupon, cta_url, quick_reply, list)
		richTplRepo := repository.NewWhatsAppRichTemplateRepository(dbManager.Client.GetClient(), logger)
		container.WhatsAppRichTemplateService = services.NewWhatsAppRichTemplateService(
			richTplRepo,
			repos.Application,
			nil, // default *http.Client
			cfg.Providers.MetaWhatsApp.APIVersion,
			cfg.Providers.MetaWhatsApp.MetaAppID,
			cfg.Providers.MetaWhatsApp.MetaAppSecret,
			logger,
		)
		container.WhatsAppRichTemplateHandler = handlers.NewWhatsAppRichTemplateHandler(
			container.WhatsAppRichTemplateService,
			logger,
		)
		container.MetaWebhookHandler.SetRichTemplateService(container.WhatsAppRichTemplateService)
		container.ChannelDispatch.RichTemplates = container.WhatsAppRichTemplateService
		if configurer, ok := container.WhatsAppRichTemplateService.(interface {
			SetChannelConnections(*services.ChannelConnectionService)
		}); ok {
			configurer.SetChannelConnections(container.ChannelConnections)
		}
		container.TwilioContentStatusHandler = handlers.NewTwilioContentStatusHandler(
			container.WhatsAppRichTemplateService,
			logger,
		)
		container.TwilioContentStatusHandler.Connections = container.ChannelConnections
		// Inbound Twilio WhatsApp webhook (replies, button taps).
		// Signature validation uses the system-level Twilio auth token; per-app
		// auth tokens are not currently surfaced to the inbound webhook because
		// Twilio signs with the account that owns the configured webhook URL,
		// which in self-hosted FRN is always the system account.
		if container.WhatsAppService != nil {
			container.TwilioInboundWebhookHandler = handlers.NewTwilioInboundWebhookHandler(
				container.WhatsAppService,
				repos.Application,
				cfg.Providers.WhatsApp.AuthToken,
				logger,
			)
		}
		container.TwilioInboundWebhookHandler.SetSenderResolver(senderResolver, cfg.Server.PublicURL)
		container.TwilioInboundWebhookHandler.Dispatch = container.ChannelDispatch
		if finder, ok := richTplRepo.(interface {
			FindByTwilioContentSID(context.Context, string) (*whatsapp.RichTemplate, error)
		}); ok {
			container.TwilioContentStatusHandler.SetVerifier(repos.Application, finder, cfg.Providers.WhatsApp.AccountSID, cfg.Providers.WhatsApp.AuthToken, cfg.Server.PublicURL)
		}
		if processor, ok := container.WhatsAppService.(whatsapp.EventProcessor); ok {
			container.TwilioContentStatusHandler.SetEventProcessor(processor)
			if configurer, ok := container.WhatsAppService.(whatsapp.TemplateEventConfigurer); ok {
				configurer.SetTemplateStatusApplier(func(ctx context.Context, b *whatsapp.InboundSenderBinding, e *whatsapp.TemplateStatusEvent) error {
					ctx = context.WithValue(ctx, whatsapp.CallbackAppKey, b.AppID)
					ctx = channelconnection.WithEnvironment(ctx, b.EnvironmentID)
					var err error
					if b.Provider == "twilio" {
						err = container.WhatsAppRichTemplateService.ApplyTwilioStatus(ctx, e.TemplateID, e.Status, e.Reason)
					} else {
						err = container.WhatsAppRichTemplateService.ApplyMetaStatus(ctx, b.AccountID, e.TemplateID, e.Status, e.Reason)
					}
					if err != nil {
						return err
					}
					return container.SSEBroadcaster.PublishMessage(&sse.SSEMessage{AppID: b.AppID, EnvironmentID: b.EnvironmentID, Type: "template_status", Data: map[string]interface{}{"app_id": b.AppID, "name": e.TemplateID, "status": e.Status, "reason": e.Reason}})
				})
			}
			eventCtx, cancel := context.WithCancel(context.Background())
			container.channelEventCancel = cancel
			go func() {
				ticker := time.NewTicker(time.Second)
				defer ticker.Stop()
				for {
					select {
					case <-eventCtx.Done():
						return
					case <-ticker.C:
						runCtx, finish := context.WithTimeout(eventCtx, 30*time.Second)
						if err := processor.RecoverChannelEvents(runCtx); err != nil {
							logger.Warn("Callback recovery scan deferred")
						}
						finish()
					}
				}
			}()
		}
		// Click attribution signer + redirect handler (Phase 3). Falls back
		// to JWTSecret if no dedicated click-signing key is configured.
		clickKey := cfg.Security.JWTSecret
		signer, err := whatsapp.NewClickSigner(clickKey)
		if err != nil {
			logger.Warn("Click attribution disabled: signer key is empty", zap.Error(err))
		} else {
			container.ClickSigner = signer
			analyticsRepo := repository.NewAnalyticsEventRepository(dbManager.Client.GetClient(), logger)
			container.ClickRedirectHandler = handlers.NewClickRedirectHandler(signer, analyticsRepo, logger)
			// Enable click-attribution wrapping in the rich template
			// service. publicURL is required: log a warning if missing so
			// operators know why tracked URLs degrade to passthrough.
			if cfg.Server.PublicURL == "" {
				logger.Warn("Click attribution: server.public_url is empty; URL buttons with track_clicks will degrade to passthrough")
			} else if container.WhatsAppRichTemplateService != nil {
				container.WhatsAppRichTemplateService.EnableClickTracking(signer, cfg.Server.PublicURL)
			}
		}
		if !cfg.Features.WhatsAppMetaEnabled {
			container.WhatsAppAdminHandler = nil
			container.WhatsAppTemplateHandler = nil
			container.WhatsAppRichTemplateHandler = nil
			container.WhatsAppConversationHandler = nil
			// Preserve the legacy outbound-only route surface when the canonical
			// switch is absent. Explicit rollback keeps signed callback readers.
			if cfg.Messaging.MetaEnabled == nil {
				container.ClickRedirectHandler = nil
				container.MetaWebhookHandler = nil
				container.TwilioInboundWebhookHandler = nil
				container.TwilioContentStatusHandler = nil
			}
		}
		logger.Info("Messaging callback recovery initialized")
	}

	// ── Twilio Content Templates ──
	// Twilio Content Templates (WhatsApp message templates) belong to the Twilio
	// account that owns the WhatsApp Business phone number. That is providers.whatsapp,
	// NOT providers.twilio (which is the SMS-only account and may be a different
	// Twilio account entirely). Using the wrong credentials causes 401 from content.twilio.com.
	if cfg.Providers.WhatsApp.AccountSID != "" && cfg.Providers.WhatsApp.AuthToken != "" {
		container.TwilioTemplateHandler = handlers.NewTwilioTemplateHandler(
			repos.Application,
			container.SSEBroadcaster,
			cfg.Providers.WhatsApp.AccountSID,
			cfg.Providers.WhatsApp.AuthToken,
			logger,
		)
		logger.Info("Twilio Content Template management enabled")
		container.TwilioTemplateHandler.Connections = container.ChannelConnections
	}

	// ── Phase 6: Multi-Environment (feature-gated) ──
	if cfg.Features.MultiEnvironmentEnabled {
		envRepo := repository.NewEnvironmentRepository(dbManager.Client.GetClient(), logger)
		// wfRepo may be nil if workflow engine is not enabled
		var wfRepo workflow.Repository
		if container.WorkflowService != nil {
			wfRepoInst := repository.NewWorkflowRepository(dbManager.Client.GetClient(), logger)
			wfRepo = wfRepoInst
		}
		container.EnvironmentService = usecases.NewEnvironmentService(envRepo, repos.Template, wfRepo, logger)
		container.EnvironmentHandler = handlers.NewEnvironmentHandler(
			container.EnvironmentService,
			container.Validator,
			logger,
		)
		logger.Info("Multi-Environment feature enabled")
	}

	// ── Cross-App Resource Linking (after all feature-gated services) ──
	container.ResourceLinkRepo = repository.NewResourceLinkRepository(dbManager.Client.GetClient(), logger)
	cascadeDeleter := services.NewCascadeDeleter(container.ResourceLinkRepo, dbManager.Client.GetClient(), repos.Application, logger)
	container.ApplicationService.(*services.ApplicationServiceImpl).SetCascadeDeleter(cascadeDeleter)
	services.SetAuthCascadeDeleter(container.AuthService, cascadeDeleter)
	container.UserHandler.SetLinkRepo(container.ResourceLinkRepo)
	container.UserHandler.SetUserRepo(repos.User)
	container.TemplateHandler.SetLinkRepo(container.ResourceLinkRepo)
	container.TemplateHandler.SetTemplateRepo(repos.Template)
	if container.WorkflowHandler != nil {
		container.WorkflowHandler.SetLinkRepo(container.ResourceLinkRepo)
		container.WorkflowHandler.SetWorkflowRepo(repository.NewWorkflowRepository(dbManager.Client.GetClient(), logger))
	}
	if container.DigestHandler != nil {
		container.DigestHandler.SetLinkRepo(container.ResourceLinkRepo)
		container.DigestHandler.SetDigestRepo(repository.NewDigestRepository(dbManager.Client.GetClient(), logger))
	}
	if container.TopicHandler != nil {
		container.TopicHandler.SetLinkRepo(container.ResourceLinkRepo)
		container.TopicHandler.SetTopicRepo(repository.NewTopicRepository(dbManager.Client.GetClient(), logger))
	}
	container.CustomProviderHandler.SetTenantService(container.TenantService)
	container.CustomProviderHandler.SetLinkRepo(container.ResourceLinkRepo)
	container.ImportHandler = handlers.NewImportHandler(
		container.ResourceLinkRepo,
		container.ApplicationService,
		container.MembershipRepo,
		repos.Application,
		repos.User,
		logger,
	)
	container.ImportHandler.SetTemplateService(container.TemplateService)
	if container.WorkflowService != nil {
		container.ImportHandler.SetWorkflowService(container.WorkflowService)
	}
	if container.DigestService != nil {
		container.ImportHandler.SetDigestService(container.DigestService)
	}
	if container.TopicService != nil {
		container.ImportHandler.SetTopicService(container.TopicService)
	}

	return container, nil
}

// Close cleans up all resources
func (c *Container) Close() error {
	if c.exotelEventCancel != nil {
		c.exotelEventCancel()
	}
	if c.channelEventCancel != nil {
		c.channelEventCancel()
	}
	if c.bizSchedulerCancel != nil {
		c.bizSchedulerCancel()
	}
	if c.rateCardSvcCancel != nil {
		c.rateCardSvcCancel()
	}
	if c.RateCardService != nil {
		c.RateCardService.Stop()
	}
	if c.Queue != nil {
		c.Queue.Close()
	}
	if c.RedisClient != nil {
		c.RedisClient.Close()
	}
	if c.SSEBroadcaster != nil {
		c.SSEBroadcaster.Close()
	}
	if c.DatabaseManager != nil {
		return c.DatabaseManager.Close()
	}
	return nil
}
