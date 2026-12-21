package handlers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"go.uber.org/zap"
)

type inboundReaderLookup struct {
	usecases.UserService
	by     string
	stored *user.User
	seen   string
}

func (r *inboundReaderLookup) lookup(ctx context.Context, by string) (*user.User, error) {
	if r.by != by {
		return nil, nil
	}
	r.seen = channelconnection.EnvironmentID(ctx)
	return r.stored, nil
}
func (r *inboundReaderLookup) GetByID(ctx context.Context, _ string) (*user.User, error) {
	return r.lookup(ctx, "id")
}
func (r *inboundReaderLookup) GetByExternalID(ctx context.Context, _, _ string) (*user.User, error) {
	return r.lookup(ctx, "external")
}
func (r *inboundReaderLookup) GetByEmail(ctx context.Context, _, _ string) (*user.User, error) {
	return r.lookup(ctx, "email")
}

func TestInboundWorkflowSubscriberScope(t *testing.T) {
	for _, by := range []string{"id", "external", "email"} {
		for _, tc := range []struct {
			name, app, env, scope string
			want                  int
		}{
			{"legacy", "willow", "", "default", 202}, {"named", "willow", "dev", "dev", 202},
			{"wrong app", "cedar", "dev", "dev", 404}, {"wrong scope", "willow", "", "dev", 404},
			{"default cannot use dev", "willow", "dev", "default", 404},
		} {
			t.Run(by+"/"+tc.name, func(t *testing.T) {
				apps := &overviewService{}
				apps.app.Settings.InboundWebhookConfig = &application.InboundWebhookConfig{EventMapping: map[string]string{"reading": "test-reading"}}
				users := &inboundReaderLookup{by: by, stored: &user.User{AppID: tc.app, EnvironmentID: tc.env, UserID: workflowReaderID}}
				runs := &readerTrigger{}
				handler := NewInboundWebhookHandler(apps, users, runs, zap.NewNop())
				app := fiber.New()
				app.Post("/incoming", func(c *fiber.Ctx) error {
					c.Locals("app_id", "willow")
					c.Locals("environment_id", tc.scope)
					return handler.Receive(c)
				})
				req := httptest.NewRequest(http.MethodPost, "/incoming", strings.NewReader(`{"event":"reading","user_id":"reader"}`))
				req.Header.Set("Content-Type", "application/json")
				res, err := app.Test(req)
				require.NoError(t, err)
				defer res.Body.Close()
				require.Equal(t, tc.want, res.StatusCode)
				require.Equal(t, tc.scope, users.seen)
				if tc.want == 202 {
					require.Equal(t, []string{workflowReaderID}, runs.users)
				} else {
					require.Empty(t, runs.users)
				}
			})
		}
	}
}

func TestInboundWorkflowSignedBody(t *testing.T) {
	const secret = "isolated-fixture"
	const body = `{"event": "reading", "user_id": "reader"}`
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	digest := hex.EncodeToString(mac.Sum(nil))
	for _, tc := range []struct {
		name, signature, raw string
		want                 int
	}{
		{"legacy bare", digest, body, 202},
		{"documented", "sha256=" + digest, body, 202},
		{"mixed prefix", "SHA256=" + digest, body, 202},
		{"empty", "", body, 401},
		{"empty digest", "sha256=", body, 401},
		{"body changed", "sha256=" + digest, body + " ", 401},
		{"malformed", "sha256==" + digest, body, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apps := &overviewService{}
			apps.app.Settings.InboundWebhookConfig = &application.InboundWebhookConfig{Secret: secret, EventMapping: map[string]string{"reading": "test-reading"}}
			users := &inboundReaderLookup{by: "id", stored: &user.User{AppID: "willow", UserID: workflowReaderID}}
			runs := &readerTrigger{}
			handler := NewInboundWebhookHandler(apps, users, runs, zap.NewNop())
			app := fiber.New()
			app.Post("/incoming", func(c *fiber.Ctx) error {
				c.Locals("app_id", "willow")
				return handler.Receive(c)
			})
			req := httptest.NewRequest(http.MethodPost, "/incoming", strings.NewReader(tc.raw))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Webhook-Signature", tc.signature)
			res, err := app.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, tc.want, res.StatusCode)
			if tc.want == 202 {
				require.Equal(t, []string{workflowReaderID}, runs.users)
			} else {
				require.Empty(t, runs.users)
				require.Empty(t, users.seen)
			}
		})
	}
}
