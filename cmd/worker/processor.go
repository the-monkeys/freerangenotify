package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	stdtemplate "text/template"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/attachment"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"github.com/the-monkeys/freerangenotify/internal/domain/billing"
	"github.com/the-monkeys/freerangenotify/internal/domain/license"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/otp"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/domain/whatsapp"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/limiter"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/metrics"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/orchestrator"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/providers"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	templateutil "github.com/the-monkeys/freerangenotify/internal/usecases/template"
	"github.com/the-monkeys/freerangenotify/pkg/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// ProcessorConfig holds configuration for the notification processor
type ProcessorConfig struct {
	WorkerCount     int
	PollInterval    time.Duration
	MaxRetries      int
	RetryDelay      time.Duration
	MaxRetryDelay   time.Duration
	ShutdownTimeout time.Duration
	ScheduledBatch  int
	LateThreshold   time.Duration
}

// NotificationProcessor processes notifications from the queue
type NotificationProcessor struct {
	otpDeliveryAuthorizer otp.DeliveryAuthorizer
	channelDispatch       *services.ChannelDispatchService
	channelInbox          whatsapp.Repository
	queue                 queue.Queue
	notifRepo             notification.Repository
	userRepo              user.Repository
	appRepo               application.Repository
	templateRepo          template.Repository
	authService           auth.Service
	licensingChecker      license.Checker
	providerManager       *providers.Manager
	creditService         *services.CreditService
	redisClient           *redis.Client
	logger                *zap.Logger
	config                ProcessorConfig
	metrics               *metrics.NotificationMetrics
	digestManager         *orchestrator.DigestManager          // Phase 1: optional digest support
	throttle              *limiter.SubscriberThrottle          // Phase 2: optional per-subscriber throttle
	richTplService        services.WhatsAppRichTemplateService // WhatsApp rich-template runtime resolver

	// attachmentResolver materialises notification.Attachment specs
	// (URL / inline base64 / file_id) for provider adapters. Optional —
	// when nil, providers fall back to their pre-attachment behaviour.
	attachmentResolver *services.AttachmentResolver

	// fileDownloadURL generates signed download URLs for file_id attachments.
	// Used by channels that can't accept binary uploads (Slack, Teams).
	fileDownloadURL providers.FileDownloadURLFunc

	wg       sync.WaitGroup
	stopChan chan struct{}
}

func (p *NotificationProcessor) SetChannelInbox(r whatsapp.Repository) { p.channelInbox = r }
func (p *NotificationProcessor) SetChannelDispatch(s *services.ChannelDispatchService) {
	p.channelDispatch = s
}

// SetDigestManager injects the optional digest manager (Phase 1).
// Uses setter injection to maintain backward compatibility.
func (p *NotificationProcessor) SetDigestManager(dm *orchestrator.DigestManager) {
	p.digestManager = dm
}

// SetSubscriberThrottle injects the optional subscriber throttle (Phase 2).
func (p *NotificationProcessor) SetSubscriberThrottle(t *limiter.SubscriberThrottle) {
	p.throttle = t
}

// SetWhatsAppRichTemplateService injects the optional WhatsApp rich-template
// runtime resolver. When set, the processor expands
// notification.Content.Data["whatsapp_rich"]["template_id"] into the
// provider-specific wire shape just before WhatsApp dispatch.
// See WHATSAPP_RICH_INTERACTIVE_PLAN.md §4.2 / §5.2.
func (p *NotificationProcessor) SetWhatsAppRichTemplateService(svc services.WhatsAppRichTemplateService) {
	p.richTplService = svc
}

// SetAttachmentResolver injects the optional attachment resolver. When set,
// the processor populates providers.AttachmentResolverKey on the ctx of
// every send so provider adapters (currently SMTP) can materialise binary
// attachments without depending on the usecases layer.
func (p *NotificationProcessor) SetAttachmentResolver(r *services.AttachmentResolver) {
	p.attachmentResolver = r
}

// SetFileDownloadURL injects the signed-URL generator for file_id attachments.
func (p *NotificationProcessor) SetFileDownloadURL(fn providers.FileDownloadURLFunc) {
	p.fileDownloadURL = fn
}

// withAttachmentResolver returns a ctx pre-bound with a per-notification
// AttachmentResolveFunc closure. The closure carries the notification's
// app_id so providers stay tenant-agnostic. When the processor has no
// resolver wired, or the notification has no attachments, the ctx is
// returned unchanged.
func (p *NotificationProcessor) withAttachmentResolver(ctx context.Context, notif *notification.Notification) context.Context {
	if p.attachmentResolver == nil || notif == nil || len(notif.Content.Attachments) == 0 {
		return ctx
	}
	appID := notif.AppID
	fn := providers.AttachmentResolveFunc(func(c context.Context, atts []notification.Attachment) ([]*attachment.Resolved, error) {
		return p.attachmentResolver.ResolveAll(c, appID, atts)
	})
	ctx = context.WithValue(ctx, providers.AttachmentResolverKey, fn)
	if p.fileDownloadURL != nil {
		ctx = context.WithValue(ctx, providers.FileDownloadURLKey, p.fileDownloadURL)
	}
	return ctx
}

// NewNotificationProcessor creates a new notification processor
func NewNotificationProcessor(
	q queue.Queue,
	notifRepo notification.Repository,
	userRepo user.Repository,
	appRepo application.Repository,
	templateRepo template.Repository,
	authService auth.Service,
	licensingChecker license.Checker,
	providerManager *providers.Manager,
	creditService *services.CreditService,
	redisClient *redis.Client,
	logger *zap.Logger,
	config ProcessorConfig,
	metrics *metrics.NotificationMetrics,
) *NotificationProcessor {
	if config.ScheduledBatch <= 0 {
		config.ScheduledBatch = 200
	}
	if config.LateThreshold <= 0 {
		config.LateThreshold = 60 * time.Second
	}
	return &NotificationProcessor{
		queue:            q,
		notifRepo:        notifRepo,
		userRepo:         userRepo,
		appRepo:          appRepo,
		templateRepo:     templateRepo,
		authService:      authService,
		licensingChecker: licensingChecker,
		providerManager:  providerManager,
		creditService:    creditService,
		redisClient:      redisClient,
		logger:           logger,
		config:           config,
		metrics:          metrics,
		stopChan:         make(chan struct{}),
	}
}

// publishActivity publishes a notification status event to Redis pub/sub
// for the admin activity feed. Fire-and-forget — errors are logged but not returned.
func (p *NotificationProcessor) publishActivity(ctx context.Context, notificationID string, appID string, channel string, status string) {
	if p.redisClient == nil {
		return
	}
	event := map[string]string{
		"notification_id": notificationID,
		"app_id":          appID,
		"channel":         channel,
		"status":          status,
		"timestamp":       time.Now().Format(time.RFC3339),
	}
	data, _ := json.Marshal(event)
	if err := p.redisClient.Publish(ctx, "notification:activity", string(data)).Err(); err != nil {
		p.logger.Debug("Failed to publish activity event", zap.Error(err))
	}
}

// Start starts the notification processor with multiple workers
func (p *NotificationProcessor) Start(ctx context.Context) error {
	p.logger.Info("Starting notification processor",
		zap.Int("worker_count", p.config.WorkerCount))

	// Start worker goroutines
	for i := 0; i < p.config.WorkerCount; i++ {
		p.wg.Add(1)
		go p.worker(ctx, i)
	}

	// Start scheduler for pending notifications
	p.wg.Add(1)
	go p.scheduler(ctx)

	// Start retry processor
	p.wg.Add(1)
	go p.retryProcessor(ctx)

	// Start metrics updater
	if p.metrics != nil {
		p.wg.Add(1)
		go p.metricsUpdater(ctx)
	}

	// Phase 5: Start un-snooze loop
	p.wg.Add(1)
	go p.unsnoozeLoop(ctx)

	// Start processing reaper for at-least-once delivery
	p.wg.Add(1)
	go p.processingReaper(ctx)

	if p.creditService != nil {
		p.wg.Add(1)
		go p.creditReservationReaper(ctx)
	}

	return nil
}

// Shutdown gracefully stops the processor
func (p *NotificationProcessor) Shutdown(ctx context.Context) error {
	p.logger.Info("Shutting down notification processor")

	close(p.stopChan)

	// Wait for workers to finish with timeout
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		p.logger.Info("All workers stopped gracefully")
		return nil
	case <-ctx.Done():
		p.logger.Warn("Shutdown timeout exceeded, forcing stop")
		return ctx.Err()
	}
}

// worker processes notifications from the queue
func (p *NotificationProcessor) worker(ctx context.Context, workerID int) {
	defer p.wg.Done()

	logger := p.logger.With(zap.Int("worker_id", workerID))
	logger.Info("Worker started")

	for {
		select {
		case <-ctx.Done():
			logger.Info("Worker stopping (context cancelled)")
			return
		case <-p.stopChan:
			logger.Info("Worker stopping (shutdown signal)")
			return
		default:
			// Try to dequeue a notification
			item, err := p.queue.Dequeue(ctx)
			if err != nil {
				logger.Error("Failed to dequeue notification", zap.Error(err))
				time.Sleep(p.config.PollInterval)
				continue
			}

			if item == nil {
				// No items available
				time.Sleep(p.config.PollInterval)
				continue
			}

			// Process the notification
			p.processNotification(ctx, item, logger)
		}
	}
}

