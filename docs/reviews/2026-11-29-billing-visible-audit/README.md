# Local business billing visible audit

**Release decision: blocked.** 20 confirmed defect groups remain unfixed. Exhaustive acceptance coverage is incomplete; blocked/unverified cases are listed rather than counted as passes.

Started2026-11-29 at22:25IST (16:55UTC). Reporting timestamp: 2026-11-29T18:36:26.988Z. Same branch: `codex/business-billing-end-to-end`. Audited runtime implementation: `76aa556`. This change adds evidence and proposed repairs only.

The [HTML matrix](audit.html) contains the role/viewport, API, functional-case and per-control inventories. [Machine-readable evidence](audit-data.json) is included. The inbuilt browser blocked the local-file HTML preview; its script/data were checked, but its display and interactions remain unverified. Screenshots/raw fixtures stay in the ignored local evidence directory; no credentials or portal tokens are included here.

## What was verified

- 108 measured main-section layouts across owner/admin/editor/viewer at1440×900,375×812 and360×800; no page-width overflow in these captures. This does not certify every interaction.
- All71 registered business-billing write routes returned403 for the read-only viewer. Additional role, tenant, same-tenant customer and portal expiry/revocation checks are listed in the report.
- Mixed-tax preview:1650.00+252.00=1902.00. Legacy-compatible draft:1650.00+297.00=1947.00. Inclusive118.00 correctly split100.00+18.00. Explicit zero-tax failed.
- UI double-click protection passed for application/product/plan/invoice/subscription creation and offline payment/refund in the exercised flows; customer/coupon/meter creation and financial API retries failed. This is not a claim that all buttons are idempotent.
- Legacy issued details/currency remained frozen after defaults/profile changes. API draft edit, issue, send and void worked; void retains historical amounts and rejects payment.
-27 audit billing notifications reached local Mailpit; the separate billing delivery screen omitted them.

## Confirmed defects and concrete repairs

### FIN-01 — Repeated financial API requests create duplicate effects

**Technical severity:** critical. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Same key: payment returned two distinct IDs and paid increased 100000→120000 instead of 110000 paisa; refund replay recorded 2000 instead of 1000 paisa; draft and subscription retries each created two IDs.

**Source:** [internal/usecases/services/bizbilling_lifecycle_service.go:1199](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_lifecycle_service.go:1199), [internal/usecases/services/bizbilling_lifecycle_service.go:1234](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_lifecycle_service.go:1234), [internal/usecases/services/bizbilling_lifecycle_service.go:1365](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_lifecycle_service.go:1365), [internal/usecases/services/bizbilling_lifecycle_service.go:677](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_lifecycle_service.go:677).

**Proposed repair:** Add optional actor/app/route-scoped durable request receipts to legacy writers. Persist key plus canonical payload hash, conditionally create the resource, resume partial effects, replay the original response, reject changed-payload reuse. Preserve no-key client contracts and all existing IDs; do not deduplicate legitimate separate purchases by name or amount. Independently fix and regression-test each writer, including concurrent workers and lost responses.

**Evidence:** payment-api-idempotency.json, refund-api-idempotency.json, creation-api-idempotency.json.

### DATA-01 — Customer Create User double-click creates two customers

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

One visible double-click created two Nisha Kapoor records with different IDs and the same email/time.

**Source:** [ui/src/components/AppUsers.tsx:110](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/AppUsers.tsx:110), [ui/src/components/AppUsers.tsx:127](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/AppUsers.tsx:127), [ui/src/components/AppUsers.tsx:544](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/AppUsers.tsx:544).

**Proposed repair:** Add a synchronous in-flight guard and disabled pending state, retain one request key across uncertain retries, and implement optional scoped server creation receipts. Keep existing duplicates and their references unchanged.

**Evidence:** confirmed-customer-duplicate.json, customer-duplicate-observation.json.

### DATA-02 — Advanced creation double-clicks duplicate coupons and meters

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Two AARAV10 coupons and two Alterations completed meters were stored after their respective Create double-clicks.

