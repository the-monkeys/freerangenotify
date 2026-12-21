package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/billing"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/bizbillingrepo"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/repository"
	"github.com/the-monkeys/freerangenotify/internal/testutil"
	"go.uber.org/zap"
)

type subscriptionOrderProbe struct {
	calls   atomic.Int32
	unknown bool
}

func (g *subscriptionOrderProbe) CreateOrder(context.Context, string, string, int64) (billing.CheckoutResponse, error) {
	n := g.calls.Add(1)
	if g.unknown {
		return billing.CheckoutResponse{}, fmt.Errorf("provider response lost after acceptance")
	}
	return billing.CheckoutResponse{OrderID: fmt.Sprintf("fixture-order-%d", n)}, nil
}
func (*subscriptionOrderProbe) VerifyPayment(context.Context, billing.PaymentVerification) error {
	return nil
}
func (*subscriptionOrderProbe) VerifyWebhook([]byte, string) (billing.WebhookEvent, error) {
	return billing.WebhookEvent{}, nil
}

func legacySubscriptionFixture(t *testing.T, faults ...*lostBillingResponse) (*BizLifecycleService, *bizbilling.Plan, bizbilling.Scope) {
	t.Helper()
	ops, es, scope := financialFixture(t, faults...)
	users := repository.NewUserRepository(es, zap.NewNop())
	mapping, err := es.Indices.PutMapping([]string{"frn_biz_subscriptions"}, strings.NewReader(`{"properties":{"legacy_creation":{"type":"object","enabled":false}}}`))
	require.NoError(t, err)
	// A brand-new isolated store may not have subscriptions yet.
	if mapping.StatusCode == 404 {
		mapping.Body.Close()
		created, err := es.Indices.Create("frn_biz_subscriptions", es.Indices.Create.WithBody(strings.NewReader(`{"mappings":{"properties":{"legacy_creation":{"type":"object","enabled":false},"app_id":{"type":"keyword"},"status":{"type":"keyword"},"created_at":{"type":"date"}}}}`)))
		require.NoError(t, err)
		require.False(t, created.IsError())
		created.Body.Close()
	} else {
		require.False(t, mapping.IsError())
		mapping.Body.Close()
	}
	svc := &BizLifecycleService{repo: bizbillingrepo.NewLifecycleRepo(es, zap.NewNop()), stores: ops.stores, operations: ops, users: users, configSvc: ops.config, defaultCurrency: "INR", logger: zap.NewNop()}
	svc.planSvc = NewBizPlanService(bizbillingrepo.NewPlanRepo(es, zap.NewNop()), bizbillingrepo.NewPlanAddonRepo(es, zap.NewNop()), nil, zap.NewNop())
	plan := &bizbilling.Plan{ID: uuid.NewString(), AppID: scope.AppID, Name: "Local monthly membership", AmountPaisa: 10000, Currency: "INR", BillingCycle: bizbilling.BillingCycleMonthly, PricingModel: bizbilling.PricingModelFlat, Active: true, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	require.NoError(t, svc.stores.Plans.Create(context.Background(), plan.ID, plan))
	t.Cleanup(func() {
		testutil.CleanupBizDocuments(t, es, scope.AppID, "frn_biz_plans", "frn_biz_subscriptions", "frn_biz_invoices", "frn_biz_configs", "frn_biz_revenue_schedules", "frn_biz_portal_tokens", "users", bizbillingrepo.NotificationOutboxIndex)
	})
	return svc, plan, scope
}

func requireSubscriptionCount(t *testing.T, svc *BizLifecycleService, app string, count int64) {
	t.Helper()
	require.NoError(t, svc.stores.Subscriptions.Refresh(context.Background()))
	_, total, err := svc.stores.Subscriptions.Find(context.Background(), bizbillingrepo.NewQuery(app).Body("created_at", 100, 0))
	require.NoError(t, err)
	require.Equal(t, count, total)
}

func TestBizLegacySubscriptionRetry(t *testing.T) {
	for _, trial := range []int{0, 7} {
		t.Run(fmt.Sprint(trial), func(t *testing.T) {
			svc, plan, scope := legacySubscriptionFixture(t)
			gateway := &subscriptionOrderProbe{}
			svc.gateway = gateway
			ctx := WithBizOperationKey(context.Background(), "same-subscription")
			req := &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, TrialDays: trial}
			first, err := svc.CreateSubscription(ctx, scope.AppID, req)
			require.NoError(t, err)
			copy := *svc
			replay, err := copy.CreateSubscription(ctx, scope.AppID, req)
			require.NoError(t, err)
			require.Equal(t, first, replay)
			require.Zero(t, req.Quantity, "normalization must not change a retry payload")
			requireSubscriptionCount(t, svc, scope.AppID, 1)
			if trial == 0 {
				requireLegacyInvoiceCount(t, svc.stores, scope.AppID, 1)
				require.Equal(t, int32(1), gateway.calls.Load())
			} else {
				requireLegacyInvoiceCount(t, svc.stores, scope.AppID, 0)
				require.Zero(t, gateway.calls.Load())
			}
			changed := *req
			changed.Quantity = 2
			_, err = svc.CreateSubscription(ctx, scope.AppID, &changed)
			require.ErrorIs(t, err, bizbilling.ErrIdempotencyConflict)
		})
	}
}

