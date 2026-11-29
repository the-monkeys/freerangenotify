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

func TestBizLegacyPaymentIdempotencyHTTP(t *testing.T) {
	f := newPortalHTTPFixture(t)
	ctx, logger := context.Background(), zap.NewNop()
	states := bizbillingrepo.NewLifecycleStateRepo(f.es)
	err := states.Mutate(ctx, f.appID, func(state *bizbilling.LifecycleState) error {
		*state = bizbilling.DefaultLifecycleState(f.appID)
		return nil
	})
	require.NoError(t, err)
	gate := services.NewBizLifecycleGate(states)
	f.operations.SetLifecycleGate(gate)
	f.lifecycle.SetLifecycleGate(gate)
	stores := bizbillingrepo.NewStores(f.es, logger)
	invoice := &bizbilling.BizInvoice{ID: "http-invoice-" + f.userID, AppID: f.appID, UserID: f.userID, Currency: "INR", Status: bizbilling.InvoiceStatusOpen, TotalPaisa: 1000, AmountDuePaisa: 1000}
	require.NoError(t, stores.Invoices.Create(ctx, invoice.ID, invoice))
	t.Cleanup(func() {
		query := fmt.Sprintf(`{"query":{"term":{"app_id":%q}}}`, f.appID)
		response, err := f.es.DeleteByQuery([]string{"users", "frn_biz_configs", "frn_biz_invoices", "frn_biz_payments", bizbillingrepo.NotificationOutboxIndex, bizbillingrepo.LifecycleStateIndex, bizbillingrepo.GatewayConnectionIndex}, strings.NewReader(query), f.es.DeleteByQuery.WithRefresh(true))
		require.NoError(t, err)
		defer response.Body.Close()
		require.False(t, response.IsError())
	})
	h := NewBizBillingHandler(BizBillingServices{Lifecycle: f.lifecycle}, logger)
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", f.appID); c.Locals("user_id", "cashier"); return c.Next() })
	app.Post("/invoices/:id/payments", h.GuardMutations, h.RecordPayment)
	request := func(key, body string, status int) map[string]any {
		req := httptest.NewRequest("POST", "/invoices/"+invoice.ID+"/payments", strings.NewReader(body))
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
	body := `{"amount_paisa":100,"method":"cash","reference":"RECEIPT-101"}`
	first := request("same-receipt", body, 201)
	require.Equal(t, first, request("same-receipt", body, 201))
	conflict := request("same-receipt", `{"amount_paisa":101,"method":"cash"}`, 409)
	require.Equal(t, "BILLING_IDEMPOTENCY_CONFLICT", conflict["code"])
	request(strings.Repeat("k", 201), body, 400)
	request("", body, 201)
	request("", body, 201)
	stored, err := stores.Invoices.Get(ctx, invoice.ID)
	require.NoError(t, err)
	require.Equal(t, int64(300), stored.AmountPaidPaisa)
	require.Equal(t, int64(700), stored.AmountDuePaisa)
	state, err := states.Load(ctx, f.appID)
	require.NoError(t, err)
	require.Equal(t, 1, state.LifecycleVersion, "recording a retry must not upgrade or migrate a legacy application")
}