**Source:** [ui/src/components/biz-billing/BizBillingSalesPanel.tsx:69](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSalesPanel.tsx:69), [ui/src/components/biz-billing/BizBillingSalesPanel.tsx:228](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSalesPanel.tsx:228), [ui/src/components/biz-billing/BizBillingOpsPanel.tsx:69](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingOpsPanel.tsx:69), [ui/src/components/biz-billing/BizBillingOpsPanel.tsx:207](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingOpsPanel.tsx:207).

**Proposed repair:** Use the existing guarded action pattern with a synchronous ref and disabled Create button, plus stable server operation keys. Add one concurrent/retry regression per creation endpoint. Do not remove historical duplicate codes/meters automatically.

**Evidence:** duplicate-coupons.json, usage-meter-create.json, extended-state.json.

### TAX-01 — Explicit zero business tax silently becomes 18 percent

**Technical severity:** critical. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Saved tax config contained default_tax_rate:0; both UI and API previewed USD10.01 as subtotal1001, tax180, total1181 paisa instead of1001 total.

**Source:** [internal/domain/bizbilling/tax.go:11](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/domain/bizbilling/tax.go:11), [internal/usecases/services/bizbilling_config_service.go:122](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_config_service.go:122), [ui/src/components/biz-billing/BizBillingSettings.tsx:103](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSettings.tsx:103).

**Proposed repair:** Represent explicit zero separately from an absent legacy default (presence-aware config or an additive explicit exemption/tax-mode field). Keep the historical unspecified default contract, honor explicitly selected no-tax billing, and regression-test preview, draft, subscription, inclusive tax and issued snapshots. Never reprice issued records.

**Evidence:** zero-tax-settings-persisted.json, zero-tax-usd-preview.json, final-api-cases.json.

### SUB-01 — Cancel at period end cancels immediately

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

UI promised end-of-period cancellation; stored status became canceled immediately, cancel_at_period_end:false, while period end remained2026-12-29.

**Source:** [ui/src/components/biz-billing/BizBillingSubscriptions.tsx:47](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSubscriptions.tsx:47), [internal/interfaces/http/handlers/biz_billing_handler_lifecycle.go:179](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/interfaces/http/handlers/biz_billing_handler_lifecycle.go:179).

**Proposed repair:** Send the existing ?at_period_end=true query parameter from this UI action. Keep the legacy endpoint contract; test that status/entitlement stays active until the period boundary and existing invoices remain unchanged.

**Evidence:** subscription-cancel-at-period-end.jpg, owned-state.json.

### SUB-02 — Quantity-only change routes through same-plan rejection

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Keeping the current plan and selecting quantity2 with immediate timing produced a generic error and kept quantity1. Changing to another plan and back succeeded.

**Source:** [ui/src/components/biz-billing/BizBillingSubscriptions.tsx:24](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSubscriptions.tsx:24), [internal/usecases/services/bizbilling_lifecycle_service.go:370](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_lifecycle_service.go:370), [internal/usecases/services/bizbilling_lifecycle_service.go:422](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_lifecycle_service.go:422).

**Proposed repair:** Omit plan_id when unchanged so quantity-only updates reach the existing quantity update path; retain proper ChangePlan proration for a different plan. Test flat/per-unit quantities and same-plan updates without changing old API payload meanings.

**Evidence:** subscription-quantity-only-rejected.json, subscription-upgraded.json, subscription-downgraded.json.

### FIN-02 — Invoice refund summary remains zero after cash refunds

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Payment/receipt reported INR1000 refunded (later another INR20 on a different payment), but AUD-000001 still showed Cash refunded INR0.00 after refresh. Historical paid1200 and due747 were intentionally retained.

**Source:** [internal/usecases/services/bizbilling_lifecycle_service.go:1365](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_lifecycle_service.go:1365), [ui/src/components/biz-billing/BizBillingInvoices.tsx:81](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingInvoices.tsx:81), [internal/usecases/services/bizbilling_invoice_service.go:152](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_invoice_service.go:152).

**Proposed repair:** Provide a correctly scoped legacy refund aggregate or a typed legacy fallback from original linked payments; keep original paid facts and outstanding amounts under the agreed refund semantics. Reconcile document, portal and dashboard summaries and test partial/full refunds.

**Evidence:** invoice-after-refund-refreshed.jpg, partial-refund.jpg, portal-360-invoice.json.