func TestBizLegacySubscriptionConcurrentRetry(t *testing.T) {
	svc, plan, scope := legacySubscriptionFixture(t)
	gateway := &subscriptionOrderProbe{}
	svc.gateway = gateway
	ctx := WithBizOperationKey(context.Background(), "concurrent-subscription")
	var wg sync.WaitGroup
	results := make([]*bizbilling.BizSubscription, 4)
	errs := make([]error, 4)
	for n := range results {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			results[n], errs[n] = svc.CreateSubscription(ctx, scope.AppID, &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1})
		}(n)
	}
	wg.Wait()
	for n := range results {
		if errs[n] != nil {
			require.ErrorIs(t, errs[n], bizbilling.ErrReconciliationRequired)
			results[n], errs[n] = svc.CreateSubscription(ctx, scope.AppID, &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1})
		}
		require.NoError(t, errs[n])
		require.Equal(t, results[0].ID, results[n].ID)
	}
	requireSubscriptionCount(t, svc, scope.AppID, 1)
	requireLegacyInvoiceCount(t, svc.stores, scope.AppID, 1)
	require.Equal(t, int32(1), gateway.calls.Load())
}

func TestBizLegacySubscriptionUnknownOrderIsNotRetried(t *testing.T) {
	svc, plan, scope := legacySubscriptionFixture(t)
	gateway := &subscriptionOrderProbe{unknown: true}
	svc.gateway = gateway
	ctx := WithBizOperationKey(context.Background(), "uncertain-order")
	for n := 0; n < 2; n++ {
		_, err := svc.CreateSubscription(ctx, scope.AppID, &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1})
		require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired)
	}
	require.Equal(t, int32(1), gateway.calls.Load())
	requireSubscriptionCount(t, svc, scope.AppID, 1)
	requireLegacyInvoiceCount(t, svc.stores, scope.AppID, 0)
}

func TestBizLegacySubscriptionLostWriteResponse(t *testing.T) {
	for _, index := range []string{"frn_biz_subscriptions", "frn_biz_invoices", "frn_biz_revenue_schedules", bizbillingrepo.NotificationOutboxIndex} {
		t.Run(index, func(t *testing.T) {
			fault := &lostBillingResponse{match: func(r *http.Request, _ []byte) bool {
				return r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/"+index+"/")
			}}
			svc, plan, scope := legacySubscriptionFixture(t, fault)
			gateway := &subscriptionOrderProbe{}
			svc.gateway = gateway
			ctx := WithBizOperationKey(context.Background(), "lost-subscription-response")
			req := &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1}
			fault.armed.Store(true)
			_, err := svc.CreateSubscription(ctx, scope.AppID, req)
			require.Error(t, err)
			replay, err := svc.CreateSubscription(ctx, scope.AppID, req)
			require.NoError(t, err)
			require.Equal(t, bizbilling.SubscriptionStatusActive, replay.Status)
			requireSubscriptionCount(t, svc, scope.AppID, 1)
			requireLegacyInvoiceCount(t, svc.stores, scope.AppID, 1)
			require.Equal(t, int32(1), gateway.calls.Load())
		})
	}
}