// processNotification processes a single notification
func (p *NotificationProcessor) processNotification(ctx context.Context, item *queue.NotificationQueueItem, logger *zap.Logger) {
	processing := &notificationProcessingState{acknowledge: true}
	ctx = context.WithValue(ctx, notificationProcessingStateKey{}, processing)
	defer func() {
		if processing.acknowledge {
			ackCtx, cancelAck := notificationAccountingContext(ctx)
			defer cancelAck()
			if ackErr := p.queue.Acknowledge(ackCtx, *item); ackErr != nil {
				logger.Error("Failed to acknowledge processed notification", zap.Error(ackErr))
			}
		}
	}()

	tracer := otel.Tracer("freerange.worker")
	ctx, span := tracer.Start(ctx, "worker.processNotification",
		trace.WithAttributes(
			attribute.String("notification.id", item.NotificationID),
			attribute.String("priority", string(item.Priority)),
		),
	)
	defer span.End()

	startTime := time.Now()

	logger.Info("Processing notification",
		zap.String("notification_id", item.NotificationID),
		zap.String("priority", string(item.Priority)))

	// Record queue latency
	if p.metrics != nil {
		queueLatency := time.Since(item.EnqueuedAt).Seconds()
		p.metrics.RecordQueueLatency(string(item.Priority), queueLatency)
	}

	// Get notification from database
	notif, err := p.notifRepo.GetByID(ctx, item.NotificationID)
	if err != nil {
		logger.Error("Failed to get notification", zap.Error(err))
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed_to_get_notification")
		return
	}
	defer func() {
		if p.channelInbox == nil || notif.Channel != notification.ChannelWhatsApp {
			return
		}
		repairCtx, cancel := notificationAccountingContext(ctx)
		defer cancel()
		saved, e := p.notifRepo.GetByID(repairCtx, notif.NotificationID)
		if e == nil {
			e = services.RepairOutboundConversation(repairCtx, p.channelInbox, saved)
		}
		if e != nil {
			retainNotificationProcessingItem(ctx)
			logger.Error("Conversation repair deferred", zap.String("notification_id", notif.NotificationID))
		}
	}()
	span.SetAttributes(
		attribute.String("app.id", notif.AppID),
		attribute.String("channel", string(notif.Channel)),
	)

	// Skip cancelled — do not send
	if notif.Status == notification.StatusCancelled {
		logger.Info("Skipping cancelled notification",
			zap.String("notification_id", notif.NotificationID))
		span.SetStatus(codes.Ok, "cancelled")
		return
	}

	// A recovered duplicate must not change successful delivery history.
	switch notif.Status {
	case notification.StatusSent, notification.StatusDelivered, notification.StatusRead:
		return
	}
	if state, _ := notif.Metadata["delivery_attempt_state"].(string); state == "dispatching" || state == "unknown" {
		logger.Warn("Delivery attempt requires reconciliation; automatic resend blocked", zap.String("notification_id", notif.NotificationID))
		return
	}

	// Skip snoozed — re-enqueue for snoozed_until so it will be processed when due
	if notif.Status == notification.StatusSnoozed && notif.SnoozedUntil != nil {
		if time.Now().Before(*notif.SnoozedUntil) {
			logger.Info("Skipping snoozed notification, re-queueing for later",
				zap.String("notification_id", notif.NotificationID),
				zap.Time("snoozed_until", *notif.SnoozedUntil))
			if err := p.queue.EnqueueScheduled(ctx, *item, *notif.SnoozedUntil); err != nil {
				logger.Error("Failed to re-enqueue snoozed notification",
					zap.String("notification_id", notif.NotificationID),
					zap.Error(err))
				span.RecordError(err)
				span.SetStatus(codes.Error, "failed_to_reenqueue_snoozed")
				// Fall through? No — we'd send it. Better to re-enqueue to main queue
				// so it gets another chance. Or leave in processing for requeue. For now just log.
			}
			span.SetStatus(codes.Ok, "snoozed")
			return
		}
		// snoozed_until has passed — treat as ready, fall through to process
	}

	// ── Phase 1: Digest check (nil-guarded for backward compat) ──
	if p.digestManager != nil {
		rule, digestKeyValue := p.digestManager.MatchesDigestRule(ctx, notif)
		if rule != nil {
			// Notification matches a digest rule — accumulate and skip immediate delivery
			if accErr := p.digestManager.Accumulate(ctx, notif, rule, digestKeyValue); accErr != nil {
				logger.Error("Failed to accumulate digest, falling back to normal delivery",
					zap.Error(accErr))
			} else {
				logger.Info("Notification accumulated for digest",
					zap.String("notification_id", notif.NotificationID),
					zap.String("digest_key", rule.DigestKey),
					zap.String("window", rule.Window))
				return
			}
		}
	}

	if claimer, ok := p.notifRepo.(interface {
		ClaimNotificationProcessing(context.Context, *notification.Notification) (bool, error)
	}); ok {
		token := uuid.NewString()
		if notif.Metadata == nil {
			notif.Metadata = map[string]interface{}{}
		}
		notif.Metadata["worker_claim"] = token
		claimed, e := claimer.ClaimNotificationProcessing(ctx, notif)
		if e != nil {
			retainNotificationProcessingItem(ctx)
			logger.Error("Processing claim unavailable", zap.Error(e))
			return
		}
		if !claimed {
			return
		}
		ctx = notification.WithProcessingClaim(ctx, token)
	}
	if deadline, ok := notificationDeliveryDeadline(notif); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, deadline)
		defer cancel()
	}
	if notificationDeliveryExpired(notif, time.Now().UTC()) {
		p.handleExpiredNotification(ctx, notif)
		return
	}
	if err := p.authorizeOTPDelivery(ctx, notif); err != nil {
		if errors.Is(err, otp.ErrStateUnavailable) || errors.Is(err, otp.ErrConflict) {
			retainNotificationProcessingItem(ctx)
			logger.Warn("OTP delivery authority unavailable")
			return
		}
		// A stale or invalid operation cannot reach billing or the provider.
		p.handleExpiredNotification(ctx, notif)
		return
	}
	// Remove stored failure fields before attempting another delivery. A failed
	// removal must recover from the processing queue, rather than leave false
	// failure history on a later successful delivery.
	if cleaner, ok := p.notifRepo.(interface {
		ClearDeliveryFailure(context.Context, string) error
	}); ok {
		if clearErr := cleaner.ClearDeliveryFailure(ctx, notif.NotificationID); clearErr != nil {
			logger.Warn("Failed to clear previous delivery diagnostics", zap.Error(clearErr))
			retainNotificationProcessingItem(ctx)
			return
		}
	}
	clearNotificationFailure(notif)
	// Update status to processing
	notif.Status = notification.StatusProcessing
	if err := p.notifRepo.UpdateStatus(ctx, notif.NotificationID, notification.StatusProcessing); err != nil {
		logger.Error("Failed to update status to processing", zap.Error(err))
	}
	p.publishActivity(ctx, notif.NotificationID, notif.AppID, string(notif.Channel), "processing")

	// Get user details (only if UserID is present)
	var usr *user.User
	if phone, reply := services.InboxReplyRecipient(notif); reply {
		usr = &user.User{UserID: notif.UserID, AppID: notif.AppID, Phone: phone}
	} else if notif.UserID != "" {
		usr, err = p.userRepo.GetByID(ctx, notif.UserID)
		if err != nil {
			logger.Error("Failed to get user", zap.Error(err))
			span.RecordError(err)
			span.SetStatus(codes.Error, "user_not_found")
			p.handleFailure(ctx, notif, item, err, "user not found")
			return
		}

		// Check user preferences
		if !p.checkUserPreferences(usr, notif) {
			logger.Info("Notification blocked by user preferences")
			p.notifRepo.UpdateStatus(ctx, notif.NotificationID, notification.StatusCancelled)
			return
		}

		// ── Phase 2: Per-subscriber throttle check (nil-guarded) ──
		if p.throttle != nil {
			throttleCfg := p.resolveThrottleConfig(ctx, usr, notif)
			allowed, err := p.throttle.Allow(ctx, usr.UserID, string(notif.Channel), throttleCfg)
			if err != nil {
				logger.Warn("Throttle check error, allowing notification", zap.Error(err))
			} else if !allowed {
				logger.Info("Notification throttled for subscriber",
					zap.String("user_id", usr.UserID),
					zap.String("channel", string(notif.Channel)))
				p.notifRepo.UpdateStatus(ctx, notif.NotificationID, notification.StatusCancelled)
				return
			}
		}
	} else if notification.IsWebhookLikeChannel(notif.Channel) {
		// Anonymous webhook-like channel (webhook, discord, slack, teams), continue without user
		logger.Debug("Processing anonymous webhook-like channel without user record",
			zap.String("channel", string(notif.Channel)))
	} else {
		// No user ID and not a webhook-like channel? Should have been caught by validation, but fail safe here.
		logger.Error("Missing user ID for non-webhook channel")
		p.handleFailure(ctx, notif, item, nil, "missing user id")
		return
	}

	var tmpl *template.Template
	// Fetch template details if template_id is set to enrich content only (avoid duplicating metadata)
	if notif.TemplateID != "" && notif.Metadata["channel_content_prepared"] != true {

		// Try by UUID first; if that fails and it's not a valid UUID, resolve by name
		if _, parseErr := uuid.Parse(notif.TemplateID); parseErr == nil {
			tmpl, err = p.templateRepo.GetByID(ctx, notif.TemplateID)
		} else {
			// template_id is a name, not a UUID — resolve via app+name
			tmpl, err = p.templateRepo.GetByAppAndName(ctx, notif.AppID, notif.TemplateID, "en")
			if err != nil {
				// Fallback: try with empty locale
				tmpl, err = p.templateRepo.GetByAppAndName(ctx, notif.AppID, notif.TemplateID, "")
			}
		}

		if err != nil {
			logger.Warn("Failed to fetch template, continuing without template details",
				zap.String("template_id", notif.TemplateID),
				zap.Error(err))
		} else {
			// Keep template context inside content; do not mirror it into metadata to avoid redundant storage
			if tmpl != nil {
				appName := ""
				for _, variable := range tmpl.Variables {
					if variable == "product" {
						if app, e := p.appRepo.GetByID(ctx, notif.AppID); e == nil && app != nil {
							appName = app.AppName
						}
						break
					}
				}
				notif.Content.Data = templateutil.EnrichData(tmpl, notif.Content.Data, usr, appName, notif.UserID, notif.AppID)
				// Render template content
				title, err := p.renderTemplate(tmpl.Subject, notif.Content.Data)
				if err != nil {
					logger.Warn("Failed to render template title", zap.Error(err))
					title = tmpl.Subject // Fallback to raw
				}

				body, err := p.renderTemplate(tmpl.Body, notif.Content.Data)
				if err != nil {
					logger.Warn("Failed to render template body", zap.Error(err))
					body = tmpl.Body // Fallback to raw
				}

				notif.Content.Title = title
				notif.Content.Body = body

				// Always populate RenderedNotification for client convenience (e.g. debugging or alternative display)
				// This field is transient and won't be saved to DB/ES due to es:"-" tag
				notif.RenderedNotification = &notification.Content{
					Title: title,
					Body:  body,
					Data:  notif.Content.Data,
				}

				logger.Debug("Template applied",
					zap.String("notification_id", notif.NotificationID),
					zap.String("template_id", notif.TemplateID),
					zap.String("template_name", tmpl.Name),
					zap.String("template_id", notif.TemplateID))
			} else {
				logger.Warn("Template is NIL in processor, skipping template enrichment",
					zap.String("notification_id", notif.NotificationID),
					zap.String("template_id", notif.TemplateID))
			}

		}
	}

	// Resolve a named webhook target independently of optional template enrichment.
	// Resolve webhook target URL if applicable
	target := ""
	if tmpl != nil && tmpl.WebhookTarget != "" {
		target = tmpl.WebhookTarget
	}

	// Allow override or manual target from data
	if notif.Content.Data != nil {
		if val, ok := notif.Content.Data["webhook_target"].(string); ok && val != "" {
			target = val
		}
	}

	if notification.IsWebhookLikeChannel(notif.Channel) && target != "" {
		app, err := p.appRepo.GetByID(ctx, notif.AppID)
		if err != nil {
			logger.Error("Failed to fetch application for webhook routing", zap.Error(err))
		} else if app != nil {
			resolved := false

			// 1. Try legacy app.Webhooks map first
			if app.Webhooks != nil {
				if url, ok := app.Webhooks[target]; ok {
					if notif.Metadata == nil {
						notif.Metadata = make(map[string]interface{})
					}
					if _, exists := notif.Metadata["webhook_url"]; !exists {
						notif.Metadata["webhook_url"] = url
						logger.Info("Resolved webhook target from application webhooks map",
							zap.String("notification_id", notif.NotificationID),
							zap.String("target_name", target),
							zap.String("url", url))
						resolved = true
					}
				}
			}

			// 2. Try custom providers (the current storage mechanism)
			if !resolved {
				for _, cp := range app.Settings.CustomProviders {
					if cp.Name == target && cp.Channel == string(notif.Channel) && cp.Active {
						if notif.Metadata == nil {
							notif.Metadata = make(map[string]interface{})
						}
						notif.Metadata["webhook_url"] = cp.WebhookURL
						// Record the resolved custom provider name so the send
						// path can dispatch directly to it. Without this the
						// notification would first be routed through the generic
						// WebhookProvider — which posts FRN's envelope shape and
						// is rejected by Slack/Discord/Teams — and the fallback
						// loop iterates ALL custom providers in registration
						// order. That caused Slack-targeted notifications to
						// land in Discord when Discord Alerts was the first
						// provider on the app.
						notif.Metadata["custom_provider_name"] = cp.Name
						logger.Info("Resolved webhook target from custom provider",
							zap.String("notification_id", notif.NotificationID),
							zap.String("target_name", target),
							zap.String("url", cp.WebhookURL))
						resolved = true
						break
					}
				}
			}

			if !resolved {
				logger.Error("Webhook target not found in application config or custom providers",
					zap.String("notification_id", notif.NotificationID),
					zap.String("target_name", target),
					zap.Int("custom_providers_count", len(app.Settings.CustomProviders)))
			}
		} else {
			logger.Error("Application not found for webhook routing",
				zap.String("notification_id", notif.NotificationID),
				zap.String("app_id", notif.AppID))
		}
	}

	if p.licensingChecker != nil && p.licensingChecker.Enabled() {
		appForCheck, appErr := p.appRepo.GetByID(ctx, notif.AppID)
		if appErr != nil || appForCheck == nil {
			logger.Error("Failed to load app for licensing check",
				zap.String("notification_id", notif.NotificationID),
				zap.String("app_id", notif.AppID),
				zap.Error(appErr))
			p.handleFailure(ctx, notif, item, appErr, "license check failed: app not found")
			return
		}

		decision, checkErr := p.licensingChecker.Check(ctx, appForCheck)
		if checkErr != nil {
			logger.Error("Licensing check errored",
				zap.String("notification_id", notif.NotificationID),
				zap.String("app_id", notif.AppID),
				zap.Error(checkErr))
			p.handleFailure(ctx, notif, item, checkErr, "license check failed")
			return
		}

		if !decision.Allowed {
			errorReason := decision.Reason
			if errorReason == "" {
				errorReason = "license_required"
			}

			logger.Warn("Notification blocked by licensing",
				zap.String("notification_id", notif.NotificationID),
				zap.String("app_id", notif.AppID),
				zap.String("mode", string(decision.Mode)),
				zap.String("state", string(decision.State)),
				zap.String("reason", errorReason),
				zap.String("source", decision.Source))

			p.handleLicenseBlocked(ctx, notif, errorReason)
			return
		}
	}

	if notificationDeliveryExpired(notif, time.Now().UTC()) {
		p.handleExpiredNotification(ctx, notif)
		return
	}

	var reservation *billing.CreditReservation
	freshReservation := false
	if p.creditService != nil {
		if id, _ := notif.Metadata["reservation_id"].(string); id != "" {
			reservation, err = p.creditService.ResolveDeliveryReservation(ctx, id, notif.AppID, notif.NotificationID, string(notif.Channel))
			if err != nil {
				p.handleCreditBlocked(ctx, notif, "existing admission requires reconciliation")
				return
			}
			if reservation != nil && reservation.Status == billing.CreditReservationReleased {
				reservation = nil
			}
		}
	}
	if reservation != nil && reservation.Quote == nil && p.channelDispatch != nil && p.channelDispatch.Quotes != nil && (notif.Channel == notification.ChannelWhatsApp || notif.Channel == notification.ChannelSMS) {
		unpriced := *p.channelDispatch
		unpriced.Quotes = nil
		prepared, e := unpriced.PrepareChannelDelivery(ctx, notif, usr)
		if e != nil {
			p.handleCreditBlocked(ctx, notif, e.Error())
			return
		}
		quote, e := p.channelDispatch.Quotes.QuoteExistingReservation(prepared, reservation)
		if e != nil {
			p.handleCreditBlocked(ctx, notif, e.Error())
			return
		}
		reservation, e = p.creditService.BindDeliveryQuote(ctx, reservation, quote)
		if e != nil {
			retainNotificationProcessingItem(ctx)
			logger.Error("Existing admission quote persistence deferred", zap.String("notification_id", notif.NotificationID))
			return
		}
	} else if reservation != nil && reservation.Quote != nil {
		notif.Metadata[billing.ChannelQuoteMetadataKey] = reservation.Quote
	}
	if p.channelDispatch != nil && (notif.Channel == notification.ChannelWhatsApp || notif.Channel == notification.ChannelSMS) {

		prepared, e := p.channelDispatch.PrepareChannelDelivery(ctx, notif, usr)
		if e != nil {
			p.handleCreditBlocked(ctx, notif, e.Error())
			return
		}
		if prepared.Snapshot.Provider == "exotel" || prepared.Snapshot.Provider == "msg91" {
			body := notif.Content.Body
			if prepared.MSG91 != nil {
				body = prepared.MSG91.Body
			}
			_, units, unitErr := billing.SMSUnits(body)
			if unitErr != nil {
				p.handleCreditBlocked(ctx, notif, unitErr.Error())
				return
			}
			budgetCtx := services.WithDeliveryBudgetIdentity(ctx, fmt.Sprintf("%s:%d", notif.NotificationID, notif.RetryCount))
			if e := p.channelDispatch.Budget.AcquireDeliveryBudget(budgetCtx, prepared.Snapshot, units); e != nil {
				var waiting *services.DeliveryBudgetDeferredError
				if errors.As(e, &waiting) {
					p.deferForChannelBudget(ctx, notif, item, waiting)
					return
				}
				p.handleCreditBlocked(ctx, notif, "sender budget policy unavailable")
				return
			}
		}
	}
	if p.creditService != nil && reservation == nil {
		tenantID := notif.AppID
		if app, appErr := p.appRepo.GetByID(ctx, notif.AppID); appErr == nil && app != nil && app.AdminUserID != "" {
			tenantID = app.AdminUserID
		}
		if p.channelDispatch != nil && p.channelDispatch.Quotes != nil && (notif.Channel == notification.ChannelWhatsApp || notif.Channel == notification.ChannelSMS) {
			prepared, e := p.channelDispatch.PrepareChannelDelivery(ctx, notif, usr)
			if e != nil {
				p.handleCreditBlocked(ctx, notif, e.Error())
				return
			}
			quote, e := p.channelDispatch.Quotes.QuoteChannelDelivery(ctx, prepared)
			if e != nil {
				p.handleCreditBlocked(ctx, notif, e.Error())
				return
			}
			quote.Attempt = notif.RetryCount
			reservation, err = p.creditService.ReserveQuotedDelivery(ctx, tenantID, notif.AppID, notif.NotificationID, quote)
		} else {
			reservation, err = p.creditService.ReserveForNotification(ctx, tenantID, notif.AppID, notif.NotificationID, string(notif.Channel))
		}

		if err != nil {
			message := annotateNotificationFailure(notif, err, err.Error())
			var unavailable *billing.CreditUnavailableError
			if errors.As(err, &unavailable) && unavailable.Reason == billing.CreditUnavailableReasonTemporarilyReserved {
				p.handleFailure(ctx, notif, item, err, message)
				return
			}
			if errors.Is(err, services.ErrInsufficientCredits) || errors.Is(err, services.ErrDailyCapExceeded) {
				p.handleCreditBlocked(ctx, notif, message)
				return
			}
			p.handleFailure(ctx, notif, item, err, fmt.Sprintf("credit reservation failed: %s", message))
			return
		}
		freshReservation = reservation != nil
	}
	if reservation != nil {
		if reservation.Status != billing.CreditReservationReserved {
			logger.Warn("Terminal reservation requires reconciliation; resend blocked", zap.String("notification_id", notif.NotificationID))
			return
		}
		if notif.Metadata == nil {
			notif.Metadata = make(map[string]interface{})
		}
		notif.Metadata["credits_used"] = reservation.CreditsReserved
		notif.Metadata["tenant_id"] = reservation.TenantID
		notif.Metadata["rate_card_version"] = reservation.RateCardVersion
		notif.Metadata["reservation_id"] = reservation.ID
	}
	if reservation != nil && notification.ProcessingClaim(ctx) != "" {
		if e := p.notifRepo.Update(ctx, notif); e != nil {
			// A fresh UUID hold was never exposed by a rejected CAS. It cannot
			// belong to the winning worker. Shared journal or reused holds
			// must remain owned by the winner and are never refunded here.
			if freshReservation && errors.Is(e, notification.ErrProcessingClaimLost) {
				if _, journal := billing.JournalSubscriptionID(reservation.ID); !journal {
					accountingCtx, cancel := notificationAccountingContext(ctx)
					if proofErr := p.creditService.RecordReservationDeliveryFailure(accountingCtx, reservation.ID); proofErr != nil {
						logger.Error("Unused hold proof persistence deferred", zap.Error(proofErr))
					}
					if releaseErr := p.creditService.ReleaseOnFailure(accountingCtx, reservation.ID, "processing claim lost before admission binding"); releaseErr != nil {
						logger.Error("Unused hold compensation deferred", zap.Error(releaseErr))
					}
					cancel()
				}
			}
			retainNotificationProcessingItem(ctx)
			logger.Error("Admission binding persistence deferred", zap.String("notification_id", notif.NotificationID))
			return
		}
	}

	if notificationDeliveryExpired(notif, time.Now().UTC()) {
		accountingCtx, cancelAccounting := notificationAccountingContext(ctx)
		defer cancelAccounting()
		if reservation != nil {
			if recordErr := p.creditService.RecordReservationDeliveryFailure(accountingCtx, reservation.ID); recordErr != nil {
				logger.Error("Failed to record pre-dispatch expiry", zap.Error(recordErr))
			}
			if releaseErr := p.creditService.ReleaseOnFailure(accountingCtx, reservation.ID, "notification expired"); releaseErr != nil {
				logger.Error("Failed to release expired notification hold", zap.Error(releaseErr))
			}
		}
		p.handleExpiredNotification(ctx, notif)
		return
	}

	// Persist uncertainty before crossing the provider boundary. A crash or lost
	// final response must not turn queue recovery into a second customer send.
	if notif.Metadata == nil {
		notif.Metadata = make(map[string]interface{})
	}
	notif.Metadata["delivery_attempt_state"] = "dispatching"
	if claimer, ok := p.notifRepo.(interface {
		ClaimChannelDeliveryAttempt(context.Context, *notification.Notification) (bool, error)
	}); ok {
		claimed, persistErr := claimer.ClaimChannelDeliveryAttempt(ctx, notif)
		if persistErr != nil {
			logger.Error("Cannot claim provider boundary", zap.Error(persistErr))
			retainNotificationProcessingItem(ctx)
			return
		}
		if !claimed {
			logger.Warn("Provider boundary already claimed", zap.String("notification_id", notif.NotificationID))
			return
		}
	} else if persistErr := p.notifRepo.Update(ctx, notif); persistErr != nil {
		logger.Error("Cannot persist delivery attempt before dispatch", zap.Error(persistErr))
		retainNotificationProcessingItem(ctx)
		return
	}

	err = p.sendNotification(ctx, notif, usr)
	if err != nil {
		var waiting *services.DeliveryBudgetDeferredError
		if errors.As(err, &waiting) {
			p.deferUnsentChannelBudget(ctx, notif, item, reservation, waiting)
			return
		}
		message := annotateNotificationFailure(notif, err, err.Error())
		accountingCtx, cancelAccounting := notificationAccountingContext(ctx)
		defer cancelAccounting()
		if !notificationDeliveryDefinitelyFailed(err) {
			notif.Metadata["delivery_attempt_state"] = "unknown"
			notif.Metadata["retryable"] = false
			notif.ErrorMessage = message
			logger.Error("Provider outcome unknown; hold and attempt quarantined", zap.String("notification_id", notif.NotificationID), zap.Error(err))
			if persistErr := p.notifRepo.Update(accountingCtx, notif); persistErr != nil {
				logger.Error("Failed to persist uncertain delivery outcome", zap.Error(persistErr))
			}
			return
		}
		notif.Metadata["delivery_attempt_state"] = "failed"
		if reservation != nil {
			if notificationDeliveryDefinitelyFailed(err) {
				if recordErr := p.creditService.RecordReservationDeliveryFailure(accountingCtx, reservation.ID); recordErr != nil {
					logger.Error("Failed to record rejected delivery attempt", zap.Error(recordErr))
				}
			}
			if releaseErr := p.creditService.ReleaseOnFailure(accountingCtx, reservation.ID, message); releaseErr != nil {
				logger.Error("Failed to release reserved credits", zap.Error(releaseErr))
			}
		}
		logger.Error("Failed to send notification", zap.Error(err))
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		// Record failure metrics
		if p.metrics != nil {
			p.metrics.RecordDeliveryFailure(string(notif.Channel), "default", "send_error")
		}
		if errors.Is(err, errNotificationDeliveryExpired) {
			p.handleExpiredNotification(ctx, notif)
		} else {
			p.handleFailure(ctx, notif, item, err, message)
		}
		return
	}

	if reservation != nil {
		accountingCtx, cancelAccounting := notificationAccountingContext(ctx)
		defer cancelAccounting()
		if _, commitErr := p.creditService.CommitOnSuccess(accountingCtx, reservation.ID); commitErr != nil {
			logger.Error("Failed to commit reserved credits",
				zap.String("notification_id", notif.NotificationID),
				zap.Error(commitErr))
		}
	}

	ctx, cancelPersistence := notificationAccountingContext(ctx)
	defer cancelPersistence()

	// Update in-memory status BEFORE persisting the full object,
	// otherwise the subsequent Update() overwrites "sent" back to "queued".
	notif.Status = notification.StatusSent
	notif.Metadata["delivery_attempt_state"] = "accepted"
	clearNotificationFailure(notif)
	now := time.Now()
	notif.SentAt = &now

	if reservation != nil {
		// Bind the proven successful delivery to its own attempt. Recovery must
		// never infer success for earlier holds from a notification-wide status.
		notif.Metadata["delivery_reservation_id"] = reservation.ID
	}
	// Persist success, time, reservation binding, and rendered content together.
	// A separate sent-only write can expose a prior attempt's reservation ID.
	if err := p.notifRepo.Update(ctx, notif); err != nil {
		logger.Warn("Failed to persist rendered content after send", zap.Error(err))
	}
	p.publishActivity(ctx, notif.NotificationID, notif.AppID, string(notif.Channel), "sent")

	// Record metrics
	if p.metrics != nil {
		processingDuration := time.Since(startTime).Seconds()
		p.metrics.RecordProcessingDuration(string(notif.Channel), string(notification.StatusSent), processingDuration)
		p.metrics.RecordDeliverySuccess(string(notif.Channel), "default")
	}

	logger.Info("Notification processed successfully",
		zap.String("notification_id", notif.NotificationID))

	// Handle Recurrence
	if notif.Recurrence != nil {
		p.handleRecurrence(ctx, notif)
	}
}

