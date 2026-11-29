package services

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/bizbillingrepo"
)

func legacyInvoiceRequest(scope bizbilling.Scope) *bizbilling.CreateInvoiceRequest {
	return &bizbilling.CreateInvoiceRequest{UserID: scope.UserID, Currency: scope.Currency, LineItems: []bizbilling.InvoiceLineItem{{Description: "Cotton shirt", Quantity: 1, UnitPrice: 10000}}, Notes: "Counter sale", Metadata: map[string]interface{}{"order_reference": "STORE-104"}}
}

func requireLegacyInvoiceCount(t *testing.T, stores *bizbillingrepo.Stores, appID string, expected int64) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, stores.Invoices.Refresh(ctx))
	_, count, err := stores.Invoices.Find(ctx, bizbillingrepo.NewQuery(appID).Body("created_at", 100, 0))
	require.NoError(t, err)
	require.Equal(t, expected, count)
}

func TestBizLegacyInvoiceRetry(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "counter-invoice")
	req := legacyInvoiceRequest(scope)
	first, err := svc.CreateOneTimeInvoice(ctx, scope.AppID, req)
	require.NoError(t, err)
	copy := *svc
	replay, err := copy.CreateOneTimeInvoice(ctx, scope.AppID, req)
	require.NoError(t, err)
	require.Equal(t, first, replay)
	require.Equal(t, "Counter sale", replay.Notes)
	require.Equal(t, "STORE-104", replay.Metadata["order_reference"])
	requireLegacyInvoiceCount(t, stores, scope.AppID, 1)
}

func TestBizLegacyInvoiceConcurrentRetry(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "parallel-invoice")
	var wg sync.WaitGroup
	results, errs := make([]*bizbilling.BizInvoice, 4), make([]error, 4)
	for n := range results {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			results[n], errs[n] = svc.CreateOneTimeInvoice(ctx, scope.AppID, legacyInvoiceRequest(scope))
		}(n)
	}
	wg.Wait()
	for n := range results {
		require.NoError(t, errs[n])
		require.Equal(t, results[0], results[n])
	}
	requireLegacyInvoiceCount(t, stores, scope.AppID, 1)
}

func TestBizLegacyInvoiceLostWriteResponse(t *testing.T) {
	fault := &lostBillingResponse{match: func(r *http.Request, _ []byte) bool {
		return r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/frn_biz_invoices/")
	}}
	svc, stores, scope := legacyPaymentFixture(t, fault)
	ctx := WithBizOperationKey(context.Background(), "interrupted-invoice")
	fault.armed.Store(true)
	_, err := svc.CreateOneTimeInvoice(ctx, scope.AppID, legacyInvoiceRequest(scope))
	require.Error(t, err)
	require.False(t, fault.armed.Load())
	replay, err := svc.CreateOneTimeInvoice(ctx, scope.AppID, legacyInvoiceRequest(scope))
	require.NoError(t, err)
	require.Equal(t, "Counter sale", replay.Notes)
	require.Equal(t, "STORE-104", replay.Metadata["order_reference"])
	requireLegacyInvoiceCount(t, stores, scope.AppID, 1)
}

func TestBizLegacyInvoiceKeyConflict(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "fixed-invoice-intent")
	_, err := svc.CreateOneTimeInvoice(ctx, scope.AppID, legacyInvoiceRequest(scope))
	require.NoError(t, err)
	changed := legacyInvoiceRequest(scope)
	changed.Notes = "Different sale"
	_, err = svc.CreateOneTimeInvoice(ctx, scope.AppID, changed)
	require.ErrorIs(t, err, bizbilling.ErrIdempotencyConflict)
	requireLegacyInvoiceCount(t, stores, scope.AppID, 1)
}

func TestBizLegacyInvoicePreservesLaterEditsAndCutover(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "invoice-before-cutover")
	first, err := svc.CreateOneTimeInvoice(ctx, scope.AppID, legacyInvoiceRequest(scope))
	require.NoError(t, err)
	newNotes := "Staff corrected the delivery instructions"
	_, err = svc.UpdateDraftInvoice(context.Background(), scope.AppID, first.ID, &bizbilling.UpdateInvoiceRequest{Notes: &newNotes})
	require.NoError(t, err)
	replay, err := svc.CreateOneTimeInvoice(ctx, scope.AppID, legacyInvoiceRequest(scope))
	require.NoError(t, err)
	require.Equal(t, first, replay)
	state := bizbilling.DefaultLifecycleState(scope.AppID)
	state.LifecycleVersion, state.Status, state.PrimaryCurrency = 2, "active", scope.Currency
	gate := NewBizLifecycleGate(&gateMemoryStore{states: map[string]bizbilling.LifecycleState{scope.AppID: state}})
	svc.SetLifecycleGate(gate)
	svc.operations.SetLifecycleGate(gate)
	replay, err = svc.CreateOneTimeInvoice(ctx, scope.AppID, legacyInvoiceRequest(scope))
	require.NoError(t, err)
	require.Equal(t, first, replay)
	stored, err := stores.Invoices.Get(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, newNotes, stored.Notes)
	requireLegacyInvoiceCount(t, stores, scope.AppID, 1)
}

func TestBizLegacyInvoiceIndependentActions(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationActor(WithBizOperationKey(context.Background(), "invoice"), "cashier-one")
	first, err := svc.CreateOneTimeInvoice(ctx, scope.AppID, legacyInvoiceRequest(scope))
	require.NoError(t, err)
	other, err := svc.CreateOneTimeInvoice(WithBizOperationActor(ctx, "cashier-two"), scope.AppID, legacyInvoiceRequest(scope))
	require.NoError(t, err)
	require.NotEqual(t, first.ID, other.ID)
	for range 2 {
		_, err = svc.CreateOneTimeInvoice(context.Background(), scope.AppID, legacyInvoiceRequest(scope))
		require.NoError(t, err)
	}
	requireLegacyInvoiceCount(t, stores, scope.AppID, 4)
	secondSvc, secondStores, secondScope := legacyPaymentFixture(t)
	separate, err := secondSvc.CreateOneTimeInvoice(ctx, secondScope.AppID, legacyInvoiceRequest(secondScope))
	require.NoError(t, err)
	require.NotEqual(t, first.ID, separate.ID)
	requireLegacyInvoiceCount(t, secondStores, secondScope.AppID, 1)
}
