package usecases

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	templateutil "github.com/the-monkeys/freerangenotify/internal/usecases/template"
	pkgerrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

// QuickSendService orchestrates the simplified quick-send flow:
// resolve recipient, resolve template, delegate to notification service.
type QuickSendService struct {
	notificationService notification.Service
	userRepo            user.Repository
	templateRepo        templateDomain.Repository
	templateLinks       resourcelink.Repository
	templateService     *TemplateService
	logger              *zap.Logger
}

// NewQuickSendService creates a new QuickSendService.
func NewQuickSendService(
	notifSvc notification.Service,
	userRepo user.Repository,
	tmplRepo templateDomain.Repository,
	tmplSvc *TemplateService,
	logger *zap.Logger,
) *QuickSendService {
	return &QuickSendService{
		notificationService: notifSvc,
		userRepo:            userRepo,
		templateRepo:        tmplRepo,
		templateService:     tmplSvc,
		logger:              logger,
	}
}

// SetTemplateLinks gives Quick Send access to the same grants used by delivery.
func (s *QuickSendService) SetTemplateLinks(links resourcelink.Repository) {
	s.templateLinks = links
}

type quickTemplateGrantKey struct{}

// A grant context binds the Quick Send resolution to the request passed to
// shared admission. It can only originate inside the Quick Send service.
type quickTemplateGrant struct {
	target, environment, templateID, source string
}