func (p *NotificationProcessor) handleLicenseBlocked(ctx context.Context, notif *notification.Notification, reason string) {
	notif.Status = notification.StatusFailed
	notif.ErrorMessage = reason
	now := time.Now()
	notif.FailedAt = &now

	if err := p.notifRepo.UpdateStatus(ctx, notif.NotificationID, notification.StatusFailed); err != nil {
		p.logger.Error("Failed to update status to failed for license block",
			zap.String("notification_id", notif.NotificationID),
			zap.Error(err))
	}
	if err := p.notifRepo.Update(ctx, notif); err != nil {
		p.logger.Error("Failed to persist license-blocked notification state",
			zap.String("notification_id", notif.NotificationID),
			zap.Error(err))
	}
	p.publishActivity(ctx, notif.NotificationID, notif.AppID, string(notif.Channel), "failed")

	if p.metrics != nil {
		p.metrics.RecordDeliveryFailure(string(notif.Channel), "licensing", reason)
	}
}

func (p *NotificationProcessor) handleCreditBlocked(ctx context.Context, notif *notification.Notification, reason string) {
	ctx, cancelPersistence := notificationAccountingContext(ctx)
	defer cancelPersistence()
	p.logger.Warn("Notification rejected by billing",
		zap.String("notification_id", notif.NotificationID),
		zap.String("app_id", notif.AppID),
		zap.String("channel", string(notif.Channel)),
		zap.String("reason", reason))

	notif.Status = notification.StatusFailed
	notif.ErrorMessage = reason
	now := time.Now()
	notif.FailedAt = &now

	if err := p.notifRepo.UpdateStatus(ctx, notif.NotificationID, notification.StatusFailed); err != nil {
		p.logger.Error("Failed to update status to failed for credit block",
			zap.String("notification_id", notif.NotificationID),
			zap.Error(err))
	}
	if err := p.notifRepo.Update(ctx, notif); err != nil {
		p.logger.Error("Failed to persist credit-blocked notification state",
			zap.String("notification_id", notif.NotificationID),
			zap.Error(err))
	}
	p.publishActivity(ctx, notif.NotificationID, notif.AppID, string(notif.Channel), "failed")
	if p.metrics != nil {
		p.metrics.RecordDeliveryFailure(string(notif.Channel), "billing", reason)
	}
}

