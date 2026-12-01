package services

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/the-monkeys/freerangenotify/internal/domain/billing"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/domain/whatsapp"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/providers"
	"go.uber.org/zap"
	"net/http"
	"strings"
	"time"
)

type ChannelDispatchService struct {
	MetaEnabled   *bool
	ExotelEnabled bool
	PublicURL     string
	Budget        *ChannelDeliveryBudget
	Quotes        *ChannelQuoteService
	Connections   *ChannelConnectionService
	Redis         *redis.Client
	Client        *http.Client
	Logger        *zap.Logger
	GraphVersion  string
	RichTemplates WhatsAppRichTemplateService
	// Customer SMS requires the verified application owner for every provider
	// and credential source. System WhatsApp keeps its compatibility gate.
	VerifySystemOwner func(context.Context, string) error
}

func (s *ChannelDispatchService) PrepareChannelDelivery(ctx context.Context, n *notification.Notification, u *user.User) (*channelconnection.PreparedDelivery, error) {
	if n == nil || u == nil || u.Phone == "" {
		return nil, fmt.Errorf("messaging recipient phone required")
	}
	if n.Channel != notification.ChannelWhatsApp && n.Channel != notification.ChannelSMS {
		return nil, fmt.Errorf("unsupported messaging channel")
	}
	var snap *channelconnection.Snapshot
	var err error
	if raw, exists := n.Metadata[channelconnection.DeliveryMetadataKey]; exists {
		data, e := json.Marshal(raw)
		if e != nil {
			return nil, fmt.Errorf("invalid admitted connection")
		}
		var safe channelconnection.Snapshot
		if json.Unmarshal(data, &safe) != nil || safe.AppID != n.AppID || safe.Channel != n.Channel {
			return nil, fmt.Errorf("invalid admitted connection")
		}
		if safe.Revision > 0 {
			snap, err = s.Connections.ResolveRevision(ctx, safe.ConnectionID, safe.Revision)
		} else {
			snap, err = s.Connections.LegacyProviderSnapshot(ctx, n.AppID, n.EnvironmentID, n.Channel, safe.Provider)
		}
		if err != nil {
			return nil, err
		}
		if snap.ConnectionID != safe.ConnectionID || snap.AppID != safe.AppID || snap.EnvironmentID != safe.EnvironmentID || snap.Channel != safe.Channel || snap.Provider != safe.Provider || snap.AccountID != safe.AccountID || strings.TrimPrefix(snap.SenderID, "whatsapp:") != strings.TrimPrefix(safe.SenderID, "whatsapp:") || snap.CredentialSource != safe.CredentialSource {
			return nil, fmt.Errorf("admitted connection identity changed; reconciliation required")
		}
		// System defaults may change, but authenticated old admissions retain
		// their original binding and policy. The envelope authenticates this copy.
		if snap.Provider == "msg91" && safe.Revision == 0 {
			snap.MSG91 = safe.MSG91.Clone()
		}
	} else {
		snap, err = s.Connections.ResolveDeliveryConnection(ctx, n.AppID, n.EnvironmentID, n.Channel)
		if err != nil {
			return nil, err
		}
	}
	if snap.CredentialSource == "system" && snap.Revision == 0 && snap.Provider != "meta" && n.Channel == notification.ChannelWhatsApp && (n.Content.Data["whatsapp_template"] != nil || n.Content.Data["whatsapp_rich"] != nil || n.Content.Data["whatsapp_interactive"] != nil || n.Content.Data["whatsapp_location"] != nil || n.Content.Data["whatsapp_video"] != nil) {
		snap, err = s.Connections.LegacyProviderSnapshot(ctx, n.AppID, n.EnvironmentID, n.Channel, "meta")
		if err != nil {
			return nil, err
		}
	}
	// Disable only new admissions. Stored snapshots keep their original recovery path.
	if snap.Provider == "meta" && s.MetaEnabled != nil && !*s.MetaEnabled && n.Metadata[channelconnection.DeliveryMetadataKey] == nil {
		return nil, fmt.Errorf("Meta delivery is disabled")
	}
	if snap.Revision > 0 && snap.Readiness != "ready" || snap.Revision == 0 && snap.Readiness != "" && snap.Readiness != "connected" && snap.Readiness != "ready" {
		return nil, fmt.Errorf("messaging connection is not ready")
	}
	if snap.AccountID == "" || snap.SenderID == "" {
		return nil, fmt.Errorf("messaging account and sender required")
	}
	switch snap.Provider {
	case "msg91":
		if n.Channel != notification.ChannelSMS || !channelconnection.ValidMSG91AuthKey(snap.Credentials["authkey"]) || snap.AccountID != channelconnection.MSG91AccountID(snap.Credentials["authkey"]) || snap.MSG91 == nil || snap.MSG91.Validate() != nil {
			return nil, fmt.Errorf("MSG91 connection unavailable")
		}
		copy := *u
		copy.Phone = notification.NormalizePhone(u.Phone)
		u = &copy
	case "twilio":
		if snap.Credentials["auth_token"] == "" {
			return nil, fmt.Errorf("messaging credentials unavailable")
		}
	case "meta":
		if n.Channel != notification.ChannelWhatsApp || snap.Credentials["access_token"] == "" {
			return nil, fmt.Errorf("Meta connection unavailable")
		}
	case "exotel":
		if !s.ExotelEnabled || snap.CredentialSource != "byoc" || snap.Credentials["api_key"] == "" || snap.Credentials["api_token"] == "" {
			return nil, fmt.Errorf("domestic SMS connection unavailable")
		}
		if _, _, e := providers.ValidateExotelMessage(snap, n, u); e != nil {
			return nil, e
		}
		if _, e := ExotelCallbackURL(s.PublicURL, snap, n); e != nil {
			return nil, e
		}
	case "vonage":
		if n.Channel != notification.ChannelSMS || snap.Credentials["api_secret"] == "" {
			return nil, fmt.Errorf("Vonage connection unavailable")
		}
	default:
		return nil, fmt.Errorf("unsupported messaging provider")
	}
	if n.Channel == notification.ChannelSMS {
		if s.VerifySystemOwner == nil {
			return nil, &notification.AdmissionError{Message: "phone_verification_required: application owner verification unavailable"}
		}
		if err := s.VerifySystemOwner(ctx, n.AppID); err != nil {
			return nil, &notification.AdmissionError{Message: "phone_verification_required: verify the application owner's phone before sending SMS", Cause: err}
		}
	} else if snap.CredentialSource == "system" && s.VerifySystemOwner != nil {
		if err := s.VerifySystemOwner(ctx, n.AppID); err != nil {
			return nil, err
		}
	}
	var msg91Payload *channelconnection.MSG91Payload
	if snap.Provider == "msg91" {
		if n.Metadata[msg91DeliveryKey] != nil {
			msg91Payload, err = s.OpenMSG91Delivery(n, snap)
		} else if channelconnection.IsMSG91Admission(ctx) && n.Metadata[channelconnection.DeliveryMetadataKey] == nil {
			msg91Payload, err = snap.MSG91.Resolve(n, u, channelconnection.MSG91OTPFromContext(ctx))
			if err == nil {
				_, units, unitErr := billing.SMSUnits(msg91Payload.Body)
				limits := snap.MSG91.Limits
				if unitErr != nil || units > limits.MaxSegments || units > limits.UnitsPerMinute || units > limits.DailyUnits || units*limits.CostMinorPerUnit > limits.DailySpendMinor {
					err = fmt.Errorf("MSG91 message exceeds its configured per-message policy ceilings")
				}
			}
			if err == nil {
				err = s.SealMSG91Delivery(n, snap, msg91Payload)
			}
		} else {
			err = fmt.Errorf("MSG91 requires a new explicit admission; legacy delivery cannot be rerouted")
		}
		if err != nil {
			return nil, err
		}
		if msg91Payload.Phone != u.Phone {
			return nil, fmt.Errorf("admitted destination changed; reconciliation required")
		}
	}
	kind := "text"
	if n.Channel == notification.ChannelWhatsApp {
		if raw, ok := n.Content.Data["whatsapp_rich"].(map[string]interface{}); ok {
			if id, _ := raw["template_id"].(string); id != "" {
				if s.RichTemplates == nil {
					return nil, fmt.Errorf("rich template resolver unavailable")
				}
				ctx = channelconnection.WithEnvironment(ctx, n.EnvironmentID)
				tpl, e := s.RichTemplates.Get(ctx, n.AppID, id)
				if e != nil {
					return nil, e
				}
				if tpl.ProviderAccountID != "" && (tpl.ProviderAccountID != snap.AccountID || tpl.ProviderType != snap.Provider) {
					return nil, fmt.Errorf("template belongs to another provider account")
				}
				var payload whatsapp.SendPayload
				b, e := json.Marshal(raw)
				if e != nil || json.Unmarshal(b, &payload) != nil {
					return nil, fmt.Errorf("invalid rich template payload")
				}
				var resolved map[string]interface{}
				if snap.Provider == "meta" {
					resolved, e = s.RichTemplates.ResolveSendPayload(ctx, n.AppID, n.NotificationID, payload)
				} else {
					resolved, e = s.RichTemplates.ResolveTwilioSendPayload(ctx, n.AppID, n.NotificationID, payload)
				}
				if e != nil {
					return nil, e
				}
				if snap.Provider == "meta" {
					// Normalize typed resolver slices to the same JSON shape used at recovery.
					b, e := json.Marshal(resolved)
					if e != nil || json.Unmarshal(b, &resolved) != nil {
						return nil, fmt.Errorf("invalid resolved payload")
					}
					switch resolved["kind"] {
					case "list":
						delete(n.Content.Data, "whatsapp_rich")
						n.Content.Data["whatsapp_interactive"] = resolved["interactive"]
						n.Content.Body, _ = resolved["body"].(string)
					case "cta_url", "quick_reply":
						delete(n.Content.Data, "whatsapp_rich")
						n.Content.Data["whatsapp_template"] = map[string]interface{}{"name": resolved["template_name"], "language": resolved["language"], "components": resolved["components"]}
					default:
						n.Content.Data["whatsapp_rich"] = resolved
					}
				} else {
					delete(n.Content.Data, "whatsapp_rich")
					for key, value := range resolved {
						n.Content.Data[key] = value
					}
				}
			}
		}
		kind, err = providers.WhatsAppPayloadKind(n, snap.Provider)
		if err != nil {
			return nil, &notification.AdmissionError{Message: "invalid WhatsApp message payload", Cause: err}
		}

		if kind == "text" {
			if s.Redis == nil {
				return nil, fmt.Errorf("WhatsApp window unavailable; approved template required")
			}
			key := channelconnection.WindowKey(n.AppID, n.EnvironmentID, snap.Provider, snap.AccountID, snap.SenderID, u.Phone)
			if s.Redis.Exists(ctx, key).Val() != 1 {
				return nil, &notification.AdmissionError{Message: "WhatsApp window closed; approved template required"}
			}
		}
	}
	if n.Metadata == nil {
		n.Metadata = map[string]interface{}{}
	}
	// Destination integrity is independent of whether billing is enabled.
	if prior, exists := n.Metadata["channel_destination"]; exists && prior != u.Phone {
		return nil, fmt.Errorf("admitted destination changed; reconciliation required")
	}
	n.Metadata["channel_destination"] = u.Phone
	// JSON conversion deliberately drops private credentials.
	safe := *snap
	safe.Credentials = nil
	n.Metadata[channelconnection.DeliveryMetadataKey] = safe
	d := &channelconnection.PreparedDelivery{Snapshot: snap, PayloadKind: kind, Notification: n, User: u}
	d.MSG91 = msg91Payload
	if s.Quotes != nil {
		if _, err := s.Quotes.QuoteChannelDelivery(ctx, d); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func (s *ChannelDispatchService) DispatchPrepared(ctx context.Context, d *channelconnection.PreparedDelivery) (*providers.Result, error) {
	if d == nil || d.Snapshot == nil || d.Notification == nil || d.User == nil {
		return nil, fmt.Errorf("delivery not prepared")
	}
	snap := d.Snapshot
	cfg := providers.Config{Timeout: 15 * time.Second, HTTPClient: s.Client}
	logger := s.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	var p providers.Provider
	var err error
	switch snap.Provider {
	case "msg91":
		payload, e := s.OpenMSG91Delivery(d.Notification, snap)
		if e != nil || payload.Phone != d.User.Phone || snap.AccountID != channelconnection.MSG91AccountID(snap.Credentials["authkey"]) {
			return nil, fmt.Errorf("MSG91 admitted delivery unavailable")
		}
		if payload.Purpose == "otp" {
			if payload.OTPExpiresAt.IsZero() || !payload.OTPExpiresAt.After(time.Now()) {
				return nil, &providers.DeliveryError{Provider: "msg91", Stage: "configuration", ErrorType: providers.ErrorTypeConfiguration, Err: fmt.Errorf("MSG91 OTP expired or deadline unavailable")}
			}
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, payload.OTPExpiresAt)
			defer cancel()
		}
		_, units, e := billing.SMSUnits(payload.Body)
		if e != nil {
			return nil, e
		}
		identity := fmt.Sprintf("%s:%d", d.Notification.NotificationID, d.Notification.RetryCount)
		if e = s.Budget.AcquireDeliveryBudget(WithDeliveryBudgetIdentity(ctx, identity), snap, units); e != nil {
			return nil, e
		}
		p, err = providers.NewMSG91Provider(providers.MSG91Config{Config: cfg, AuthKey: snap.Credentials["authkey"], Payload: *payload, CredentialSource: snap.CredentialSource}, logger)
	case "twilio":
		if snap.Channel == notification.ChannelSMS {
			p, err = providers.NewTwilioProvider(providers.TwilioConfig{Config: cfg, AccountSID: snap.AccountID, AuthToken: snap.Credentials["auth_token"], FromNumber: snap.SenderID}, logger)
		} else {
			p, err = providers.NewWhatsAppProvider(providers.WhatsAppConfig{Config: cfg, AccountSID: snap.AccountID, AuthToken: snap.Credentials["auth_token"], FromNumber: snap.SenderID}, logger)
		}
	case "exotel":
		if !s.ExotelEnabled {
			return nil, fmt.Errorf("domestic SMS disabled")
		}
		callback, e := ExotelCallbackURL(s.PublicURL, snap, d.Notification)
		if e != nil {
			return nil, e
		}
		p, err = providers.NewExotelProvider(providers.ExotelConfig{Config: cfg, Snapshot: snap, StatusCallback: callback}, logger)
	case "meta":
		p, err = providers.NewMetaWhatsAppProvider(providers.MetaWhatsAppConfig{Config: cfg, PhoneNumberID: snap.SenderID, AccessToken: snap.Credentials["access_token"], APIVersion: s.GraphVersion}, logger)
	case "vonage":
		p, err = providers.NewVonageProvider(providers.VonageConfig{Config: cfg, APIKey: snap.AccountID, APISecret: snap.Credentials["api_secret"], FromNumber: snap.SenderID}, logger)
	default:
		err = fmt.Errorf("unsupported messaging provider")
	}
	if err != nil {
		return nil, &providers.DeliveryError{Provider: snap.Provider, Stage: "configuration", ErrorType: providers.ErrorTypeConfiguration, CredentialSource: snap.CredentialSource, Err: err}
	}
	return s.sendBoundProvider(ctx, p, snap, d.Notification, d.User)
}

func (s *ChannelDispatchService) sendBoundProvider(ctx context.Context, p providers.Provider, snap *channelconnection.Snapshot, n *notification.Notification, u *user.User) (*providers.Result, error) {
	defer p.Close()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, &providers.DeliveryError{Provider: snap.Provider, Stage: "send", ErrorType: providers.ErrorTypeNetwork, Err: err}
	}
	result, err := p.Send(ctx, n, u)
	if err == nil && result != nil && !result.Success {
		err = result.Error
	}
	if err == nil && (result == nil || !result.Success || result.ProviderMessageID == "") {
		err = fmt.Errorf("provider acceptance unconfirmed")
	}
	if err != nil {
		category := providers.ErrorTypeUnknown
		if result != nil {
			category = result.ErrorType
		}
		stage := "send"
		if result != nil && result.Metadata["acceptance_rejected"] == true {
			stage = "rejected"
		}
		return result, &providers.DeliveryError{Provider: p.GetName(), Stage: stage, CredentialSource: snap.CredentialSource, ErrorType: category, Retryable: category == providers.ErrorTypeRateLimit, Err: err}
	}
	result.Metadata["credential_source"] = snap.CredentialSource
	result.Metadata["provider"] = snap.Provider
	return result, nil
}
