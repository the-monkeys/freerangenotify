package services

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/bizbillingrepo"
	"go.uber.org/zap"
)

func legacyRefundFixture(t *testing.T, faults ...*lostBillingResponse) (*BizLifecycleService, *bizbillingrepo.Stores, bizbilling.Scope, *bizbilling.BizPayment) {
	t.Helper()
	svc, stores, scope := legacyPaymentFixture(t, faults...)
	invoice := legacyPaymentInvoice(t, stores, scope, 1000)
	payment, err := svc.RecordPayment(WithBizOperationKey(context.Background(), "received"), scope.AppID, invoice.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 1000})
	require.NoError(t, err)
	return svc, stores, scope, payment
}

func TestBizLegacyRefundRetry(t *testing.T) {
	for _, amount := range []int64{0, 100} {
		name := "partial"
		if amount == 0 {
			name = "full"
		}
		t.Run(name, func(t *testing.T) {
			svc, stores, scope, payment := legacyRefundFixture(t)
			ctx := WithBizOperationKey(context.Background(), "refund-receipt")
			req := &bizbilling.RefundPaymentRequest{AmountPaisa: amount, Reason: "Returned item"}
			first, err := svc.RefundPayment(ctx, scope.AppID, payment.ID, req)
			require.NoError(t, err)
			copy := *svc
			replay, err := copy.RefundPayment(ctx, scope.AppID, payment.ID, req)
			require.NoError(t, err)
			require.Equal(t, first, replay)
			stored, err := stores.Payments.Get(ctx, payment.ID)
			require.NoError(t, err)
			require.Equal(t, first.RefundedPaisa, stored.RefundedPaisa)
			changed := *req
			changed.Reason = "Another return"
			_, err = svc.RefundPayment(ctx, scope.AppID, payment.ID, &changed)
			require.ErrorIs(t, err, bizbilling.ErrIdempotencyConflict)
		})
	}
}

func TestBizLegacyRefundConcurrentRetry(t *testing.T) {
	svc, stores, scope, payment := legacyRefundFixture(t)
	ctx := WithBizOperationKey(context.Background(), "parallel-refund")
	var wg sync.WaitGroup
	results, errs := make([]*bizbilling.BizPayment, 4), make([]error, 4)
	for n := range results {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			results[n], errs[n] = svc.RefundPayment(ctx, scope.AppID, payment.ID, &bizbilling.RefundPaymentRequest{AmountPaisa: 100, Reason: "Returned item"})
		}(n)
	}
	wg.Wait()
	for n := range results {
		require.NoError(t, errs[n])
		require.Equal(t, results[0], results[n])
	}
	stored, err := stores.Payments.Get(ctx, payment.ID)
	require.NoError(t, err)
	require.Equal(t, int64(100), stored.RefundedPaisa)
}

func TestBizLegacyRefundLostWriteResponse(t *testing.T) {
	for _, index := range []string{"frn_biz_payments", bizbillingrepo.NotificationOutboxIndex} {
		t.Run(index, func(t *testing.T) {
			fault := &lostBillingResponse{match: func(r *http.Request, _ []byte) bool {
				return r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/"+index+"/")
			}}
			svc, stores, scope, payment := legacyRefundFixture(t, fault)
			ctx := WithBizOperationKey(context.Background(), "lost-refund-response")
			req := &bizbilling.RefundPaymentRequest{AmountPaisa: 100, Reason: "Returned item"}
			fault.armed.Store(true)
			_, err := svc.RefundPayment(ctx, scope.AppID, payment.ID, req)
			require.Error(t, err)
			replay, err := svc.RefundPayment(ctx, scope.AppID, payment.ID, req)
			require.NoError(t, err)
			require.Equal(t, int64(100), replay.RefundedPaisa)
			stored, err := stores.Payments.Get(ctx, payment.ID)
			require.NoError(t, err)
			require.Equal(t, int64(100), stored.RefundedPaisa)
		})
	}
}

func TestBizLegacyRefundDistinctActions(t *testing.T) {
	svc, stores, scope, payment := legacyRefundFixture(t)
	ctx := context.Background()
	req := &bizbilling.RefundPaymentRequest{AmountPaisa: 100, Reason: "Returned item"}
	firstCtx := WithBizOperationActor(WithBizOperationKey(ctx, "refund"), "cashier-one")
	first, err := svc.RefundPayment(firstCtx, scope.AppID, payment.ID, req)
	require.NoError(t, err)
	_, err = svc.RefundPayment(WithBizOperationActor(firstCtx, "cashier-two"), scope.AppID, payment.ID, req)
	require.NoError(t, err)
	for range 2 {
		_, err = svc.RefundPayment(ctx, scope.AppID, payment.ID, req)
		require.NoError(t, err)
	}
	stored, err := stores.Payments.Get(ctx, payment.ID)
	require.NoError(t, err)
	require.Equal(t, int64(400), stored.RefundedPaisa)
	replay, err := svc.RefundPayment(firstCtx, scope.AppID, payment.ID, req)
	require.NoError(t, err)
	require.Equal(t, first, replay, "a retry returns its original receipt, retaining later refund facts")
	stored, err = stores.Payments.Get(ctx, payment.ID)
	require.NoError(t, err)
	require.Equal(t, int64(400), stored.RefundedPaisa)
	_, err = svc.RefundPayment(firstCtx, "foreign-app", payment.ID, req)
	require.Error(t, err)
}