// sendNotification sends the notification via the appropriate provider
func (p *NotificationProcessor) sendNotification(ctx context.Context, notif *notification.Notification, usr *user.User) error {
	if p.channelDispatch != nil && (notif.Channel == notification.ChannelWhatsApp || notif.Channel == notification.ChannelSMS) {
		d, err := p.channelDispatch.PrepareChannelDelivery(ctx, notif, usr)
		if err != nil {
			return &providers.DeliveryError{Provider: "messaging", Stage: "configuration", ErrorType: providers.ErrorTypeConfiguration, Err: err}
		}
		result, err := p.channelDispatch.DispatchPrepared(ctx, d)
		if err != nil {
			return err
		}
		notif.Metadata["provider_message_id"] = result.ProviderMessageID
		if p.providerManager != nil {
			p.providerManager.EmitPreparedUsage(notif, result, d.Snapshot.Provider)
		}
		return nil
	}
	// Use provider manager to route and send
	if p.providerManager == nil {
		// Fallback: simulate sending if no provider manager (for testing)
		time.Sleep(100 * time.Millisecond)
		return nil
	}

	// Inject the attachment-resolver closure (pre-bound to this notif's
	// app_id) onto the ctx so provider adapters can materialise
	// notification.Attachment specs without touching the usecases layer.
	// No-op when the processor has no resolver wired or the notification
	// carries no attachments — preserves the legacy fast path.
	ctx = p.withAttachmentResolver(ctx, notif)

	// Send via provider manager
	// Send via provider manager
	p.logger.Info("Routing notification to provider",
		zap.String("notification_id", notif.NotificationID),
		zap.String("channel", string(notif.Channel)),
		zap.String("user_id", notif.UserID))

	// If it's an email, inject app-specific credentials only when the app has explicitly
	// configured valid credentials. Otherwise we use default .env SMTP.
	if notif.Channel == notification.ChannelEmail {
		app, err := p.appRepo.GetByID(ctx, notif.AppID)
		if err == nil && app != nil && app.Settings.EmailConfig != nil {
			ec := app.Settings.EmailConfig
			if hasValidEmailConfig(ec) {
				ctx = context.WithValue(ctx, providers.EmailConfigKey, ec)
				p.logger.Debug("Using app email config",
					zap.String("app_id", notif.AppID),
					zap.String("provider_type", ec.ProviderType))
			} else {
				p.logger.Debug("App email config incomplete or system default, using .env SMTP",
					zap.String("app_id", notif.AppID),
					zap.String("provider_type", ec.ProviderType))
			}
		}
	}

	// If it's WhatsApp, inject app-specific credentials (Twilio or Meta) when configured.
	if notif.Channel == notification.ChannelWhatsApp {
		app, err := p.appRepo.GetByID(ctx, notif.AppID)
		isByoc := false
		if err == nil && app != nil && app.Settings.WhatsApp != nil {
			waCfg := app.Settings.WhatsApp
			// Twilio BYOC: has AccountSID + AuthToken
			if waCfg.AccountSID != "" && waCfg.AuthToken != "" {
				ctx = context.WithValue(ctx, providers.WhatsAppConfigKey, waCfg)
				p.logger.Debug("Using app WhatsApp config (Twilio BYOC)",
					zap.String("app_id", notif.AppID))
				isByoc = true
			}
			// Meta BYOC: provider explicitly set to "meta" with Meta credentials
			if !isByoc && waCfg.Provider == "meta" && waCfg.MetaPhoneNumberID != "" && waCfg.MetaAccessToken != "" {
				ctx = context.WithValue(ctx, providers.WhatsAppConfigKey, waCfg)
				p.logger.Debug("Using app WhatsApp config (Meta BYOC)",
					zap.String("app_id", notif.AppID),
					zap.String("phone_number_id", waCfg.MetaPhoneNumberID))
				isByoc = true
			}
		}

		// Phone verification gate for system credentials (non-BYOC only)
		if !isByoc && app != nil {
			adminUser, err := p.authService.GetCurrentUser(ctx, app.AdminUserID)
			if err != nil {
				p.logger.Error("Failed to fetch admin user for WhatsApp phone verification check",
					zap.String("admin_id", app.AdminUserID), zap.Error(err))
				return fmt.Errorf("phone verification check failed")
			}
			if !adminUser.PhoneVerified {
				p.logger.Warn("Blocked system WhatsApp send due to unverified phone",
					zap.String("app_id", app.AppID),
					zap.String("admin_id", app.AdminUserID))
				return fmt.Errorf("phone_verification_required")
			}
		}
	}

	// If it's SMS, inject app-specific Twilio credentials when configured.
	if notif.Channel == notification.ChannelSMS {
		app, err := p.appRepo.GetByID(ctx, notif.AppID)
		isByoc := false
		if err == nil && app != nil && app.Settings.SMS != nil {
			smsCfg := app.Settings.SMS
			if smsCfg.AccountSID != "" && smsCfg.AuthToken != "" {
				ctx = context.WithValue(ctx, providers.SMSConfigKey, smsCfg)
				p.logger.Debug("Using app SMS config",
					zap.String("app_id", notif.AppID))
				isByoc = true
			}
		}

		// Phase 3 block for SMS: Phone verification gate for system credentials
		if !isByoc && app != nil {
			adminUser, err := p.authService.GetCurrentUser(ctx, app.AdminUserID)
			if err != nil {
				p.logger.Error("Failed to fetch admin user for SMS phone verification check",
					zap.String("admin_id", app.AdminUserID), zap.Error(err))
				return fmt.Errorf("phone verification check failed")
			}
			if !adminUser.PhoneVerified {
				p.logger.Warn("Blocked system SMS send due to unverified phone",
					zap.String("app_id", app.AppID),
					zap.String("admin_id", app.AdminUserID))
				return fmt.Errorf("phone_verification_required")
			}
		}
	}

	// Check for provider fallback chains
	app, err := p.appRepo.GetByID(ctx, notif.AppID)
	if err == nil && app != nil {
		// Checkout and usage APIs fund the owner's personal wallet;
		// organization tenancy is a separate authorization scope.
		tenantID := app.AdminUserID
		if tenantID != "" {
			if notif.Metadata == nil {
				notif.Metadata = make(map[string]interface{})
			}
			notif.Metadata["tenant_id"] = tenantID
		}
	}

	// Short-circuit: webhook channel notifications whose target was resolved
	// to a registered custom provider must dispatch directly through that
	// provider. The generic WebhookProvider posts FRN's envelope JSON, which
	// Slack/Discord/Teams reject (typically 400/404), and falling back through
	// the custom-provider loop in registration order can deliver a message to
	// the wrong destination (e.g. a Slack-targeted alert landing in Discord).
	if err == nil && app != nil && notification.IsWebhookLikeChannel(notif.Channel) && notif.Metadata != nil {
		if name, ok := notif.Metadata["custom_provider_name"].(string); ok && name != "" {
			for _, cp := range app.Settings.CustomProviders {
				if cp.Name != name || cp.Channel != string(notif.Channel) || !cp.Active {
					continue
				}
				p.logger.Info("Dispatching directly to resolved custom provider",
					zap.String("notification_id", notif.NotificationID),
					zap.String("provider", cp.Name),
					zap.String("kind", cp.Kind))
				customProvider := providers.NewCustomProvider(
					cp.Name, cp.Channel, cp.Kind, cp.WebhookURL, cp.SigningKey, cp.SignatureVersion, cp.Headers, p.logger,
				)
				customResult, customErr := customProvider.Send(ctx, notif, usr)
				if customErr != nil {
					return fmt.Errorf("custom provider %q send failed: %w", cp.Name, customErr)
				}
				if customResult == nil || !customResult.Success {
					// Surface BOTH the categorized error type AND the wrapped
					// error (which contains the upstream HTTP status + body).
					// Without this, callers see only "provider_api" and have
					// no way to diagnose payload-shape rejections from
					// Discord/Slack/Teams.
					errType := ""
					var wrapped error
					if customResult != nil {
						errType = customResult.ErrorType
						wrapped = customResult.Error
					}
					if wrapped != nil {
						return fmt.Errorf("custom provider %q delivery failed [%s]: %w", cp.Name, errType, wrapped)
					}
					return fmt.Errorf("custom provider %q delivery failed: %s", cp.Name, errType)
				}
				if customResult.ProviderMessageID != "" {
					notif.Metadata["provider_message_id"] = customResult.ProviderMessageID
				}
				return nil
			}
			p.logger.Warn("Resolved custom provider not found at dispatch time; falling through to generic webhook",
				zap.String("notification_id", notif.NotificationID),
				zap.String("provider", name))
		}
	}

	if notificationDeliveryExpired(notif, time.Now().UTC()) {
		return errNotificationDeliveryExpired
	}

	if err == nil && app != nil && len(app.Settings.ProviderFallbacks) > 0 {
		for _, fb := range app.Settings.ProviderFallbacks {
			if fb.Channel == string(notif.Channel) && len(fb.Providers) > 0 {
				p.logger.Info("Using provider fallback chain",
					zap.String("notification_id", notif.NotificationID),
					zap.String("channel", fb.Channel),
					zap.Strings("providers", fb.Providers))
				result, fbErr := p.providerManager.SendWithFallback(ctx, notif, usr, fb.Providers)
				if fbErr != nil {
					return fmt.Errorf("all fallback providers failed: %w", fbErr)
				}
				if !result.Success {
					return fmt.Errorf("fallback delivery failed: %s", result.ErrorType)
				}
				return nil
			}
		}
	}

	// Explicit WhatsApp provider routing: the provider-manager default is map-iteration-order
	// dependent (see local/TWILIO_META_PRODUCTION_PLAN.md). Route deterministically based on
	// payload shape and app BYOC configuration:
	//   1. content_sid in data => Twilio Content API (Twilio-only concept) - force "whatsapp"
	//   2. app.Settings.WhatsApp.Provider == "meta" => "meta_whatsapp"
	//   3. otherwise => Twilio "whatsapp" (system credentials or Twilio BYOC)
	if notif.Channel == notification.ChannelWhatsApp {
		// Resolve FRN rich-template runtime payload BEFORE provider routing.
		// When whatsapp_rich.template_id is present, expand it into the
		// provider-specific wire shape so the chosen provider's renderer
		// has everything it needs. See WHATSAPP_RICH_INTERACTIVE_PLAN §4.2.
		if p.richTplService != nil {
			p.resolveWhatsAppRich(ctx, notif, app)
		}
		waProviderChain := []string{"whatsapp", "meta_whatsapp"}
		if notif.Content.Data != nil {
			if sid, _ := notif.Content.Data["content_sid"].(string); sid != "" {
				waProviderChain = []string{"whatsapp"}
				p.logger.Info("Forcing Twilio WhatsApp provider (content_sid present)",
					zap.String("notification_id", notif.NotificationID),
					zap.String("content_sid", sid))
				// Strip any Meta BYOC config that was injected earlier; content_sid requires Twilio.
				ctx = context.WithValue(ctx, providers.WhatsAppConfigKey, nil)
			} else if _, hasMetaTemplate := notif.Content.Data["whatsapp_template"]; hasMetaTemplate {
				waProviderChain = []string{"meta_whatsapp"}
				p.logger.Info("Forcing Meta WhatsApp provider (whatsapp_template present)",
					zap.String("notification_id", notif.NotificationID))
			}
		}
		if len(waProviderChain) > 1 && app != nil && app.Settings.WhatsApp != nil {
			if app.Settings.WhatsApp.Provider == "meta" {
				waProviderChain = []string{"meta_whatsapp", "whatsapp"}
			}
		}
		result, waErr := p.providerManager.SendWithFallback(ctx, notif, usr, waProviderChain)
		if waErr != nil {
			p.logger.Error("WhatsApp provider send failed",
				zap.String("notification_id", notif.NotificationID),
				zap.Strings("chain", waProviderChain),
				zap.Error(waErr))
			return fmt.Errorf("whatsapp send failed: %w", waErr)
		}
		if result == nil || !result.Success {
			errType := ""
			if result != nil {
				errType = result.ErrorType
			}
			return fmt.Errorf("whatsapp delivery failed: %s", errType)
		}
		if result.ProviderMessageID != "" {
			if notif.Metadata == nil {
				notif.Metadata = make(map[string]interface{})
			}
			notif.Metadata["provider_message_id"] = result.ProviderMessageID
		}
		return nil
	}

	// Phase 3 silent-fallback fix:
	//
	// The named-target dispatch path is handled above (search for
	// "Dispatching directly to resolved custom provider"). If we reach this
	// point, no custom provider was resolved — either no `webhook_target`
	// was set on the request, or the user provided only a raw `webhook_url`.
	// In that case, do NOT iterate `app.Settings.CustomProviders` looking
	// for any active webhook provider to deliver through. The historical
	// loop here caused Slack-targeted notifications to land in Discord
	// because Discord happened to be the first active webhook custom
	// provider on the app. Without an explicit target, any choice is a
	// guess — fail loudly so the caller knows the message did not land
	// where they intended.
	result, err := p.providerManager.Send(ctx, notif, usr)
	if err != nil {
		p.logger.Error("Provider manager send failed",
			zap.String("notification_id", notif.NotificationID),
			zap.Error(err))
		return fmt.Errorf("provider send failed: %w", err)
	}

	p.logger.Info("Provider manager send result",
		zap.String("notification_id", notif.NotificationID),
		zap.Bool("success", result.Success),
		zap.String("provider_message_id", result.ProviderMessageID))

	if !result.Success {
		if result.Error != nil {
			return fmt.Errorf("provider delivery failed (%s): %w", result.ErrorType, result.Error)
		}
		return fmt.Errorf("provider delivery failed: %s", result.ErrorType)
	}

	if result.ProviderMessageID != "" {
		if notif.Metadata == nil {
			notif.Metadata = make(map[string]interface{})
		}
		notif.Metadata["provider_message_id"] = result.ProviderMessageID
		for k, v := range result.Metadata {
			notif.Metadata[k] = v
		}
		_ = p.notifRepo.Update(ctx, notif)
	}

	return nil
}

