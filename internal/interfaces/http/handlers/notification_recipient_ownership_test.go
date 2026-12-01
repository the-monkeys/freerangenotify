package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

type recipientScopeUsers struct {
	user.Repository
	lookupError error
}

func (r *recipientScopeUsers) GetByID(context.Context, string) (*user.User, error) {
	if r.lookupError != nil {
		return nil, r.lookupError
	}
	return &user.User{UserID: "00000000-0000-4000-8000-000000000001", AppID: "foreign-app", Email: "private@example.test"}, nil
}
func (r *recipientScopeUsers) GetByExternalID(context.Context, string, string) (*user.User, error) {
	if r.lookupError != nil {
		return nil, r.lookupError
	}
	return nil, fmt.Errorf("not found")
}

type recipientScopeTemplates struct{ template.Repository }

func (*recipientScopeTemplates) GetByAppAndName(context.Context, string, string, string) (*template.Template, error) {
	return &template.Template{ID: "owned-template", AppID: "app-a", Channel: "email", Body: "Hello"}, nil
}

type recipientScopeSender struct {
	notification.Service
	calls int
}

func (s *recipientScopeSender) Send(context.Context, notification.SendRequest) (*notification.Notification, error) {
	s.calls++
	return &notification.Notification{NotificationID: "accepted", Status: notification.StatusPending}, nil
}

func TestNotificationRecipientOwnershipQuickSendClassifiesRejectionsWithoutDispatch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cause  error
		status int
	}{{"foreign", nil, 404}, {"outage", fmt.Errorf("database unavailable private@example.test"), 500}, {"canceled", context.Canceled, 500}} {
		t.Run(tc.name, func(t *testing.T) {
			sender := &recipientScopeSender{}
			service := usecases.NewQuickSendService(sender, &recipientScopeUsers{lookupError: tc.cause}, &recipientScopeTemplates{}, nil, zap.NewNop())
			h := NewQuickSendHandler(service, validator.New(), zap.NewNop())
			f := fiber.New()
			f.Post("/", func(c *fiber.Ctx) error { c.Locals("app_id", "app-a"); return h.Send(c) })
			req := httptest.NewRequest("POST", "/", strings.NewReader(`{"to":"00000000-0000-4000-8000-000000000001","template":"owned-template"}`))
			req.Header.Set("Content-Type", "application/json")
			res, err := f.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, tc.status, res.StatusCode)
			raw, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			require.NotContains(t, string(raw), "private@example.test")
			require.Zero(t, sender.calls)
		})
	}
}
