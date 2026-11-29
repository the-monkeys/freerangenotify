package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/bizbillingrepo"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/repository"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

func legacyPaymentFixture(t *testing.T, faults ...*lostBillingResponse) (*BizLifecycleService, *bizbillingrepo.Stores, bizbilling.Scope) {
	t.Helper()
	ops, es, scope := financialFixture(t, faults...)
	users := repository.NewUserRepository(es, zap.NewNop())
	credit := NewBizCreditService(ops.stores, ops.config, users, nil, zap.NewNop())
	svc := &BizLifecycleService{repo: bizbillingrepo.NewLifecycleRepo(es, zap.NewNop()), stores: ops.stores, configSvc: ops.config, creditSvc: credit, users: users, operations: ops, logger: zap.NewNop()}
	t.Cleanup(func() {
		query := fmt.Sprintf(`{"query":{"term":{"app_id":%q}}}`, scope.AppID)
		for range 4 {
			res, err := es.DeleteByQuery([]string{"frn_biz_invoices", "frn_biz_payments", "frn_biz_subscriptions", "users", bizbillingrepo.NotificationOutboxIndex}, strings.NewReader(query), es.DeleteByQuery.WithRefresh(true), es.DeleteByQuery.WithIgnoreUnavailable(true), es.DeleteByQuery.WithConflicts("proceed"))
			require.NoError(t, err)
			var result struct {
				VersionConflicts int   `json:"version_conflicts"`
				Failures         []any `json:"failures"`
			}
			err = json.NewDecoder(res.Body).Decode(&result)
			res.Body.Close()
			require.NoError(t, err)
			require.False(t, res.IsError())
			require.Empty(t, result.Failures)
			if result.VersionConflicts == 0 {
				return
			}
		}
		t.Fatal("payment fixture cleanup did not settle")
	})
	return svc, ops.stores, scope
}

func TestBizLegacyPaymentRetry(t *testing.T) {
	for _, amount := range []int64{0, 300, 1200} {
		t.Run(stringAmount(amount), func(t *testing.T) {
			svc, stores, scope := legacyPaymentFixture(t)
			inv := legacyPaymentInvoice(t, stores, scope, 1000)
			ctx := WithBizOperationKey(context.Background(), "record-payment")
			req := &bizbilling.RecordPaymentRequest{AmountPaisa: amount, Method: "cash", Reference: "counter payment"}
			first, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
			require.NoError(t, err)
			// A fresh service instance represents a retry after process restart.
			copy := *svc
			svc = &copy
			replay, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
			require.NoError(t, err)
			require.Equal(t, first, replay)
			stored, err := svc.GetInvoice(context.Background(), scope.AppID, inv.ID)
			require.NoError(t, err)
			require.Equal(t, first.AmountPaisa, stored.AmountPaidPaisa)
			changed := *req
			changed.Notes = "different intent"
			_, err = svc.RecordPayment(ctx, scope.AppID, inv.ID, &changed)
			require.ErrorIs(t, err, bizbilling.ErrIdempotencyConflict)
		})
	}
}

func stringAmount(amount int64) string {
	if amount == 0 {
		return "remaining-balance"
	}
	if amount == 300 {
		return "partial"
	}
	return "overpayment"
}

func TestBizLegacyPaymentConcurrentRetry(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	inv := legacyPaymentInvoice(t, stores, scope, 1000)
	ctx := WithBizOperationKey(context.Background(), "parallel-payment")
	const count = 4
	results := make([]*bizbilling.BizPayment, count)
	errs := make([]error, count)
	var wg sync.WaitGroup
	for n := range results {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			results[n], errs[n] = svc.RecordPayment(ctx, scope.AppID, inv.ID, &bizbilling.RecordPaymentRequest{AmountPaisa: 100, Method: "cash"})
		}(n)
	}
	wg.Wait()
	for n := range results {
		require.NoError(t, errs[n])
		require.Equal(t, results[0], results[n])
	}
	stored, err := svc.GetInvoice(context.Background(), scope.AppID, inv.ID)
	require.NoError(t, err)
	require.Equal(t, int64(100), stored.AmountPaidPaisa)
	require.Equal(t, int64(900), stored.AmountDuePaisa)
}

