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
	"github.com/the-monkeys/freerangenotify/internal/testutil"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	"go.uber.org/zap"
)

func TestBizLegacyInvoiceIdempotencyHTTP(t *testing.T) {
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
	require.NoError(t, stores.Invoices.Refresh(ctx))
	_, before, err := stores.Invoices.Find(ctx, bizbillingrepo.NewQuery(f.appID).Body("created_at", 100, 0))
	require.NoError(t, err)
	t.Cleanup(func() {
		testutil.CleanupBizDocuments(t, f.es, f.appID, "users", "frn_biz_configs", "frn_biz_invoices", "frn_biz_payments", bizbillingrepo.NotificationOutboxIndex, bizbillingrepo.LifecycleStateIndex, bizbillingrepo.GatewayConnectionIndex)
	})
	h := NewBizBillingHandler(BizBillingServices{Lifecycle: f.lifecycle}, logger)
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", f.appID); c.Locals("user_id", "cashier"); return c.Next() })
	app.Post("/invoices", h.GuardMutations, h.CreateInvoice)
	request := func(key, body string, status int) map[string]any {
		req := httptest.NewRequest("POST", "/invoices", strings.NewReader(body))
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
	body := fmt.Sprintf(`{"user_id":%q,"currency":"INR","line_items":[{"description":"Cotton shirt","quantity":1,"unit_price":1000}],"notes":"Counter sale","metadata":{"order_reference":"HTTP-104"}}`, f.userID)
	first := request("same-invoice", body, 201)
	require.Equal(t, first, request("same-invoice", body, 201))
	conflict := request("same-invoice", strings.Replace(body, "Counter sale", "Another sale", 1), 409)
	require.Equal(t, "BILLING_IDEMPOTENCY_CONFLICT", conflict["code"])
	request(strings.Repeat("k", 201), body, 400)
	request("", body, 201)
	request("", body, 201)
	require.NoError(t, stores.Invoices.Refresh(ctx))
	_, count, err := stores.Invoices.Find(ctx, bizbillingrepo.NewQuery(f.appID).Body("created_at", 100, 0))
	require.NoError(t, err)
	require.Equal(t, before+3, count)
}
