package handlers

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"go.uber.org/zap"
)

type mixedWorkflowService struct{ notification.Service }

func (mixedWorkflowService) Broadcast(context.Context, notification.BroadcastRequest) (*notification.BroadcastResult, error) {
	return &notification.BroadcastResult{Total: 4, Triggered: 1, Rejected: 1, Unknown: 2, Partial: true}, nil
}
func TestBroadcastWorkflowPartialReceipt(t *testing.T) {
	h := NewNotificationHandler(mixedWorkflowService{}, zap.NewNop())
	app := fiber.New()
	app.Post("/broadcast", func(c *fiber.Ctx) error { c.Locals("app_id", "lark"); return h.Broadcast(c) })
	req := httptest.NewRequest("POST", "/broadcast", strings.NewReader(`{"workflow_trigger_id":"print","channel":"email","priority":"normal"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, 202, res.StatusCode)
	var receipt map[string]any
	require.NoError(t, json.NewDecoder(res.Body).Decode(&receipt))
	require.Equal(t, float64(1), receipt["sent"])
	require.Equal(t, float64(4), receipt["total"])
	require.Equal(t, float64(1), receipt["rejected"])
	require.Equal(t, float64(2), receipt["unknown"])
	require.Equal(t, true, receipt["partial"])
	require.Equal(t, false, receipt["retryable"])
}