// Send resolves human-readable identifiers and delegates to the notification service.
func (s *QuickSendService) Send(ctx context.Context, appID string, req *dto.QuickSendRequest) (*dto.QuickSendResponse, error) {
	// 1. Resolve template (or use inline content) — done first so we know the channel.
	var templateID string
	var channel notification.Channel
	inlineSMS := req.Template == "" && req.Body != "" && req.Channel == string(notification.ChannelSMS)

	if req.Template != "" {
		tmpl, err := s.resolveTemplate(ctx, appID, req.EnvironmentID, req.Template)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve template %q: %w", req.Template, err)
		}
		templateID = tmpl.ID
		channel = notification.Channel(tmpl.Channel)
		if tmpl.AppID != appID {
			if req.Channel != "" && req.Channel != tmpl.Channel {
				return nil, fmt.Errorf("linked templates must use their original channel: %w", notification.ErrInvalidChannel)
			}
			if req.DigestKey != "" {
				return nil, &notification.AdmissionError{Message: "Digest batching requires a template owned by the sending application"}
			}
			ctx = context.WithValue(ctx, quickTemplateGrantKey{}, quickTemplateGrant{
				target: appID, environment: req.EnvironmentID, templateID: tmpl.ID, source: tmpl.AppID,
			})
		}
	} else if req.Body != "" {
		if inlineSMS {
			// An invented per-send ID cannot match a registered MSG91 binding.
			channel = notification.ChannelSMS
		} else {
			tmpl, err := s.createTransientTemplate(ctx, appID, req)
			if err != nil {
				return nil, fmt.Errorf("failed to create inline template: %w", err)
			}
			templateID = tmpl.ID
			channel = notification.Channel(tmpl.Channel)
		}
	} else if req.Data != nil {
		if _, ok := req.Data["content_sid"]; ok {
			return nil, &notification.AdmissionError{Message: channelconnection.ErrProviderRetired.Error(), Cause: channelconnection.ErrProviderRetired}
		} else if _, ok := req.Data["whatsapp_template"]; ok {
			// Meta WhatsApp Template: whatsapp_template in data is sufficient
			if req.Channel != "" {
				channel = notification.Channel(req.Channel)
			} else {
				channel = notification.ChannelWhatsApp
			}
		} else {
			return nil, notification.ErrEmptyContent
		}
	} else {
		return nil, notification.ErrEmptyContent
	}

	// 2. Channel: explicit > inferred from template
	if req.Channel != "" {
		channel = notification.Channel(req.Channel)
	}

	// 3. Resolve recipient — webhook-like channels deliver to a URL, not a user.
	var userID string
	if notification.IsWebhookLikeChannel(channel) {
		userID = ""
	} else {
		if req.To == "" {
			return nil, fmt.Errorf("'to' is required for %s channel", channel)
		}
		var err error
		userID, err = s.resolveRecipient(channelconnection.WithEnvironment(ctx, req.EnvironmentID), appID, req.To, channel != notification.ChannelSMS)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve recipient %q: %w", req.To, err)
		}
	}

	// 4. Priority: default to "normal"
	priority := notification.PriorityNormal
	if req.Priority != "" {
		priority = notification.Priority(req.Priority)
	}

	// 5. Build send request and delegate
	sendReq := notification.SendRequest{
		AppID:         appID,
		EnvironmentID: req.EnvironmentID,
		UserID:        userID,
		Channel:       channel,
		Priority:      priority,
		TemplateID:    templateID,
		Data:          req.Data,
		ScheduledAt:   req.ScheduledAt,
		// Rich webhook content propagates as top-level Notification.Content
		// fields. Renderers degrade gracefully when a target does not support
		// a given field (e.g. polls become numbered lists on Slack/Teams).
		Attachments: req.Attachments,
		Actions:     req.Actions,
		Fields:      req.Fields,
		Mentions:    req.Mentions,
		Poll:        req.Poll,
		Style:       req.Style,
	}
	if inlineSMS {
		sendReq.Title, sendReq.Body = req.Subject, req.Body
		if sendReq.Title == "" {
			sendReq.Title = "SMS notification"
		}
	}

	// Pass digest_key as metadata for digest batching
	if req.DigestKey != "" {
		sendReq.Metadata = map[string]interface{}{"digest_key": req.DigestKey}
	}

	// Pass webhook URL through Data if provided
	if req.WebhookURL != "" {
		if sendReq.Data == nil {
			sendReq.Data = make(map[string]interface{})
		}
		sendReq.Data["webhook_url"] = req.WebhookURL
	}

	// Pass webhook target (registered provider name) through Data so the
	// worker's resolution step (cmd/worker/processor.go) maps it to the
	// matching custom provider and dispatches through that provider's
	// channel-specific renderer.
	if req.WebhookTarget != "" {
		if sendReq.Data == nil {
			sendReq.Data = make(map[string]interface{})
		}
		sendReq.Data["webhook_target"] = req.WebhookTarget
	}

	notif, err := s.notificationService.Send(ctx, sendReq)
	if err != nil {
		return nil, err
	}
	if notif == nil {
		return nil, &notification.AdmissionError{Message: "Recipient has no usable contact for the selected channel"}
	}

	return &dto.QuickSendResponse{
		NotificationID: notif.NotificationID,
		Status:         string(notif.Status),
		UserID:         userID,
		Channel:        string(channel),
		Message:        "Notification accepted for delivery",
	}, nil
}