func TestBizLegacySubscriptionUnkeyedAndActorIsolation(t *testing.T) {
	svc, plan, scope := legacySubscriptionFixture(t)
	req := &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1, TrialDays: 7}
	first, err := svc.CreateSubscription(context.Background(), scope.AppID, req)
	require.NoError(t, err)
	second, err := svc.CreateSubscription(context.Background(), scope.AppID, req)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, second.ID)
	ctx := WithBizOperationKey(context.Background(), "shared-key")
	a, err := svc.CreateSubscription(WithBizOperationActor(ctx, "owner-a"), scope.AppID, req)
	require.NoError(t, err)
	b, err := svc.CreateSubscription(WithBizOperationActor(ctx, "owner-b"), scope.AppID, req)
	require.NoError(t, err)
	require.NotEqual(t, a.ID, b.ID)
	replay, err := svc.CreateSubscription(WithBizOperationActor(ctx, "owner-a"), scope.AppID, req)
	require.NoError(t, err)
	require.Equal(t, a, replay)
	requireSubscriptionCount(t, svc, scope.AppID, 4)
	other, otherPlan, otherScope := legacySubscriptionFixture(t)
	separate, err := other.CreateSubscription(WithBizOperationActor(ctx, "owner-a"), otherScope.AppID, &bizbilling.CreateSubscriptionRequest{UserID: otherScope.UserID, PlanID: otherPlan.ID, Quantity: 1, TrialDays: 7})
	require.NoError(t, err)
	require.NotEqual(t, a.ID, separate.ID)
	_, err = svc.CreateSubscription(WithBizOperationKey(context.Background(), "foreign-customer"), scope.AppID, &bizbilling.CreateSubscriptionRequest{UserID: otherScope.UserID, PlanID: plan.ID, Quantity: 1, TrialDays: 7})
	require.Error(t, err)
	requireSubscriptionCount(t, svc, scope.AppID, 4)
}

func TestBizLegacySubscriptionPreservesLaterChangesAndCutover(t *testing.T) {
	svc, plan, scope := legacySubscriptionFixture(t)
	ctx := WithBizOperationKey(context.Background(), "before-cutover")
	req := &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1}
	first, err := svc.CreateSubscription(ctx, scope.AppID, req)
	require.NoError(t, err)
	_, err = svc.PauseSubscription(context.Background(), scope.AppID, first.ID)
	require.NoError(t, err)
	state := bizbilling.DefaultLifecycleState(scope.AppID)
	state.LifecycleVersion, state.Status, state.PrimaryCurrency = 2, "active", scope.Currency
	gate := NewBizLifecycleGate(&gateMemoryStore{states: map[string]bizbilling.LifecycleState{scope.AppID: state}})
	svc.SetLifecycleGate(gate)
	svc.operations.SetLifecycleGate(gate)
	svc.planSvc = nil // a completed replay must not reload/reprice the plan
	replay, err := svc.CreateSubscription(ctx, scope.AppID, req)
	require.NoError(t, err)
	require.Equal(t, first, replay)
	stored, err := svc.stores.Subscriptions.Get(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, bizbilling.SubscriptionStatusPaused, stored.Status)
	requireSubscriptionCount(t, svc, scope.AppID, 1)
}

func TestBizLegacySubscriptionKeepsAcceptedPriceOnRecovery(t *testing.T) {
	fault := &lostBillingResponse{match: func(r *http.Request, _ []byte) bool {
		return r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/frn_biz_subscriptions/")
	}}
	svc, plan, scope := legacySubscriptionFixture(t, fault)
	ctx := WithBizOperationKey(context.Background(), "accepted-price")
	req := &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1}
	fault.armed.Store(true)
	_, err := svc.CreateSubscription(ctx, scope.AppID, req)
	require.Error(t, err)
	_, err = svc.stores.Plans.Update(context.Background(), plan.ID, func(p *bizbilling.Plan) error { p.AmountPaisa = 90000; return nil })
	require.NoError(t, err)
	sub, err := svc.CreateSubscription(ctx, scope.AppID, req)
	require.NoError(t, err)
	require.NoError(t, svc.stores.Invoices.Refresh(context.Background()))
	invoices, count, err := svc.stores.Invoices.Find(context.Background(), bizbillingrepo.NewQuery(scope.AppID).Term("subscription_id", sub.ID).Body("created_at", 10, 0))
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
	require.Equal(t, int64(10000), invoices[0].SubtotalPaisa)
}

