package dto

import (
	"encoding/json"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"strings"
	"testing"
)

func TestChannelSettingsSecrets(t *testing.T) {
	app := &application.Application{APIKey: "fixture-master-key", Settings: application.Settings{
		WhatsApp:        &application.WhatsAppAppConfig{AuthToken: "fixture-wa-token", MetaAccessToken: "fixture-meta-token"},
		SMS:             &application.SMSAppConfig{AuthToken: "fixture-sms-token"},
		EmailConfig:     &application.EmailConfig{SMTP: &application.SMTPConfig{Password: "fixture-smtp-password"}},
		CustomProviders: []application.CustomProviderConfig{{SigningKey: "fixture-signing", Headers: map[string]string{"Authorization": "fixture-header"}, WebhookURL: "https://example.com/fixture-url-token?q=fixture-query"}},
	}}
	out, _ := json.Marshal(ToApplicationResponse(app))
	for _, secret := range []string{"fixture-master-key", "fixture-wa-token", "fixture-meta-token", "fixture-sms-token", "fixture-smtp-password", "fixture-signing", "fixture-header", "fixture-url-token", "fixture-query"} {
		if strings.Contains(string(out), secret) {
			t.Errorf("ordinary response exposed %s", secret)
		}
	}
	if app.Settings.WhatsApp.AuthToken != "fixture-wa-token" || app.Settings.CustomProviders[0].Headers["Authorization"] != "fixture-header" {
		t.Fatal("response mutated stored credentials")
	}
}

func TestChannelSettingsSecretsProviderRoundTrip(t *testing.T) {
	old := application.Settings{CustomProviders: []application.CustomProviderConfig{{ProviderID: "p", Name: "fixture", SigningKey: "fixture-key", Headers: map[string]string{"Authorization": "fixture-header"}, WebhookURL: "https://example.test/private?key=value"}}}
	next := ToSafeApplicationSettings(old).Settings
	merged, err := PreserveSettingsSecrets(old, next, nil)
	if err != nil || merged.CustomProviders[0].SigningKey != "fixture-key" || merged.CustomProviders[0].Headers["Authorization"] != "fixture-header" || merged.CustomProviders[0].WebhookURL != old.CustomProviders[0].WebhookURL {
		t.Fatal("safe response round-trip erased provider credentials")
	}
}
func TestChannelSettingsNestedSMTPAndHeaders(t *testing.T) {
	old := application.Settings{EmailConfig: &application.EmailConfig{ProviderType: "smtp", SMTP: &application.SMTPConfig{Host: "smtp.example.test", Port: 587, Username: "fixture-user", Password: "fixture-password", FromEmail: "sender@example.test"}}, ValidationConfig: &application.ValidationConfig{Method: "GET", TokenPlacement: "header", StaticHeaders: map[string]string{"Authorization": "fixture-auth", "X-Feature": "old"}}}
	next, err := MergeSettingsPatch(old, []byte(`{"email_config":{"smtp":{"port":2525}},"validation_config":{"static_headers":{"X-Feature":"next"}}}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if next.EmailConfig.ProviderType != "smtp" || next.EmailConfig.SMTP.Host != old.EmailConfig.SMTP.Host || next.EmailConfig.SMTP.Username != "fixture-user" || next.EmailConfig.SMTP.Password != "fixture-password" || next.EmailConfig.SMTP.Port != 2525 || next.ValidationConfig.StaticHeaders["Authorization"] != "fixture-auth" || next.ValidationConfig.StaticHeaders["X-Feature"] != "next" || next.ValidationConfig.Method != "GET" {
		t.Fatal("nested SMTP/header patch lost existing configuration")
	}
}

func TestInboundEventMappingPatch(t *testing.T) {
	old := application.Settings{InboundWebhookConfig: &application.InboundWebhookConfig{Secret: "retained", EventMapping: map[string]string{"reading.reserved": "remind", "reading.updated": "confirm"}}}
	for _, tc := range []struct {
		name, raw string
		want      map[string]string
	}{
		{"unrelated", `{"enable_analytics":true}`, old.InboundWebhookConfig.EventMapping},
		{"legacy merge", `{"inbound_webhook_config":{"event_mapping":{"reading.updated":"new"}}}`, map[string]string{"reading.reserved": "remind", "reading.updated": "new"}},
		{"legacy empty", `{"inbound_webhook_config":{"event_mapping":{}}}`, old.InboundWebhookConfig.EventMapping},
		{"remove one", `{"inbound_webhook_config":{"event_mapping":{"reading.updated":null}}}`, map[string]string{"reading.reserved": "remind"}},
		{"remove all", `{"inbound_webhook_config":{"secret":"","event_mapping":{"reading.reserved":null,"reading.updated":null}}}`, map[string]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next, err := MergeSettingsPatch(old, []byte(tc.raw), nil)
			if err != nil {
				t.Fatal(err)
			}
			cfg := next.InboundWebhookConfig
			if cfg == nil || cfg.Secret != "retained" || len(cfg.EventMapping) != len(tc.want) {
				t.Fatal("unexpected mapping count or secret changed")
			}
			for key, trigger := range tc.want {
				if cfg.EventMapping[key] != trigger {
					t.Fatalf("lost mapping %q", key)
				}
			}
			if len(old.InboundWebhookConfig.EventMapping) != 2 {
				t.Fatal("mutated input")
			}
		})
	}
}
