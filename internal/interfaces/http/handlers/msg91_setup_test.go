package handlers

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/config"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
)

func TestMSG91SetupViewReloadsMappingsWithoutSecrets(t *testing.T) {
	for _, actor := range []string{"owner", "editor", "viewer"} {
		t.Run(actor, func(t *testing.T) {
			cfg := &channelconnection.MSG91ConnectionConfig{Templates: []channelconnection.MSG91TemplateBinding{{Purpose: "sms", FRNTemplateID: "frn-a", TemplateID: "flow-a", Body: "##NAME## ##Name##", Variables: map[string]string{"NAME": "name", "Name": "nickname"}}}}
			stored := &onboardingConnections{row: &channelconnection.Connection{ID: channelconnection.ID("a", "default", "sms"), AppID: "a", Channel: "sms", Provider: "msg91", CredentialSource: "byoc", Revision: 2, Readiness: "ready", MSG91: cfg, Secrets: map[string]channelconnection.EncryptedSecret{"authkey": {Ciphertext: "private-encrypted-value"}}}}
			h := &ChannelConnectionHandler{Members: overviewMembers{}, Service: &services.ChannelConnectionService{WritesEnabled: true, Repo: stored, Apps: &channelAppRepo{apps: []*application.Application{{AppID: "a", AdminUserID: "owner"}}}}}
			f := fiber.New()
			f.Use(func(c *fiber.Ctx) error { c.Locals("user_id", actor); return c.Next() })
			f.Get("/apps/:id/:channel", h.Get)
			resp, err := f.Test(httptest.NewRequest("GET", "/apps/a/sms", nil))
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, 200, resp.StatusCode)
			raw, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NotContains(t, string(raw), "private-encrypted-value")
			var body struct {
				Data struct {
					MSG91      *channelconnection.MSG91ConnectionConfig `json:"msg91"`
					Writes     bool                                     `json:"writes_enabled"`
					Configured map[string]bool                          `json:"secret_configured"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(raw, &body))
			require.Equal(t, cfg, body.Data.MSG91)
			require.Equal(t, true, body.Data.Configured["authkey"])
			require.Equal(t, actor == "owner", body.Data.Writes)
		})
	}
}

func TestMSG91SetupCapabilitiesOfferMSG91AndNeverExposeCredentials(t *testing.T) {
	cfg := &config.Config{}
	cfg.Providers.MSG91.AuthKey = "private-operator-authkey"
	h := &ChannelCapabilitiesHandler{Config: cfg}
	f := fiber.New()
	f.Get("/", h.Get)
	resp, err := f.Test(httptest.NewRequest("GET", "/", nil))
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "private-operator-authkey")
	var body struct {
		Data struct {
			SMS struct {
				Providers []string `json:"providers"`
			} `json:"sms"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &body))
	require.Contains(t, body.Data.SMS.Providers, "msg91")
	require.NotContains(t, body.Data.SMS.Providers, "twilio")
}