### REP-01 — Revenue collected is zero despite recorded payments

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Legacy revenue response reported total_collected_paisa:0 and an empty month series while successful cash payments totaled120000 paisa gross. Invoice analytics recorded those payments.

**Source:** [internal/usecases/services/bizbilling_analytics_service.go:44](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_analytics_service.go:44).

**Proposed repair:** Use the actual success/payment status vocabulary instead of filtering only completed. Define and label gross collections, refunds and net receipts separately; retain currency separation. Test successful, partially refunded and fully refunded legacy payments against list/statement totals.

**Evidence:** extended-state.json, analytics-loaded.json.

### PORT-01 — Portal waits for payment without opening checkout

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Legacy pay response contains order metadata but no key_id. The UI nevertheless entered Awaiting payment confirmation with Check payment status, although no checkout opened and the invoice stayed partially paid.

**Source:** [ui/src/hooks/useBizRazorpayCheckout.ts:64](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/hooks/useBizRazorpayCheckout.ts:64), [internal/interfaces/http/handlers/biz_portal_handler.go:213](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/interfaces/http/handlers/biz_portal_handler.go:213), [ui/src/pages/portal/PortalInvoice.tsx:25](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/pages/portal/PortalInvoice.tsx:25).

**Proposed repair:** Validate descriptor capability before entering pending. Show a clear unavailable/contact-business state for legacy metadata without a checkout key or operation, and disable unsupported payment affordances. Preserve the legacy metadata response and never label an unstarted checkout pending/paid.

**Evidence:** portal-375-invoice-pending-without-checkout.json, extended-security.json.

### DEL-01 — Messages/receipts omits legacy billing deliveries

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Twenty-seven audit notifications were sent through the legacy pipeline and reached local Mailpit; the billing delivery API/page still returned zero records.

**Source:** [ui/src/components/biz-billing/BizBillingDeliveries.tsx:10](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingDeliveries.tsx:10), [internal/usecases/services/bizbilling_notifier.go:139](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_notifier.go:139).

**Proposed repair:** Expose a clearly distinguished, read-only legacy delivery history or explain the capability boundary explicitly. Correlate message IDs to original invoices/payments. Never automatically resend uncertain or already sent messages while bridging the views.

**Evidence:** notifications-evidence.json, billing-deliveries.jpg, extended-state.json.

### DEL-02 — Estimate email subject contains an unresolved company variable

**Technical severity:** medium. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Mailpit received Estimate EST-000001 from <no value>.

**Source:** [internal/usecases/services/bizbilling_estimate_service.go:207](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_estimate_service.go:207), [internal/usecases/services/bizbilling_notifier.go:47](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_notifier.go:47).

**Proposed repair:** Populate company_name from the saved business branding in estimate Send; validate required template variables before dispatch and add a rendered-email regression. Keep business-edited template content intact.

**Evidence:** notifications-evidence.json.

### VAL-01 — Invalid GSTIN and state text persist

**Technical severity:** medium. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

INVALID123 and XX saved and reloaded in a fresh visible tab.

**Source:** [ui/src/components/biz-billing/BizBillingSettings.tsx:104](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSettings.tsx:104), [internal/usecases/services/bizbilling_config_service.go:269](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/usecases/services/bizbilling_config_service.go:269).

**Proposed repair:** Keep GSTIN optional. Validate provided format/checksum and recognized state code on both UI/server, explain the fields with examples, and check state agreement when both are supplied. This audit does not establish a legal tax classification.

**Evidence:** checks.json, audit-owner-settings-invalid-gstin-persisted.jpg.

### A11Y-01 — Touch controls are below the requested44px minimum

**Technical severity:** medium. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Measured enabled New button at approximately70.25×28CSSpx on360px phone; default Save payment approximately113.60×32CSSpx. Shared button sizes use h-7/h-8.

**Source:** [ui/src/components/ui/button.tsx:22](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/ui/button.tsx:22), [ui/src/components/biz-billing/BillingForm.tsx:5](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BillingForm.tsx:5).

**Proposed repair:** Provide44×44minimum actual hit areas for interactive controls using the existing design primitives and responsive spacing. Preserve compact visual styling if desired, but verify non-overlapping hit targets, including icon actions and selects.