func TestBizLegacySubscriptionGatewayDurableBoundaries(t *testing.T) {
	for _, stage := range []string{"dispatch-claim", "order-result", "completion"} {
		t.Run(stage, func(t *testing.T) {
			fault := &lostBillingResponse{match: func(r *http.Request, body []byte) bool {
				if r.Method != http.MethodPut || !strings.HasPrefix(r.URL.Path, "/frn_biz_subscriptions/") {
					return false
				}
				var sub bizbilling.BizSubscription
				if json.Unmarshal(body, &sub) != nil || sub.LegacyCreation == nil {
					return false
				}
				receipt := sub.LegacyCreation
				switch stage {
				case "dispatch-claim":
					return receipt.GatewayDispatched && !receipt.GatewayDone
				case "order-result":
					return receipt.GatewayDone && !receipt.Completed
				case "completion":
					return receipt.Completed
				}
				return false
			}}
			svc, plan, scope := legacySubscriptionFixture(t, fault)
			gateway := &subscriptionOrderProbe{}
			svc.gateway = gateway
			ctx := WithBizOperationKey(context.Background(), "boundary-"+stage)
			req := &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1}
			fault.armed.Store(true)
			_, err := svc.CreateSubscription(ctx, scope.AppID, req)
			require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired)
			require.False(t, fault.armed.Load())
			sub, err := svc.CreateSubscription(ctx, scope.AppID, req)
			if stage == "dispatch-claim" {
				require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired)
				require.Zero(t, gateway.calls.Load())
				require.NoError(t, svc.stores.Subscriptions.Refresh(ctx))
				pending, _, err := svc.stores.Subscriptions.Find(ctx, bizbillingrepo.NewQuery(scope.AppID).Body("created_at", 10, 0))
				require.NoError(t, err)
				require.Len(t, pending, 1)
				_, err = svc.PauseSubscription(context.Background(), scope.AppID, pending[0].ID)
				require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired)
				_, err = svc.GetSubscription(context.Background(), scope.AppID, pending[0].ID)
				require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired)
			} else {
				require.NoError(t, err)
				require.Equal(t, bizbilling.SubscriptionStatusActive, sub.Status)
				require.Equal(t, int32(1), gateway.calls.Load())
				requireLegacyInvoiceCount(t, svc.stores, scope.AppID, 1)
			}
		})
	}
}

func TestBizLegacySubscriptionPortalAndNotificationRecovery(t *testing.T) {
	fault := &lostBillingResponse{match: func(r *http.Request, _ []byte) bool {
		return r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/frn_biz_portal_tokens/")
	}}
	svc, plan, scope := legacySubscriptionFixture(t, fault)
	svc.portalSvc = NewBizPortalService(svc.stores, "https://local-portal.example.invalid", zap.NewNop())
	ctx := WithBizOperationKey(context.Background(), "portal-recovery")
	req := &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1}
	fault.armed.Store(true)
	_, err := svc.CreateSubscription(ctx, scope.AppID, req)
	require.Error(t, err)
	sub, err := svc.CreateSubscription(ctx, scope.AppID, req)
	require.NoError(t, err)
	stored, err := svc.stores.Subscriptions.Get(ctx, sub.ID)
	require.NoError(t, err)
	r := stored.LegacyCreation
	require.NotNil(t, r.PortalToken)
	require.NotEmpty(t, r.Invoice.PaymentLink)
	require.NoError(t, svc.stores.PortalTokens.Refresh(ctx))
	_, count, err := svc.stores.PortalTokens.Find(ctx, bizbillingrepo.NewQuery(scope.AppID).Body("created_at", 10, 0))
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
	_, err = svc.stores.PortalTokens.Update(ctx, r.PortalToken.ID, func(token *bizbilling.PortalToken) error { now := time.Now().UTC(); token.RevokedAt = &now; return nil })
	require.NoError(t, err)
	_, err = svc.CreateSubscription(ctx, scope.AppID, req)
	require.NoError(t, err)
	token, err := svc.stores.PortalTokens.Get(ctx, r.PortalToken.ID)
	require.NoError(t, err)
	require.NotNil(t, token.RevokedAt)
	outbox := &BizOutboxService{operations: svc.operations}
	for _, intent := range r.Notifications {
		row, err := svc.operations.notificationOutbox.Records.Get(ctx, bizbilling.NotificationIntentID(intent))
		require.NoError(t, err)
		require.True(t, outbox.deliveryFinanciallyReady(ctx, row))
		if intent.InvoiceID != "" {
			data, err := outbox.preparePayload(ctx, row)
			require.NoError(t, err)
			require.Equal(t, r.Invoice.PaymentLink, data["payment_link"])
		}
	}
	require.NoError(t, svc.operations.notificationOutbox.Records.Refresh(ctx))
	_, count, err = svc.operations.notificationOutbox.Records.Find(ctx, bizbillingrepo.NewQuery(scope.AppID).Body("created_at", 10, 0))
	require.NoError(t, err)
	require.Equal(t, int64(2), count)
}