// handleFailure handles notification send failure. When err is non-nil and
// classified as non-retryable, the notification is moved directly to the
// dead-letter queue without consuming further retry attempts.
func (p *NotificationProcessor) handleFailure(ctx context.Context, notif *notification.Notification, item *queue.NotificationQueueItem, err error, errorMsg string) {
	ctx, cancelPersistence := notificationAccountingContext(ctx)
	defer cancelPersistence()
	errorMsg = annotateNotificationFailure(notif, err, errorMsg)
	notif.ErrorMessage = errorMsg
	if p.metrics != nil {
		p.metrics.RecordRetry(string(notif.Channel), errorMsg)
	}
	if incErr := p.notifRepo.IncrementRetryCount(ctx, notif.NotificationID, errorMsg); incErr != nil {
		p.logger.Error("Failed to increment retry count", zap.Error(incErr))
	}
	// Keep the full notification write consistent with the atomic increment.
	notif.RetryCount++
	maxRetries := p.config.MaxRetries
	app, appErr := p.appRepo.GetByID(ctx, notif.AppID)
	if appErr == nil && app != nil && app.Settings.RetryAttempts > 0 {
		maxRetries = app.Settings.RetryAttempts
	}
	terminal := isNonRetryableError(err)
	if terminal || notif.RetryCount > maxRetries {
		if redisQueue, ok := p.queue.(*queue.RedisQueue); ok {
			reason := fmt.Sprintf("max retries exceeded: %s", errorMsg)
			if terminal {
				reason = fmt.Sprintf("non-retryable: %s", errorMsg)
			}
			if dlqErr := redisQueue.EnqueueDeadLetter(ctx, *item, reason); dlqErr != nil {
				p.logger.Error("Failed to move to dead letter queue", zap.Error(dlqErr))
			}
		}
		notif.Status = notification.StatusFailed
		now := time.Now().UTC()
		notif.FailedAt = &now
		if updateErr := p.notifRepo.Update(ctx, notif); updateErr != nil {
			p.logger.Error("Failed to persist terminal notification failure", zap.Error(updateErr))
		}
		p.publishActivity(ctx, notif.NotificationID, notif.AppID, string(notif.Channel), "failed")
		return
	}

	delay := utils.CalculateBackoff(p.config.RetryDelay, notif.RetryCount-1, p.config.MaxRetryDelay)
	if notificationDeliveryExpired(notif, time.Now().Add(delay)) {
		p.handleExpiredNotification(ctx, notif)
		return
	}

	// Redis has a dedicated retry queue; other Queue implementations support
	// delayed delivery through the existing scheduling contract.
	retryItem := *item
	retryItem.RetryCount = notif.RetryCount
	var retryErr error
	if retryQueue, ok := p.queue.(interface {
		EnqueueRetry(context.Context, queue.NotificationQueueItem, time.Duration) error
	}); ok {
		retryErr = retryQueue.EnqueueRetry(ctx, retryItem, delay)
	} else {
		retryErr = p.queue.EnqueueScheduled(ctx, retryItem, time.Now().Add(delay))
	}
	if retryErr != nil {
		retainNotificationProcessingItem(ctx)
		p.logger.Error("Failed to enqueue retry", zap.Error(retryErr))
		_ = p.notifRepo.Update(ctx, notif)
		return
	}
	notif.Status = notification.StatusQueued
	if updateErr := p.notifRepo.Update(ctx, notif); updateErr != nil {
		p.logger.Error("Failed to persist notification retry state", zap.Error(updateErr))
	}
}