**Evidence:** primary-button-style.json, owner-final-mobile360-inventory.json.

### A11Y-02 — Primary-button text contrast is below AA

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Enabled12.8px/14px light text uses the captured coral primary background; calculated sRGB contrast is below4.5:1.

**Source:** [ui/src/index.css:15](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/index.css:15), [ui/src/components/ui/button.tsx:12](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/ui/button.tsx:12).

**Proposed repair:** Adjust the shared primary foreground/background pair to at least4.5:1 for normal-size text; test light/dark enabled, hover and focus states without inventing another billing-only style. Disabled controls are not used as contrast failures.

**Evidence:** primary-button-style.json, contrast.json.

### A11Y-03 — Advanced form fields and icon actions lack accessible names

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Contract/estimate/credit-note labels render as generic text without linked input IDs; coupon, expense, connector and customer icon actions appear as unnamed buttons.

**Source:** [ui/src/components/biz-billing/BizBillingSalesPanel.tsx:115](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSalesPanel.tsx:115), [ui/src/components/biz-billing/BizBillingOpsPanel.tsx:115](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingOpsPanel.tsx:115), [ui/src/components/AppUsers.tsx:589](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/AppUsers.tsx:589).

**Proposed repair:** Reuse BillingField or connect Label htmlFor to stable input IDs. Add contextual aria-label to each icon-only action, describe validation errors and verify names in the accessibility tree. Do not infer missing labels merely from the raw inventory display-name field.

**Evidence:** contract-mobile-form-filled.json, owner-desktop-advanced-sales-coupons.json, owner-desktop-advanced-operations-expenses.json.

### A11Y-04 — Closing a billing dialog loses keyboard focus

**Technical severity:** medium. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Shift+Tab/Tab wrapped inside New subscription correctly; Escape closed it but focus remained on BODY after settling instead of returning to the opener.

**Source:** [ui/src/components/biz-billing/BizBillingSubscriptions.tsx:50](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSubscriptions.tsx:50).

**Proposed repair:** Use the existing DialogTrigger pattern or retain the opener ref and restore focus with onCloseAutoFocus. Cover close, Escape, successful submit and failed submit for invoice/payment/subscription dialogs.

**Evidence:** keyboard-modal-focus.json.

### RBAC-01 — Viewer is offered customer write controls

**Technical severity:** medium. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Read-only viewer could open and submit Add User; server correctly returned403 and no customer was created. Import/edit/delete affordances are also displayed.

**Source:** [ui/src/components/AppUsers.tsx:110](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/AppUsers.tsx:110), [ui/src/components/AppUsers.tsx:332](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/AppUsers.tsx:332).

**Proposed repair:** Pass the effective role/canManageUsers permission into AppUsers and gate every mutation affordance, retaining server enforcement. Keep search/history readable for viewers and test role changes without exposing stale controls.

**Evidence:** viewer-customer-write-attempt.json, extended-security.json.

### RBAC-02 — Viewer cannot browse Advanced read-only tabs

**Technical severity:** medium. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

The outer fieldset disables Refresh and the Advanced inner tabs for viewers, including Analytics/Customer, rather than only mutation controls.

**Source:** [ui/src/components/AppBizBilling.tsx:80](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/AppBizBilling.tsx:80).

**Proposed repair:** Remove role disabling from the navigation/read-only container; pass granular manage permissions to mutation controls. Keep lazy-transition busy protection and all server write denials.

**Evidence:** viewer-desktop-advanced.json, viewer-mobile375-inventory.json.

### AUTH-01 — Logout calls a nonexistent endpoint

**Technical severity:** high. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Visible role switches logged404; fresh API request confirmed Cannot POST /v1/auth/logout. The real authenticated route is /v1/admin/logout. UI clears local credentials but server logout did not run.

**Source:** [ui/src/contexts/AuthContext.tsx:93](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/contexts/AuthContext.tsx:93), [internal/interfaces/http/routes/routes.go:637](C:/Users/Dave/the_monkeys/FreeRangeNotify/internal/interfaces/http/routes/routes.go:637).

**Proposed repair:** Call the existing authenticated /admin/logout route, retain local clearing in finally, and test that the fixture refresh session is actually revoked. Preserve compatibility through an additive alias only if established clients require it.