func TestBizLegacyPaymentLostWriteResponse(t *testing.T) {
	for _, index := range []string{"frn_biz_invoices", "frn_biz_payments", "users", bizbillingrepo.NotificationOutboxIndex} {
		t.Run(index, func(t *testing.T) {
			fault := &lostBillingResponse{match: func(r *http.Request, _ []byte) bool {
				return r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/"+index+"/")
			}}
			svc, stores, scope := legacyPaymentFixture(t, fault)
			inv := legacyPaymentInvoice(t, stores, scope, 1000)
			ctx := WithBizOperationKey(context.Background(), "lost-response")
			req := &bizbilling.RecordPaymentRequest{AmountPaisa: 1200, Method: "cash"}
			fault.armed.Store(true)
			_, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
			require.Error(t, err)
			payment, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
			require.NoError(t, err)
			require.Equal(t, int64(1200), payment.AmountPaisa)
			stored, err := svc.GetInvoice(context.Background(), scope.AppID, inv.ID)
			require.NoError(t, err)
			require.Equal(t, int64(1200), stored.AmountPaidPaisa)
			balance, err := stores.UserBalances.Get(context.Background(), scope.UserID)
			require.NoError(t, err)
			require.Equal(t, int64(200), balance.BalancePaisa)
		})
	}
}

func TestBizLegacyPaymentIndependentActionsAndRefundReplay(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := context.Background()
	inv := legacyPaymentInvoice(t, stores, scope, 1000)
	req := &bizbilling.RecordPaymentRequest{AmountPaisa: 100, Method: "cash", TDSPaisa: 10}
	firstCtx := WithBizOperationActor(WithBizOperationKey(ctx, "counter-payment"), "first-cashier")
	first, err := svc.RecordPayment(firstCtx, scope.AppID, inv.ID, req)
	require.NoError(t, err)
	second, err := svc.RecordPayment(WithBizOperationActor(firstCtx, "second-cashier"), scope.AppID, inv.ID, req)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, second.ID)
	third, err := svc.RecordPayment(WithBizOperationKey(firstCtx, "next-payment"), scope.AppID, inv.ID, req)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, third.ID)
	// Legacy callers without retry keys still represent independent actions.
	for range 2 {
		_, err = svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
		require.NoError(t, err)
	}
	stored, err := stores.Invoices.Get(ctx, inv.ID)
	require.NoError(t, err)
	require.Equal(t, int64(500), stored.AmountPaidPaisa)
	require.Equal(t, int64(450), stored.AmountDuePaisa)
	_, err = svc.RecordPayment(firstCtx, "foreign-app", inv.ID, req)
	require.Error(t, err)
	// Later refunds must survive replay of the original received-payment action.
	_, err = stores.Payments.Update(ctx, first.ID, func(p *bizbilling.BizPayment) error { p.RefundedPaisa = 50; return nil })
	require.NoError(t, err)
	replay, err := svc.RecordPayment(firstCtx, scope.AppID, inv.ID, req)
	require.NoError(t, err)
	require.Equal(t, first, replay)
	refunded, err := stores.Payments.Get(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, int64(50), refunded.RefundedPaisa)
}

func TestBizLegacyPaymentMoneyAndProfilePreservation(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "exact-money")
	inv := legacyPaymentInvoice(t, stores, scope, math.MaxInt64)
	_, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: math.MaxInt64, TDSPaisa: 1})
	require.ErrorIs(t, err, bizbilling.ErrMoneyOverflow)
	stored, err := stores.Invoices.Get(ctx, inv.ID)
	require.NoError(t, err)
	require.Zero(t, stored.AmountPaidPaisa)
	amount := int64(9007199254740993)
	first, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: amount})
	require.NoError(t, err)
	replay, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: amount})
	require.NoError(t, err)
	require.Equal(t, first, replay)
	require.Equal(t, amount, replay.AmountPaisa)
	// A customer CAS updates credit fields without dropping contact details.
	profile, err := svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	profile.FullName, profile.Phone = "Neha Kapoor", "+919876543210"
	profile.BillingMeta = map[string]interface{}{"customer_reference": "LOYAL-104"}
	require.NoError(t, svc.users.Update(ctx, profile))
	_, err = stores.Invoices.Update(ctx, inv.ID, func(i *bizbilling.BizInvoice) error { i.AmountDuePaisa = 10; return nil })
	require.NoError(t, err)
	_, err = svc.RecordPayment(WithBizOperationKey(ctx, "excess"), scope.AppID, inv.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 20})
	require.NoError(t, err)
	profile, err = svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	require.Equal(t, int64(10), profile.BalancePaisa)
	require.Equal(t, "Neha Kapoor", profile.FullName)
	require.Equal(t, "+919876543210", profile.Phone)
	require.Equal(t, "LOYAL-104", profile.BillingMeta["customer_reference"])
}

func TestBizLegacyPaymentOneReceiptIntent(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "receipt-notification")
	inv := legacyPaymentInvoice(t, stores, scope, 1000)
	for range 2 {
		_, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 1200})
		require.NoError(t, err)
	}
	outbox := NewBizOutboxService(nil, svc.operations, nil, nil, nil, zap.NewNop())
	require.NoError(t, svc.operations.notificationOutbox.Records.Refresh(ctx))
	rows, count, err := svc.operations.notificationOutbox.Records.Find(ctx, bizbillingrepo.NewQuery(scope.AppID).Body("created_at", 10, 0))
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, rows, 1)
	require.True(t, outbox.deliveryFinanciallyReady(ctx, rows[0]), "a legacy receipt must not require an upgraded stream")
	_, err = outbox.preparePayload(ctx, rows[0])
	require.NoError(t, err, "legacy overpayments must not be rejected by upgraded invoice invariants")
	profile, err := svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	require.Equal(t, int64(200), profile.BalancePaisa)
}

