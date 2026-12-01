package services

import (
	"context"
	"errors"
	"fmt"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/environment"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/secrets"
	"strings"
	"time"
)

type ChannelConnectionService struct {
	MetaEnabled   *bool
	Repo          channelconnection.Repository
	Apps          application.Repository
	Environments  environment.Repository
	Codec         *secrets.ConnectionCodec
	WritesEnabled bool
	ExotelEnabled bool
	System        map[notification.Channel]*channelconnection.Snapshot
}

func (s *ChannelConnectionService) checkScope(ctx context.Context, appID, envID string) error {
	app, err := s.Apps.GetByID(ctx, appID)
	if err != nil || app == nil {
		return fmt.Errorf("application unavailable")
	}
	if envID != "" && envID != "default" {
		if s.Environments == nil {
			return fmt.Errorf("environment unavailable")
		}
		env, err := s.Environments.GetByID(ctx, envID)
		if err != nil || env == nil || env.AppID != appID {
			return fmt.Errorf("environment does not belong to application")
		}
	}
	return nil
}
func (s *ChannelConnectionService) ResolveDeliveryConnection(ctx context.Context, appID, envID string, ch notification.Channel) (*channelconnection.Snapshot, error) {
	if err := s.checkScope(ctx, appID, envID); err != nil {
		return nil, err
	}
	if envID == "" {
		envID = "default"
	}
	scopes := []string{envID}
	if envID != "default" {
		scopes = append(scopes, "default")
	}
	for _, scope := range scopes {
		c, err := s.Repo.Get(ctx, channelconnection.ID(appID, scope, ch))
		if errors.Is(err, channelconnection.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if c.Readiness == "disconnected" {
			return nil, channelconnection.ErrDisconnected
		}
		if channelconnection.IsRetiredProvider(c.Provider) {
			return nil, channelconnection.ErrProviderRetired
		}
		return s.snapshot(c)
	}
	snap, err := s.LegacySnapshot(ctx, appID, envID, ch)
	if err == nil && channelconnection.IsRetiredProvider(snap.Provider) {
		return nil, channelconnection.ErrProviderRetired
	}
	return snap, err
}

// LegacySnapshot is read-only. Customer credentials never borrow missing fields
// from the global account, which could accidentally bill or sign as another owner.
func (s *ChannelConnectionService) LegacySnapshot(ctx context.Context, appID, envID string, ch notification.Channel) (*channelconnection.Snapshot, error) {
	app, err := s.Apps.GetByID(ctx, appID)
	if err != nil || app == nil {
		return nil, fmt.Errorf("application unavailable")
	}
	snap := &channelconnection.Snapshot{ConnectionID: channelconnection.ID(appID, "default", ch), AppID: appID, EnvironmentID: "default", Channel: ch, CredentialSource: "system", Readiness: "", Credentials: map[string]string{}}
	switch ch {
	case notification.ChannelWhatsApp:
		snap.Provider = "meta"
		wa := app.Settings.WhatsApp
		if wa != nil {
			snap.Readiness = wa.ConnectionStatus
			if wa.ConnectionStatus == "disconnected" {
				return nil, channelconnection.ErrDisconnected
			}
			if wa.Provider == "meta" {
				snap.Provider = "meta"
				snap.AccountID = wa.MetaWABAID
				// Older outbound-only Meta settings did not persist a WABA.
				if snap.AccountID == "" && wa.MetaPhoneNumberID != "" {
					snap.AccountID = "phone:" + wa.MetaPhoneNumberID
				}
				snap.SenderID = wa.MetaPhoneNumberID
				snap.Credentials = map[string]string{"access_token": wa.MetaAccessToken, "app_secret": wa.MetaAppSecret}
				if wa.MetaWABAID != "" || wa.MetaPhoneNumberID != "" || wa.MetaAccessToken != "" || wa.MetaAppSecret != "" {
					snap.CredentialSource = "byoc"
				}
			} else {
				snap.AccountID = wa.AccountSID
				snap.SenderID = wa.FromNumber
				snap.Credentials["auth_token"] = wa.AuthToken
				if wa.AccountSID != "" || wa.AuthToken != "" || wa.FromNumber != "" || channelconnection.IsRetiredProvider(wa.Provider) {
					snap.Provider = "twilio"
					snap.CredentialSource = "byoc"
				}
			}
		}
	case notification.ChannelSMS:
		snap.Provider = "msg91"
		sms := app.Settings.SMS
		if sms != nil {
			snap.AccountID = sms.AccountSID
			snap.SenderID = sms.FromNumber
			snap.Credentials["auth_token"] = sms.AuthToken
			if sms.AccountSID != "" || sms.AuthToken != "" || sms.FromNumber != "" {
				snap.Provider = "twilio"
				snap.CredentialSource = "byoc"
			}
		}
	default:
		return nil, fmt.Errorf("unsupported channel")
	}
	if snap.CredentialSource == "system" {
		system := s.System[ch]
		if snap.Provider == "meta" {
			system = s.System[notification.Channel("meta_whatsapp")]
		}
		if system == nil {
			return nil, channelconnection.ErrUnconfigured
		}
		copy := *system
		snap.Provider = copy.Provider
		snap.AccountID = copy.AccountID
		if snap.SenderID == "" {
			snap.SenderID = copy.SenderID
		}
		snap.Credentials = map[string]string{}
		snap.MSG91 = copy.MSG91.Clone()
		for field, value := range copy.Credentials {
			snap.Credentials[field] = value
		}
	}
	return snap, nil
}
func (s *ChannelConnectionService) binding(c *channelconnection.Connection, field string) secrets.SecretBinding {
	return secrets.SecretBinding{ConnectionID: c.ID, AppID: c.AppID, EnvironmentID: c.EnvironmentID, Provider: c.Provider, Field: field}
}
func (s *ChannelConnectionService) snapshot(c *channelconnection.Connection) (*channelconnection.Snapshot, error) {
	snap := &channelconnection.Snapshot{ConnectionID: c.ID, AppID: c.AppID, EnvironmentID: c.EnvironmentID, Channel: c.Channel, Revision: c.Revision, Provider: c.Provider, CredentialSource: c.CredentialSource, AccountID: c.AccountID, SenderID: c.SenderID, Readiness: c.Readiness, Exotel: c.Exotel, Credentials: map[string]string{}}
	snap.MSG91 = c.MSG91.Clone()
	if c.CredentialSource == "system" {
		system := s.System[c.Channel]
		if c.Provider == "meta" && c.Channel == notification.ChannelWhatsApp {
			system = s.System[notification.Channel("meta_whatsapp")]
		}
		if system == nil || system.Provider != c.Provider || system.AccountID != c.AccountID {
			return nil, fmt.Errorf("system account no longer matches connection")
		}
		for k, v := range system.Credentials {
			snap.Credentials[k] = v
		}
	} else {
		for field, value := range c.Secrets {
			plain, err := s.Codec.Open(value, s.binding(c, field))
			if err != nil {
				return nil, err
			}
			snap.Credentials[field] = string(plain)
		}
	}
	return snap, nil
}
func (s *ChannelConnectionService) UpdateConnection(ctx context.Context, id string, revision int64, patch channelconnection.Patch) (*channelconnection.Connection, error) {
	if !s.WritesEnabled {
		return nil, channelconnection.ErrWritesDisabled
	}
	c, err := s.Repo.Get(ctx, id)
	creating := errors.Is(err, channelconnection.ErrNotFound)
	if errors.Is(err, channelconnection.ErrNotFound) {
		if revision != 0 {
			return nil, channelconnection.ErrConflict
		}
		env := patch.EnvironmentID
		if env == "" {
			env = "default"
		}
		c = &channelconnection.Connection{ID: id, AppID: patch.AppID, EnvironmentID: env, Channel: patch.Channel, CredentialSource: "byoc", CreatedAt: time.Now().UTC(), Secrets: map[string]channelconnection.EncryptedSecret{}}
		if id != channelconnection.ID(c.AppID, env, c.Channel) {
			return nil, fmt.Errorf("invalid connection identity")
		}
	} else if err != nil {
		return nil, err
	}
	if c.Revision != revision {
		return nil, channelconnection.ErrConflict
	}
	if err := s.checkScope(ctx, c.AppID, c.EnvironmentID); err != nil {
		return nil, err
	}
	if c.Channel != notification.ChannelWhatsApp && c.Channel != notification.ChannelSMS {
		return nil, fmt.Errorf("unsupported channel")
	}
	old := *c
	providerChanged := patch.Provider != nil && *patch.Provider != old.Provider
	if channelconnection.IsRetiredProvider(old.Provider) && (!providerChanged || channelconnection.IsRetiredProvider(*patch.Provider)) {
		return nil, channelconnection.ErrProviderRetired
	}
	credentials := map[string]string{}
	for field, value := range c.Secrets {
		if providerChanged {
			continue
		}
		plain, err := s.Codec.Open(value, s.binding(&old, field))
		if err != nil {
			return nil, err
		}
		credentials[field] = string(plain)
	}
	if providerChanged {
		c.AccountID = ""
		c.SenderID = ""
		c.CredentialSource = "byoc"
	}
	if patch.Provider != nil {
		c.Provider = *patch.Provider
	}
	if patch.CredentialSource != nil {
		c.CredentialSource = *patch.CredentialSource
	}
	if patch.AccountID != nil {
		c.AccountID = *patch.AccountID
	}
	if patch.SenderID != nil {
		c.SenderID = *patch.SenderID
	}
	if creating && !patch.Disconnect {
		inherited, e := s.ResolveDeliveryConnection(ctx, c.AppID, c.EnvironmentID, c.Channel)
		if e != nil && !errors.Is(e, channelconnection.ErrUnconfigured) && !errors.Is(e, channelconnection.ErrDisconnected) && !(errors.Is(e, channelconnection.ErrProviderRetired) && patch.Provider != nil && !channelconnection.IsRetiredProvider(*patch.Provider)) {
			return nil, e
		}
		if e == nil && (c.Provider == "" || c.Provider == inherited.Provider) {
			if c.Provider == "" {
				c.Provider = inherited.Provider
			}
			if c.AccountID == "" {
				c.AccountID = inherited.AccountID
			}
			if c.SenderID == "" {
				c.SenderID = inherited.SenderID
			}
			if c.CredentialSource == "byoc" && inherited.CredentialSource == "byoc" && c.Provider == inherited.Provider && c.AccountID == inherited.AccountID {
				for field, value := range inherited.Credentials {
					if value != "" {
						credentials[field] = value
					}
				}
			}
		}
	}
	if c.Provider == "" && patch.Disconnect {
		if c.Channel == notification.ChannelSMS {
			c.Provider = "msg91"
		} else {
			c.Provider = "meta"
		}
	}
	if channelconnection.IsRetiredProvider(c.Provider) {
		return nil, channelconnection.ErrProviderRetired
	}
	if c.Provider != "meta" && !((c.Provider == "vonage" || c.Provider == "exotel" || c.Provider == "msg91") && c.Channel == notification.ChannelSMS) {
		return nil, fmt.Errorf("unsupported provider")
	}
	if c.Provider == "meta" && !patch.Disconnect && s.MetaEnabled != nil && !*s.MetaEnabled {
		return nil, fmt.Errorf("Meta onboarding is disabled")
	}
	if c.Provider == "meta" && c.Channel != notification.ChannelWhatsApp {
		return nil, fmt.Errorf("Meta is only available for WhatsApp")
	}
	if c.CredentialSource != "byoc" && c.CredentialSource != "system" {
		return nil, fmt.Errorf("invalid credential source")
	}
	if c.Provider == "exotel" && c.CredentialSource != "byoc" {
		return nil, fmt.Errorf("Exotel requires customer credentials")
	}
	if old.Provider != "" && old.Provider != c.Provider {
		c.Exotel = nil
		c.MSG91 = nil
		credentials = map[string]string{}
	}
	if patch.Exotel != nil {
		if c.Provider != "exotel" {
			return nil, fmt.Errorf("domestic SMS configuration requires Exotel")
		}
		c.Exotel = patch.Exotel
	}
	if patch.MSG91 != nil {
		if c.Provider != "msg91" || c.CredentialSource != "byoc" {
			return nil, fmt.Errorf("MSG91 platform templates and policy are operator managed")
		}
		c.MSG91 = patch.MSG91.Clone()
	}
	for _, field := range patch.ClearSecrets {
		delete(credentials, field)
	}
	for field, value := range patch.Secrets {
		if field != "access_token" && field != "auth_token" && field != "app_secret" && !(field == "api_secret" && c.Provider == "vonage") && !((field == "api_key" || field == "api_token") && c.Provider == "exotel") && !(field == "authkey" && c.Provider == "msg91") {
			return nil, fmt.Errorf("unsupported secret field")
		}
		if strings.TrimSpace(value) != "" && !strings.HasPrefix(value, "****") {
			credentials[field] = value
		}
	}
	if c.Provider == "msg91" && !patch.Disconnect {
		if c.CredentialSource == "system" {
			system := s.System[c.Channel]
			if patch.SenderID != nil || patch.AccountID != nil || len(patch.Secrets) != 0 || len(patch.ClearSecrets) != 0 || system == nil || system.Provider != "msg91" || !channelconnection.ValidMSG91AuthKey(system.Credentials["authkey"]) {
				return nil, fmt.Errorf("MSG91 platform account and sender are operator managed")
			}
			c.AccountID, c.SenderID, c.MSG91 = channelconnection.MSG91AccountID(system.Credentials["authkey"]), system.SenderID, system.MSG91.Clone()
		} else {
			c.AccountID = channelconnection.MSG91AccountID(credentials["authkey"])
			if !channelconnection.ValidMSG91AuthKey(credentials["authkey"]) {
				return nil, fmt.Errorf("MSG91 customer authkey required")
			}
		}
		if c.SenderID == "" || c.MSG91 == nil || c.MSG91.Validate() != nil {
			return nil, fmt.Errorf("MSG91 sender, registered templates and policy required")
		}
	}
	c.Secrets = map[string]channelconnection.EncryptedSecret{}
	if c.CredentialSource == "byoc" {
		for field, value := range credentials {
			sealed, err := s.Codec.Seal([]byte(value), s.binding(c, field))
			if err != nil {
				return nil, err
			}
			c.Secrets[field] = sealed
		}
	}
	c.Readiness = "pending"
	c.Facts = nil
	if patch.Disconnect {
		c.Readiness = "disconnected"
		c.Secrets = nil
	}
	c.Revision++
	c.UpdatedAt = time.Now().UTC()
	if err = s.Repo.Save(ctx, c, revision); err != nil {
		return nil, err
	}
	return c, nil
}
func (s *ChannelConnectionService) ResolveRevision(ctx context.Context, id string, revision int64) (*channelconnection.Snapshot, error) {
	c, err := s.Repo.GetRevision(ctx, id, revision)
	if err != nil {
		return nil, err
	}
	return s.snapshot(c)
}

// SystemProvider selects an explicitly requested platform provider. A BYOC
// snapshot is never eligible for this compatibility route.
func (s *ChannelConnectionService) LegacyProviderSnapshot(ctx context.Context, app, env string, ch notification.Channel, provider string) (*channelconnection.Snapshot, error) {
	if channelconnection.IsRetiredProvider(provider) {
		return nil, channelconnection.ErrProviderRetired
	}
	snap, err := s.LegacySnapshot(ctx, app, env, ch)
	if err != nil {
		return nil, err
	}
	if snap.CredentialSource != "system" || snap.Provider == provider {
		return snap, nil
	}
	system := s.System[notification.Channel(provider+"_"+string(ch))]
	if system == nil {
		return nil, channelconnection.ErrUnconfigured
	}
	snap.Provider = system.Provider
	snap.MSG91 = system.MSG91.Clone()
	snap.AccountID = system.AccountID
	snap.SenderID = system.SenderID
	snap.Credentials = map[string]string{}
	for k, v := range system.Credentials {
		snap.Credentials[k] = v
	}
	return snap, nil
}
