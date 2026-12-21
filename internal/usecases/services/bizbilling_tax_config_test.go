package services

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/bizbillingrepo"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/database"
	"github.com/the-monkeys/freerangenotify/internal/testutil"
	"go.uber.org/zap"
)

// These exercise the stored config boundary and both real calculation paths.
// Treating a saved zero as absent must fail the explicit-zero cases.
func TestBizTaxConfiguredZeroAndLegacyDefaults(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    map[string]interface{}
		wantTax int64
	}{
		{"missing config", nil, 180},
		{"historical missing field", map[string]interface{}{"business_state": "KA"}, 180},
		{"historical null field", map[string]interface{}{"default_tax_rate": nil}, 180},
		{"explicit zero", map[string]interface{}{"default_tax_rate": 0}, 0},
		{"explicit five", map[string]interface{}{"default_tax_rate": 5}, 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &billingPreferencesRepo{}
			if tc.data != nil {
				repo.config = &bizbilling.BizConfig{AppID: "app", ConfigType: bizbilling.ConfigTypeTax, Data: tc.data}
			}
			svc := NewBizConfigService(repo, zap.NewNop())
			cfg, err := svc.TaxConfig(context.Background(), "app")
			require.NoError(t, err)
			for _, checked := range []bool{false, true} {
				items := []bizbilling.InvoiceLineItem{{Description: "Service", Quantity: 1, UnitPrice: 1001}}
				var totals bizbilling.InvoiceTotals
				if checked {
					totals, err = bizbilling.ComputeInvoiceTotalsChecked(items, cfg, "", nil)
					require.NoError(t, err)
				} else {
					totals = bizbilling.ComputeInvoiceTotals(items, cfg, "")
				}
				require.Equal(t, tc.wantTax, totals.TaxPaisa, "checked=%v", checked)
				require.Equal(t, int64(1001)+tc.wantTax, totals.TotalPaisa)
			}
			require.Zero(t, repo.writes, "reading old configuration must not rewrite it")
		})
	}
}