func TestBizLegacyPaymentConcurrentExcessCredit(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "parallel-excess")
	inv := legacyPaymentInvoice(t, stores, scope, 1000)
	var wg sync.WaitGroup
	results, errs := make([]*bizbilling.BizPayment, 4), make([]error, 4)
	for n := range results {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			results[n], errs[n] = svc.RecordPayment(ctx, scope.AppID, inv.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 1200})
		}(n)
	}
	wg.Wait()
	for n := range results {
		require.NoError(t, errs[n])
		require.Equal(t, results[0], results[n])
	}
	profile, err := svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	require.Equal(t, int64(200), profile.BalancePaisa)
	require.Equal(t, []string{results[0].ID}, profile.LegacyCreditIDs)
	stored, err := stores.Invoices.Get(ctx, inv.ID)
	require.NoError(t, err)
	require.Len(t, stored.LegacyPayments, 1)
	require.Equal(t, int64(1200), stored.AmountPaidPaisa)
}

func TestBizLegacyPaymentRetryAcrossCutover(t *testing.T) {
	for _, interrupted := range []bool{false, true} {
		t.Run(fmt.Sprint(interrupted), func(t *testing.T) {
			fault := &lostBillingResponse{match: func(r *http.Request, _ []byte) bool {
				return r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/frn_biz_invoices/")
			}}
			svc, stores, scope := legacyPaymentFixture(t, fault)
			ctx := WithBizOperationKey(context.Background(), "before-cutover")
			inv := legacyPaymentInvoice(t, stores, scope, 1000)
			req := &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 100}
			fault.armed.Store(interrupted)
			first, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
			if interrupted {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			state := bizbilling.DefaultLifecycleState(scope.AppID)
			state.LifecycleVersion, state.Status, state.PrimaryCurrency = 2, "active", scope.Currency
			gate := NewBizLifecycleGate(&gateMemoryStore{states: map[string]bizbilling.LifecycleState{scope.AppID: state}})
			svc.SetLifecycleGate(gate)
			svc.operations.SetLifecycleGate(gate)
			replay, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
			if interrupted {
				require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired)
			} else {
				require.NoError(t, err)
				require.Equal(t, first, replay)
			}
			stored, err := stores.Invoices.Get(ctx, inv.ID)
			require.NoError(t, err)
			require.Equal(t, int64(100), stored.AmountPaidPaisa)
			require.Len(t, stored.LegacyPayments, 1)
		})
	}
}

func TestBizLegacyPaymentDoesNotRepeatSubscriptionRecovery(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "settle-old-invoice")
	inv := legacyPaymentInvoice(t, stores, scope, 1000)
	sub := &bizbilling.BizSubscription{ID: "subscription-" + scope.UserID, AppID: scope.AppID, UserID: scope.UserID, Status: bizbilling.SubscriptionStatusPastDue, CurrentPeriodStart: time.Now().Add(-time.Hour)}
	require.NoError(t, stores.Subscriptions.Create(ctx, sub.ID, sub))
	_, err := stores.Invoices.Update(ctx, inv.ID, func(i *bizbilling.BizInvoice) error { i.SubscriptionID = sub.ID; return nil })
	require.NoError(t, err)
	req := &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 1000}
	first, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
	require.NoError(t, err)
	recovered, err := stores.Subscriptions.Get(ctx, sub.ID)
	require.NoError(t, err)
	require.Equal(t, bizbilling.SubscriptionStatusActive, recovered.Status)
	_, err = stores.Subscriptions.Update(ctx, sub.ID, func(s *bizbilling.BizSubscription) error { s.Status = bizbilling.SubscriptionStatusPastDue; return nil })
	require.NoError(t, err)
	replay, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
	require.NoError(t, err)
	require.Equal(t, first, replay)
	later, err := stores.Subscriptions.Get(ctx, sub.ID)
	require.NoError(t, err)
	require.Equal(t, bizbilling.SubscriptionStatusPastDue, later.Status)
}