// resolveRecipient resolves a "to" value to an internal user UUID.
// Accepts: email address or UUID.
// Email-address recipients may be created when supported by the selected channel.
func (s *QuickSendService) resolveRecipient(ctx context.Context, appID, to string, allowCreate bool) (string, error) {
	// Check if it's a UUID (existing internal ID)
	if _, err := uuid.Parse(to); err == nil {
		existing, err := s.userRepo.GetByID(ctx, to)
		if failure := recipientLookupFailure(err); failure != nil {
			return "", failure
		}
		if err == nil && existing != nil && existing.AppID == appID && channelconnection.MatchesEnvironment(ctx, existing.EnvironmentID) {
			return existing.UserID, nil
		}
	}

	// Check if it's an email
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if emailRegex.MatchString(to) {
		// Try to find existing user by email
		existing, err := s.userRepo.GetByEmail(ctx, appID, to)
		if failure := recipientLookupFailure(err); failure != nil {
			return "", failure
		}
		if err == nil && existing != nil && existing.AppID == appID && channelconnection.MatchesEnvironment(ctx, existing.EnvironmentID) {
			return existing.UserID, nil
		}
		if !allowCreate {
			return "", &notification.AdmissionError{Message: "SMS requires an existing subscriber with a phone number"}
		}

		// Auto-create user
		now := time.Now()
		newUser := &user.User{
			EnvironmentID: channelconnection.EnvironmentID(ctx),
			UserID:        uuid.New().String(),
			AppID:         appID,
			Email:         to,
			Preferences: user.Preferences{
				EmailEnabled: boolPtr(true),
				PushEnabled:  boolPtr(true),
				SMSEnabled:   boolPtr(true),
			},
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.userRepo.Create(ctx, newUser); err != nil {
			return "", fmt.Errorf("failed to auto-create user: %w", err)
		}
		s.logger.Info("Auto-created user for quick-send",
			zap.String("email", to),
			zap.String("user_id", newUser.UserID))
		return newUser.UserID, nil
	}

	// Try external_id lookup
	existing, err := s.userRepo.GetByExternalID(ctx, appID, to)
	if failure := recipientLookupFailure(err); failure != nil {
		return "", failure
	}
	if err == nil && existing != nil && existing.AppID == appID && channelconnection.MatchesEnvironment(ctx, existing.EnvironmentID) {
		return existing.UserID, nil
	}

	// Try direct lookup by user_id (external identifier stored as ES document ID)
	existing, err = s.userRepo.GetByID(ctx, to)
	if failure := recipientLookupFailure(err); failure != nil {
		return "", failure
	}
	if err == nil && existing != nil && existing.AppID == appID && channelconnection.MatchesEnvironment(ctx, existing.EnvironmentID) {
		return existing.UserID, nil
	}

	return "", pkgerrors.NotFound("user", to).
		WithMetadata("hint", "use an email address, user_id, external_id, or internal UUID belonging to this application")
}

// resolveTemplate resolves a template reference by name or UUID.
func (s *QuickSendService) resolveTemplate(ctx context.Context, appID, environmentID, ref string) (*templateDomain.Template, error) {
	ctx = channelconnection.WithEnvironment(ctx, environmentID)
	// Try UUID first
	if _, err := uuid.Parse(ref); err == nil {
		tmpl, err := s.templateRepo.GetByID(ctx, ref)
		if err == nil && tmpl != nil && tmpl.AppID == appID && channelconnection.MatchesEnvironment(ctx, tmpl.EnvironmentID) {
			return tmpl, nil
		}
		if templateLookupUnavailable(err) {
			return nil, templateutil.ErrLinkCheckUnavailable
		}
	}

	for _, locale := range []string{"en", ""} {
		tmpl, err := s.templateRepo.GetByAppAndName(ctx, appID, ref, locale)
		if templateLookupUnavailable(err) {
			return nil, templateutil.ErrLinkCheckUnavailable
		}
		if err == nil && tmpl != nil {
			if tmpl.AppID != appID || !channelconnection.MatchesEnvironment(ctx, tmpl.EnvironmentID) {
				return nil, notification.ErrTemplateNotFound
			}
			return tmpl, nil
		}
	}

	return templateutil.FindLinkedTemplate(ctx, s.templateRepo, s.templateLinks, appID, environmentID, ref)
}

func templateLookupUnavailable(err error) bool {
	return err != nil && !errors.Is(err, notification.ErrTemplateNotFound) && !pkgerrors.IsNotFound(err) &&
		err.Error() != "template not found" && err.Error() != "not found"
}

// createTransientTemplate creates a system-managed template for inline content.
func (s *QuickSendService) createTransientTemplate(ctx context.Context, appID string, req *dto.QuickSendRequest) (*templateDomain.Template, error) {
	ch := req.Channel
	if ch == "" {
		ch = "email" // Default channel for inline content
	}

	// Generate a unique name for the inline template
	name := fmt.Sprintf("_inline_%s", uuid.New().String()[:8])

	createReq := &templateDomain.CreateRequest{
		EnvironmentID: req.EnvironmentID,
		AppID:         appID,
		Name:          name,
		Channel:       ch,
		Subject:       req.Subject,
		Body:          req.Body,
		Locale:        "en",
		CreatedBy:     "system:quick-send",
	}

	return s.templateService.Create(ctx, createReq)
}

func boolPtr(b bool) *bool { return &b }