func TestBizTaxZeroInvoiceAndSubscriptionHistory(t *testing.T) {
	for _, reviewed := range []bool{false, true} {
		name := "legacy"
		if reviewed {
			name = "reviewed"
		}
		t.Run(name, func(t *testing.T) {
			var svc *BizLifecycleService
			var scope bizbilling.Scope
			var plan *bizbilling.Plan
			if reviewed {
				current, _, _, es, currentScope := financialFacadesFixture(t)
				svc, scope = current, currentScope
				templates := &database.IndexTemplates{}
				ensureBillingIndex(t, es, "frn_biz_plans", templates.GetBizPlansTemplate())
				ensureBillingIndex(t, es, "frn_biz_subscriptions", templates.GetBizSubscriptionsTemplate())
				ensureBillingIndex(t, es, bizbillingrepo.BillingPeriodIndex, templates.GetBizBillingPeriodsTemplate())
				svc.SetPeriodService(NewBizPeriodService(es, svc, nil, zap.NewNop()))
				t.Cleanup(func() {
					testutil.CleanupBizDocuments(t, es, scope.AppID, "frn_biz_plans", "frn_biz_subscriptions", "frn_biz_invoices", "frn_biz_configs", "frn_biz_revenue_schedules", "frn_biz_portal_tokens", "users", bizbillingrepo.BillingPeriodIndex, bizbillingrepo.NotificationOutboxIndex, bizbillingrepo.OperationIndex, bizbillingrepo.JournalIndex, bizbillingrepo.StreamIndex, bizbillingrepo.CustomerBalanceIndex)
				})
				plan = &bizbilling.Plan{ID: uuid.NewString(), AppID: scope.AppID, Name: "Zero tax membership", AmountPaisa: 10000, Currency: scope.Currency, BillingCycle: bizbilling.BillingCycleMonthly, PricingModel: bizbilling.PricingModelFlat, Active: true, CreatedAt: time.Now().UTC()}
				require.NoError(t, svc.stores.Plans.Create(context.Background(), plan.ID, plan))
			} else {
				svc, plan, scope = legacySubscriptionFixture(t)
			}
			ctx := context.Background()
			_, err := svc.configSvc.UpdateConfig(ctx, scope.AppID, bizbilling.ConfigTypeTax, map[string]interface{}{"default_tax_rate": 18})
			require.NoError(t, err)
			req := &bizbilling.CreateInvoiceRequest{UserID: scope.UserID, Currency: scope.Currency, LineItems: []bizbilling.InvoiceLineItem{{Description: "Service", Quantity: 1, UnitPrice: 1001}}}
			old, err := svc.CreateOneTimeInvoice(WithBizOperationKey(ctx, "old-tax-invoice"), scope.AppID, req)
			require.NoError(t, err)
			old, err = svc.IssueInvoice(WithBizOperationKey(ctx, "issue-old-tax"), scope.AppID, old.ID)
			require.NoError(t, err)
			frozen, err := json.Marshal(old)
			require.NoError(t, err)
			_, err = svc.configSvc.UpdateConfig(ctx, scope.AppID, bizbilling.ConfigTypeTax, map[string]interface{}{"default_tax_rate": 0})
			require.NoError(t, err)
			preview, err := NewBizInvoiceService(svc).Preview(ctx, scope.AppID, *req)
			require.NoError(t, err)
			require.Zero(t, preview.TaxAmountPaisa)
			require.Equal(t, int64(1001), preview.TotalPaisa)
			draft, err := svc.CreateOneTimeInvoice(WithBizOperationKey(ctx, "new-zero-tax-invoice"), scope.AppID, req)
			require.NoError(t, err)
			require.Equal(t, int64(1001), draft.TotalPaisa)
			require.Zero(t, draft.TaxAmountPaisa)
			sub, err := svc.CreateSubscription(WithBizOperationKey(ctx, "zero-tax-subscription"), scope.AppID, &bizbilling.CreateSubscriptionRequest{UserID: scope.UserID, PlanID: plan.ID, Quantity: 1})
			require.NoError(t, err)
			require.NoError(t, svc.stores.Invoices.Refresh(ctx))
			invoices, _, err := svc.stores.Invoices.Find(ctx, bizbillingrepo.NewQuery(scope.AppID).Body("created_at", 100, 0))
			require.NoError(t, err)
			found := 0
			for _, inv := range invoices {
				if inv.SubscriptionID == sub.ID {
					found++
					require.Zero(t, inv.TaxAmountPaisa)
					require.Equal(t, int64(10000), inv.TotalPaisa)
				}
			}
			require.Equal(t, 1, found)
			current, err := svc.GetInvoice(ctx, scope.AppID, old.ID)
			require.NoError(t, err)
			currentJSON, err := json.Marshal(current)
			require.NoError(t, err)
			require.JSONEq(t, string(frozen), string(currentJSON), "issued invoice must not be repriced")
		})
	}
}

func TestBizTaxSavedZeroInclusiveAndLineOverrides(t *testing.T) {
	repo := &billingPreferencesRepo{}
	svc := NewBizConfigService(repo, zap.NewNop())
	ctx := context.Background()
	_, err := svc.UpdateConfig(ctx, "app", bizbilling.ConfigTypeTax, map[string]interface{}{"default_tax_rate": 0, "tax_inclusive": true})
	require.NoError(t, err)
	cfg, err := svc.TaxConfig(ctx, "app")
	require.NoError(t, err)
	items := []bizbilling.InvoiceLineItem{{Quantity: 1, UnitPrice: 1001}}
	got := bizbilling.ComputeInvoiceTotals(items, cfg, "")
	require.Equal(t, int64(1001), got.SubtotalPaisa)
	require.Zero(t, got.TaxPaisa)
	got, err = bizbilling.ComputeInvoiceTotalsChecked(items, cfg, "", nil)
	require.NoError(t, err)
	require.Equal(t, int64(1001), got.SubtotalPaisa)
	require.Zero(t, got.TaxPaisa)
	cfg.TaxInclusive = false
	rate := 18
	got, err = bizbilling.ComputeInvoiceTotalsChecked(items, cfg, "", []bizbilling.LineTaxOverride{{Rate: &rate}})
	require.NoError(t, err)
	require.Equal(t, int64(180), got.TaxPaisa, "explicit line override still wins")
	require.Equal(t, 1, repo.writes)
	require.Equal(t, 0, repo.config.Data["default_tax_rate"])
}
