package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/middleware"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	"go.uber.org/zap"
)

type retiredValidationConnections struct {
	*onboardingConnections
	saves, revisionReads int
}

func (r *retiredValidationConnections) GetRevision(ctx context.Context, id string, revision int64) (*channelconnection.Connection, error) {
	r.revisionReads++
	return r.onboardingConnections.GetRevision(ctx, id, revision)
}
func (r *retiredValidationConnections) Save(ctx context.Context, row *channelconnection.Connection, expected int64) error {
	r.saves++
	return r.onboardingConnections.Save(ctx, row, expected)
}

func TestMSG91RetiredValidationCannotRewriteConnectionHistory(t *testing.T) {
	for _, tc := range []struct {
		channel  notification.Channel
		provider string
	}{{notification.ChannelSMS, "twilio"}, {notification.ChannelWhatsApp, "twilio"}, {notification.ChannelWhatsApp, "whatsapp"}} {
		t.Run(string(tc.channel)+"/"+tc.provider, func(t *testing.T) {
			row := &channelconnection.Connection{ID: channelconnection.ID("a", "default", tc.channel), AppID: "a", EnvironmentID: "default", Channel: tc.channel, Provider: tc.provider, CredentialSource: "byoc", AccountID: "preserved-account", SenderID: "preserved-sender", Revision: 3, Readiness: "ready", Facts: map[string]string{"historical": "preserve"}}
			before, err := json.Marshal(row)
			require.NoError(t, err)
			repo := &retiredValidationConnections{onboardingConnections: &onboardingConnections{row: row}}
			h := &ChannelConnectionHandler{Service: &services.ChannelConnectionService{WritesEnabled: true, Repo: repo, Apps: &channelAppRepo{apps: []*application.Application{{AppID: "a", AdminUserID: "owner"}}}}, Validator: &services.ConnectionValidator{}}
			f := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler(zap.NewNop())})
			f.Post("/apps/:id/:channel", func(c *fiber.Ctx) error { c.Locals("user_id", "owner"); return h.Validate(c) })
			req := httptest.NewRequest("POST", "/apps/a/"+string(tc.channel), strings.NewReader(`{"revision":3}`))
			req.Header.Set("Content-Type", "application/json")
			res, err := f.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, 400, res.StatusCode)
			raw, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			require.Contains(t, string(raw), "provider_retired")
			require.Zero(t, repo.saves)
			require.Zero(t, repo.revisionReads, "retired credentials must not be resolved")
			after, err := json.Marshal(repo.row)
			require.NoError(t, err)
			require.JSONEq(t, string(before), string(after))
		})
	}
}