**Evidence:** final-api-cases.json.

### UX-01 — Unsupported legacy capabilities are presented as generic retry failures

**Technical severity:** medium. **Release blocker:** yes under the requested acceptance policy. **Status:** unfixed, locally reproduced.

Explicit tax overrides preview successfully but save409; credit balance returns409 requiring review, yet Retry customer credit is offered; scheduled subscription changes likewise hide the specific reason.

**Source:** [ui/src/components/biz-billing/BillingActions.tsx:60](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BillingActions.tsx:60), [ui/src/components/biz-billing/BizBillingInvoices.tsx:67](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingInvoices.tsx:67), [ui/src/components/biz-billing/BizBillingSubscriptions.tsx:32](C:/Users/Dave/the_monkeys/FreeRangeNotify/ui/src/components/biz-billing/BizBillingSubscriptions.tsx:32).

**Proposed repair:** Read lifecycle capabilities before offering unsupported actions. Surface the reviewed-upgrade reason for definitive non-retryable conflicts, preserve input, and offer a relevant next step instead of a retry loop. Do not enable collection or migrate historical records just to make a test green.

**Evidence:** legacy-override-rejection.json, customer-credit-api.json, automatic-collection-blocked.json.

## Coverage limits and next acceptance work

- **CSV-download — BLOCKED — tool:** Visible CSV Template click was attempted; download continuation stalled and expired. File contents/download completion and CSV import were not verified.
- **modern-journal-gateway — BLOCKED — configuration:** App lifecycle remains legacy; new_collection_enabled:false; no verified merchant. New journal, credits, scheduled changes, provider refunds/mandates/renewals/outbox replay need a controlled reviewed fixture.
- **genuine-historical-records — BLOCKED — absent fixtures:** Earlier authorized reset removed old invoices/plans; only the three pre-existing application records remain. Legacy-format records created in this audit are not genuine historical/grandfathered acceptance evidence.
- **full-control-activation — NOT COMPLETE:** Inventory is complete for the listed rendered billing sections, but every rendered control was not individually activated in every role/viewport. Populated next-page pagination, CSV import/export, delete/reject branches, all tax/proration permutations, provider races/webhooks and every keyboard journey remain unverified.
- **PDF-file-export — NOT VERIFIED:** Printable invoice view and saved issued document rendered. An actual saved PDF file/print preview was not verified after the download tool stalled.
- **runtime-network-capture — LIMITED:** Native local HTTP statuses and selected browser console observations were used. No complete browser HAR/network trace exists. The browser console buffer reset after tool recovery; a later empty buffer is not evidence of a clean entire session.

Real configured roles are owner, admin, editor and viewer. Customer access uses an opaque scoped portal credential. There is no separate Billing Manager/Accountant role in this implementation; those names were examples in the request and were not invented as roles. Cross-object denial uses404 for privacy; cross-application denial uses403, and missing/invalid/expired credentials use401. Expected negative4xx checks are distinguished from unexpected failures.

Touch target44×44 is the project requirement; it is not universally the WCAG2.1AA threshold. See [W3C target-size guidance](https://www.w3.org/WAI/WCAG21/Understanding/target-size). Primary text contrast calculated approximately2.99:1 against the required4.5:1 for normal text; see [W3C contrast guidance](https://www.w3.org/WAI/WCAG20/Understanding/contrast-minimum.html). No WCAG certification is claimed.

## State hygiene and delivery

Owned audit data was removed; the original three application records were preserved with unchanged before/after hashes. The cleanup command is safe to repeat and does not flush shared data or remove volumes. Foreign Docker resources are verified separately. No pre-existing duplicate app was deleted or merged. The original plan and feedback remain intact. Every future repair must stay on this branch in its own focused commit, with failing-then-passing regressions and visible verification; this report authorizes no production rollout.

## Engineering and growth boundary

Engineering status: audit findings documented; product fixes unimplemented, release blocked, production acceptance unperformed. Production registration baseline/current/net/deletions and date range are unknown because no production source was accessed. Local fixture counts are excluded. Active users, sessions, page views, search clicks, paying customers and revenue were not inferred. Growth/distribution unchanged: no outreach, activation or monetization evidence was generated.