// checkUserPreferences checks if notification should be sent based on user preferences
func (p *NotificationProcessor) checkUserPreferences(usr *user.User, notif *notification.Notification) bool {

	// Check if channel is enabled
	switch notif.Channel {
	case notification.ChannelEmail:
		if !utils.BoolValue(usr.Preferences.EmailEnabled) {
			return false
		}
	case notification.ChannelPush:
		if !utils.BoolValue(usr.Preferences.PushEnabled) {
			return false
		}
	case notification.ChannelSMS:
		if !utils.BoolValue(usr.Preferences.SMSEnabled) {
			return false
		}
	// Phase 3: New channels default to enabled (opt-out model).
	// nil means "enabled" — only block if explicitly set to false.
	case notification.ChannelSlack:
		if usr.Preferences.SlackEnabled != nil && !*usr.Preferences.SlackEnabled {
			return false
		}
	case notification.ChannelDiscord:
		if usr.Preferences.DiscordEnabled != nil && !*usr.Preferences.DiscordEnabled {
			return false
		}
	case notification.ChannelWhatsApp:
		if usr.Preferences.WhatsAppEnabled != nil && !*usr.Preferences.WhatsAppEnabled {
			return false
		}
	}

	// Check quiet hours (except for critical notifications)
	if notif.Priority != notification.PriorityCritical {
		if utils.IsQuietHours(usr) {
			return false
		}
	}

	return true
}

// resolveThrottleConfig returns the effective ThrottleConfig for a user+channel.
// User-level overrides take precedence; otherwise fall back to app-level defaults.
func (p *NotificationProcessor) resolveThrottleConfig(ctx context.Context, usr *user.User, notif *notification.Notification) limiter.ThrottleConfig {
	ch := string(notif.Channel)

	// User-level override
	if usr.Preferences.Throttle != nil {
		if tc, ok := usr.Preferences.Throttle[ch]; ok {
			return limiter.ThrottleConfig{MaxPerHour: tc.MaxPerHour, MaxPerDay: tc.MaxPerDay}
		}
	}

	// App-level default
	app, err := p.appRepo.GetByID(ctx, notif.AppID)
	if err == nil && app != nil && app.Settings.SubscriberThrottle != nil {
		if ac, ok := app.Settings.SubscriberThrottle[ch]; ok {
			return limiter.ThrottleConfig{MaxPerHour: ac.MaxPerHour, MaxPerDay: ac.MaxPerDay}
		}
	}

	return limiter.ThrottleConfig{} // no throttle
}

