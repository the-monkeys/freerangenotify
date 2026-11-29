package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/bizbillingrepo"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	"go.uber.org/zap"
)

func TestBizLegacyRefundIdempotencyHTTP(t *testing.T) {
	f := newPortalHTTPFixture(t)
	ctx, logger := context.Background(), zap.NewNop()
	states := bizbillingrepo.NewLifecycleStateRepo(f.es)
	require.NoError(t, states.Mutate(ctx, f.appID, func(state *bizbilling.LifecycleState) error {
		*state = bizbilling.DefaultLifecycleState(f.appID)
		return nil
	}))
	gate := services.NewBizLifecycleGate(states)
	f.lifecycle.SetLifecycleGate(gate)
	f.operations.SetLifecycleGate(gate)
	stores := bizbillingrepo.NewStores(f.es, logger)
	payment := &bizbilling.BizPayment{ID: "http-refund-" + f.userID, AppID: f.appID, UserID: f.userID, Currency: "INR", Status: bizbilling.PaymentStatusSuccess, AmountPaisa: 1000, Method: "cash"}
	require.NoError(t, stores.Payments.Create(ctx, payment.ID, payment))
	t.Cleanup(func() {
		query := fmt.Sprintf(`{"query":{"term":{"app_id":%q}}}`, f.appID)
		response, err := f.es.DeleteByQuery([]string{"frn_biz_payments", bizbillingrepo.NotificationOutboxIndex, bizbillingrepo.LifecycleStateIndex}, strings.NewReader(query), f.es.DeleteByQuery.WithRefresh(true), f.es.DeleteByQuery.WithConflicts("proceed"))
		require.NoError(t, err)
		defer response.Body.Close()
		require.False(t, response.IsError())
	})
	h := NewBizBillingHandler(BizBillingServices{Lifecycle: f.lifecycle}, logger)
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", f.appID); c.Locals("user_id", "cashier"); return c.Next() })
	app.Post("/payments/:id/refund", h.GuardMutations, h.RefundPayment)
	request := func(key, body string, status int) map[string]any {
		req := httptest.NewRequest("POST", "/payments/"+payment.ID+"/refund", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		response, err := app.Test(req, 30000)
		require.NoError(t, err)
		defer response.Body.Close()
		var payload map[string]any
		require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
		require.Equal(t, status, response.StatusCode, payload)
		return payload
	}
	body := `{"amount_paisa":100,"reason":"Returned item"}`
	first := request("same-refund", body, 200)
	require.Equal(t, first, request("same-refund", body, 200))
	conflict := request("same-refund", `{"amount_paisa":101}`, 409)
	require.Equal(t, "BILLING_IDEMPOTENCY_CONFLICT", conflict["code"])
	request(strings.Repeat("k", 201), body, 400)
	request("", body, 200)
	request("", body, 200)
	stored, err := stores.Payments.Get(ctx, payment.ID)
	require.NoError(t, err)
	require.EqualValues(t, 300, stored.RefundedPaisa)
}
