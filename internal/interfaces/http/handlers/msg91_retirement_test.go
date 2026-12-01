package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	"io"
	"net/http/httptest"
	"testing"
)

func TestMSG91RetirementHistoricalSMSReadOverHTTP(t *testing.T) {
	apps := &channelAppRepo{apps: []*application.Application{{AppID: "a", AdminUserID: "owner", Settings: application.Settings{SMS: &application.SMSAppConfig{AccountSID: "historical-account", AuthToken: "historical-secret", FromNumber: "+12345678901"}}}}}
	h := &ChannelConnectionHandler{Service: &services.ChannelConnectionService{Apps: apps, Repo: &onboardingConnections{}}}
	f := fiber.New()
	f.Use(func(c *fiber.Ctx) error { c.Locals("user_id", "owner"); return c.Next() })
	f.Get("/apps/:id/:channel", h.Get)
	resp, err := f.Test(httptest.NewRequest("GET", "/apps/a/sms", nil))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Contains(t, string(raw), "historical-account")
	require.Contains(t, string(raw), "retired")
	require.NotContains(t, string(raw), "historical-secret")
}

func assertRetiredCallback(t *testing.T, handler func(*fiber.Ctx) error) {
	t.Helper()
	f := fiber.New()
	f.Post("/", handler)
	res, err := f.Test(httptest.NewRequest("POST", "/", nil))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, 410, res.StatusCode)
}

func TestMSG91RetirementRemoteTemplateOperationsReturnGone(t *testing.T) {
	h := &TwilioTemplateHandler{}
	for _, operation := range []func(*fiber.Ctx) error{h.CreateTemplate, h.ListTemplates, h.GetTemplate, h.UpdateTemplate, h.DeleteTemplate, h.SubmitApproval, h.GetApprovalStatus, h.SyncTemplate, h.PreviewTemplate} {
		app := fiber.New()
		app.All("/", operation)
		resp, err := app.Test(httptest.NewRequest("POST", "/", nil))
		require.NoError(t, err)
		require.Equal(t, 410, resp.StatusCode)
		resp.Body.Close()
	}
}
