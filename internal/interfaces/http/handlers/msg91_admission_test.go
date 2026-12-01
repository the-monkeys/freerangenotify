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
	"go.uber.org/zap"
)

type msg91DeniedNotification struct{ notification.Service }

func (*msg91DeniedNotification) Send(context.Context, notification.SendRequest) (*notification.Notification, error) {
	return nil, &notification.AdmissionError{Message: "phone_verification_required", Cause: fmt.Errorf("private owner account detail")}
}
func TestMSG91OwnerAdmissionRejectionIsClientErrorOverHTTP(t *testing.T) {
	h := NewNotificationHandler(&msg91DeniedNotification{}, zap.NewNop())
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", "a"); return c.Next() })
	app.Post("/send", h.Send)
	req := httptest.NewRequest("POST", "/send", strings.NewReader(`{"user_id":"u","channel":"sms","priority":"high","body":"Hello"}`))
	req.Header.Set("Content-Type", "application/json")
	response, err := app.Test(req)
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, 400, response.StatusCode)
	raw, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.Contains(t, string(raw), "phone_verification_required")
	require.NotContains(t, string(raw), "private owner account detail")
}