type pausedLegacyRefundRead struct {
	bizbilling.BizLifecycleRepository
	captured, resume chan struct{}
	once             sync.Once
}

func (r *pausedLegacyRefundRead) GetPayment(ctx context.Context, id string) (*bizbilling.BizPayment, error) {
	payment, err := r.BizLifecycleRepository.GetPayment(ctx, id)
	if err == nil && bizOperationKey(ctx) == "" {
		r.once.Do(func() { close(r.captured); <-r.resume })
	}
	return payment, err
}

func TestBizLegacyRefundLegacyWriterPreservesNewReceipt(t *testing.T) {
	svc, stores, scope, payment := legacyRefundFixture(t)
	ctx := context.Background()
	base := svc.repo
	paused := &pausedLegacyRefundRead{BizLifecycleRepository: base, captured: make(chan struct{}), resume: make(chan struct{})}
	svc.repo = paused
	release := sync.OnceFunc(func() { close(paused.resume) })
	defer release()
	legacyResult := make(chan error, 1)
	go func() {
		_, err := svc.RefundPayment(ctx, scope.AppID, payment.ID, &bizbilling.RefundPaymentRequest{AmountPaisa: 200})
		legacyResult <- err
	}()
	select {
	case <-paused.captured:
	case <-time.After(15 * time.Second):
		t.Fatal("legacy refund did not reach its read")
	}
	other := *svc
	other.repo = base
	keyedCtx := WithBizOperationKey(ctx, "racing-refund")
	first, err := other.RefundPayment(keyedCtx, scope.AppID, payment.ID, &bizbilling.RefundPaymentRequest{AmountPaisa: 100})
	require.NoError(t, err)
	release()
	select {
	case err = <-legacyResult:
		require.NoError(t, err)
	case <-time.After(30 * time.Second):
		t.Fatal("legacy refund did not finish")
	}
	stored, err := stores.Payments.Get(ctx, payment.ID)
	require.NoError(t, err)
	require.Equal(t, int64(300), stored.RefundedPaisa, "the legacy writer must mutate the current counter instead of replacing a stale payment")
	replay, err := other.RefundPayment(keyedCtx, scope.AppID, payment.ID, &bizbilling.RefundPaymentRequest{AmountPaisa: 100})
	require.NoError(t, err)
	require.Equal(t, first, replay)
}

func TestBizLegacyRefundOneIntentAndCutoverReplay(t *testing.T) {
	svc, stores, scope, payment := legacyRefundFixture(t)
	ctx := WithBizOperationKey(context.Background(), "refund-before-cutover")
	req := &bizbilling.RefundPaymentRequest{AmountPaisa: 100, Reason: "Returned item"}
	first, err := svc.RefundPayment(ctx, scope.AppID, payment.ID, req)
	require.NoError(t, err)
	state := bizbilling.DefaultLifecycleState(scope.AppID)
	state.LifecycleVersion, state.Status, state.PrimaryCurrency = 2, "active", scope.Currency
	gate := NewBizLifecycleGate(&gateMemoryStore{states: map[string]bizbilling.LifecycleState{scope.AppID: state}})
	svc.SetLifecycleGate(gate)
	svc.operations.SetLifecycleGate(gate)
	replay, err := svc.RefundPayment(ctx, scope.AppID, payment.ID, req)
	require.NoError(t, err)
	require.Equal(t, first, replay)
	stored, err := stores.Payments.Get(ctx, payment.ID)
	require.NoError(t, err)
	require.EqualValues(t, 100, stored.RefundedPaisa)
	require.NoError(t, svc.operations.notificationOutbox.Records.Refresh(ctx))
	rows, _, err := svc.operations.notificationOutbox.Records.Find(ctx, bizbillingrepo.NewQuery(scope.AppID).Body("created_at", 10, 0))
	require.NoError(t, err)
	outbox := NewBizOutboxService(nil, svc.operations, nil, nil, nil, zap.NewNop())
	refundRows := 0
	for _, row := range rows {
		if row.Intent.TemplateID != "biz_refund_processed" {
			continue
		}
		refundRows++
		require.True(t, outbox.deliveryFinanciallyReady(ctx, row))
		payload, err := outbox.preparePayload(ctx, row)
		require.NoError(t, err)
		require.Equal(t, FormatPaisa(100, scope.Currency), payload["amount"])
		row.Intent.Payload["amount"] = "tampered"
		require.False(t, outbox.deliveryFinanciallyReady(ctx, row))
	}
	require.Equal(t, 1, refundRows)
}

func TestBizLegacyRefundBounds(t *testing.T) {
	svc, stores, scope, payment := legacyRefundFixture(t)
	ctx := WithBizOperationKey(context.Background(), "refund-bounds")
	for _, amount := range []int64{-1, 1001} {
		_, err := svc.RefundPayment(ctx, scope.AppID, payment.ID, &bizbilling.RefundPaymentRequest{AmountPaisa: amount})
		require.Error(t, err)
	}
	stored, err := stores.Payments.Get(ctx, payment.ID)
	require.NoError(t, err)
	require.Zero(t, stored.RefundedPaisa)
	_, err = svc.RefundPayment(ctx, scope.AppID, payment.ID, &bizbilling.RefundPaymentRequest{})
	require.NoError(t, err)
	_, err = svc.RefundPayment(WithBizOperationKey(ctx, "another-full-refund"), scope.AppID, payment.ID, &bizbilling.RefundPaymentRequest{})
	require.Error(t, err)
}