func (p *NotificationProcessor) scheduler(ctx context.Context) {
	defer p.wg.Done()

	p.logger.Info("Scheduler started")
	ticker := time.NewTicker(p.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("Scheduler stopping")
			return
		case <-p.stopChan:
			p.logger.Info("Scheduler stopping")
			return
		case <-ticker.C:
			scheduledItems, err := p.queue.GetScheduledItems(ctx, int64(p.config.ScheduledBatch))
			if err != nil {
				p.logger.Error("Failed to get scheduled items from Redis", zap.Error(err))
			} else if len(scheduledItems) > 0 {
				p.logger.Info("Found ready scheduled notifications in Redis", zap.Int("count", len(scheduledItems)))
				scheduledItems = p.claimScheduledItems(ctx, scheduledItems)
				if err := p.queue.EnqueueBatch(ctx, scheduledItems); err != nil {
					p.logger.Error("Failed to enqueue scheduled items from Redis", zap.Error(err))
				}

				// Update statuses to queued in ES
				var ids []string
				for _, item := range scheduledItems {
					ids = append(ids, item.NotificationID)
				}

				// Late detection (best effort)
				if p.config.LateThreshold > 0 {
					now := time.Now()
					for _, id := range ids {
						if notif, err := p.notifRepo.GetByID(ctx, id); err == nil && notif.ScheduledAt != nil {
							delay := now.Sub(*notif.ScheduledAt)
							if delay > p.config.LateThreshold {
								p.logger.Warn("Scheduled notification delivered late",
									zap.String("notification_id", id),
									zap.Duration("delayed_by", delay),
									zap.Time("scheduled_at", *notif.ScheduledAt))
							}
						}
					}
				}
			}

			pending, err := p.notifRepo.GetPending(ctx)
			if err != nil {
				p.logger.Error("Failed to get pending notifications from ES", zap.Error(err))
				continue
			}

			if len(pending) == 0 {
				continue
			}

			p.logger.Info("Found pending notifications in ES (fallback/sync)", zap.Int("count", len(pending)))

			// Enqueue
			var items []queue.NotificationQueueItem
			for _, notif := range pending {
				items = append(items, queue.NotificationQueueItem{
					NotificationID: notif.NotificationID,
					AppID:          notif.AppID,
					Priority:       notif.Priority,
					EnqueuedAt:     time.Now(),
				})
			}

			items = p.claimScheduledItems(ctx, items)
			if len(items) == 0 {
				continue
			}
			if err := p.queue.EnqueueBatch(ctx, items); err != nil {
				p.logger.Error("Failed to enqueue pending notifications from ES", zap.Error(err))
				continue
			}

			// Late detection for fallback path
			if p.config.LateThreshold > 0 {
				now := time.Now()
				for _, notif := range pending {
					if notif.ScheduledAt != nil {
						delay := now.Sub(*notif.ScheduledAt)
						if delay > p.config.LateThreshold {
							p.logger.Warn("Pending scheduled notification delivered late via ES fallback",
								zap.String("notification_id", notif.NotificationID),
								zap.Duration("delayed_by", delay),
								zap.Time("scheduled_at", *notif.ScheduledAt))
						}
					}
				}
			}
		}
	}
}

// retryProcessor processes notifications from the retry queue
func (p *NotificationProcessor) retryProcessor(ctx context.Context) {
	defer p.wg.Done()

	p.logger.Info("Retry processor started")
	ticker := time.NewTicker(p.config.PollInterval)
	defer ticker.Stop()

	redisQueue, ok := p.queue.(*queue.RedisQueue)
	if !ok {
		p.logger.Warn("Queue is not RedisQueue, retry processor disabled")
		return
	}

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("Retry processor stopping")
			return
		case <-p.stopChan:
			p.logger.Info("Retry processor stopping")
			return
		case <-ticker.C:
			// Get retryable items
			items, err := redisQueue.GetRetryableItems(ctx, 100)
			if err != nil {
				p.logger.Error("Failed to get retryable items", zap.Error(err))
				continue
			}

			if len(items) == 0 {
				// DLQ items are NOT auto-replayed — they stay in the DLQ
				// until an admin manually triggers replay via the admin API.
				// Auto-replay causes infinite loops when the underlying issue
				// (e.g. unreachable webhook URL) is not fixed.
				continue
			}

			p.logger.Info("Found retryable notifications", zap.Int("count", len(items)))

			// Re-enqueue them to appropriate priority queue
			if err := p.queue.EnqueueBatch(ctx, items); err != nil {
				p.logger.Error("Failed to re-enqueue retryable notifications", zap.Error(err))
			}
		}
	}
}

// metricsUpdater periodically updates queue depth metrics
func (p *NotificationProcessor) metricsUpdater(ctx context.Context) {
	defer p.wg.Done()

	p.logger.Info("Metrics updater started")
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("Metrics updater stopping")
			return
		case <-p.stopChan:
			p.logger.Info("Metrics updater stopping")
			return
		case <-ticker.C:
			// Get queue depths
			depths, err := p.queue.GetQueueDepth(ctx)
			if err != nil {
				p.logger.Error("Failed to get queue depths", zap.Error(err))
				continue
			}

			// Update metrics for each priority
			for priority, depth := range depths {
				p.metrics.SetQueueDepth(priority, float64(depth))
			}
		}
	}
}

// handleRecurrence schedules the next instance of a recurring notification
func (p *NotificationProcessor) handleRecurrence(ctx context.Context, notif *notification.Notification) {
	// Calculate next run time
	lastRun := time.Now()
	if notif.ScheduledAt != nil {
		lastRun = *notif.ScheduledAt
	}

	nextRun, err := notif.Recurrence.CalculateNextRun(lastRun)
	if err != nil {
		p.logger.Error("Failed to calculate next run for recurring notification",
			zap.String("notification_id", notif.NotificationID),
			zap.Error(err))
		return
	}

	if nextRun.IsZero() {
		return // No more runs
	}

	// Create new notification
	newRecurrence := *notif.Recurrence
	newRecurrence.CurrentCount++

	newNotif := &notification.Notification{
		NotificationID: uuid.New().String(),
		AppID:          notif.AppID,
		EnvironmentID:  notif.EnvironmentID,
		UserID:         notif.UserID,
		Channel:        notif.Channel,
		Priority:       notif.Priority,
		Status:         notification.StatusPending,
		Content:        notif.Content,
		Category:       notif.Category,
		TemplateID:     notif.TemplateID,
		ScheduledAt:    &nextRun,
		Recurrence:     &newRecurrence,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		RetryCount:     0,
	}

	// New occurrence receives its own quote and connection, never the previous hold.
	raw, e := json.Marshal(newNotif.Content)
	if e != nil || json.Unmarshal(raw, &newNotif.Content) != nil {
		p.logger.Error("Cannot copy recurring content")
		return
	}
	if p.channelDispatch != nil && (newNotif.Channel == notification.ChannelSMS || newNotif.Channel == notification.ChannelWhatsApp) {
		usr, e := p.userRepo.GetByID(ctx, newNotif.UserID)
		if e != nil {
			p.logger.Error("Cannot admit recurring recipient")
			return
		}
		if _, e = p.channelDispatch.PrepareChannelDelivery(ctx, newNotif, usr); e != nil {
			p.logger.Error("Cannot admit recurring message", zap.Error(e))
			return
		}
		newNotif.Metadata["channel_content_prepared"] = true
	}
	// Save new notification
	if err := p.notifRepo.Create(ctx, newNotif); err != nil {
		p.logger.Error("Failed to create next recurring notification", zap.Error(err))
		return
	}

	p.logger.Info("Scheduled next recurring notification",
		zap.String("original_id", notif.NotificationID),
		zap.String("new_id", newNotif.NotificationID),
		zap.Time("next_run", nextRun))

	// Enqueue in scheduled queue
	queueItem := queue.NotificationQueueItem{
		NotificationID: newNotif.NotificationID,
		AppID:          newNotif.AppID,
		Priority:       newNotif.Priority,
		EnqueuedAt:     time.Now(),
	}

	if err := p.queue.EnqueueScheduled(ctx, queueItem, nextRun); err != nil {
		p.logger.Error("Failed to enqueue next recurring notification", zap.Error(err))
		// Not a critical failure as scheduler will pick it up from DB eventually
	}
}