func TestBizLegacyPaymentStaleProfileCannotEraseCreditReceipt(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := context.Background()
	firstInvoice := legacyPaymentInvoice(t, stores, scope, 1000)
	_, err := svc.RecordPayment(WithBizOperationKey(ctx, "first-credit"), scope.AppID, firstInvoice.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 1200})
	require.NoError(t, err)
	stale, err := svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	secondInvoice := *firstInvoice
	secondInvoice.ID += "-second"
	require.NoError(t, stores.Invoices.Create(ctx, secondInvoice.ID, &secondInvoice))
	secondCtx := WithBizOperationKey(ctx, "second-credit")
	payment, err := svc.RecordPayment(secondCtx, scope.AppID, secondInvoice.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 1300})
	require.NoError(t, err)
	stale.FullName = "Edited in another tab"
	require.Error(t, svc.users.Update(ctx, stale), "a stale balance snapshot must not erase a concurrent payment credit")
	current, err := svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	require.Equal(t, int64(500), current.BalancePaisa)
	require.Len(t, current.LegacyCreditIDs, 2)
	replay, err := svc.RecordPayment(secondCtx, scope.AppID, secondInvoice.ID, &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 1300})
	require.NoError(t, err)
	require.Equal(t, payment, replay)
	current.FullName = "Updated after refresh"
	require.NoError(t, svc.users.Update(ctx, current), "a current profile snapshot retains ordinary update compatibility")
}

func TestBizLegacyPaymentMissingCreditRecipientRemainsRetryable(t *testing.T) {
	svc, stores, scope := legacyPaymentFixture(t)
	ctx := WithBizOperationKey(context.Background(), "recover-credit-recipient")
	inv := legacyPaymentInvoice(t, stores, scope, 1000)
	profile, err := svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	require.NoError(t, svc.users.Delete(ctx, scope.UserID))
	req := &bizbilling.RecordPaymentRequest{Method: "cash", AmountPaisa: 1200}
	_, err = svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
	require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired, "an applied payment must stay pending rather than discard its retry key")
	require.NoError(t, svc.users.Create(ctx, profile))
	payment, err := svc.RecordPayment(ctx, scope.AppID, inv.ID, req)
	require.NoError(t, err)
	require.Equal(t, int64(1200), payment.AmountPaisa)
	profile, err = svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	require.Equal(t, int64(200), profile.BalancePaisa)
	stored, err := stores.Invoices.Get(ctx, inv.ID)
	require.NoError(t, err)
	require.Equal(t, int64(1200), stored.AmountPaidPaisa)
}

func TestBizLegacyPaymentProfileUpdateKeepsNestedFields(t *testing.T) {
	svc, _, scope := legacyPaymentFixture(t)
	ctx := context.Background()
	profile, err := svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	profile.BillingAddress = &user.BillingAddress{Line1: "42 Market Road", City: "Bengaluru", Country: "IN"}
	require.NoError(t, svc.users.Update(ctx, profile))
	profile.BillingAddress = &user.BillingAddress{City: "Pune"}
	require.NoError(t, svc.users.Update(ctx, profile))
	saved, err := svc.users.GetByID(ctx, scope.UserID)
	require.NoError(t, err)
	require.Equal(t, "42 Market Road", saved.BillingAddress.Line1)
	require.Equal(t, "IN", saved.BillingAddress.Country)
	require.Equal(t, "Pune", saved.BillingAddress.City)
}

type legacyCreditConflictRepository struct{ user.Repository }

func (legacyCreditConflictRepository) GetByID(context.Context, string) (*user.User, error) {
	return &user.User{UserID: "customer", AppID: "shop"}, nil
}
func (legacyCreditConflictRepository) GetByExternalID(context.Context, string, string) (*user.User, error) {
	return &user.User{UserID: "customer", AppID: "shop"}, nil
}
func (legacyCreditConflictRepository) Update(context.Context, *user.User) error {
	return apperrors.Conflict("Customer credit changed")
}

func TestUserBillingCreditConflictReachesServiceCaller(t *testing.T) {
	svc := NewUserService(legacyCreditConflictRepository{}, zap.NewNop())
	err := svc.Update(context.Background(), &user.User{UserID: "customer", AppID: "shop"})
	conflict, ok := apperrors.AsAppError(err)
	require.True(t, ok)
	require.Equal(t, string(apperrors.ErrCodeConflict), conflict.Code)
	_, err = svc.UpdateByExternalID(context.Background(), "shop", "customer", func(*user.User) {})
	conflict, ok = apperrors.AsAppError(err)
	require.True(t, ok)
	require.Equal(t, string(apperrors.ErrCodeConflict), conflict.Code)
}

func legacyPaymentInvoice(t *testing.T, stores *bizbillingrepo.Stores, scope bizbilling.Scope, total int64) *bizbilling.BizInvoice {
	t.Helper()
	inv := &bizbilling.BizInvoice{ID: "invoice-" + scope.UserID, AppID: scope.AppID, UserID: scope.UserID, Currency: scope.Currency, Status: bizbilling.InvoiceStatusOpen, InvoiceNumber: "COUNTER-001", TotalPaisa: total, AmountDuePaisa: total}
	require.NoError(t, stores.Invoices.Create(context.Background(), inv.ID, inv))
	return inv
}