type legacySubscriptionTemplateLookup struct{ template.Repository }

func (legacySubscriptionTemplateLookup) GetByAppAndName(_ context.Context, app, name, locale string) (*template.Template, error) {
	return &template.Template{ID: "custom-" + name, AppID: app, Name: name, Locale: locale, Channel: "sms"}, nil
}

func TestBizLegacySubscriptionPreservesTemplateChannel(t *testing.T) {
	svc, plan, scope := legacySubscriptionFixture(t)
	svc.notifier = &BizNotifier{templateRepo: legacySubscriptionTemplateLookup{}, logger: zap.NewNop()}
	sub, err := svc.CreateSubscription(WithBizOperationKey(context.Background(), "custom-sms-template"), scope.AppID, &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1})
	require.NoError(t, err)
	stored, err := svc.stores.Subscriptions.Get(context.Background(), sub.ID)
	require.NoError(t, err)
	for _, intent := range stored.LegacyCreation.Notifications {
		require.Equal(t, "sms", intent.Channel, "a retry key must not switch the app's configured channel")
	}
}

func TestBizLegacySubscriptionPendingInvoiceIsNotOperational(t *testing.T) {
	fault := &lostBillingResponse{match: func(r *http.Request, _ []byte) bool {
		return r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/"+bizbillingrepo.NotificationOutboxIndex+"/")
	}}
	svc, plan, scope := legacySubscriptionFixture(t, fault)
	ctx := WithBizOperationKey(context.Background(), "pending-invoice")
	req := &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1}
	fault.armed.Store(true)
	_, err := svc.CreateSubscription(ctx, scope.AppID, req)
	require.Error(t, err)
	require.NoError(t, svc.stores.Invoices.Refresh(ctx))
	invoices, count, err := svc.stores.Invoices.Find(ctx, bizbillingrepo.NewQuery(scope.AppID).Body("created_at", 10, 0))
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
	_, err = svc.GetInvoice(context.Background(), scope.AppID, invoices[0].ID)
	require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired)
	_, err = svc.MarkOverdue(context.Background(), invoices[0])
	require.ErrorIs(t, err, bizbilling.ErrReconciliationRequired)
	outbox := &BizOutboxService{operations: svc.operations}
	require.NoError(t, svc.stores.Subscriptions.Refresh(ctx))
	subs, _, err := svc.stores.Subscriptions.Find(ctx, bizbillingrepo.NewQuery(scope.AppID).Body("created_at", 10, 0))
	require.NoError(t, err)
	for _, intent := range subs[0].LegacyCreation.Notifications {
		require.False(t, outbox.deliveryFinanciallyReady(ctx, &bizbilling.NotificationDelivery{Scope: subs[0].LegacyCreation.Scope, Intent: intent}))
	}
	_, err = svc.CreateSubscription(ctx, scope.AppID, req)
	require.NoError(t, err)
	_, err = svc.MarkOverdue(context.Background(), invoices[0])
	require.NoError(t, err)
	sub, err := svc.GetSubscription(context.Background(), scope.AppID, subs[0].ID)
	require.NoError(t, err)
	require.Equal(t, bizbilling.SubscriptionStatusPastDue, sub.Status)
}