// renderTemplate renders a template string with data.
// It normalizes bare {{var}} references to {{.var}} for backward compatibility.
func (p *NotificationProcessor) renderTemplate(tmplStr string, data map[string]interface{}) (string, error) {
	if tmplStr == "" {
		return "", nil
	}

	p.logger.Debug("Rendering template")

	tmplStr = usecases.NormalizeTemplateBody(tmplStr)
	tmpl, err := stdtemplate.New("notification").Parse(tmplStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		p.logger.Error("Template execution failed", zap.Error(err))
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	result := buf.String()
	p.logger.Debug("Template rendered successfully")

	return result, nil
}

// resolveWhatsAppRich expands notification.Content.Data["whatsapp_rich"]
// into the provider-specific wire shape:
//
//   - Meta path: replaces "whatsapp_rich" with a resolved interactive/template
//     payload that meta_whatsapp_provider.buildRichMessage understands.
//   - Twilio path: lifts content_sid + content_variables into Content.Data
//     and removes "whatsapp_rich" so the existing Twilio code path renders.
//
// This runs once per notification, just before WhatsApp provider chain
// selection. Errors are logged but non-fatal: the provider will surface a
// proper validation error if the resulting payload is unusable.
func (p *NotificationProcessor) resolveWhatsAppRich(ctx context.Context, notif *notification.Notification, app *application.Application) {
	if notif == nil || notif.Content.Data == nil {
		return
	}
	raw, ok := notif.Content.Data["whatsapp_rich"]
	if !ok {
		return
	}
	rawMap, ok := raw.(map[string]interface{})
	if !ok {
		return
	}
	tplID, _ := rawMap["template_id"].(string)
	if tplID == "" {
		return
	}

	// Re-encode through JSON to honour json-tag-driven decoding into the
	// strongly-typed SendPayload. This is robust against arbitrary nested
	// shapes coming off the queue.
	buf, err := json.Marshal(rawMap)
	if err != nil {
		p.logger.Warn("whatsapp_rich: failed to marshal payload", zap.Error(err))
		return
	}
	var payload whatsapp.SendPayload
	if err := json.Unmarshal(buf, &payload); err != nil {
		p.logger.Warn("whatsapp_rich: failed to decode SendPayload", zap.Error(err))
		return
	}
	if payload.TemplateID == "" {
		return
	}

	provider := ""
	if app != nil && app.Settings.WhatsApp != nil {
		provider = strings.ToLower(strings.TrimSpace(app.Settings.WhatsApp.Provider))
	}

	switch provider {
	case "meta":
		resolved, err := p.richTplService.ResolveSendPayload(ctx, notif.AppID, notif.NotificationID, payload)
		if err != nil {
			p.logger.Error("whatsapp_rich: meta resolution failed",
				zap.String("notification_id", notif.NotificationID),
				zap.String("template_id", payload.TemplateID),
				zap.Error(err))
			return
		}
		notif.Content.Data["whatsapp_rich"] = resolved
	default:
		// Twilio (or system) — flatten to content_sid + content_variables.
		resolved, err := p.richTplService.ResolveTwilioSendPayload(ctx, notif.AppID, notif.NotificationID, payload)
		if err != nil {
			p.logger.Error("whatsapp_rich: twilio resolution failed",
				zap.String("notification_id", notif.NotificationID),
				zap.String("template_id", payload.TemplateID),
				zap.Error(err))
			return
		}
		if sid, ok := resolved["content_sid"].(string); ok && sid != "" {
			notif.Content.Data["content_sid"] = sid
		}
		if vars, ok := resolved["content_variables"]; ok {
			notif.Content.Data["content_variables"] = vars
		}
		delete(notif.Content.Data, "whatsapp_rich")
	}
}

// hasValidEmailConfig returns true if the app has explicitly configured and complete
// credentials for its chosen email provider. "system" or incomplete config means use default .env SMTP.
func hasValidEmailConfig(ec *application.EmailConfig) bool {
	if ec == nil {
		return false
	}
	switch ec.ProviderType {
	case "", "system":
		return false
	case "smtp":
		return ec.SMTP != nil && strings.TrimSpace(ec.SMTP.Host) != ""
	case "sendgrid":
		return ec.SendGrid != nil && strings.TrimSpace(ec.SendGrid.APIKey) != ""
	default:
		return false
	}
}

// needTemplateVar returns true if data does not contain a non-empty value for the given key.
func needTemplateVar(data map[string]interface{}, key string) bool {
	v, ok := data[key]
	if !ok {
		return true
	}
	s, _ := v.(string)
	return strings.TrimSpace(s) == ""
}

func containsString(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

// mergeTemplateData merges control defaults, saved control values, and user payload
// into a single data map for template rendering. Priority (lowest to highest):
//  1. Control defaults (from template control schema)
//  2. Saved control values (editor overrides)
//  3. User payload (API caller runtime overrides)
func (p *NotificationProcessor) mergeTemplateData(tmpl *template.Template, payload map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})

	// 1. Apply control defaults
	for _, ctrl := range tmpl.Controls {
		if ctrl.Default != "" {
			merged[ctrl.Key] = ctrl.Default
		}
	}

	// 2. Apply saved control values (override defaults)
	for k, v := range tmpl.ControlValues {
		merged[k] = v
	}

	// 3. Apply user payload (highest priority)
	for k, v := range payload {
		merged[k] = v
	}

	return merged
}

// ── Phase 5: Un-snooze loop ─────────────────────────────────────

// unsnoozeLoop periodically checks for snoozed notifications that are due
// and transitions them back to sent so they reappear in the user's inbox.
func (p *NotificationProcessor) unsnoozeLoop(ctx context.Context) {
	defer p.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	p.logger.Info("Un-snooze loop started (30s interval)")

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("Un-snooze loop shutting down (context cancelled)")
			return
		case <-p.stopChan:
			p.logger.Info("Un-snooze loop shutting down (stop signal)")
			return
		case <-ticker.C:
			due, err := p.notifRepo.ListSnoozedDue(ctx, time.Now())
			if err != nil {
				p.logger.Error("Failed to fetch snoozed-due notifications", zap.Error(err))
				continue
			}
			if len(due) == 0 {
				continue
			}

			p.logger.Info("Un-snoozing notifications", zap.Int("count", len(due)))

			for _, notif := range due {
				// Set status to queued (not sent) so worker will actually deliver
				if err := p.notifRepo.UpdateSnooze(ctx, notif.NotificationID, notification.StatusQueued, nil); err != nil {
					p.logger.Error("Failed to un-snooze notification",
						zap.String("notification_id", notif.NotificationID),
						zap.Error(err))
					continue
				}

				// Re-enqueue for delivery — worker will pick up and send
				queueItem := queue.NotificationQueueItem{
					NotificationID: notif.NotificationID,
					AppID:          notif.AppID,
					Priority:       notif.Priority,
					RetryCount:     0,
					EnqueuedAt:     time.Now(),
				}
				if err := p.queue.Enqueue(ctx, queueItem); err != nil {
					p.logger.Error("Failed to re-enqueue un-snoozed notification",
						zap.String("notification_id", notif.NotificationID),
						zap.Error(err))
					// Revert status? Could leave as queued; processing reaper might help. For now log.
					continue
				}

				// Publish to SSE via Redis pub/sub so browser clients see activity
				if p.redisClient != nil {
					event := map[string]string{
						"notification_id": notif.NotificationID,
						"app_id":          notif.AppID,
						"channel":         string(notif.Channel),
						"status":          string(notification.StatusQueued),
						"timestamp":       time.Now().Format(time.RFC3339),
					}
					data, _ := json.Marshal(event)
					_ = p.redisClient.Publish(ctx, "notification:activity", string(data)).Err()
				}

				p.logger.Debug("Un-snoozed and re-enqueued notification",
					zap.String("notification_id", notif.NotificationID))
			}
		}
	}
}

// processingReaper periodically checks for items stuck in the processing set
// (visibility timeout expired) and requeues them for at-least-once delivery.
func (p *NotificationProcessor) processingReaper(ctx context.Context) {
	defer p.wg.Done()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	p.logger.Info("Processing reaper started (30s interval)")

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.stopChan:
			return
		case <-ticker.C:
			if rq, ok := p.queue.(*queue.RedisQueue); ok {
				count, err := rq.RequeueExpiredProcessing(ctx)
				if err != nil {
					p.logger.Error("Processing reaper error", zap.Error(err))
				}
				if count > 0 {
					p.logger.Info("Processing reaper requeued items", zap.Int("count", count))
				}
			}
		}
	}
}

func (p *NotificationProcessor) creditReservationReaper(ctx context.Context) {
	defer p.wg.Done()

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	p.logger.Info("Credit reservation reaper started (60s interval)")

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("Credit reservation reaper shutting down (context cancelled)")
			return
		case <-p.stopChan:
			p.logger.Info("Credit reservation reaper shutting down (stop signal)")
			return
		case <-ticker.C:
			released, err := p.creditService.ReapExpiredReservations(ctx)
			if err != nil {
				p.logger.Error("Credit reservation reaper failed", zap.Error(err))
				continue
			}
			if released > 0 {
				p.logger.Info("Credit reservation reaper released holds", zap.Int("count", released))
			}
		}
	}
}

// Capacity waits happen before financial admission and before provider dispatch.
func (p *NotificationProcessor) deferForChannelBudget(ctx context.Context, n *notification.Notification, item *queue.NotificationQueueItem, waiting *services.DeliveryBudgetDeferredError) {
	resume := time.Now().UTC().Add(waiting.RetryAfter)
	n.Status = notification.StatusQueued
	if n.Metadata == nil {
		n.Metadata = map[string]interface{}{}
	}
	n.Metadata["delivery_wait_reason"] = waiting.Reason
	n.Metadata["delivery_resume_at"] = resume.Format(time.RFC3339Nano)
	if e := p.notifRepo.Update(ctx, n); e != nil {
		retainNotificationProcessingItem(ctx)
		return
	}
	if e := p.queue.EnqueueScheduled(ctx, *item, resume); e != nil {
		retainNotificationProcessingItem(ctx)
	}
}

// A typed budget deferral is returned before any HTTP provider request. Release
// its wallet hold and replace the dispatch claim durably before requeueing it.
func (p *NotificationProcessor) deferUnsentChannelBudget(ctx context.Context, n *notification.Notification, item *queue.NotificationQueueItem, reservation *billing.CreditReservation, waiting *services.DeliveryBudgetDeferredError) {
	accountingCtx, cancel := notificationAccountingContext(ctx)
	defer cancel()
	if reservation != nil {
		if p.creditService == nil {
			retainNotificationProcessingItem(ctx)
			return
		}
		if err := p.creditService.RecordReservationDeliveryFailure(accountingCtx, reservation.ID); err != nil {
			retainNotificationProcessingItem(ctx)
			p.logger.Error("Unsent budget-wait evidence persistence deferred", zap.Error(err))
			return
		}
		if err := p.creditService.ReleaseOnFailure(accountingCtx, reservation.ID, "sender budget deferred before provider request"); err != nil {
			retainNotificationProcessingItem(ctx)
			p.logger.Error("Unsent budget-wait hold release deferred", zap.Error(err))
			return
		}
	}
	if n.Metadata == nil {
		n.Metadata = map[string]interface{}{}
	}
	n.Metadata["delivery_attempt_state"] = "failed"
	n.ErrorMessage = ""
	p.deferForChannelBudget(accountingCtx, n, item, waiting)
}
