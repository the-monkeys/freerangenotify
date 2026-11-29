# App Business Billing Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Native execution is already selected by the user. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Complete app-scoped product/subscriber billing with each business's own Razorpay account, both collection modes, recoverable accounting, and responsive business/customer experiences without losing existing data or integrations.

**Architecture:** Retain `/v1/biz/*`, its Elasticsearch records, and the existing service facade. Add a small, ordered financial-operation journal with versioned projections, encrypted merchant connections, and durable gateway/notification processing. Activate the upgraded lifecycle per app; never dual-write through old and new financial paths.

**Tech Stack:** Go 1.26.1, Fiber 2, Elasticsearch 8.18.0 fixture (matching the committed Compose image), Redis 7, existing Razorpay Go SDK, React 19, TypeScript, Vite, and the locked Playwright version on Ubuntu 24.04 for browser CI. No new database, crypto implementation, or runtime browser/PDF service.

**Spec:** `docs/superpowers/specs/2026-11-11-business-billing-end-to-end-design.md` (user approved 2026-11-11).

**Execution:** All six phases, native implementation, one branch: `codex/business-billing-end-to-end`. Base `94acfe1`; design commit `dcff935`. This document is the authoritative local plan, decisions, feedback and handoff record. Read the current-state section first; dated execution entries below are historical evidence, not the current task status.

## Current state and handoff — updated 2026-11-29

- **Active delivery:** The original six billing phases remain implemented. The approved navigation follow-up (Tasks26–32) is complete for its scoped local/CI acceptance on the same `codex/business-billing-end-to-end` branch. Final implementation76aa556 passed all eight jobs in CI46205400125, including both image builds,345required billing checks with0skips,70financial browser cases,66navigation/mocked browser cases plus1configuration skip,34documentation browser cases and the separately configured legacy-signup case. The previous3937b74 run's360px failure remains recorded below. Subsequent handoff documentation does not change the verified runtime implementation. No production deployment or acceptance is claimed.
- **Visible behavior:** Desktop billing uses all nine directly visible, one-click destinations in the Templates-style card header, with existing Button components. Phone/tablet retain the approved compact section picker and application bottom navigation. The scrollbar-width jump and first-load Advanced-panel collapse were repaired separately; actual inbuilt-browser recordings and390/768/1280CSS-pixel checks are retained privately. These checks used no financial writes.
- **Current local runtime:** One saved six-service FreeRangeNotify project is running and healthy, with rebuilt backend/UI images, telemetry disabled and email isolated to its own Mailpit. The user-authorized reset described below superseded the old smoke-test dataset. The fresh account has three saved applications: both original Aarav Textiles duplicates and the single Bengaluru application used for the passing idempotency check. Preserve all three and all foreign Docker projects/volumes, including IBI. Do not restore the old dataset or reset again.
- **Remaining scope:** Original walkthrough feedback remains recorded below. Navigation-specific items2,3,9,10,12,13 have implementation, visible acceptance and passing final CI evidence. Two minor navigation-history follow-ups remain explicitly deferred. GST/settings validation, financial-display issues, input guidance, save-model design, other creation actions and real-provider/manual-payment walkthroughs are not silently counted as fixed. Logo replacement remains optional and unimplemented.
- **Delivery constraints:** Same branch, separate commit per fix, visible inbuilt browser for local UI testing, backward-compatible routes/APIs and preserved data. Branch publication and non-deploying CI are authorized. No PR, merge, production deployment, real charge or external notification is authorized. Use the existing private local runtime configuration; do not load production secrets or start a second cluster.
- **Inventory and production boundary:** The walkthrough inventory is scoped and incomplete for the overall platform:7observed failures,1inspection gap,10UX/feature suggestions and optional logo item19. Navigation fixes are locally tested and committed/pushed; production deployment/acceptance is unperformed. Financial and operational follow-ups remain separate. No production registration or growth data was accessed in this FreeRangeNotify navigation task on2026-11-29: previous verified total, current verified total, net increment and deletions are unknown; no comparable date range or production source is established here. The three localhost applications are excluded from production registrations. Active users, sessions, page views, search clicks, paying customers and revenue remain distinct and unverified. No outreach or growth activation was performed for this fix; no prospect tracker/operations scorecard was found in this repository. Do not treat these development results as measured business growth or import them into Monkeys production counts.

## Earlier billing checkpoint — historical 2026-11-17

The entries in this section describe the earlier billing milestone and saved dataset; the current state above and dated user-authorized reset below supersede their runtime/resume instructions. Their implementation and verification history is retained.

- **Scope:** Business billing inside an application for the business's own customers. Gateway-free invoicing and recording received cash/direct-UPI/bank payments remain available. A business choosing online collection uses its own Razorpay account; connecting a gateway is optional for manual billing. Support invoice/payment-link and customer-authorized automatic collection, selected per subscription. Notification delivery credits and platform subscriptions remain separate financial systems.
- **Current implementation:** All six implementation phases are complete on `codex/business-billing-end-to-end`. CI44105923469 passed all eight jobs for implementation59be7bb, including required billing, race, browser, recovery and image-build checks. Two local recovery rehearsals also passed. The saved walkthrough project has been rebuilt/restored with its three volumes, one running cluster, telemetry off, zero restarts and exactly unchanged saved billing sources. The guided user smoke test and real Razorpay test-account acceptance remain unfinished. Branch publication for CI is authorized; no PR or production deployment is authorized.
- **Phase 3 progress:** Tasks 12–15 are complete locally. Final verification covered 72 unique targeted billing checks with no required skips, including 250 due subscriptions, concurrent schedulers, manual and provider-authorized collection through real local stores/HTTP, and durable invoice/receipt/reminder delivery. The broad batch's only failures were reused synthetic test IDs; the test-only correction was followed by all 17 delivery/domain/HTTP checks passing. No production source changed between those batches. Generated references, documentation checks and the outgoing secret scan passed. Phase 4 implementation is complete; its joint UI smoke test remains pending.
- **Phase 4 progress:** Task 16 is complete locally: guided setup/readiness, app-scoped form-currency preferences, typed business/tax/numbering settings, write-only per-business payment-account controls, paged catalog and add-on management, and caller-role-aware editing. All 24 browser cases passed at 360/390/768/1280 widths (light settings/CRUD and dark keyboard flows), including app-switch races, errors, concurrent account revision recovery and secret clearing. Two backend contracts passed, covering all four caller roles and currency validation. All 98 existing billing API transport bodies were preserved during extraction. Production UI build, generated references and documentation checks passed. Task 17 is also complete: searchable customer selection, invoice preview/issue, correct paid/credit/refund display, manual payments, subscription collection choices, refunds and delivery recovery. The temporary legacy financial component has been removed. Combined setup/financial verification passed 44 browser cases and the production UI build. Task 18 is complete: digest-only new portal credentials, original legacy expiry, revocation, customer-scoped APIs and Redis rate limiting with privacy before logging/tracing. Nine targeted contracts passed, including the signed callback after expiry. Task 19 implementation is complete: customer-only portal, verified checkout/authorization state, private document printing, mobile/light/dark layouts, scoped public transport and initial-page privacy. The combined 64-case browser suite passed; the final 19 portal checks passed after the paging/header correction. Generated references/check, TypeScript, production UI build and documentation checks passed. The user subsequently authorized rebuild/start. Backend/UI images and runtime checks passed; the joint on-screen smoke test is now paused at the user’s request. Real-provider canary remains pending.
- **Current local runtime:** Down at the user’s latest request; verified zero project containers and all three named volumes preserved. Backend/UI images were successfully rebuilt before the walkthrough. Reuse this same project/volumes when the user resumes; no telemetry stack or other project changes. Do not start containers or continue testing automatically.
- **Guided smoke-test resume point:** Customer search, INR default and live server tax preview passed. Saved a new clearly labelled local test draft `INV-000002`: INR 10.00 subtotal + INR 1.80 tax = INR 11.80 total/due, INR 0 paid. The original overdue USD invoice remains. Paused immediately after the saved draft appeared; refresh-persistence, issuing, manual payment, refund, receipt and customer portal checks remain to walk through. No payment or real charge was made. When the user returns, start the existing images/project, refresh the draft to verify persistence, then continue one visible step at a time while the agent operates and the user asks questions.
- **Phase 1 verification evidence:** 115 top-level billing tests across seven packages; broader short suite across 63 packages; nine legacy HTTP end-to-end scenarios; six live lifecycle HTTP boundary checks; four fixture-safety tests; generated API check and UI production build all passed. This is local evidence, not live-provider or production verification.
- **Phase 2 verification evidence:** 149 billing regressions across nine packages passed with zero skipped cases; the final terminal-refund correction was followed by 17 refund/provider/HTTP regressions passing with zero skips. The broader short suite passed (36 tested packages plus 32 packages compiled without tests), as did generated-reference consistency, documentation contracts, TypeScript examples, webhook examples, seven Node safety checks, UI type checking and the Vite production build. Native main-Compose backend/UI builds and additive setup passed. One cluster/five services are running with zero restart counts and telemetry disabled. Read-only API checks verified merchant readiness/status routes and rejection of an unsigned callback with 401. The smoke subscription/invoice/payment documents match their pre-rebuild snapshot exactly; the UI serves the updated guide and API reference. Payment/refund execution used local fixtures only; a real Razorpay test-mode canary remains unperformed.
- **Guided setup/lifecycle smoke:** Created Smoke Test Product, Smoke Test Monthly (USD 10/month), and Smoke Test Customer in the local test application LocalOnly-Billing. Created a quantity-one subscription with no trial, generated its first invoice, and verified pause/resume restored the subscription to active without creating an extra invoice or payment.
- **Saved financial result:** At the end of the guided test there was exactly one active subscription and one open invoice; subtotal USD 10.00, test tax USD 1.80, total/due USD 11.80, actual paid USD 0.00, and zero payment records. The current UI incorrectly renders USD 11.80 under Amount Paid; this is a confirmed display mapping bug, not a collected payment. Actual payment collection/manual payment entry has not been exercised through this UI. The legacy HTTP payment flow was covered by automated checks. Before the Phase 2 rebuild, the existing scheduler had marked the immediately-due unpaid invoice overdue and its subscription past due (2026-11-11 22:30 UTC). The one invoice remains USD 11.80 due, USD 0.00 paid, with no payment records. Preserve these current records and statuses; do not reset them to make a demo appear paid or active.
- **Deferred user findings:** (1) INR-first selectable default currency, preserving alternate currencies and existing historical amounts; (2) app-scoped searchable customer picker for large customer lists; (3) correct Amount Paid mapping. These belong to Phase 4 Tasks 16/17. Currency is also tracked in [GitHub issue 130](https://github.com/the-monkeys/freerangenotify/issues/130). Real-time FX conversion and conversion charges remain separate future design. The user explicitly requested recording these findings and continuing the plan rather than implementing them during the smoke test. A started two-line paid-column edit was reverted; no running UI update or money change was made for it.
- **Additional observation for later triage:** Leaving the customer phone number empty resulted in the list displaying only the selected country code. Preserve this observation alongside the three user-prioritized findings; do not silently treat it as fixed.
- **Compatibility and rollout:** Existing applications remain on their legacy lifecycle. New collection activation defaults off. Migration requires explicit review, currency decisions and drained-writer readiness. No historical money, invoice identifiers, balances, SSE contracts or existing integrations may be silently rewritten.
- **Local resources:** At most one FreeRangeNotify Compose cluster at a time, including test fixtures. Use the main `docker-compose.yml` with the existing private local override; never use the telemetry Compose file locally. Telemetry is disabled. Preserve local volumes and all production data; leave other projects' clusters alone. The current local UI is `http://127.0.0.1:18762` and API is `http://127.0.0.1:18761`; runtime configuration and synthetic credentials stay in private scratch, never in this document or commits.
- **Permissions:** Native execution and local commits on the same branch are approved. The user permits optional pushing of this branch, but explicitly forbids opening a pull request until instructed. A proposed Saturday merge is a planning target, not authorization to merge, deploy, make live charges, send external notifications or migrate production. Report publication status accurately.
- **Milestones:** Proposed PR review Saturday, 2026-11-14; business presentation Sunday, 2026-11-15. Readiness depends on the implemented and verified demonstration path, not the calendar alone. Phase 4 owns responsive billing UI; Phase 6 owns broader regression and release evidence. The wider nontechnical-user application restructuring is deferred until the six phases finish.
- **Continuation:** Use this document as the single source of truth for task order, approvals and deferred scope. Private `.superpowers/sdd/2026-11-11-business-billing-end-to-end/` files contain supporting logs, ownership manifests and transient runtime state; they are evidence, not an alternate plan. Do not load production `.env`, start another cluster, create a PR or expand scope merely to recover context.

## Global Constraints

- Preserve existing routes, authentication, RBAC, identifiers, response envelopes, amount units, and status meanings. Add optional fields and endpoints; do not rename legacy fields.
- Missing subscription collection mode means `invoice`; existing records never acquire a payment mandate or automatic charges through migration.
- Existing `frn_biz_*` records and indices are retained. Do not reindex into empty replacements, delete history, regenerate invoice numbers, or recalculate issued historical totals.
- Preserve stored currencies and minor units. Never sum currencies or silently convert them.
- Each business choosing online collection connects its own Razorpay account; platform notification-credit purchases and workspace licensing are outside this project. Do not require merchant onboarding for issuing an invoice, recording authorized manual cash/direct-UPI/bank receipts, or sending the corresponding receipt.
- Upgrade the billing lifecycle per app through an explicit, recorded readiness/cutover step. Apps not yet upgraded retain their legacy API behavior.
- Initial automatic collection supports fixed-amount INR plans with cycles and terms supported by the connected merchant's Razorpay Subscriptions capability. Unsupported combinations are rejected before authorization.
- Automatic collection freezes its invoice total and excludes manual collection/adjustment until the debit is captured or definitively stopped. Verified unexpected money is recorded and reconciled, not discarded.
- No negative customer balance or implicit reopening of another invoice to fund a refund. Spent overpayment credit restricts refundability.
- At 360, 390, 768, and 1280 CSS pixels, primary actions and forms must work without page-wide horizontal scrolling. Test light/dark modes, keyboard focus, and permissions.
- Reuse existing infrastructure; no new database. Production remains untouched unless a later rollout is authorized.
- Keep at most one owned FreeRangeNotify Compose project running, reuse it for local tests and UI, and never start local telemetry services. Preserve volumes and leave other projects' resources untouched.
- No pull request may be opened until the user explicitly instructs it. Optional branch pushing is permitted, subject to secret checks and deployment-trigger inspection; it does not authorize merging or production deployment.
- Do not touch the user's existing changes in `cmd/frn/admin.go`, `cmd/frn/config.go`, or `docker-compose.yml`, or unrelated untracked files. Do not stage whole directories or run destructive cleanup.
- No live payment, production backup/migration, deployment, GitHub issue comment/closure, or external notification is authorized by this plan. Provider test-mode canaries require supplied test configuration; local fixtures are not real-provider evidence.
- Each task follows a failing-test → minimal implementation → passing-test cycle, except baseline characterization which must pass on the old behavior. Commit only that task's explicit files. Stop and investigate failures rather than weakening assertions.
- Every task adding/changing a public route or documented DTO includes its annotations and generated reference updates in the same commit, not only in Phase 5. Its allowed companion files are `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`, `ui/public/swagger.json`, `docs/openapi/swagger.yaml`, `docs/openapi/otp.yaml`, `docs/openapi/whatsapp-rich.yaml`, and affected `tests/contracts/routes_test.go`/router fixtures. Run `go run ./cmd/docsgen` followed by `go run ./cmd/docsgen -check`; never hand-edit generated payloads. Task 22 adds full recipes and consolidates coverage.

## Review Focus

1. **RF1 — spoofed replay identity:** changing the event-ID header on the same signed body cannot settle twice; reusing an event ID with different bytes cannot suppress a legitimate payment. Task 10 tests both.
2. **RF2 — uncertain external effects:** a gateway succeeds, then the response/persistence is lost during key rotation. Recovery must find the original result, not repeat the order/refund/mandate. Tasks 9 and 11 test this.
3. **RF3 — live cutover races:** a legacy request starts before app activation or a merchant-slot switch; it cannot commit through a stale writer or settle against the new merchant. Tasks 6 and 8 test fencing and immutable bindings.
4. **RF4 — credit provenance under concurrency:** refund and credit spend race against the same overpayment. The accepted total never exceeds available source funds and creates no hidden debt. Tasks 5 and 11 test this.
5. **RF5 — portal expiry mid-payment:** a customer link expires after checkout begins. A verified gateway capture still settles once; the expired link grants no fresh access. Tasks 18 and 19 test both sides.

## Files and shared decisions

Keep `BizLifecycleService` and its constructor/callers compatible; optional dependencies can be installed by explicit setters. Move only cohesive responsibilities into `bizbilling_*` collaborators. Domain types remain in `internal/domain/bizbilling`; persistence remains in `internal/infrastructure/bizbillingrepo`. Do not create a second billing engine/package tree.

The following named contracts are defined by the task that owns their file. Later tasks consume them unchanged:

- `Scope{AppID, UserID, Currency string}` identifies a customer/currency financial stream. `GatewayMode` is `test|live`. `GatewayRef{ConnectionID, AccountID string; Mode GatewayMode; CredentialRevision int64}` is immutable on a transaction.
- `LifecycleState{AppID, PrimaryCurrency string; LifecycleVersion int; Status string; Epoch int64; MutationPermits map[string]MutationPermit; MerchantSlots map[GatewayMode]string}`. Versions: 1 legacy, 2 journal. States: `legacy|preparing|ready|activating|active`. Missing state reads as legacy. `MutationPermit{AppID,WriterID,OperationID string; Epoch int64; StartedAt,ExpiresAt time.Time}` fences every financial writer. Derive active-writer counts from registered permits; do not maintain an unrelated counter. Expired legacy permits require source/operation recovery review before clearing, not automatic permission to activate.
- `Command{Scope Scope; Kind CommandKind; IdempotencyKey string; Payload json.RawMessage}` uses a closed set of explicitly decoded financial command kinds. No arbitrary JSON patch/expression execution. `OperationResult{OperationID string; Status string; ResourceID string; Sequence int64}`; statuses `pending|applying|completed|rejected`. An accepted journal fact is immutable; rejection is possible only before that fact exists.
- `JournalEvent{ID, OperationID, IntentHash string; Scope Scope; Sequence int64; Kind CommandKind; Payload json.RawMessage; Notifications []NotificationIntent; OccurredAt time.Time}`. Its typed payload carries exact money effects and resource IDs; it is not a generic workflow DSL.
- New indices only: `frn_biz_lifecycle_states`, `frn_biz_operations`, `frn_biz_streams`, `frn_biz_journal`, `frn_biz_balances`, `frn_biz_gateway_connections`, `frn_biz_gateway_events`, `frn_biz_notification_outbox`, and `frn_biz_migration_reviews`. Add mappings; preserve existing index contents/mappings.
- Stream heads hold committed sequence, active operation, lease generation/owner, and migration fences. No unbounded list of past operation IDs in a customer document. Per-resource checkpoints and immutable journal entries provide replay evidence.
- Safe projection reads must honor the active stream operation. Before final commit, its tentative projections are used only by the owning operation/reconciler; ordinary invoice/balance/statement APIs serve the last completed projection revision or a specific reconciliation-pending response. A competing request must not spend a partially projected balance or display a refund as completed. Historical/imported v1 records retain their normal reads until explicit cutover.
- New requests may send `Idempotency-Key`. Gateway effects and scheduled operations always derive deterministic keys. For legacy manual APIs without a key, separate submissions remain distinct intentional actions; give each accepted request an operation ID and make interrupted/uncertain requests resumable through that ID. The new UI retains the same key across retries. Do not pretend identical requests prove the user meant only one payment.
- `internal/domain/bizbilling/errors.go` owns typed/sentinel errors referenced below (`ErrIdempotencyConflict`, `ErrCurrencyMismatch`, `ErrAutomaticCollectionInProgress`, `ErrActiveLegacyWriter`, reconciliation-required, stale-permit, and busy/conflict errors). HTTP mapping preserves existing envelopes. `testutil.ErrUnownedFixture` is test-only and belongs to the fixture guard, not the business domain.
- `GET /v1/biz/operations/:id` exposes only the authenticated app's sanitized progress. Incomplete synchronous operations retain the existing error envelope plus additive `operation_id`, `operation_status`, and `retryable`; use 409 for competing/changed intents and 503 for unavailable or uncertain completion. Success retains existing envelopes/status codes and only follows required projections.
- Merchant management: `GET|PUT|DELETE /v1/biz/gateway-connections/:mode`; saving authenticates through a read-only API and deleting disconnects the active slot while retaining historical credentials; callback `POST /v1/webhooks/biz/razorpay/:connection_id`. These are separate from old connector callbacks and platform `/v1/billing/*` routes.
- Upgrade management: `GET /v1/biz/lifecycle`, `POST /v1/biz/lifecycle/prepare`, `POST /v1/biz/lifecycle/activate`; review `GET /v1/biz/lifecycle/reviews`, `POST /v1/biz/lifecycle/reviews/:id/resolve`. Existing `manage_billing` write authorization applies; app scope always comes from auth, never a body override.
- Add `collection_mode?: invoice|automatic`, `gateway_mode?: test|live`, and `change_timing?: immediate|next_period`. Missing mode stays invoice. Legacy manual change-plan without timing keeps immediate proration; new UI explicitly selects next period. Automatic currency/pricing/cycle incompatibility is a validation error, never fallback.
- Customer links stay under the existing `/v1/portal/:token` API and `/portal/:token` React paths. New v2 tokens are stored by digest, last 30 days by default (matching legacy TTL), and support revocation. Keep read-only legacy token lookup until its original expiry.
- Print-ready React invoice/receipt views supply an explicitly named **Print / Save as PDF** action using the browser print facility. Headless Playwright verifies actual PDF output in tests; do not deploy Chromium or add a server PDF library. Do not promise a server-generated PDF endpoint.
- `BizBillingConfig.NewCollectionEnabled` binds `FREERANGE_BIZ_BILLING_NEW_COLLECTION_ENABLED` and defaults false for v2 initiation/activation. It does not change unupgraded legacy API behavior. Disabling it blocks new checkout/mandate initiation and new FRN-originated automatic collection; callbacks, financial recording, and recovery remain enabled. **It does not stop Razorpay from collecting an existing authorized subscription**: stopping that requires a provider-confirmed pause/cancel. Runbooks and UI must state this explicitly.

## Fixture and command conventions

Task 1 creates `scripts/biz-billing-fixtures.mjs`. Commands below use:

`node scripts/biz-billing-fixtures.mjs run [--stack] -- <command> <args>`

The runner creates its own uniquely named/labelled Compose project using `tests/fixtures/biz-billing.compose.yml`; ES/Redis host ports are random and loopback-only. `--stack` builds and launches server/worker/migrate binaries from a temporary working directory containing an explicit fixture config. It never changes the user's Compose file or reads the workspace `.env`. Child environment is an allowlist; provider credentials, `NODE_OPTIONS`, arbitrary proxy settings, and user `VITE_*` values are excluded. Gateway calls use injected local HTTP fixtures, never real Razorpay keys.

The manifest `FRN_BIZ_FIXTURE_MANIFEST` records container IDs, owner labels, project name, addresses, and run ID. Tests verify that identity before any cleanup. `FRN_BIZ_REQUIRED=1` means missing billing flag/auth/fixtures fails, rather than skips. Existing optional integration entrypoints remain optional outside that mode. Remove only the runner's own verified containers/volumes/processes and temporary files. No production-like default URLs are accepted for required tests.

Go unit commands below use explicit package paths to avoid traversing `node_modules`. Run broader suites once per completed phase, and again only after a relevant change/failure. Assertion snippets specify acceptance checks after arranging the named scenario; task-owned fixtures must exercise real service/repository/handler paths, not duplicate implementation logic.

## Phase 1 — Compatibility and financial foundation

### Task 1: Characterize legacy contracts and introduce a disabled lifecycle gate

**Files:** Create `tests/fixtures/biz-billing/legacy-contracts.json`, `tests/fixtures/biz-billing.compose.yml`, `scripts/biz-billing-fixtures.mjs`, `scripts/biz-billing-fixtures.test.mjs`, `internal/testutil/bizbilling_fixture.go`, `internal/domain/bizbilling/scope.go`, `internal/domain/bizbilling/lifecycle_state.go`, `internal/domain/bizbilling/errors.go`, `internal/infrastructure/bizbillingrepo/lifecycle_state_repo.go`, `internal/usecases/services/bizbilling_lifecycle_gate.go`, `internal/usecases/services/bizbilling_lifecycle_gate_test.go`, `internal/interfaces/http/handlers/biz_billing_compatibility_test.go`, `internal/infrastructure/database/biz_billing_index_templates_v2.go`, `internal/config/biz_billing_test.go`; modify `tests/integration/biz_billing_e2e_test.go`, `internal/container/container.go`, `internal/config/config.go`, `config/config.yaml`, `internal/infrastructure/database/index_manager.go`, `cmd/migrate/main.go`.

**Interfaces:** Produce shared `Scope`, `GatewayMode`, and `GatewayRef` in `scope.go`, then `LifecycleGate.State(ctx, appID) (LifecycleState,error)`, `AcquireMutation(ctx, appID) (MutationPermit,error)`, `CheckMutation(ctx, MutationPermit) error`, and `ReleaseMutation(ctx, MutationPermit) error`. Permits register in durable app state and expire only into a recovery/drain check, not permission to overwrite an unknown operation. Initial wiring selects legacy behavior; activation is implemented in Task 6.

- [x] **1. Tests:** Capture legacy create/list/get, manual payment, immediate change-plan, error envelopes, invoice units/statuses, portal links, API-key/JWT/RBAC, feature-off routes, and platform-billing/SSE noninterference. Characterization must pass before modifications. Then add failing `TestBizLifecycleMissingStateUsesLegacy` and `TestBizRequiredFixtureRejectsUnownedEndpoint`:
  ```go
  require.Equal(t, 1, state.LifecycleVersion)
  require.Equal(t, "legacy", state.Status)
  require.ErrorIs(t, unownedFixtureError, testutil.ErrUnownedFixture)
  ```
- [x] **2. Red:** `node --test scripts/biz-billing-fixtures.test.mjs`; `go test -short ./internal/interfaces/http/handlers ./internal/usecases/services -run 'TestBiz(Legacy|Lifecycle)' -count=1`. New gate/safety cases must fail; legacy fixture differences must be understood before proceeding.
- [x] **3. Implement:** Add the runner/Go fixture guard and disabled gate with the signatures above; generate fixture JWT/encryption secrets at runtime, redact output, and preserve all existing constructor behavior. Add the default-false v2 collection flag and only the lifecycle-state index initially; Task 4 extends its mapping file. Wrap legacy as well as v2 financial facade entrypoints in durable mutation permits, carried in context, so preparation can drain all writers; check the permit before persistence and release only after writes finish. Required-fixture guards must run before suite setup/cleanup. Do not activate v2 apps or change legacy API defaults.
- [x] **4. Green:** Repeat focused tests, then run the legacy `TestBizBillingE2ESuite` through the owned `--stack` runner. Verify expected cases execute and feature/RBAC setup does not skip.
- [x] **5. Commit:** Stage only listed files; `git commit -m "test(biz-billing): pin legacy contracts and isolated fixture safety"`.

### Task 2: Checked money, explicit zero tax, and stable calendar anchors

**Files:** Create `internal/domain/bizbilling/money.go`, `money_test.go`, `calendar.go`, `calendar_test.go`, `tax_test.go`, `proration_test.go`; modify `tax.go`, `proration.go`, `invoice.go`, `credit_note.go`, `config.go` in that same domain directory.

**Interfaces:** Produce `CheckedAdd(a,b int64) (int64,error)`, `CheckedMul(a,b int64) (int64,error)`, `ProrateMinor(amount,numerator,denominator int64) (int64,error)`, `NextAnchoredPeriod(start time.Time, cycle BillingCycle, cycleDays, anchorDay int) (time.Time,error)`, and `ComputeInvoiceTotalsChecked(items []InvoiceLineItem,cfg TaxConfig,state string,overrides []LineTaxOverride) (InvoiceTotals,error)` with `LineTaxOverride{Rate *int; Exempt bool}`. Keep current public helpers as legacy wrappers; new journal writers use checked variants. Optional override fields distinguish explicit zero from omitted/legacy zero.

- [x] **1. Tests:** `TestBizMoneyOverflow`, `TestBizExplicitZeroTaxPreservesLegacyDefault`, `TestBizAnchoredCalendar`, `TestBizProrationTruncatesMinorUnits`; cover maximum integers, negatives, January 31 → February 28 → March 31, leap-day years, and partial periods.
  ```go
  require.Error(t, overflowErr)
  require.Zero(t, explicitZero.TaxPaisa)
  require.Equal(t, int64(1800), legacyDefault.TaxPaisa) // 10,000 taxable paisa
  require.Equal(t, "2027-03-31", march.Format("2006-01-02"))
  ```
- [x] **2. Red:** `go test ./internal/domain/bizbilling -run 'TestBiz(Money|Explicit|Anchored|Proration)' -count=1`.
- [x] **3. Implement:** Preserve truncation toward minor units using checked integer/rational arithmetic; validate rather than clamp invalid new inputs. Preserve issued snapshots and legacy defaults. Retain the original anniversary across short months; provider-confirmed periods take precedence for automatic collection.
- [x] **4. Green:** Repeat command; include table/fuzz seeds for boundary amounts and date arithmetic. No historical fixture changes.
- [x] **5. Commit:** Stage listed domain files; `git commit -m "fix(biz-billing): validate money and preserve billing anchors"`.

### Task 3: Conditional creation and pure optimistic-concurrency mutations

**Files:** Modify `internal/infrastructure/bizbillingrepo/store.go`, `lifecycle_repo.go`; create `versioned_store.go`, `versioned_store_test.go` in that directory; modify `internal/usecases/services/bizbilling_lifecycle_service.go` only to remove external effects from retryable mutation closures.

**Interfaces:** Produce `Version{SeqNo,PrimaryTerm int64}`, `Store[T].GetVersioned(ctx,id) (*T,Version,error)`, `CreateIfAbsent(ctx,id,doc *T) (bool,error)`, and `ReplaceVersioned(ctx,id,doc *T,expected Version) error`. Existing `Create/Update` signatures remain; immutable IDs use `op_type=create`. CAS retries are capped at 8, return conflict on exhaustion, and do no external work inside mutation callbacks.

- [x] **1. Tests:** `TestBizCreateDoesNotOverwrite`, `TestBizCASNoLostUpdate`, `TestBizCASPreservesUnknownFields`, `TestBizRetryDoesNotRepeatGatewayEffect`. Assert two concurrent increments survive, mismatched term/sequence produces 409, unknown optional source fields survive known-field edits, and gateway calls remain one outside CAS retries.
  ```go
  require.Equal(t, int64(2), storedCounter)
  require.Equal(t, "retained", raw["future_field"])
  require.Equal(t, 1, gatewayCalls)
  ```
- [x] **2. Red:** `node scripts/biz-billing-fixtures.mjs run -- go test ./internal/infrastructure/bizbillingrepo -run 'TestBiz(Create|CAS|Retry)' -count=1`.
- [x] **3. Implement:** Use actual ES sequence/term guards; retain unknown source keys while applying owned-field changes, including intentional removals. A blind full-document replace is not an OCC fix. Keep generic `BaseRepository` behavior outside this module unchanged.
- [x] **4. Green:** Repeat against real ES; kill one response/force contention in fixtures and verify bounded retry behavior.
- [x] **5. Commit:** Stage only listed files; `git commit -m "fix(biz-billing): fence concurrent document mutations"`.

Evidence: owned ES regression suite 9/9 PASS (13.554s), gateway retry regression PASS; full short domain/repository/service/handler suites PASS. Unknown write response tested through a disconnected HTTP transport; only confirmed version conflicts are retried.

### Task 4: Ordered journal and resumable projections

**Files:** Create `internal/domain/bizbilling/operation.go`, `internal/domain/bizbilling/balance.go`, `internal/domain/bizbilling/notification_intent.go`, `internal/infrastructure/bizbillingrepo/operation_repo.go`, `journal_repo.go`, `stream_repo.go`, `internal/usecases/services/bizbilling_operation_service.go`, `bizbilling_projection_service.go`, `bizbilling_operation_test.go`; modify `internal/infrastructure/database/biz_billing_index_templates_v2.go`, `internal/infrastructure/database/index_manager.go`, `cmd/migrate/main.go`, `internal/container/container.go`.

**Interfaces:** Produce `BizOperationService.Apply(ctx, Command) (OperationResult,error)`, `Get(ctx,appID,id string) (OperationResult,error)`, `Resume(ctx,appID,id string) (OperationResult,error)`, `Reconcile(ctx context.Context, limit int) (int,error)`; repository `Begin(ctx,Command) (*Operation,bool,error)`, `Claim(ctx,Scope,operationID string) (*StreamClaim,error)`, `Append(ctx,StreamClaim,JournalEvent) error`, and `Complete(ctx,StreamClaim) error`. `Operation` stores intent hash, immutable command, state, resource/effect references, and sanitized progress; `StreamClaim` carries scope, sequence, operation ID, owner, and fencing generation. Define `CustomerBalance{Scope Scope; AvailablePaisa,ReservedPaisa,LastSequence int64; UnresolvedLegacy bool}`, `BalanceAdjustment{DeltaPaisa int64; Reason string}`, and `NotificationIntent` from Task 15's contract now, to avoid forward type dependencies. Implement opening-balance/explicit balance-adjustment cases using private `buildFinancialEvent(ctx,Command,StreamClaim) (JournalEvent,error)` and `applyFinancialProjection(ctx,StreamClaim,JournalEvent) error`; Task 5 extends this closed dispatcher with remaining real commands, not a new financial-service hierarchy or test-only kinds.

- [x] **1. Tests:** `TestBizOperationReplay`, `TestBizProjectionCrashRecovery`, `TestBizProjectionReadDoesNotExposePartialCommit`, `TestBizLeaseCannotSkipAcceptedOperation`, `TestBizIdempotencyIntentConflict`. Inject failure after journal creation and after each resource projection; restart using persisted ES state. While interrupted, ordinary reads must return their last completed revision or reconciliation-pending error, never a newly spendable partial balance.
  ```go
  require.Equal(t, first.OperationID, replay.OperationID)
  require.Equal(t, int64(1), journalFacts)
  require.Equal(t, int64(400), balance.AvailablePaisa)
  require.ErrorIs(t, changedIntentErr, ErrIdempotencyConflict)
  ```
- [x] **2. Red:** Run the owned runner with `go test ./internal/usecases/services -run 'TestBiz(Operation|Projection|Lease|Idempotency)' -count=1`.
- [x] **3. Implement the concrete journal protocol:** conditionally persist immutable intent; claim the customer/currency stream by CAS; reserve sequence `committed+1`; validate against completed prior projections; CAS-freeze the computed event payload in the operation; conditionally append that exact immutable fact; apply each typed projection with its checkpoint in the same CAS as its money update; then complete and release the head. A second worker reads the already-frozen event, never recomputes prices/tax after lease transfer. Frozen/prepared facts cannot be discarded to let a different operation overtake them. The journal fact itself durably carries notification intents; Task 15 materializes outbox rows idempotently. Gate normal reads on completed projection revisions as specified above, including during a crash. Lease expiry transfers recovery of the **same** active operation, never permits the next operation to skip it. A validation failure before freezing can release/reject; once frozen, recovery must append/project or record an explicit compensation. External gateway waits occur outside this stream lock; money reservations are short, journaled commands. Reconciliation scans stable pages of 100, max 8 CAS attempts per update, with 30-second renewable worker leases. No generic saga/patch interpreter.
- [x] **4. Green:** Repeat, including parallel different invoices on one customer/currency, independent customers, and a lease transfer immediately before/after event freezing. A competing worker must reuse identical frozen bytes despite changed mutable configuration. Assert no duplicated financial effects and no unbounded per-customer dedupe arrays. Required projections must complete before synchronous success.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(biz-billing): journal financial operations with crash recovery"`.

Evidence: persisted ES replay, four response-loss boundaries, partial-read gate, lease transfer/frozen-byte reuse, rejection, first credit, schema fencing, bounded recovery/fairness PASS; repository refuses aborting frozen events and committing missing journal/projection. Final repeatable service suite55.367s; repository invariant suite0.634s.

### Task 5: Route every money writer through the protected path

**Files:** Create `internal/usecases/services/bizbilling_financial_commands_test.go`; move the private financial dispatcher/projection functions from Task 4 into cohesive `bizbilling_financial_commands.go` as they grow, preserving their signatures; modify `bizbilling_lifecycle_service.go`, `bizbilling_credit_service.go`, `bizbilling_coupon_service.go`, `bizbilling_estimate_service.go`, `bizbilling_usage_service.go`, `bizbilling_analytics_service.go` in services; modify domain `balance.go`, `invoice.go`, `credit_note.go`, `payment.go`; add handler tests in `internal/interfaces/http/handlers/biz_billing_operations_test.go` and handler file `biz_billing_handler_operations.go`; modify existing lifecycle/sales handlers and routes.

**Interfaces:** Consume Tasks 1–4 and extend their `buildFinancialEvent`/`applyFinancialProjection` functions. Produce `BizOperationService.Balance(ctx,Scope) (CustomerBalance,error)` using Task 4's model. Existing facade methods call `BizOperationService.Apply`; there is no extra Execute→Apply→Execute cycle. Typed command payloads cover invoice issue/amendment, manual payment/TDS, coupon reservation/release, late fee, write-off, void, credit note, retainer, balance adjustment/application/reversal, and refund reservation/settlement. `CreditLot{ID,SourcePaymentID,Currency string; OriginalPaisa,AvailablePaisa,ReservedPaisa int64}` records provenance. Keep facade methods and legacy DTOs; optional currency/idempotency flow is additive.

- [x] **1. Tests:** `TestBizAllMoneyWritersUseJournal`, `TestBizCurrencylessCreditRequest`, `TestBizCreditSpendRefundRace` (RF4), `TestBizCrossCurrencyCreditRejected`, `TestBizInvoiceAccountingInvariant`. Include indirect estimate conversion, usage billing, and coupon limits shared across customers; a global coupon redemption cap needs its own CAS reservation and recovery, not a customer lock alone.
  ```go
  require.Equal(t, "INR", defaulted.Scope.Currency)
  require.Equal(t, int64(0), doubleSpentPaisa)
  require.Equal(t, int64(1000), refundableAfterSpentExcess)
  require.ErrorIs(t, mismatchedCurrencyErr, ErrCurrencyMismatch)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services ./internal/interfaces/http/handlers -run 'TestBiz(AllMoney|Currencyless|CreditSpend|CrossCurrency|InvoiceAccounting)' -count=1`.
- [x] **3. Implement:** Protect all active-v2 entrypoints, including scalar user-balance mirrors and generic-store writes. Retain legacy behavior for non-upgraded apps. Invoice paid fact is not reversed by a cash refund; expose refunds separately. Frozen/automatic-owned invoices reject competing initiated payments/adjustments, while verified unexpected captures remain recordable. Preserve existing manual APIs without pretending no-key requests are deduplicable.
- [x] **4. Green:** Repeat; verify balances/statement/payment projections match journal facts after restart, concurrency, and a failure between projections. Existing financial response snapshots still match.
- [x] **5. Commit:** Stage listed files; `git commit -m "fix(biz-billing): protect balances and all monetary mutations"`.

### Task 6: Non-destructive inventory, review, and per-app cutover

**Files:** Create `cmd/migrate/biz_billing_v2.go`, `internal/usecases/services/bizbilling_migration_service.go`, `bizbilling_migration_test.go`, `internal/interfaces/http/handlers/biz_billing_handler_upgrade.go`, `internal/infrastructure/bizbillingrepo/migration_review_repo.go`; modify the lifecycle gate, `cmd/migrate/main.go`, container wiring, and routes.

**Interfaces:** Produce `Prepare(ctx,appID string,options MigrationOptions) (*MigrationReport,error)`, `Resolve(ctx,appID,reviewID string,decision LegacyResolution) error`, `Activate(ctx,appID,reportID string) error`. `MigrationOptions{DryRun bool; ExpectedReportID string}` defaults to dry run at both CLI/HTTP boundaries. `MigrationReport` includes source revisions/hash, resource counts, unresolved currency/ownership, missing references, legacy gateway bindings, checkpoint, and readiness. `LegacyResolution` carries actor, reason, assigned currency/reference, and expected source revision. CLI `migrate biz-billing-v2 --app-id ID` defaults to dry run; `--apply --report-id ID` is explicit. Dry-run reports use a deterministic content digest and are returned without persistence; explicit preparation persists a reviewed report before resolutions/activation.

- [x] **1. Tests:** `TestBizMigrationDryRunNoWrites`, `TestBizMigrationResumePreservesSources`, `TestBizAmbiguousCurrencyNeedsReview`, `TestBizCutoverFencesOldWriter` (RF3). Pause a real legacy mutation holding its permit while activation begins; neither a timed-out lease nor stale report permits activation over that unresolved writer.
  ```go
  require.Equal(t, before.SourceHashes, after.SourceHashes)
  require.False(t, report.Ready) // mixed/untraceable credit currency
  require.ErrorIs(t, activationErr, ErrActiveLegacyWriter)
  require.Equal(t, 2, activated.LifecycleVersion)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services -run 'TestBiz(Migration|Ambiguous|Cutover)' -count=1`.
- [x] **3. Implement:** Before opening-balance capture, acquire the app migration fence, stop admission of new app money writes, drain registered writers and accepted operations, and snapshot/check source revisions. All new instances must register permits for legacy as well as v2 writes; deployment must first drain binaries unaware of this protocol. Dry run only reads; reviewed apply writes additive opening facts/checkpoints, preserving original documents. Stale source/review hashes invalidate activation. Release back to legacy on aborted preparation, or switch atomically to v2 after complete projection/readiness checks. Primary-currency selection never relabels old credit; ambiguous money remains unavailable pending owner review. Re-running uses the same opening-event identities.
- [x] **4. Green:** Repeat with crashes at every migration stage, post-report source changes, old server-wide orders, and duplicate apply. Verify original totals/numbers/history unchanged and one active writer version per app. Do not run against production.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(biz-billing): add reviewed resumable app upgrades"`.

### Task 7: Fix audit date filtering (#67)

**Files:** Modify `internal/domain/audit/models.go`, `internal/interfaces/http/handlers/audit_handler.go`, `internal/infrastructure/repository/audit_repository.go`; create `internal/interfaces/http/handlers/audit_date_filter_test.go`, `internal/infrastructure/repository/audit_date_filter_test.go`.

**Interfaces:** Add `FromDate,ToDate *time.Time` and `ToDateExclusive bool` to `audit.Filter`; add local `parseAuditDateRange(from,to string) (*time.Time,*time.Time,bool,error)`. Date-only bounds use UTC; date-only end is next-day exclusive; RFC3339 timestamps retain exact instants. Both count/list use the identical range.

- [x] **1. Tests:** `TestAuditDateBounds`, `TestAuditDateFilteringKeepsTenantScope`: same-day date range includes 23:59:59.999, excludes next midnight, handles offsets, rejects malformed/reversed bounds with 400, preserves count/pagination and app ownership.
  ```go
  require.Equal(t, "2026-11-12T00:00:00Z", end.Format(time.RFC3339))
  require.True(t, exclusive)
  require.Equal(t, int64(2), filteredCount)
  ```
- [x] **2. Red:** `go test -short ./internal/interfaces/http/handlers ./internal/infrastructure/repository -run 'TestAuditDate' -count=1`.
- [x] **3. Implement:** Parse explicitly and add ES `created_at` range alongside existing app filters. Do not silently ignore invalid input or change other filters.
- [x] **4. Green:** Repeat; verify actual ES range/count once through the owned runner.
- [x] **5. Commit:** Stage listed files; `git commit -m "fix(audit): apply date range filters consistently"`.

Evidence: parser/HTTP validation and tenant-scoped List/Count tests PASS; owned ES same-day boundary/count/pagination PASS (6.67s); generated API references updated and docsgen -check PASS. Legacy page count envelope is retained.

**Phase 1 checkpoint:** Run focused domain/repository/service/handler suites and legacy compatibility fixtures. Report commits, executed test counts, unresolved migration cases, and the fact v2 activation remains off. No production writes or implicit rollout.

Phase 1 evidence (2026-11-12): 115 top-level billing checks across seven packages passed against owned local data; the broader short suite covered 63 packages including API route/contracts and SSE. Nine legacy HTTP end-to-end scenarios and six live lifecycle boundary checks passed. API generation/check, UI type-check/production build, and four fixture-safety tests passed. A fresh review's four important findings were reproduced and fixed in one verified pass. Native execution used checkpoint `7d8d895` plus one atomic final Task 5/6 commit because their remaining financial and migration wiring shares contracts.

The local UI/API/worker use one main Compose project, with telemetry disabled and synthetic credentials; other projects and production data were untouched. Existing apps remain legacy and new activation defaults off. Ambiguous historical money, active legacy writers, unfinished operations, legacy gateway bindings and unsupported active subscriptions block cutover. Operator currency review and drained-writer recovery are explicit audited actions. Merchant collection, recurring renewals, delivery outbox, the full billing UI overhaul and release rehearsals remain assigned to later phases. The guided user smoke test must finish before Phase 2.


## Phase 2 — Each business's Razorpay account

### Task 8: Encrypted merchant onboarding and immutable account binding

**Manual-mode compatibility requirement:** Razorpay is optional. Characterize `TestBizManualBillingDoesNotRequireMerchant` alongside the merchant tests: no merchant credentials, provider calls or gateway readiness requirement for manual invoice/cash/direct-UPI recording. Treat an already-passing manual path as baseline evidence, not as a missing-feature RED. Only online checkout/automatic collection require their supported merchant prerequisites. A manually entered UPI reference is staff-recorded evidence, not provider-verified settlement.

**Files:** Create `internal/domain/bizbilling/gateway.go`, `internal/infrastructure/bizbillingrepo/gateway_connection_repo.go`, `internal/usecases/services/bizbilling_gateway_connection_service.go`, `bizbilling_gateway_connection_test.go`, `internal/interfaces/http/handlers/biz_billing_handler_gateway.go`; modify lifecycle state slots, container/config bindings, index mappings, and routes. Reuse `internal/infrastructure/secrets/connection_codec.go` unchanged unless a narrowly tested compatibility extension is necessary.

**Interfaces:** `MerchantConnection{ID,AppID,AccountID string; Mode GatewayMode; Revision int64; Readiness string; Secrets map[string]channelconnection.EncryptedSecret}`; plaintext belongs only in write-only `MerchantPatch`/in-memory credentials. Produce `Save(ctx,appID string,mode GatewayMode,expectedRevision int64,patch MerchantPatch) (MerchantSnapshot,error)`, `Snapshot(ctx,appID string,mode GatewayMode) (MerchantSnapshot,error)`, `Resolve(ctx,GatewayRef) (MerchantCredentials,error)`, `Disconnect(ctx,appID string,mode GatewayMode,expectedRevision int64) error`.

- [x] **1. Tests:** `TestBizMerchantEncryptionAndRBAC`, `TestBizMerchantSlotSwitchKeepsOldOrder` (RF3), `TestBizMerchantRotationKeepsCallbackSecret`. Assert wrong-app AAD fails; reads/logs omit keys; test/live cannot cross; stale revision conflicts; old connection/account remains resolvable after slot replacement.
  ```go
  require.NotContains(t, responseBody, fixtureSecret)
  require.Equal(t, original.AccountID, oldOrderCredentials.AccountID)
  require.Error(t, crossAppDecryptErr)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services ./internal/interfaces/http/handlers -run 'TestBizMerchant' -count=1`.
- [x] **3. Implement:** Use existing AES-GCM binding with connection/app/mode/provider/field; reuse the configured encryption keyring, never the platform Razorpay keys. Changing merchant identity creates a new immutable connection; slot switching does not overwrite the old account. Retain referenced connection/secret revisions and block destructive deletion while in-flight effects exist. Validate credentials with a documented read-only API and pin the expected merchant account ID; show API authentication and signed-callback account verification as distinct readiness facts. A key prefix alone proves neither account ownership nor recurring capability. Do not assume a partner-only account API is available to ordinary merchants. Gate live automatic readiness on verified linkage/capabilities, and verify payment/order ownership using the pinned credentials on every financial settlement. Missing keyring fails onboarding closed.
- [x] **4. Green:** Repeat including unavailable retained key, previous webhook secret, disconnected slot with a late old capture, and permission denial.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(biz-billing): connect encrypted per-app Razorpay merchants"`.

Task 8 verification: owned local merchant/lifecycle regression batch passed (services 9.612s, provider 2.192s, handlers 0.231s, repository 0.210s; container/migrate compile passed). Includes real lost-write acknowledgments, expired metadata-fence recovery, unavailable retained keys and gateway-free cash/UPI/bank recording. API authentication alone leaves account verification and automatic readiness false. No live provider canary performed.

### Task 9: App-scoped orders and verified checkout

**Files:** Create `internal/infrastructure/payment/biz_razorpay.go`, `biz_razorpay_test.go`, `internal/usecases/services/bizbilling_checkout_service.go`, `bizbilling_checkout_test.go`; modify `internal/interfaces/http/handlers/biz_portal_handler.go`, container wiring, and domain gateway contracts. Keep platform `razorpay.go` behavior independent.

**Interfaces:** `GatewayFactory.For(ctx,GatewayRef) (BizGateway,error)`; `BizGateway.CreateOrder(ctx,OrderIntent) (GatewayOrder,error)`, `FindOrder(ctx,OrderIntent) (*GatewayOrder,error)`, `FetchPayment(ctx,paymentID string) (CapturedPayment,error)`, `VerifyCheckout(orderID,paymentID,signature string) error`. `OrderIntent` pins operation/invoice/account/mode/currency/amount/receipt; `CapturedPayment` carries provider IDs/account/captured status/amount/currency. `BizCheckoutService.Start(ctx,appID,userID,invoiceID string,mode GatewayMode,key string) (CheckoutDescriptor,error)` and `Verify(ctx,appID,userID,invoiceID string,proof CheckoutProof) (OperationResult,error)`. Descriptor adds public key ID, amount/currency, order ID, merchant display name, operation ID; no private credential.

- [x] **1. Tests:** `TestBizCheckoutMerchantIsolation`, `TestBizCheckoutVerifyServerFacts`, `TestBizOrderUnknownOutcomeDoesNotRecreate` (RF2). Cover paid/void/automatic-locked invoices, tampered signature, authorized-but-uncaptured payments, amount/currency mismatch, partial manual balances, and lost order response.
  ```go
  require.Equal(t, invoice.AmountDuePaisa, descriptor.AmountPaisa)
  require.Equal(t, 1, remoteOrderCreateCalls)
  require.NotEqual(t, "paid", uncapturedInvoice.Status)
  ```
- [x] **2. Red:** `go test ./internal/infrastructure/payment ./internal/usecases/services -run 'TestBiz(Checkout|Order)' -count=1`; real ES variants through runner.
- [x] **3. Implement:** Persist external-effect intent before API call; use bounded 10-second request timeout and cancelable HTTP transport. Reconcile exact stored account/receipt/amount/currency on unknown outcomes; if lookup is ambiguous/unavailable, leave pending instead of issuing another order. Only expose supported verified facts. Add `POST /v1/portal/:token/invoices/:id/verify-payment`; preserve existing `/pay` fields while extending its descriptor. New v2 orders never fall back to platform credentials.
- [x] **4. Green:** Strict `httptest` wire tests plus owned repository/real-handler flow; demonstrate one remote order after crash/replay and zero false paid states.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(biz-billing): add scoped invoice checkout and capture verification"`.

Task 9 verification: final owned batch passed (services 67.764s, provider 1.003s, real portal HTTP handlers 2.757s; container/domain/migrate compile passed). Verified wrong account/money/status/proof rejection, one capture on replay, lost remote/persisted response recovery, test/live invoice separation, legacy-mode precondition and a new remainder attempt only after earlier capture settles. Retained attempt chains and key bindings preserve old order identities. Provider canary remains unperformed.

### Task 10: Signed durable gateway inbox and replay-safe settlement

**Files:** Create `internal/infrastructure/bizbillingrepo/gateway_event_repo.go`, `internal/usecases/services/bizbilling_gateway_event_service.go`, `bizbilling_gateway_event_test.go`, `internal/interfaces/http/handlers/biz_billing_gateway_callback.go`, `biz_billing_gateway_callback_test.go`; modify routes, container wiring, and existing legacy `BizGatewayRecorder` adapter only where needed to preserve its bound historical orders.

**Interfaces:** `Accept(ctx,connectionID,eventID string,raw []byte,signature string) (GatewayEventReceipt,error)`, `Process(ctx,eventID string) (OperationResult,error)`, `Reconcile(ctx,limit int) (int,error)`. Receipt stores raw-body digest, encrypted/minimized event fields, verified account/mode/secret revision, and processing state. Internal lookup IDs must be namespaced by connection, not the untrusted header alone.

- [x] **1. Tests:** `TestBizGatewayReplayIdentity` (RF1), `TestBizGatewayOutOfOrder`, `TestBizGatewayWrongAccountOrMoney`, `TestBizInboxPersistBeforeAck`. Same signed body/new header settles once; same header/different body is quarantined and reported; concurrent captured/order-paid events share one financial effect; unknown invoice remains visible for reconciliation.
  ```go
  require.Equal(t, int64(1), settlementFacts)
  require.Equal(t, 503, persistFailedHTTPStatus)
  require.Equal(t, "unmatched", orphanReceipt.Status)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services ./internal/interfaces/http/handlers -run 'TestBiz(Gateway|Inbox)' -count=1`.
- [x] **3. Implement:** Verify raw HMAC with retained valid secret revisions, then persist verified receipt before 2xx. Deduplicate independently by underlying merchant payment/refund/period identity; changing unsigned event headers cannot bypass accounting dedupe. No local settlement from browser proof or unverified metadata. New merchant callbacks do not reuse the notification-only connector parser, and no event can settle a platform credit purchase accidentally.
- [x] **4. Green:** Repeat with reordered captured/failed events, ES outage before/after inbox acceptance, rotated credentials, real stored legacy order routing, and restart recovery. Never swallow errors with an unpersisted success acknowledgment.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(biz-billing): reconcile signed gateway events durably"`.

Task 10 verification: signed inbox, replay/header collision, out-of-order and concurrent capture, unmatched/restart recovery, retained-secret/API rotation, app-scoped status reads and storage-before-ack HTTP tests passed. Final focused services 34.311s, handlers 2.313s, provider 2.284s; repository/container/migrate compile passed. Full checkout/callback regression also passed (services 95.031s), including real-wire browser rotation. Stored legacy-order callback and platform order/credit idempotency contracts passed separately (2.624s). Original data/bindings retained; no provider canary or production change.

### Task 11: Real refunds, provenance reservations, and uncertain outcomes

**Additional verified safety requirement:** a real local regression showed test-mode overpayment entering the live customer wallet. Keep sandbox money in separate optional `Scope.mode=test` streams, exclude it from default real-money reports and primary customer balance mirrors, and prohibit cross-mode spending/refunds. Missing mode remains live with byte-identical existing stream IDs; do not rewrite production balances. Gateway mode is pinned by the business invoice. Test document numbering must not consume the live sequence. Phase 3 notification outbox must suppress real receipt/reminder delivery for sandbox money by default. This corrects test/live isolation within Phase 2; it does not expand into a new payment provider or broader UI restructuring.

**Files:** Create `internal/usecases/services/bizbilling_refund_service.go`, `bizbilling_refund_test.go`; extend `internal/infrastructure/payment/biz_razorpay.go`, its tests, domain gateway/payment contracts, and the existing refund handler facade.

**Interfaces:** Add `BizGateway.Refund(ctx,RefundIntent) (GatewayRefund,error)`, `FindRefund(ctx,RefundIntent) (*GatewayRefund,error)`; produce `BizRefundService.Request(ctx,appID,paymentID string,req RefundPaymentRequest,key string) (OperationResult,error)` and `Confirm(ctx,GatewayRefund) (OperationResult,error)`. `RefundIntent` pins account/payment/currency/amount/reservation/operation; offline recording is an explicit authorized command, not a successful online refund.

- [x] **1. Tests:** `TestBizRefundOnlyAfterProviderConfirmation`, `TestBizRefundSpentCreditCap` (RF4), `TestBizRefundUnknownOutcomeAfterRotation` (RF2), `TestBizRefundDoesNotReopenInvoice`. Include a 1,200 payment/1,000 invoice/200 excess: spent excess limits refund to 1,000; unspent excess may be reversed with the refund; simultaneous spend/refund cannot both consume it.
  ```go
  require.Equal(t, int64(1000), refundableWithSpentExcess)
  require.Equal(t, 1, providerRefundCalls)
  require.Equal(t, "paid", originalInvoice.Status)
  require.Equal(t, "pending", uncertain.Status)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services ./internal/infrastructure/payment -run 'TestBizRefund' -count=1`.
- [x] **3. Implement:** Journal reservation before external call; reserve both cash refund budget and relevant source credit lots. On confirmation journal the refund/reversal and release holds exactly once; on definitive failure release reservations; on uncertainty retain holds and reconcile without blind retry. Validate provider refund state/amount/currency/account. Legacy provenance ambiguity requires explicit review, not assumed refundability.
- [x] **4. Green:** Repeat with partial refunds, duplicate callbacks, multiple refund requests, provider timeouts after success, disconnected merchants, and attempted refund beyond unreserved funds. Verify no debt or double credit.
- [x] **5. Commit:** Stage listed files; `git commit -m "fix(biz-billing): reconcile real refunds without double credit"`.

**Phase 2 checkpoint:** Demonstrate two apps using distinct fixture merchants, test/live separation, successful capture/refund recovery, and preserved platform/legacy gateway contracts. Report local gateway fixtures separately from any real Razorpay test-mode canary; lack of credentials never becomes a claim of live-provider verification.

**Native Phase 2 checkpoint — 2026-11-12:** Tasks 8-10 are committed as `f49bb93`, `f1ca44a`, and `1c4029f`; the Task 11 commit containing this entry completes the phase. The final refund run covered 17 top-level regressions (services 74.360 s, handlers 3.227 s, provider 2.024 s), including pending versus processed/failed outcomes, partial/multiple refunds, spent excess, spend/refund races, disconnect/rotation, signed duplicate callbacks, restart and lost durable-write responses. A documented provider `refunded` status exposed a second-request edge case; an already fully refunded local payment now rejects new unattempted work rather than leaving a new effect permanently pending. Original uncertain attempts retain their holds and never receive a blind second provider POST.

Sandbox wallet/stream isolation and distinct test numbering passed actual local regressions; existing live scope serialization/IDs remain unchanged. Only additive gateway metadata mappings were applied, with no index deletion, recreation or financial backfill. Native fixture job metadata was archived with original snapshots retained; financial records and volumes were preserved. The existing migration CLI summary calls the three metadata mapping updates “created”; accurate action/count wording is a minor Phase 5 operator-visibility follow-up, not evidence of index recreation.

Local verification is available at `http://127.0.0.1:18762`. The user’s smoke invoice remains USD 11.80 due, USD 0.00 paid, with no payments; its existing overdue/past-due lifecycle statuses were preserved. UI currency selection, customer search and Amount Paid display correction remain assigned to Phase 4. Actual receipt delivery and subscription collection modes remain Phase 3. No real merchant credentials were used, no production data was accessed, and no push, PR or deployment was performed. **Wait for the user before starting Task 12.**

## Phase 3 — Both subscription modes and invoice lifecycle

### Task 12: Complete manual invoice flow and immutable issued snapshots

**Explicit gateway-free journey:** An authorized business without Razorpay can issue an invoice, record cash or a direct-UPI/bank amount and reference, handle partial/full settlement, and obtain a receipt. Preserve the distinction between staff-confirmed external money and provider-verified capture. Gateway unavailability must not prevent manual invoice issue or receipt recording. Task 15 owns reliable receipt delivery, independently of the completed money fact; Task 17 exposes the manual controls without requiring gateway onboarding. Protect automatically owned invoices under the existing collection-owner rules.

**Files:** Create `internal/usecases/services/bizbilling_invoice_service.go`, `bizbilling_invoice_test.go`; modify domain `invoice.go`, `subscription.go`, `config.go`; modify lifecycle facade, financial commands, plan/product services, and `internal/interfaces/http/handlers/biz_billing_handler_lifecycle.go`.

**Interfaces:** Produce `BizInvoiceService.Issue(ctx,appID,invoiceID,key string) (*BizInvoice,error)`, `Preview(ctx,appID string,req CreateInvoiceRequest) (InvoicePreview,error)` and `Document(ctx,appID,userID,invoiceID string) (BillingDocument,error)`. `BillingDocument` contains immutable issued issuer/customer identity, line items, currency, rounding/tax totals, invoice number, timestamps, and applied payment/refund references. Product/plan edits cannot mutate an issued snapshot. Subscriber references must belong to the app.

- [x] **1. Tests:** `TestBizManualInvoiceEndToEnd`, `TestBizIssuedSnapshotSurvivesProfileEdit`, `TestBizPreviewEqualsIssue`, `TestBizDraftAndReferencedEntityValidation`. Cover zero/partial/full payment, coupon/credit/retainer application, void/write-off, and archived products/plans with existing subscriptions.
  ```go
  require.Equal(t, preview.TotalPaisa, issued.TotalPaisa)
  require.Equal(t, originalIssuer, document.Issuer)
  require.Equal(t, "partially_paid", partiallyPaid.Status)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services ./internal/interfaces/http/handlers -run 'TestBiz(ManualInvoice|Issued|Preview|Draft)' -count=1`.
- [x] **3. Implement:** Keep old paths/envelopes, checked totals, currency-aware adjustments, stable numbering, and one issue event. Separate gateway order preparation from invoice issue CAS; a gateway outage leaves a valid issued invoice with visible checkout-pending state, not a fake payment link or duplicate number. Snapshot data only at issue; preserve historical issued totals as-is.
- [x] **4. Green:** Repeat; validate statements/analytics by currency and advanced estimate/contract/retainer integrations touched by this refactor.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(biz-billing): complete recoverable invoice and document lifecycle"`.

**Task 12 local checkpoint:** Invoice preview, issue snapshots, staff-confirmed cash/UPI references and scoped document payment/credit/refund history are implemented. Thirty-seven selected top-level billing regressions passed across four packages, including schema-2 completed/frozen/accepted recovery. New facts use schema 3 to prevent older workers discarding snapshots; historical schema-2 facts remain intact. Archived-catalog renewal coverage is tracked with Task 14, where the period engine is implemented. Receipt delivery remains Task 15 and dashboard controls remain Phase 4.

### Task 13: Explicit mandate authorization and collection-mode transitions

**Files:** Create `internal/usecases/services/bizbilling_recurring_service.go`, `bizbilling_recurring_test.go`; extend domain `gateway.go`, `subscription.go`, adapter `biz_razorpay.go`, lifecycle facade/handlers, container, and routes.

**Interfaces:** Add `BizGateway.CreateSubscription(ctx,RecurringIntent) (GatewaySubscription,error)`, `FindSubscription(ctx,RecurringIntent) (*GatewaySubscription,error)`, `FetchSubscription(ctx,id string) (GatewaySubscription,error)`, `ChangeSubscription(ctx,id string,action SubscriptionAction) (GatewaySubscription,error)`. Produce `BizRecurringService.Authorize(ctx,appID,userID,subscriptionID string,mode GatewayMode,key string) (AuthorizationDescriptor,error)` and `ChangeCollection(ctx,appID,subscriptionID string,mode CollectionMode,key string) (OperationResult,error)`. Add `POST /biz/subscriptions/:id/collection-mode` and customer `POST /portal/:token/subscriptions/:id/authorize`.

- [x] **1. Tests:** `TestBizAutomaticNeedsExplicitAuthorization`, `TestBizCollectionModeTransition`, `TestBizUnsupportedAutomaticPlanRejected`, `TestBizAutomaticInvoiceExcludesManualPayment`. Confirm no mandate is created for legacy/missing mode; authorized is not captured; changing to automatic does not charge arrears; changing away waits for remote cancellation of future debits.
  ```go
  require.Zero(t, legacyMandateCreateCalls)
  require.Equal(t, "invoice", legacy.CollectionMode)
  require.ErrorIs(t, parallelManualPaymentErr, ErrAutomaticCollectionInProgress)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services ./internal/infrastructure/payment -run 'TestBiz(Automatic|Collection|Unsupported)' -count=1`.
- [x] **3. Implement:** Verify current official Razorpay request/signature/state contracts against primary docs and strict HTTP fixtures before coding their mappings. Persist authorization/remote references; recurring charge total includes the frozen invoice's actual tax/discount/setup/add-on effects. If these cannot be represented by the supported fixed plan, reject automatic setup with an explanation. Provider plans are versioned; never edit a shared remote plan to change old subscriptions. Native lifecycle transitions remain pending during unknown outcomes. Hosted authorization keeps card/mandate secrets outside FRN.
- [x] **4. Green:** Repeat with unsupported currencies/cycles/pricing, lost create response, remote pause/cancel failures, late captures, and merchant slot/key changes. A customer choosing invoice mode must still have a complete working path.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(biz-billing): authorize automatic collection per subscription"`.

**Task 13 local checkpoint:** Optional recurring-provider capability, fixed-price mandate preparation, customer signature verification, signed subscription callbacks, account/capability readiness, cancellation fencing and restart recovery are implemented. Sixty-nine selected regressions passed; all five business-provider contract tests also pass, including pause/resume wire requests and provider failures. New-subscription initial periods, due-period synchronization and native pause/resume lifecycle coordination are verified with Task 14; no Phase 3 completion or live-provider claim is made here.

### Task 14: Idempotent renewals, provider periods, and scheduler catch-up

**Files:** Create `internal/usecases/services/bizbilling_period_service.go`, `bizbilling_period_test.go`; modify scheduler, lifecycle facade, recurring/event services, domain subscription fields, and repository stable-page queries.

**Interfaces:** Produce `EnsurePeriod(ctx,appID,subscriptionID string,start,end time.Time) (OperationResult,error)` and `RunDue(ctx,limit int) (int,error)`; derive period ID from app/subscription/confirmed period-start, not worker time. Store pending change timing and original anniversary. Provide PIT/`search_after` iteration ordered by due time, mapped `id` keyword, and PIT `_shard_doc` tie-breaker (never sort on ES `_id`); recheck each record's current due state before mutation. Page size 100, renewable 30-second claims, no single-page cap on a run. Expired PIT restarts the idempotent scan safely.

**Shared acceptance dependencies:** Verify archived catalog entries do not break existing subscription renewals (from Task 12). Model a new automatic subscription as awaiting its initial authorized provider period; do not give away the first cycle by generating a manual first invoice and scheduling the first debit a month later. Preserve future-only starts and no-arrears charging when an existing invoice subscription changes to automatic. Native automatic pause/resume changes must wait for confirmed provider outcomes; adapter contracts are already covered by Task 13.

- [x] **1. Tests:** `TestBizRenewalCrashDoesNotLoseInvoice`, `TestBizMultipleSchedulersOnePeriod`, `TestBizMoreThan100DueSubscriptions`, `TestBizProviderInvoiceMapsToSamePeriod`, `TestBizLegacyChangePlanTiming`. Run 250 due subscriptions and two schedulers; crash between invoice creation and period advancement, including trial conversion and zero-value invoices.
  ```go
  require.Equal(t, 250, completedPeriods)
  require.Equal(t, int64(1), invoiceCountForPeriod)
  require.Equal(t, providerPeriodStart, internalPeriodStart)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services -run 'TestBiz(Renewal|MultipleSchedulers|MoreThan|ProviderInvoice|LegacyChange)' -count=1`.
- [x] **3. Implement:** Journal/resume period creation and progression rather than update-then-create. Automatic subscriptions mirror provider-generated invoices/captures into the same period, without issuing a second debit. Manual subscriptions issue their own invoice. Catch up bounded pages until no due work remains or context cancels; cancellation resumes next run. Never infer paid status from renewal. Preserve old immediate manual proration; explicit new next-period changes snapshot future prices. Handle trial/past-due/pause/cancel/non-renewing states through the same fenced lifecycle.
- [x] **4. Green:** Repeat including leap years, month-end anchors, delayed events, restart, provider/internal invoice ordering, and incompatible auto plan changes. Verify no period skipped or charged twice.
- [x] **5. Commit:** Stage listed files; `git commit -m "fix(biz-billing): recover renewals and deduplicate billing periods"`.

Task 14 verification: durable period, interrupted projection, competing schedulers and 250-subscription pagination passed. Final affected regression batch: 49 top-level tests, 0 failures, 0 skips; services300.754s, domain2.550s, provider3.048s, HTTP10.209s, repository/container compilation passed. Tests protect initial automatic billing, confirmed-stop cash/UPI collection, unstarted cancellation, native terminal outcomes/pause eligibility, frozen trial pricing, debt status, list read fencing, reviewed migration and historical schemas2/3. Earlier expanded migration/invoice checks passed; no live debit or production change.

### Task 15: Durable invoice, receipt, and reminder delivery

**Files:** Create `internal/infrastructure/bizbillingrepo/notification_outbox_repo.go`, `internal/usecases/services/bizbilling_outbox_service.go`, `bizbilling_outbox_test.go`; extend `internal/domain/bizbilling/notification_intent.go` from Task 4, and modify notifier, scheduler, operation/event services, config DTOs, container, and worker wiring.

**Interfaces:** `NotificationIntent{ID,AppID,UserID,TemplateID,EventID,InvoiceID,StepID,Channel string; Payload map[string]string}`; `DispatchDue(ctx,limit int) (int,error)` and `RefreshDelivery(ctx,limit int) (int,error)`. Intent ID uses app/event/template/step/channel; progress `pending|accepted|delivered|failed|unknown`. Add `GET /biz/notification-deliveries` and authorized retry endpoint via a small handler; return sanitized failure codes.

- [x] **1. Tests:** `TestBizNotificationFailureDoesNotUndoPayment`, `TestBizSameDayReminderChannels`, `TestBizOutboxAdmissionRecovery`, `TestBizAcceptedIsNotDelivered`. Include credit rejection, absent channel readiness, duplicate worker, restart after enqueue response loss, and retry exhaustion.
  ```go
  require.Equal(t, "paid", invoice.Status)
  require.Len(t, sameDayEmailAndWhatsAppIntents, 2)
  require.Equal(t, "accepted", enqueuedOnly.Status)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services -run 'TestBiz(Notification|SameDay|Outbox|Accepted)' -count=1`.
- [x] **3. Implement:** Persist intent as part of accepted operation progress; separate payment completion from notification delivery. Immutable journal payloads contain document/link references, not raw bearer URLs. Where retryable delivery must retain a link, use the existing secret codec for its sensitive outbox envelope and resolve it only at dispatch. The ordinary notification engine may still persist rendered delivery content containing the link under its existing retention policy: disclose and test that boundary instead of claiming all copies are hashed. Use existing admission/queue dedupe and app channel configuration; do not modify generic API semantics to fit billing. Retry known admission failures with bounded backoff; query deterministic notification identity after uncertainty before resending. Keep unknown provider outcomes visible. Reminder keys include step/channel; legacy already-sent reminder markers are imported conservatively to avoid resending history.
- [x] **4. Green:** Repeat; verify retrying a receipt never recharges/refunds a customer and no false delivered state appears in the business API.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(biz-billing): persist and recover receipt and reminder delivery"`.

**Phase 3 checkpoint:** Execute one-time, manual recurring, and authorized automatic flows through real handlers/stores with strict local gateway fixtures. Report scheduler/concurrency/replay results, notification failure recovery, and unsupported automatic combinations. No real debit or automatic migration of existing subscribers.

## Phase 4 — Responsive business UI and customer portal

### Task 16: Guided app setup, typed API contracts, and focused navigation

**Guided smoke-test feedback, assigned to this Phase 4 task:** Offer an application-level default-currency selector, initially INR for new setups, with explicit alternate supported currencies. Persist the choice and use it in catalog/add-on forms and displays instead of hardcoded USD. Preserve existing configured defaults and historical plan/invoice/payment/balance currencies and amounts. Track the requested behavior in [the deferred currency issue](https://github.com/the-monkeys/freerangenotify/issues/130). Real-time exchange-rate conversion and conversion charges require a separate future design; do not introduce them implicitly or recalculate historical money when the default changes.

**Files:** Create `ui/src/components/biz-billing/BizBillingSetup.tsx`, `BizBillingSettings.tsx`, `BizBillingCatalog.tsx`, `useBizBillingResource.ts`, `ui/src/services/bizBilling.ts`, `ui/src/types/bizBilling.ts`, `e2e/biz-billing.config.ts`, `e2e/biz-billing/setup-catalog.spec.ts`; modify `AppBizBilling.tsx`, `biz-billing/shared.tsx`, `ui/src/services/api.ts`, `ui/src/types/index.ts`, app-detail/sidebar navigation as required. Reuse `scripts/docs-preview.mjs` for clean preview; do not change its existing fixture defaults.

**Interfaces:** Move billing methods into `createBizBillingAPI(client: AxiosInstance,authHeaders:(apiKey:string)=>Record<string,string>)` in `services/bizBilling.ts`; initialize it once from `services/api.ts` with the existing client/header helper, preserving the `bizBillingAPI` export. The extracted module must not import `api.ts`, avoiding a circular dependency or a second auth/refresh implementation. New hook `useBizBillingResource<T>(key:string,load:(signal:AbortSignal)=>Promise<T>)` returns data/loading/error/retry and discards stale app responses. New setup forms consume lifecycle/gateway/config contracts; no secret in caches/persistent browser storage. Browser config uses isolated preview, no production storage state/global setup.

- [x] **1. Tests:** `setup-catalog.spec.ts`: switch app while a request is pending; prove data cannot cross apps; gateway errors are not rendered as empty success; secret fields never echo; viewer cannot edit; product/plan CRUD, pagination, typed tax/numbering forms and readiness work at all four widths.
  ```ts
  await expect(page.getByRole('alert')).toContainText('Could not load');
  await expect(page.getByLabel('Razorpay key secret')).toHaveValue('');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  ```
- [x] **2. Red:** `npx playwright test -c e2e/biz-billing.config.ts setup-catalog.spec.ts`; target new setup/real error flow must fail.
- [x] **3. Implement:** Split existing component by behavior, keep its existing app entrypoint and advanced panels. Replace raw JSON with typed forms, app-aware loading/error states and explicit upgrade readiness/review. Load/paginate only active view. Server validation remains authoritative; confirmation for activation shows unresolved balances and immutable old-account references. Use existing responsive/accessibility primitives.
- [x] **4. Green:** Repeat with light/dark, keyboard navigation, disconnected merchants, stale revisions, secret rotation, and 503 retry without losing form data. `npm --prefix ui run build` passes.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(ui): guide app billing setup and responsive catalog management"`.

### Task 17: Subscription, invoice, payment, and reconciliation workflows

**Guided smoke-test feedback, assigned to this Phase 4 task:** Replace manual customer-ID entry with an application-scoped searchable subscriber picker showing recognizable name/email, suitable for 500-1000+ customers without preloading the entire customer base. Reuse the existing subscriber search API and preserve the internal `user_id` request contract. Add a regression for the discovered invoice-table mapping: Amount Paid must use the saved paid amount, not the invoice total. Verify unpaid, partially paid, fully paid, credited and refunded cases against saved amounts; the local smoke invoice had USD 11.80 total/due and USD 0 paid while the current table incorrectly displayed USD 11.80 paid. These findings are deferred to the assigned UI phase at the user's request; do not interrupt the Phase 1 smoke test with implementation.

**Files:** Create `ui/src/components/biz-billing/BizBillingOverview.tsx`, `BizBillingSubscriptions.tsx`, `BizBillingInvoices.tsx`, `BizBillingPayments.tsx`, `BizBillingDeliveries.tsx`, `e2e/biz-billing/business-workflows.spec.ts`; modify the app billing shell/shared types/API from Task 16 and existing advanced panels only where needed for currency or operation status.

**Interfaces:** UI mutation helpers retain one idempotency key per submitted action and return/resume `operation_id`; no automatic retry with a new key. Use existing subscriber search API; do not add a separate billing customer entity. Expose legacy-compatible immediate and explicit next-period change timing honestly.

- [x] **1. Tests:** `business-workflows.spec.ts`: select subscriber by search; create invoice/subscription with either mode; show unsupported auto combination before authorization; preview/issue/pay/refund; recover interrupted operation; preserve form on conflict; show ambiguous legacy credits and blocked spent-credit refunds. Ensure reports are separated by currency and advanced features remain reachable.
  ```ts
  await expect(page.getByRole('status')).toContainText('Payment pending');
  await expect(page.getByRole('button', {name:'Record payment'})).toBeDisabled(); // auto-owned invoice
  expect(new Set(submittedIdempotencyKeys).size).toBe(1);
  ```
- [x] **2. Red:** `npx playwright test -c e2e/biz-billing.config.ts business-workflows.spec.ts`.
- [x] **3. Implement:** Focused forms/detail views, currency/minor-unit conversion without floating money drift, payment/refund confirmations, scoped retry/status polling with cancellation, and honest delivery states. Use responsive cards or contained secondary-table scrolling. Do not hide API errors or expose infrastructure jargon as ordinary customer instructions.
- [x] **4. Green:** Repeat all four widths, permissions, empty/loading/error states, network interruption after successful mutation, and app navigation mid-request; build UI.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(ui): complete subscriber invoice and payment workflows"`.

### Task 18: Secure portal tokens and customer-scoped action APIs

**Files:** Modify `internal/usecases/services/bizbilling_portal_service.go`, `internal/interfaces/http/handlers/biz_portal_handler.go`, portal-token model in `internal/domain/bizbilling/connector.go`, `cmd/server/main.go`, and routes; create `internal/interfaces/http/middleware/biz_portal_privacy.go`, `biz_portal_privacy_test.go`, `internal/usecases/services/bizbilling_portal_test.go`, `internal/interfaces/http/handlers/biz_portal_security_test.go`.

**Interfaces:** Preserve `CreateToken/Resolve/PortalLink` calls; add `Revoke(ctx,appID,tokenID string) error` and `ResolveScope(ctx,token string) (PortalScope,error)` where `PortalScope{AppID,UserID,TokenID string; ExpiresAt time.Time}`. Lookup uses the v2 token digest and permitted scope, never a plaintext token index key. If a stable existing `payment_link` response/retry requires re-rendering a newly issued link, retain its bearer value only in an AES-GCM envelope using the existing codec, with token/app/customer/purpose binding; do not persist plaintext on a v2 invoice or journal. Do not rotate/mint a new link on each portal GET, which would allow uncontrolled extension of access. Add customer subscription list/detail, operation status, invoice document and receipt endpoints beneath `/portal/:token`, checking the same customer/app each time. Server callback processing uses merchant scope, never portal-token validity.

- [x] **1. Tests:** `TestBizPortalCrossCustomerAndApp`, `TestBizPortalLegacyExpiry`, `TestBizPortalExpiredAfterCheckoutCapture` (RF5), `TestBizPortalSecretsNeverLogged`. Try guessed invoice/payment/operation IDs, revoked/expired links, and existing raw legacy tokens.
  ```go
  require.Equal(t, 404, otherCustomerInvoiceStatus)
  require.Equal(t, 401, expiredPortalStatus)
  require.Equal(t, "paid", capturedAfterExpiry.Status)
  require.NotContains(t, logs, rawPortalToken)
  ```
- [x] **2. Red:** Owned runner: `go test ./internal/usecases/services ./internal/interfaces/http/handlers -run 'TestBizPortal' -count=1`.
- [x] **3. Implement:** Constant-meaning digest lookup for new tokens and bounded legacy lookup until original expiry; revocation and rate-limited access. Return no private gateway keys. Add `Referrer-Policy: no-referrer` and `Cache-Control: no-store`; install privacy controls before the global logger/OTel middleware in `cmd/server/main.go`. Log a templated route for portal requests and omit raw token-bearing URL attributes (skip automatic portal spans if this middleware cannot sanitize them safely). Test actual logger/trace output, not just handler log lines. Querying an operation must also verify customer ownership, not just app.
- [x] **4. Green:** Repeat through real handlers; prove link expiry does not suppress a valid callback or grant renewed portal access. Preserve feature-disabled behavior.
- [x] **5. Commit:** Stage listed files; `git commit -m "fix(biz-billing): protect customer portal scopes and legacy links"`.

### Task 19: Mobile customer checkout, authorization, invoices and PDF output

**Files:** Create `ui/src/pages/portal/BillingPortal.tsx`, `PortalInvoice.tsx`, `PortalSubscription.tsx`, `BillingDocument.tsx`, `ui/src/hooks/useBizRazorpayCheckout.ts`, `ui/src/services/bizPortal.ts`, `ui/src/pages/portal/print.css`, `e2e/biz-billing/customer-portal.spec.ts`; modify `ui/src/App.tsx`, `ui/nginx.conf`, and shared billing types. Do not change platform `useRazorpayCheckout.ts` to implement app billing.

**Interfaces:** Public `/portal/:token`, `/portal/:token/invoices/:invoiceId`, `/portal/:token/subscriptions/:subscriptionId`, and `/portal/:token/invoices/:invoiceId/print` routes. Hook handles descriptor-based order checkout or mandate authorization and then queries server operation state; SDK load is shared/deduplicated and errors are recoverable. `BillingDocument` renders the immutable document from Task 12, never current mutable business/user settings.

- [x] **1. Tests:** `customer-portal.spec.ts`: invoice/full/partial payment, mandate consent, canceled checkout, delayed verified capture, refund receipt, expired/revoked legacy/new links, reload after success, and viewport/accessibility checks. RF5 expires the link after opening checkout, then verifies payment via the fixture callback while fresh portal access fails.
  ```ts
  await expect(page.getByText('Awaiting payment confirmation')).toBeVisible();
  expect(pdfBytes.subarray(0,4).toString()).toBe('%PDF');
  await expect(page.getByRole('button', {name:'Manage merchant credentials'})).toHaveCount(0);
  ```
- [x] **2. Red:** `npx playwright test -c e2e/biz-billing.config.ts customer-portal.spec.ts`.
- [x] **3. Implement:** Public customer-only navigation, real pending/failure states, invoice/receipt download through clearly labelled Print / Save as PDF, and brand-consistent accessible mobile layouts. `bizPortal.ts` uses the configured API base with a token-scoped public transport (`credentials: omit`), no dashboard Authorization/X-API-Key headers, and no dashboard 401 login-redirect interceptor. Configure Nginx's initial `/portal/` document response with no-referrer/no-store and sanitized or disabled raw-path access logging, so privacy does not depend on React loading first. No dashboard login, analytics leakage, token in localStorage, or dashboard API token in public code. Deterministic SDK stubs are CI evidence; actual test-mode SDK/callback acceptance is a separately recorded canary.
- [x] **4. Green:** Repeat four widths, light/dark, keyboard/focus recovery, SDK load failure, malicious text in issued documents (React escapes), and generated A4 PDF layout with complete totals/identities. UI build passes.
- [x] **5. Commit:** Stage listed files; `git commit -m "feat(ui): ship mobile billing portal and invoice payment flows"`.

**Phase 4 checkpoint:** Demonstrate the full business-to-customer journey with local gateway fixtures, all viewport checks, role isolation, old links, and actual PDF output. Report screenshots/test counts and remaining real-provider setup; do not call mocked payment acceptance a production success.

## Phase 5 — Related delivery issues and documentation

### Task 20: Verify WhatsApp broadcast and billing reminders (#87)

**Files:** Create `tests/integration/biz_billing_whatsapp_test.go`, `e2e/biz-billing/whatsapp-reminders.spec.ts`; extend existing `cmd/worker/channel_reply_integration_test.go`, `internal/usecases/services/channel_connection_routing_test.go`, and `e2e/whatsapp-runtime-config.spec.ts` only for uncovered regressions. Potential production fixes are restricted to demonstrated defects in `internal/usecases/notification_service.go`, `internal/usecases/services/channel_connection_service.go`, `internal/infrastructure/providers/meta_whatsapp_provider.go`, `whatsapp_provider.go`, and their exact existing tests; no speculative fixes in unrelated layers.

**Interfaces:** Consume existing channel admission/connection/broadcast/provider contracts and Task 15 outbox. No new WhatsApp API or alternate billing notifier. Merchant credentials must never be confused with notification-channel credentials.

- [ ] **1. Tests:** `TestBizWhatsAppBroadcastAndReminderScope`: two apps, approved Meta templates versus Twilio Content templates, invalid recipient/config, correct connection selection and billing link/body variables. Browser test starts from actual broadcast UI. Preserve SSE event/token contracts and custom SMTP send tests.
  ```go
  require.Equal(t, appAConnectionID, sent.ConnectionID)
  require.Equal(t, 1, acceptedNotificationsForIntent)
  require.Zero(t, sendsUsingAppBCredentials)
  ```
- [ ] **2. Red/characterize:** Run focused owned fixture integration and browser spec. If old report already passes, record it as verified locally and add only meaningful regression coverage; do not manufacture a code change or claim a vendor canary.
- [ ] **3. Implement:** For a reproduced failure, trace admission → prepared notification → queue → provider and fix its owning existing layer. Never bypass template approval/window/recipient rules to force success. Reuse billing outbox progress for errors.
- [ ] **4. Green:** Run the targeted reproducer plus impacted existing channel/SSE/custom SMTP regressions once. Record provider acceptance separately and leave issue closure unauthorized.
- [ ] **5. Commit:** Stage only actual test/fix files; `git commit -m "test(delivery): verify scoped WhatsApp broadcast and billing reminders"` (use a fix title if a defect is repaired).

### Task 21: Measure and repair demonstrated worker bottlenecks (#93)

**Files:** Create `cmd/worker/biz_billing_benchmark_test.go`; inspect/modify only profile-proven bottlenecks in existing `cmd/worker/main.go`, `processor_delivery.go`, `internal/infrastructure/queue/redis_queue.go`. Record results in this plan's execution evidence section, not another speculative report.

**Interfaces:** Add `BenchmarkBizBillingFanout6000` and `TestBizWorkerConfiguredConcurrency`. Exercise existing pool/queue/provider admission limits; fixture provider has a declared fixed latency and no external sends. Capture admission, queue wait p50/p95, provider latency, throughput, peak concurrency, and persisted terminal outcomes.

- [ ] **1. Baseline/test:** 6,000 distinct notifications with deterministic fake provider; hold provider calls to verify a configured pool above 10 actually permits that concurrency without bypassing per-app/provider limits. Assert every accepted ID is accounted for once; latency claims are limited to fixture conditions.
  ```go
  require.Equal(t, 6000, len(uniqueTerminalIDs))
  require.Greater(t, peakConcurrent, 10) // fixture configured for 32; provider allows 32
  require.LessOrEqual(t, peakConcurrent, 32)
  ```
- [ ] **2. Measure:** Owned runner: `go test ./cmd/worker -run TestBizWorkerConfiguredConcurrency -count=1`; then `go test ./cmd/worker -run '^$' -bench BenchmarkBizBillingFanout6000 -benchtime=1x -benchmem -cpuprofile <owned-temp-path>`. Store baseline parameters/results.
- [ ] **3. Implement only if demonstrated:** Fix polling/pool/connection/repeated-IO bottlenecks located by that profile; preserve fairness, ordered financial events, rate limits, and lease recovery. Do not just raise all concurrency or remove backpressure. If no bottleneck is demonstrated, ship tests/evidence with no performance production patch.
- [ ] **4. Verify:** Repeat the same fixture/hardware parameters; report measured before/after and integrity assertions. No “instant email” or unmeasured provider/inbox SLA claim.
- [ ] **5. Commit:** Stage actual listed files; `git commit -m "perf(delivery): verify and improve measured billing queue throughput"` (use test prefix if no runtime change).

### Task 22: Accurate billing/API and telemetry documentation (#114)

**Files:** Create `ui/src/docs/business-billing.md`, `business-billing-payments.md`, `customer-billing-portal.md`, `observability.md`, `tests/contracts/biz_billing_guide_cases_test.go`; modify `ui/src/config/docsNav.tsx`, new/existing business handler annotations, `examples/docs/api-cases.json`, `e2e/docs/reference.spec.ts`, and generated Swagger/OpenAPI outputs through existing `cmd/docsgen` only. Existing `tests/contracts/examples_test.go` helpers supply executable guide-case arrangements; telemetry claims are checked against `internal/telemetry/telemetry.go`.

**Interfaces:** Public examples show app creation, backend API-key use, product/plan/subscriber/invoice/payment flow, both subscription modes, merchant setup, webhook verification, portal links, refund/credit limits, and recovery operation IDs. Document actual feature/capability prerequisites and minor units. Explain collected telemetry/redaction/retention/configuration; no private token examples.

- [ ] **1. Tests:** `TestBizBillingGuideContracts` plus docs browser checks: every documented request uses actual DTOs/routes/envelopes, examples handle asynchronous operation status and legacy defaults, docs display on mobile, telemetry text matches configured instrumentation fields.
  ```go
  require.Equal(t, documentedStatus, actualHandlerStatus)
  require.NotContains(t, publicSpec, "key_secret_example_value")
  ```
- [ ] **2. Red:** `go test ./tests/contracts -run TestBizBillingGuideContracts -count=1`; add failing browser/route cases for newly documented endpoints.
- [ ] **3. Implement:** Write executable examples and regenerate with `go run ./cmd/docsgen`; preserve existing API doc URLs and UI spec fallback. Document actual provider sampling/request attributes and portal redaction verified in Task 18, not aspirational privacy claims. Cross-link relevant operational alerts and setup.
- [ ] **4. Green:** `node scripts/verify-docs.mjs`; `npx playwright test -c e2e/docs.config.ts`; verify generated copies, all handler/route coverage and examples. Revalidate existing docs/SDK checks if their shared registries changed.
- [ ] **5. Commit:** Stage explicit docs/annotation/fixture/generated files only; `git commit -m "docs(biz-billing): publish verified merchant and subscriber workflows"`.

**Phase 5 checkpoint:** Report #67/#87/#93/#114 evidence by issue, with unresolved provider canaries clearly separate. Keep #122 and the remaining template/SDK/retention issues outside this release as the approved design specifies. Do not close issues or send external messages.

## Phase 6 — CI, data recovery rehearsal, and release readiness

### Task 23: Mandatory business-billing CI with real stores and mobile checks

**Files:** Modify `.github/workflows/ci.yml`, `tests/integration/biz_billing_e2e_test.go`, fixture runner/tests, browser config; create `tests/integration/biz_billing_v2_e2e_test.go`, `scripts/verify-biz-billing.mjs`, `scripts/verify-biz-billing.test.mjs`.

**Interfaces:** `node scripts/verify-biz-billing.mjs` orchestrates explicit package tests through owned fixtures, full billing browser checks and existing docs/SDK compatibility. It fails on missing flags/credentials/fixture manifest or unexpected skipped required cases. Default CI uses local gateway fixtures, not repository payment secrets. Dedicated job `business-billing` on Ubuntu 24.04 uses Go 1.26.1/Node 24, billing enabled, CGO race checks, and the committed dependency locks.

- [x] **1. Tests:** `TestBizBillingRequiredSuiteCannotSkip`, verifier environment/exit-code tests, and v2 real HTTP/ES/Redis E2E for app setup → prepare/activate → subscriber → invoice/manual/automatic payment → refund → statement/outbox → portal. Include feature-off and legacy apps simultaneously.
  ```go
  require.Zero(t, skippedRequiredBillingCases)
  require.Equal(t, before.LegacyIDs, after.LegacyIDs)
  require.Equal(t, "completed", finalOperation.Status)
  ```
- [x] **2. Red:** `node --test scripts/verify-biz-billing.test.mjs`; run required suite with intentionally absent billing flag and confirm nonzero exit instead of skip.
- [x] **3. Implement:** Wire mandatory isolated job; upload sanitized test/coverage/browser artifacts on failure, never secrets/tokenized URLs/raw gateway bodies. Keep CI/build checks independent from deployment. Linux `go test -race -p 2` covers new domain/repo/services/handlers and affected worker code. Test script and container ownership before cleanup.
- [x] **4. Green:** `node scripts/verify-biz-billing.mjs`; existing verifier, SDK and mocked browser jobs; UI production build. Require all required billing tests to execute, not merely a green job with feature skips.
- [x] **5. Commit:** Stage listed files; `git commit -m "ci(biz-billing): require real-store and mobile contract checks"`.

### Task 24: Backup/restore and migration rehearsal on owned fixtures

**Files:** Create `tests/integration/biz_billing_migration_rehearsal_test.go`, `scripts/rehearse-biz-billing-migration.mjs`, `documents/business-billing-rollout-runbook.md`; modify `tests/fixtures/biz-billing.compose.yml` to provide an owned snapshot volume and explicit ES `path.repo`, and modify migration service/CLI only if a rehearsal exposes a defect.

**Interfaces:** `node scripts/rehearse-biz-billing-migration.mjs` operates only on a verified owned fixture. It snapshots/restores fixture data, computes per-ID source checksums/currency totals, simulates reader-first/app-fenced upgrade, interruptions, restart, rollback of new admissions, and continued reconciliation. Real production procedures are documented but not executed.

- [x] **1. Tests:** `TestBizMigrationRehearsalPreservesHistory` loads old/new-schema and ambiguous fixtures with unknown fields; attempts snapshot restore, repeat migration, stale report, failed currency assignment, legacy order late callback, and disabling new collection while accepted operations drain.
  ```go
  require.Equal(t, sourceChecksums, restoredChecksums)
  require.Equal(t, originalInvoiceNumbers, migratedInvoiceNumbers)
  require.Equal(t, int64(1), openingFactsPerAssignedBalance)
  require.Equal(t, "completed", drainingOperation.Status)
  ```
- [x] **2. Red:** Run the fixture rehearsal before migration implementation is complete; it must expose missing restore/resume guarantees, not access external endpoints.
- [x] **3. Implement:** Add only proven repairs. Runbook requires backup inventory/restore verification, reader-first deployment, draining old unaware writers, app review/cutover, merchant/account/primary-currency confirmation, and post-cutover reconciliation. Configure `FREERANGE_BIZ_BILLING_NEW_COLLECTION_ENABLED=false` to stop new FRN-initiated collection only; callbacks/recovery remain enabled. Existing Razorpay mandates continue until a separately confirmed provider pause/cancel: test and document this distinction. Do not disable the entire business module or revert to old writers while accepted v2 operations exist. No destructive down migration or rollback of financial history.
- [x] **4. Green:** Run full rehearsal twice on distinct fresh fixtures; compare counts, IDs, numbers, source hashes, journal/currency invariants and migration checkpoints. Report simulated evidence separately from any unperformed production backup.
- [x] **5. Commit:** Stage listed files; `git commit -m "test(biz-billing): rehearse data-preserving upgrade and recovery"`.

### Task 25: Whole-branch review, final verification, and handoff

**Files:** Update this plan's execution evidence and rollout runbook with exact commands/commits/results. Fix only confirmed review/CI defects in their owning files with focused regression tests; preserve unrelated local changes.

**Interfaces:** Consume all completed tasks. Native implementation is followed by one fresh whole-branch reviewer using `superpowers:requesting-code-review`; do not switch to per-task subagent implementation. Review app/account scoping, all money writers, external uncertainty, cutover leases, raw-body callbacks, portal token handling, refund provenance, and mobile/legacy behavior.

- [x] **1. Verify:** Run `go test -p 2 -short -count=1 ./cmd/... ./internal/... ./pkg/... ./sdk/go/... ./tests/... ./examples/docs/go`, mandatory billing verifier and migration rehearsal, Linux billing/affected messaging race suite, `node scripts/verify-docs.mjs`, SDK tests, UI build, docs/mocked/billing browser suites. Use isolated env; no production `.env` or default external test URLs.
- [x] **2. Review:** Obtain one fresh branch review against `94acfe1`. Reproduce significant findings, add failing regressions, repair, and rerun relevant checks. Do not equate reviewer silence with a provider canary or broad correctness proof.
- [x] **3. Audit:** Check every spec requirement maps to a completed task; scan the entire outgoing commit range and committed tree with a checksum-verified secret scanner; inspect staged paths and generated contracts. Remove only this task's verified scratch/fixture artifacts; keep the user's files.
- [x] **4. Remote CI if published:** The user explicitly permitted optional pushing of this branch on 2026-11-12, while forbidding a PR until separately instructed. Before any push, inspect workflow deployment triggers and outgoing files for secrets; push only this exact branch, inspect CI, and fix failures without deploying. If kept local, report that status and pending remote checks explicitly. No PR, force push, merge, production release or live billing migration is authorized by this step.
- [x] **5. Handoff:** Commit evidence/runbook updates only. Report phase completion, test counts, branch/commits, review repairs, migration results, compatibility evidence, and remaining real-provider/production rollout prerequisites. Zero hidden required skips; no unsupported claim of zero future failures.

## Phase-wise reporting and execution ledger

### Presentation target and deferred application restructuring

User steering on 2026-11-12: aim to review a coherent billing pull request on Saturday, 2026-11-14, ahead of the business presentation on Sunday, 2026-11-15. This is a planning target, not authorization to push, merge, deploy, migrate production or represent unverified payment behavior as working. Demo readiness requires the demonstrated path to pass its functional, monetary-state, permission and compatibility checks. Distinguish a local/mock or provider-test demonstration from verified live collection. Keep the current six-phase scope focused; report any missing provider access or incomplete demo requirement explicitly.

Responsive billing UI verification belongs to Phase 4 at the existing four viewport widths, including keyboard, permission, loading/error and currency-state checks. Phase 6 must also exercise the critical existing application journeys across Templates, Subscribers, Notifications, notification-credit billing and business Billing Setup; identify coverage gaps rather than calling the whole application verified from a billing-only browser suite.

After the approved six phases are complete, revisit a broader restructuring of those screens and their navigation on the same branch. Record and review that later design before implementing it. Aim for a coherent journey while retaining the distinct meanings and balances of notification delivery credits and business subscriber invoicing/payments. Preserve existing API routes, response/authentication contracts, SSE integrations and production data. Keep focused, reviewable commits and relevant regression checks even on one large branch; file count is not a target, and unrelated cleanup or broad renaming is not part of the current scope.

Additional future usability requirement: support nontechnical businesses end to end, with a doctor sending patients reminders for appointments today or tomorrow as an example persona, not a separate healthcare-only product. Later design should explore task-oriented guided flows, understandable customer/template/channel/time selection, previews and clear delivery/payment outcomes, while keeping technical identifiers and provider setup out of ordinary daily tasks. Cover notifications and both billing areas coherently, with advanced administration still accessible. Use synthetic examples for demonstrations. A successful single-recipient notification does not establish bulk performance; retain realistic delivery/capacity verification as a requirement. This is deferred design feedback and must not expand or interrupt the currently approved six-phase work.

### Demonstration checklist

- [ ] Use one owned local/test Compose cluster and synthetic customer data. Label local/mock versus real-provider test mode accurately; no live charges or production changes.
- [ ] Log in, open the test application, and explain the distinction between notification delivery credits and billing the business's own customers.
- [ ] Show the product and plan price/currency. New forms default to INR; the original USD plan and invoice remain USD. Currency conversion is deferred; changing a preference does not convert existing money.
- [ ] Create/select the test customer, attach the plan with the intended quantity/trial, and show the saved subscription and period.
- [ ] Verify invoice subtotal, tax, total, due and actual paid amount against saved data. The paid-column bug is fixed and tested; the saved unpaid invoices still have zero paid.
- [ ] Rehearse staff-confirmed cash/direct UPI or bank recording, partial payment and receipt through the dashboard. These do not require Razorpay; never represent a direct UPI transfer as independently verified by the gateway.
- [ ] Demonstrate a provider-test payment and receipt only after gateway, settlement and UI steps are implemented and verified. Otherwise finish this portion at the clearly unpaid invoice; never imply collection occurred.
- [ ] Verify an existing notification reaches a synthetic/test recipient, and distinguish queued/admitted from delivered. Verify pause/resume does not duplicate an invoice or payment.
- [ ] Rehearse the demonstrated flow on the intended desktop and mobile widths, check permissions/errors, and retain the tested commit/results and known limitations for the presentation.

After each phase, send a concise update containing its delivered behavior, commits, verification evidence, and pending risks. The latest user instruction authorizes native execution of Phase5 followed by Phase6 on this same branch. Optional branch pushes for verification are authorized; do not open a PR, merge, deploy or migrate production. Keep one local Compose project running, preserve its volumes, and leave telemetry off. Joint dashboard smoke testing and later application restructuring remain separate follow-up work.

- [x] Phase 1 implementation: Tasks 1–7; automated verification and guided setup/lifecycle check performed. Three known UI findings are assigned to Phase 4 at the user's request; payment collection through the UI remains unverified. Phase 2 is now complete locally.
- [x] Phase 2: Tasks 8–11; local merchant, checkout, callback and refund verification complete. Complete locally; the user has now authorized Phase 3, then Phase 4. No real-provider canary or production deployment claimed.
- [x] Phase 3: Tasks 12–15; 72 unique targeted checks, no required skips; see execution ledger.
- [x] Phase 4 implementation: Tasks 16–19; automated browser/API/privacy/PDF verification complete. Joint live user smoke remains pending.
- [x] Phase 5: Tasks 20–22; scoped channel/SMTP/SSE characterization, 6000-recipient profiling and published guide/API checks passed locally.
- [x] Phase 6 implementation: Tasks23–25; full required CI345 selected Go cases/0required skips, Linux race,158 browser checks, repeated recovery and both image builds passed. Joint UI smoke and real-provider acceptance remain release prerequisites.

At execution, append exact test totals, commands, commit SHAs, performance parameters/results, review decisions, and unavailable external checks here. Do not check off a phase on compilation alone.

## Plan self-review

Before handoff, verify specification coverage, exact file existence/ownership, type/signature consistency, all five Review Focus regressions, legacy/manual timing semantics, every competing money writer, safe fixture/cleanup boundaries, and proportionality. This is a local plan review, not another subagent dispatch or an assertion that the implementation passes.

Self-review completed 2026-11-11:

- Scope/compatibility/data-preservation requirements map to Tasks 1, 5, 6, 18, and 24; calculations and all money writers to Tasks 2–5 and 11; merchant/callback/uncertainty to Tasks 8–11; lifecycle/collection/notification guarantees to Tasks 12–15; mobile business/customer/PDF experiences to Tasks 16–19; bounded issue work/docs to Tasks 7 and 20–22; CI/recovery/review to Tasks 23–25.
- All five Review Focus cases have explicit named regressions in their owning tasks. Additional coverage includes partially projected reads, old in-flight writers, expiry of a link during payment, spent-credit refunds, legacy omitted timing/currency, and month-end/trial catch-up.
- Corrected repository-specific paths: docs navigation is `ui/src/config/docsNav.tsx`; portal token model is `internal/domain/bizbilling/connector.go`; channel connection routing is in services, not a nonexistent orchestrator channel manager. Shared types/notification intent now precede consumers; no redundant financial Execute/Apply service cycle or UI transport import cycle.
- Clarified dry-run reporting versus explicit preparation, default-false collection configuration, provider mandates continuing after local admission stops, frozen event payloads during recovery, and digest lookup versus encrypted/rendered delivery-link copies. Existing API/reference tests must remain current throughout all phases.
- Plan is 25 independently testable tasks in six phases, with focused assertions, red/green commands, scoped commits, and one final independent branch review under native execution. It contains decisions and acceptance checks, not full implementation bodies.

Initial review status (historical): the detailed plan was approved before native implementation. Consult the current-state section for execution progress; production actions remain unauthorized.

Execution 2026-11-11: Task 1 compatibility/gate foundation verified: Node fixture safety 4/4; focused Go domain/config/service/handler/fixture/CLI tests pass; real ES/Redis legacy billing E2E 9/9, zero skips (101.855s). Owned fixture containers and volume removed. Task 2 independent math implementation is in progress; no v2 app activation or production change.

Task 2 evidence: checked arithmetic/tax/calendar tests RED→GREEN; legacy zero-rate default retained. Five-second independent big-integer-oracle fuzz run passed 164,884 executions. No historical periods/totals or public DTOs changed; strict overrides are integrated into protected writers in Task 5 before advertising them.

### Phase 5 measured delivery evidence — 2026-11-17

Task 20 committed as `0f4c064`: Meta/Twilio payload and business isolation integration test plus three broadcast/receipt browser checks pass. Existing scoped channel/window/unknown-admission, custom SMTP, SSE isolation and broadcast preparation regressions pass. Provider fixtures simulate acceptance; no external messages or vendor canary were performed.

Task 21: `go test -p 1 ./cmd/worker -run '^TestBizWorkerConfiguredConcurrency$' -count=1 -timeout 1m -v` passed. Real processor Start configured with 32 workers accounted for all 6,000 unique IDs once; peak concurrency 32, every saved memory-fixture terminal status sent. Windows amd64, Ryzen 9 8945HS, GOMAXPROCS=2, fixed 2ms provider, memory queue/repository, delivery credits disabled: admission 8.81ms, drain 433.57ms, queue p50 211.11ms/p95 409.25ms, provider p95 2.74ms, 13,838.5 notifications/s. A one-hour polling interval in the first test fixture stalled cancellation; corrected the fixture to 1ms and bounded shutdown, with no runtime production patch.

Same-code CPU-profiled benchmark: `go test -p 1 ./cmd/worker -run '^$' -bench '^BenchmarkBizBillingFanout6000$' -benchtime=1x -benchmem -cpuprofile <owned-private-path> -timeout 1m` passed: 461,605,900ns/op; 13,558 notifications/s; queue p95 420,088us; 23,860,944B/op; 270,477 allocations/op. Drain 442.55ms, admission 6.98ms, provider p95 2.91ms, peak32. The 466ms profile sampled160ms CPU, mainly timer wakeups and fixture/provider bookkeeping; it does not demonstrate a production queue bottleneck. No worker/queue production change is justified by this evidence. These are local fixture measurements, not inbox delivery, real-store or provider throughput guarantees.

Task22 final evidence: new guide contract root +5 examples RED404→GREEN through actual authentication/handlers/services; all tests/contracts PASS0.358s. API generation and generated-copy check exit0. Executable TypeScript examples and signed/tampered/unsigned webhook fixtures pass. Documentation browser suite34/34, including16 guide/viewport checks; payment-guide390/1280 screenshots visually inspected. Reproduced tablet overflow repaired by allowing the flex content pane to shrink and wrapping long inline API paths; code blocks retain local scrolling. Legacy documentation URLs/API authentication and invoice money fields remain unchanged. UI production-mode build passed as part of browser preview. Gitleaks8.30.1 published SHA256 verified; outgoing27-commit history against94acfe1:0 findings.
Phase5 #67 foundation/lifecycle work remains covered by earlier phases and will be exercised again in the required Phase6 suite; #87 scoped WhatsApp/reminders, #93 measured worker capacity and #114 API/privacy documentation have local evidence above. No issue was closed and no provider canary is claimed. Phase6 Tasks23–25 next.

### Phase 6 implementation checkpoint — 2026-11-17

- `e0ae7a5`: final review repairs for terminal mode rejection, sandbox credit scope/reporting, exact successor-key mandate proof, pending authorization UI, changed-balance checkout recovery, recurring event listing, durable invoice resend and overdue pagination beyond200. Native gateway wire tests passed; eight new service roots passed. Sandbox credit creation passed; corrected its follow-up test to use the existing omitted live-mode identity. The full required run includes that final assertion.
- `e5bfc01`: mandatory disposable-store CI/verifier, fail-closed required tests, explicit legacy/V2 HTTP cases, safe partial-start cleanup, generated fixture authentication, fixed UTC reliability fixture and the missing dependency setup in the historical retry test. Node12/12 passed. Broad short backend/Go SDK/contract suite passed. Portal22/22 and reliability34/34 passed. Existing Phase5 docs34/34, billing67/67 and mocked19 plus explicit legacy variant1/1 remain recorded evidence; the required run repeats applicable browser checks.
- `0368ab5`: snapshot/restore and unknown-source migration rehearsals plus rollout runbook. Restore success is still pending the complete required run; no production backup, migration or provider call has been performed.
- Final review: one independent reviewer, nine accepted scoped findings, one repair pass with reproducing regressions. Unknown provider outcomes continue blocking replacement actions; original merchant/account/mode references remain retained. Provider tests use local HTTP fixtures.
- Verification setup caught and corrected three skipped legacy permission cases: the nested runner must retain only its freshly generated signing/admin credentials after validating the disposable manifest. Required missing credentials now fail immediately. A known-invalid partial run was stopped and cleaned; it is not a passing full suite.
- Execution ruling: publish these incremental commits to the same branch for Linux CI while the corrected local mandatory run continues. This overlaps independent verification and does not complete Phase6 or authorize image publication, a PR, or deployment. Final results, secret audit, saved-data comparison and restored local runtime must be recorded before handoff.

### Native recovery and local runtime evidence — 2026-11-17

Two actual Elasticsearch snapshot/renamed-restore rehearsals passed on a fresh owned disposable database cluster, with9passed/0skipped each (6roots and3 interruption subcases). Five indices and eight mixed legacy/new sources retained every captured ID, source hash, amount, currency, invoice number, period date and unknown field; originals were unchanged. Explicit/ambiguous balances, stale report rejection, interrupted journal/balance/activation and repeated activation were exercised. These are synthetic local recoveries, not a production backup or restore.

The first complete native required selection ran872.209s in services and found one obsolete Phase1 readiness assertion; all nine new financial review roots and legacy permission cases passed. `0cb795f` corrects that test's exact reconciliation-versus-legacy-conflict expectations without changing runtime code or its no-partial-effect assertions. The subsequent full native short suite passed. A separate CI run exposed a near-real-time search race in the subscription migration fixture; `59be7bb` explicitly refreshes its seeded plan and requires that date/ID preservation case in the verifier and both rehearsals. Both corrected cases then passed five native repetitions (10case executions,46.529s), retaining all strict assertions. Neither known-failing run is counted as a passing full verifier. Full corrected Linux HTTP/race/browser/recovery verification is tracked at https://github.com/the-monkeys/freerangenotify/actions/runs/44105923469 for implementation59be7bb.

Saved local backend/UI images built successfully. The same project/three volumes were restored; final readiness shows1project/5running/0restarts, telemetryoff. The saved billing source digest, including INV-000002 INR draft, exactly matches the pre-start snapshot. Invalid portal API401 and UI200 both retain no-referrer/no-store. The first readiness probe raced UI startup; the unchanged subsequent probe passed. No payment, refund, invoice issue or notification was submitted in the saved walkthrough. Temporary test resources and source-audit copies were cleaned by verified ownership; unrelated projects and user edits remain untouched.

Outgoing history34commits and the exact committed implementation tree15.62MB were scanned with checksum-verified Gitleaks8.30.1:0findings. Same branch was pushed; no PR, merge, deployment, production migration or real-provider payment was performed. Final CI outcome and evidence-only handoff commit remain pending.

### Required billing CI acceptance — implementation 59be7bb

Run44105923469 required business-billing job passed. Its sanitized summary records345 unique selected Go root/subcase names passed,0 required skips. Services passed345.915s; Linux race services passed363.444s. Both public migration/restore repetitions passed9cases/0skips (services13.955s and14.133s), including the plan-visibility/date/ID preservation case. Browser results:70 billing,34 documentation,19 standard mocked,34 reliability, and1 explicit legacy-signup variant passed (158 executed checks). The standard mocked selection conditionally skips that legacy variant; the separate flagged run executes it. Generated documentation, executable examples, signed webhook fixtures, JavaScript SDK7cases, React/UI type checks and UI production build all passed. General unit/integration, messaging Linux race, documentation/public UI and coverage jobs also passed. Backend/UI container-image CI builds are the remaining run steps at this checkpoint; image publication is disabled for manual feature-branch verification.

### Final phase completion

CI44105923469 concluded success for implementation59be7bb: all eight jobs passed, including backend/UI image builds. Image publishing was skipped by the manual feature-branch guard; no production deployment occurred. All six implementation phases are complete. Final follow-up changes only this master plan and the rollout runbook to record evidence; production, test and workflow code remain exactly the passing implementation. Preserve the distinction between automated acceptance and the pending joint dashboard walkthrough/real Razorpay test-account canary. A separately authorized production backup/cutover remains required before release.

The original Report Focus checks RF1–RF5 map to the completed gateway deduplication, immutable-account recovery/rotation, writer-fenced cutover, source-tracked credit/refund concurrency and expired-portal-after-capture regressions. All nine final review findings were repaired and their scoped regressions passed in the full required gate. Legacy/manual APIs, old financial schemas, custom SMTP and SSE retain explicit compatibility coverage; production data was not accessed or migrated. The broader nontechnical-user restructuring and FX remain deferred design work. No PR, merge or issue closure was performed.

### Joint navigation responsiveness review — 2026-11-28 (findings only)

User requested testing and recording first, with fixes deferred. Inspected Applications and LocalOnly-Billing Overview at phone390×844, tablet768×1024 and desktop1280×900. No page-level horizontal overflow was measured in these states. This is a scoped navigation review, not acceptance of every screen or payment flow.

- Mobile header menu opener is28×28CSS pixels, has no accessible name/title, and uses an unclear collapse-style icon. User explicitly requested a more appropriate button.
- Mobile drawer opens; tapping outside and Escape close it. Clicking its top `Collapse sidebar` button leaves it open, on both Applications and application navigation.
- Applications sidebar collapses on tablet into an icon rail; the collapse control then has zero geometry and no visible expand control remains. That compact state persists on desktop. Restoring expanded navigation was not verified through a visible control; entering the application produced its expanded contextual menu.
- At tablet width, the expanded sidebar occupies about one-third of the screen and the Applications card title wraps despite available unused content space. Record as usability/layout feedback.
- Application navigation scrolls independently; Billing Setup is below the initial mobile fold but becomes visible after scrolling. It is reachable, not missing. The contextual sidebar collapse button also had no visible effect at tablet width.
- Application Overview fits the phone width, but code-language tabs extend past the visible row. Tablet language-tab list measured401px client width/582px scroll width, with visible overflow; investigate clipping and horizontal access before declaring this control responsive.

Screenshots and viewport measurements are retained locally under `.superpowers/sdd/2026-11-11-business-billing-end-to-end/responsive-review/`. No interface fix, financial write, invoice issue, payment, refund or test email was performed during these checks. User next requested a desktop Billing Setup demonstration; review billing screens separately and retain the no-fix instruction.

Additional user feedback: Business billing section buttons (Setup, Overview, Catalog, Subscriptions, Invoices, Payments, Messages / receipts, Business settings, Advanced) should follow the established tab styling and interaction used elsewhere in the application. Record for a later consistent, responsive UI correction; no fix authorized during this walkthrough. Demonstration starts with Business settings, then Catalog, Subscriptions, Invoices and Payments; Setup is the entry checklist, Overview summarizes activity, and Advanced is last.

Billing walkthrough feedback: add plain-language helper text and realistic examples to every billing input, including GSTIN and GST state code, and explain that each section saves independently. Provide a complete dashboard/API billing user guide, reviewing existing documentation before adding duplicates. Karnataka example: state code29 matches the first two GSTIN characters. Demo GST identifiers must be clearly synthetic and confined to local test data. No UI/documentation implementation requested during the demonstration.

Mobile Business Settings walkthrough: user proposes a single Save action for a single page, or separate settings pages; defer design/fix while demonstrating current behavior. Current narrow browser measured312x675CSS pixels despite requested390x844 override; record actual measured size, not an exact390px pass. Page scrollWidth304: no page horizontal overflow. Section navigation wraps into multiple rows; forms stack to one column, all section save controls remain below their own fields, but page is long and long business/address/footer text is clipped within single-line inputs. Tax fields and save button were visibly reachable by scrolling. Synthetic GSTIN/state remain unsaved. INR and business-details saves previously succeeded; complete manual billing journey and real gateway rehearsal are still pending. Screenshots billing-settings-mobile-top.jpg and billing-settings-mobile-tax.jpg in private responsive-review directory. No code fixes or email sends.

Mobile navigation acceptance feedback: user explicitly rejects treating width-fit as sufficient usability. Primary sidebar disappears behind an unclear opener; secondary billing navigation becomes crowded wrapped button rows at the page top and is unavailable at the current scroll position. Future navigation design must keep app and billing navigation discoverable and readily reachable during long-form use, clearly indicate current section, and use consistent touch-friendly controls. No layout/navigation fix during this test; evaluate the design before implementation. Latest browser screenshot returned desktop after user-side viewport transition, so do not mislabel it as additional mobile evidence.

Business Settings local acceptance: user authorized saving demo details. Currency preferences and business profile saved; synthetic GSTIN29AAAAA0000A1Z5/state29 tax18exclusive, existing numbering prefixesINV/EST/CN/CTR, and due_on_receipt payment terms each saved successfully through their own UI/API action. Full page reload returned all five groups with their expected values; no pending edits remain. Payment account status refresh showed no error; no gateway credentials configured or payment attempted. Scope is successful local settings save/read smoke, not all billing API acceptance. Source inspection found tax validator checks decoding/rate0..28 but not GSTIN format/checksum or GSTIN/state consistency; other config groups lack strict service validation apart from preferences. Record API validation hardening for later review, without changing code now.

Focused native follow-up: three domain tax tests passed (0.478s). Additional services selection was canceled before producing results as the user moved the live demonstration to Catalog; do not count preferences/numbering/draft service tests as newly passed or claim a full API regression run. Existing CI evidence remains historical. Catalog opened and displayed the original active Smoke Test Product; no catalog mutations made yet.

Catalog walkthrough: user requested understandable realistic offering names and delegated choice. Created active Clinic Care Membership (monthly appointment coordination/reminders/clinic support), unit membership, existing demo18percent tax, optional HSN/SAC blank. Creation/list/refresh persistence passed; both original Smoke Test Product and new product remain active. Original linked test journey preserved, no delete/archive/price/subscription/invoice/payment/email action. Real-world tax classification has not been established;18percent is a test fixture value. Next: create/review INR pricing plan for the new product.

User requested removing obsolete Smoke Test Monthly plan. UI showed actual priceUSD10.00 (not USD100/USDT). Used available recoverable Archive action; verified statusArchived, Restore plan action and Plan updated confirmation. Plan remains listed as archived; no permanent deletion or financial-history removal. No new plan created yet. Use Clinic Care Membership INR plan for continuing demo; existing subscription behavior after archive has not yet been re-tested.

Visible UI walkthrough: created Monthly Membership for Clinic Care Membership at INR500/month flat, trial0/setup0, price excludes tax. Saved plan list showsActive alongside archived USD demo. New-plan success text incorrectly says Product updated; record wording bug. Subscriptions tab shows original past_due subscription and customer UUID; its currency label says See plan currency after archive (investigate historical plan resolution). Opened New subscription form: only active INR plan offered, customer searchable selector present, invoice collection default. No new subscription submitted. User requests every tab be demonstrated visibly, and product/plan/subscription deletion policy be reviewed later; preserve historical financial references and consider safe deletion for unreferenced records. No deletion implementation authorized during walkthrough.

Joint UI subscription journey: browser had returned to Products before next action; original Smoke Test Product observedArchived (not performed by this agent in this step). Navigated visibly Subscriptions > New subscription, selected existing Smoke Test Customer through dropdown, Monthly Membership INR500monthly, quantity1/trial0/invoice collection. Submitted once; UI Subscription completed, new subscriptionActive/nextperiod28Dec2026. Invoices shows new INV-000003 open totalINR590, paid0/creditapplied0/due590/refunded0; prior INRdraft and USDoverdue remain. Opened new invoice: saved demo issuer/customer and monthly500line/590total/0payments visible. Customer credit panel failed to load and still failed after one Retry; record defect/compatibility-readiness investigation, no fix yet. Card for new active-plan subscription also says See plan currency, so that display issue is not confined to archived plans. No payment/refund submitted. Subscription creation may enqueue normal local notifications; all configured email remains Mailpit-isolated, actual Mailpit delivery not yet verified for this action. No external provider request initiated deliberately.

2026-11-29 USER-AUTHORIZED LOCAL RESET supersedes saved local smoke-record preservation: user explicitly requested permanently deleting only FreeRangeNotify Compose volumes for a clean demonstration; IBI/India Business Intelligence and all other projects must remain untouched. Guarded local-reset helper verified exact project/owner/six services/four unshared volumes and recorded foreign container IDs/start times/mounts/volume names. Project-scoped down then explicit removal of only elasticsearch_data, redis_data, frn_files and mailpit_data completed; other containers and foreign volumes unchanged immediately afterward. Fresh DB startup healthy; backend/UI rebuild and full runtime restart pending. Repository feedback/docs/source unchanged by reset; no production actions. Original demo accounts/products/plans/subscriptions/invoices intentionally erased, old baselines/history must not be restored automatically. Stop at fresh UI entry for next joint stepwise walkthrough: realistic product, service and recurring membership examples.

Fresh walkthrough steering: use realistic business/person/product/service details and synthetic email; all records via visible inbuilt-browser UI. Explicitly test duplicate-click/idempotency for account/application/invoice creation and record actual outcomes (not inferred passing). UI image build passed; backend build remains compiling. Started UI only with --no-deps after user could not see it; HTTP/login200. Created visible inbuilt browser tab on /register, entered Aarav Sharma and aarav@example.test; password fields empty, no account submitted. Prior browser state reset after inactivity; do not claim full six-service startup or account creation before verification.

Fresh runtime verification completed: backend image build exit0 (compile658.4s), UI image build exit0. Same project six containers running; foreign container IDs/start times/mounts and all foreign volume names unchanged, including IBI. First compose readiness failed because API initial index creation exceeded healthcheck startup grace; first fresh-check correctly failed while applications index absent. Sanitized errors were resource_already_exists for streams/coupons during concurrent initial creation; no mapping failure established. API later served health200. Unchanged fresh-check passed:39 selected business/core indices all zero, API/UI ready, Mailpit0, API/worker only internal network, SMTPmailpit1025, OTeloff. Do not claim first readiness attempt passed. User-visible registration form discrepancy: capture outside Codex unsupported; browser visibility gettrue, later fresh AX showedblankname/email matching user report. Retyped only Aarav Sharma via indexed UI input and verified screenshot; email currentlyblank, passwordsblank, no accountcreated. Need confirm shared visibility before further walkthrough and user handoff for new credentials under browser control policy.

2026-11-29 P1 DUPLICATE APPLICATION CREATION REPRODUCED IN JOINT UI TEST: fresh account Aarav Sharma / aarav@example.test registered through visible UI, registration Create Account double-click reached OTP; exactly one verification email observed in this project's Mailpit. Entering six OTP digits auto-submitted verification; UI Account created successfully and free onboarding followed. Activated free plan, logged out and signed back in successfully. Created Aarav Textiles, description Customer invoicing, tailoring services and membership billing for Aarav Textiles. Double-clicked Create Application once via clickCount2. UI returned TWO active cards with distinct ID prefixesf351f6b3 and96035a67 and identical name/description. User witnessed and flagged duplicates. This is a FAILED duplicate-click acceptance check, not passing idempotency. Preserve evidence screenshot responsive-review/application-double-click-duplicate.jpg; no duplicate deleted, no app selected yet. Investigate submit locking plus server idempotency before fixing; user currently requests test-and-record, no fix applied. New credentials remain local demonstration only; do not publish them. Account verification and application creation read/count checks do not establish all-button or concurrent-request idempotency.

### Consolidated open walkthrough feedback — 2026-11-29

Count:18 distinct feedback items, grouped as7 observed failures,1 code-inspection validation gap and10 UX/feature improvements. Group repeated observations of the same control together; pending checks such as tax-inclusive invoices are not counted as failures. These are review items, not18 independently established root causes. All fixes stay on this branch and each fix gets its own focused commit. Local duplicates remain as evidence until cleanup is explicitly requested.

Observed failures:
1. Duplicate applications from one Create Application double-click (initial local counts:1auth user,2applications). Fixed in9dcb365 with test-fixture follow-up9347107; visible rebuilt-UI retest and final CI passed. Both original records preserved. Other write flows remain separate verification work.
2. Sidebar collapse control has no visible effect in mobile drawer and contextual application/tablet states. Navigation repairsf962958/4886776 implement working compact Close and persistent desktop collapse; rebuilt inbuilt-browser acceptance and final CI46205400125 passed. Not deployed/verified in production.
3. Collapsed global sidebar has no visible expand control on tablet/desktop. Navigation repair64f7eae restores a labeled Expand control; compact tablets now use the reachable drawer instead of an unusable rail. Rebuilt inbuilt-browser acceptance and final CI46205400125 passed. Not deployed/verified in production.
4. Subscription cards show See plan currency instead of their currency, including active INR plan.
5. Invoice customer-credit panel fails and still fails after Retry.
6. Creating a plan reports Product updated instead of the correct action/entity.
7. Fresh database initialization exceeds API healthcheck startup grace; Compose reports unhealthy before eventual readiness. Concurrent index-create already-exists errors also observed; investigate separately within startup item before assigning root causes.

Code-inspection gap:
8. Settings service lacks GSTIN/state-consistency checks and strict validation for several non-tax config groups; establish backward-compatible validation requirements before implementation.

UX/feature improvements:
9. Mobile menu opener needs appropriate icon, accessible name and comfortable touch target. Implementedf962958 with labeled44px controls; compact application navigation also exposes workspace/account access. Rebuilt visible acceptance and final CI46205400125 passed. Not deployed/verified in production.
10. Expanded tablet sidebar/content/card allocation is cramped and wastes available space. Implemented60b578a with the compact shell below1024px and tablet spacing repair8bcb5ff; short-screen scroll repairs2c68a37/727a22f retain access to lower destinations. Rebuilt768px acceptance and final CI46205400125 passed. Not deployed/verified in production.
11. Integration code-language tabs extend past the visible row; investigate clipping and horizontal access.
12. Billing section controls should match the established tab styling elsewhere. Final desktop correction5794d0c reuses Templates Card/Header/Content and existing small Buttons, all nine destinations directly available with one click and no desktop menu/sheet. Rebuilt desktop acceptance and final CI46205400125 passed. Not deployed/verified in production.
13. Mobile billing navigation is crowded and hard to reach after scrolling; improve section discovery and access. Implemented8a87fa9 with the compact section selector, shared sheet and app bottom navigation; phone/tablet selection, history, dirty guards and touch reachability verified visibly. Advanced-shake corrections4d90749/3937b74 retain stable width and existing content during first code load;76aa556 keeps narrow-phone inner tabs contained. Final CI46205400125 passed. Not deployed/verified in production.
14. Simplify settings save model: one save on one page, or distinct section pages; design deferred.
15. Add input explanations/examples and consolidate a complete dashboard/API billing user guide.
16. Long business/address/footer values are hard to review in narrow single-line fields.
17. Subscription cards should show understandable customer identity instead of only an internal UUID.
18. Define safe deletion versus archive behavior for products/plans/subscriptions, protecting linked financial history.

Pending checks, excluded from defect count: tax-inclusive/exclusive invoice calculations through the joint UI, zero-tax/non-GST flow, full payment/receipt/refund walkthrough, real Razorpay test-account rehearsal and broader creation/retry idempotency. Earlier INR-default/customer-search/amount-paid feedback was implemented in Phase4 and is not counted again as an open bug here.

User steering after feedback count: fix duplicate application creation first, then address the remaining failures/validation/UI feedback incrementally. Stay on the existing branch for all work; each fix must be a separate focused commit. Additional UX/branding feedback19: user dislikes the current logo; review as its own design task, not bundled with the duplicate fix. Cross-cutting acceptance: nontechnical users should accomplish common tasks in fewer clicks with clear language, simpler application navigation, accessible controls and effective mobile use; training is supplementary, not a substitute for usable UI.

Duplicate creation root cause confirmed: AppsList has no submit-in-flight guard or disabled submit state and calls applicationsAPI.create for every submit; create API sends no operation key; ApplicationHandler always calls service.Create; service generates a new UUID on every call; repository indexes without create-only semantics. Two accepted submits therefore create two applications. Plan for this single fix: add failing UI/HTTP/storage behavioral regressions first; implement synchronous UI submit guard plus stable optional creation-operation key; honor that key atomically on server with actor isolation/payload mismatch rejection and no new API-secret response cache; preserve existing clients without the optional key and preserve current records. Verify concurrent/retry behavior and the actual double-click in visible UI, then commit only fix/tests/associated API documentation. Do not remove the two reproduced duplicate records without separate cleanup instruction.

Clarification: logo replacement is OPTIONAL and subject to user review; do not promise or generate a generic AI-looking logo. Prefer a professional brand treatment consistent with the existing product, if any replacement is proposed later. Repeated activation of the same write action should have one effect; do not conflate idempotent retries with intentional distinct creations. Expand double-click/retry acceptance across relevant write flows incrementally; do not claim all controls are idempotent from one test.

User explicitly chose to KEEP BOTH reproduced Aarav Textiles applications for now. Do not delete, merge, rename or change their IDs/data as part of the duplicate-creation fix. Core new HTTP/storage regression selection went RED (4HTTP roots plus1storage root; legacy rootpassed), then GREEN after first implementation. Actual updated Docker/UI retest is still pending; no commit yet. Additional review recovery cases are undergoing headed-browser RED verification; do not report a live UI pass until rebuilt runtime is actually tested.

Duplicate-application fix checkpoint (2026-11-29): committed separately as `9dcb365` on `codex/business-billing-end-to-end`. Optional actor-scoped creation keys, create-only Elasticsearch writes, immutable pending UI requests and refresh recovery now protect repeated creation actions; callers without the optional header keep their existing contract. Receipts last while the application exists; no cleanup, merge or migration was performed. Existing application IDs `96035a67-3f38-43c8-9baa-dc4c69ccc63e` and `f351f6b3-84fb-4d2b-8881-295935882fee` were verified unchanged after restart. There are still exactly two applications; no extra live application was created during the fix retest.

Verification: eight HTTP regression roots plus the repository create-only regression passed; eleven headed application-creation browser cases passed within the mocked suite (30 passed, one existing configuration-specific skip). Recovery regressions were observed failing before their fixes, including page refresh, immutable pending input, late-response cleanup and definitive permission rejection. The broader Linux short suites for `internal/...`, `pkg/...` and `tests/contracts/...` passed with external network disabled during test execution. UI production build and subsequent TypeScript check passed; API references were regenerated and generation drift check passed. Scoped review had no remaining concrete findings; staged secret scan found no leaks. Both local images were rebuilt and the same six-service cluster restarted: API/UI HTTP 200, foreign containers and volumes unchanged, telemetry off, Mailpit isolation retained. This does not certify every other write action or a real payment-provider rehearsal.

Outstanding joint verification for feedback1: the built-in browser service repeatedly timed out (`service_info`) after the voice session ended. Opening the local preview was queued, not proof of a visible or tested screen. Do not replace this with hidden live automation or claim that the rebuilt live double-click test passed. When the user returns, use the visible built-in browser to create one clearly distinct application (suggested: Aarav Textiles Bengaluru), double-click submit, refresh and verify exactly one new record plus the two original unchanged records. Other feedback items remain open and must be handled individually on this branch with separate fix commits. The focused fix is committed; live joint smoke verification remains pending.

Subsequent live verification supersedes that pending-browser checkpoint: after the user returned, reconnecting the built-in browser succeeded. Used visible tab5, enabled browser visibility, reloaded the rebuilt UI, opened New Application and entered Aarav Textiles Bengaluru with a realistic Bengaluru-store description. Double-clicked Create Application once; the button and inputs disabled while pending. Exactly one new card appeared (ID prefix6df457ee). After a full page refresh it remained exactly one new card alongside both original Aarav Textiles cards. Read-only database verification confirmed originalApplicationsPreserved2, newApplications1, total3. No deletion or modification of the two originals. The live duplicate-click acceptance check for application creation now PASSES.

Full native documentation verifier subsequently passed with localhost access allowed (generation drift, Go documentation contracts/examples, TypeScript examples and webhook receiver fixtures). The earlier restricted Windows run failed local fixture delivery and must not be counted as a passing run. CI46183307968 passed unit, integration and documentation checks but found a race in the new test's simulated authentication: it retained Fiber's pooled header memory as the fake stored actor. Real JWTAuth gets an independently owned repository-decoded user ID. Reviewer confirmed the cause; copying the synthetic actor with strings.Clone fixes the fixture without changing production code. Ten repeated native application-creation regression runs passed. That test-only correction is committed separately as9347107 and pushed on the same branch; fresh branch CI was dispatched. Await its final result before claiming CI is clear. Application implementation remains9dcb365, with the passing live check and existing data intact.

User subsequently requested an IMAGE FIRST for mobile navigation across the three existing scopes, without implementing a redesign yet. Generated a four-screen preview concept: (1) application switcher in a persistent top header, with access to all applications and workspace/account navigation; (2) five labeled bottom destinations for daily app work; (3) one billing-section selector opening a modal bottom sheet containing all nine current billing destinations, grouped into work/configuration; (4) searchable More page grouping less-used application tools. Proposed customer-facing labels in the image are exploratory, not approved renames. Preserve global versus app-scoped workflows/topics/digest rules, and explicitly distinguish notification-credit billing from customer business billing. No feature, route, permission or data removal is implied. Only one navigation overlay should open at a time; labels, comfortable touch targets, visible selection and keyboard/focus behavior are required. Desktop/tablet behavior and exact destination grouping still need design review. Existing URLs/query parameters (including environment), browser Back, permissions and API integrations must stay compatible. No navigation code changed; obtain design feedback before writing the implementation plan.

User response to the concept: "Yes but keep the context of what have we talked earlier and our original plan". Retain this direction within the original billing plan and existing navigation/accessibility feedback (especially2,3,9,10,12,13), preserving their history and priorities. Continue on the same branch with focused separate commits, TDD/regression checks, backward-compatible APIs/deep links and all existing data intact. The image approval is direction-level feedback; detailed desktop/tablet/mobile behavior and the implementation plan still need review before navigation code is changed. The earlier billing acceptance, pending user walkthroughs, manual/gateway payment distinctions and unresolved feedback remain in this single source of truth.

Navigation design safeguards from the current code: both global `/billing` and application `?tab=billing` render WorkspaceBilling (the latter with appId); customer billing is the separate `?tab=biz-billing` surface. Preserve both notification-credit entry points and their scope while clarifying their labels. The application switcher must key rows by app ID and distinguish duplicate display names with an organization or short ID, never merge or rename the two preserved applications. Keep current route/query state and valid environment context within each app, without carrying another app's environment ID across app switches. Reuse the central appDetailNav inventory rather than maintaining divergent desktop/mobile feature lists. Focus handling, closing overlays, browser Back, scroll reachability and permission-based behavior require regression checks alongside viewport checks.

### Navigation follow-up design proposal — pending detailed review

This proposal follows the completed six billing phases and the recorded walkthrough feedback. It does not reopen financial implementation or replace the original plan. Purpose: make workspace, application and billing navigation understandable and reachable for nontechnical users in a mobile web browser, while retaining every existing destination and integration. The generated image is a direction preview, not an implemented screen.

Approach: use a persistent app-context header, a small application bottom bar on phones, a searchable More page for secondary tools, and a billing section picker on compact screens. Reusing one long drawer would require fewer UI changes but would keep daily actions buried. Keeping nine wrapped billing buttons retains the demonstrated crowding. The user accepted the contextual navigation direction; exact wording and the detailed behavior below remain reviewable.

Workspace and application context:
- Outside an application, show workspace navigation with a clearly labeled, touch-friendly menu and the Applications page; do not show an app-specific bottom bar or stale app name.
- Inside an application, the header always identifies the current app and offers a searchable switcher, All applications and Workspace/account destinations. Duplicate names show a stable identifying subtitle. Global workflows/topics/digest rules and their application-scoped counterparts remain distinct.
- Account notification bell behavior stays separate from the app's notification history. Preserve the current account, role and valid app/environment context; never infer identity from a display name or an unscoped last-app label.

Application navigation:
- Five primary destinations: overview, subscribers, notifications, customer business billing, More. The image's Home/Customers/Messages/Billing wording is provisional; API names and existing route IDs remain unchanged.
- More groups secondary destinations into content/channels, automations, management and developer tools. Every current tab remains reachable, including templates/library, files, WhatsApp, digest rules, workflows, schedules, topics, team, providers, import, environments, settings, integration and notification-credit usage. Grouping must derive from the existing central inventory, with regression coverage for missing or duplicate destinations.
- App switching, primary navigation and More links must respect unsaved-billing guards and existing authorization. Opening a menu does not save, submit, resend or replay any write operation. Navigation must not change the idempotency keys of unresolved operations.

Business billing navigation:
- Compact view shows the current billing page and an explicit picker. Its modal sheet contains all nine existing views, grouped into daily work and configuration. Selection remains backed by the existing billing_view parameter; preserve tab, environment and unrelated query parameters.
- Wider screens use the application's established section-navigation styling and a compact overflow/picker when space is insufficient. Do not simply wrap nine buttons into multiple rows.
- Preserve current section contents, payment-account mode guards, read-only behavior, saved invoices/subscriptions/payments and the distinction between offline recording and verified online collection. Settings Save behavior, GST validation, invoice-credit errors and plan-toast wording are separate existing feedback items, not silently bundled into navigation work.

Responsive and accessible behavior:
- Use actual available CSS width, not device-name assumptions: phone layouts need reachable persistent navigation; tablet layouts must avoid a stranded collapsed rail or cramped content; desktop needs an obvious, working expand/collapse control. Reuse current responsive breakpoints unless measured tests show a reason to adjust them.
- Only one navigation overlay at a time; visible Close control, selected-page indication, meaningful accessible labels, focus trapping/return for modal sheets, keyboard operation, Escape and appropriate browser Back behavior. Content must scroll independently when needed without making final menu items unreachable.
- Preserve space for browser chrome, safe areas, zoom and the on-screen keyboard. Forms and their Save actions must remain reachable above bottom navigation; navigation must not cover content or trap scrolling. This is responsive web work, not a native Android/iOS application.

Verification and delivery boundaries:
- Reproduce each existing control failure before its fix. Add meaningful regression coverage for repeated toggles, app switching with duplicate names, all destinations, dirty billing forms, read-only roles, deep links, query preservation, Back/forward and account isolation.
- Check measured phone/tablet/desktop widths, short-height and zoomed layouts, touch and keyboard use. Include the existing billing and application-creation regressions; do the user's acceptance walkthrough in the visible built-in browser, without substituting hidden live automation.
- Stay on codex/business-billing-end-to-end. Keep each distinct defect fix in its own commit and keep navigation presentation changes separate from financial behavior changes. No data cleanup, migration, account reset, PR or production deployment. Reuse the one existing local Compose project and Mailpit isolation for any later build/test.
- Before implementation, review this detailed proposal, then write its executable task plan within the original roadmap. The current image approval establishes direction; no navigation implementation has started.

Proposed defaults resolving the design-review questions (builder choices for the user to review):
- Below1024CSS pixels, including portrait tablets, use the compact header/bottom-navigation pattern inside an app. At1024and above, retain one contextual sidebar with working, labeled collapse/expand controls. Outside an app, compact layouts use workspace navigation rather than an app bottom bar. Billing uses its section picker whenever its own available width is insufficient; device labels alone must not decide fit.
- Switching applications opens the target application's overview. Do not carry invoice IDs, payment selections, customer selections or the source app's environment ID into another app. Respect dirty-form guards before switching; the newly selected app/context must be visible before any write action. Restoring each app's last screen is deferred rather than silently introduced.
- Proposed mobile Back behavior: an open navigation sheet is dismissed before leaving the underlying page. Selecting a different destination replaces that temporary menu entry with the destination, so Back returns to the prior visible page, not an abandoned overlay. Billing section changes become navigable pages in history on both compact and wide layouts; repeated selection of the current page adds no entry. This is an explicit proposed UX change from the current replace-only billing section navigation, while existing deep-link/query formats remain supported. Test close buttons, Escape, Back/forward and dirty-form cancellation consistently.

Final fix verification checkpoint: CI46183968060 completed SUCCESS for implementation9347107; all eight jobs passed (unit tests, messaging race checks, integration tests, documentation/public UI, required business billing, coverage and both image builds). Required billing Go summary recorded345passed/0skipped; that gate also completed its migration rehearsal, browser suites and SDK/type/build checks. GHCR login steps were skipped for both manual feature-branch image builds; no production publishing/deployment, PR or merge occurred. Documentation-only follow-ups preserve the walkthrough context and navigation proposal; they do not change the verified runtime implementation. Feedback1's application-creation acceptance is complete, with existing records preserved and the visible double-click/refresh plus database count checks passed. The navigation design reviewer reported nothing important left after the proposed defaults were documented; detailed user review and the subsequent implementation task plan are next. Navigation code is still unchanged, and all other existing feedback remains tracked.

## Approved navigation implementation follow-up — 2026-11-29

User approved native phase-wise implementation on this same branch. This authorizes the detailed design above and routine implementation decisions; do not stop for repeated between-phase confirmations. Keep Tasks1–25/history intact; navigation continues as Tasks26–32.

**Goal:** Deliver the approved three-level responsive navigation without changing APIs or existing data.
**Architecture:** Reuse the central destination inventory and existing router, add one shared navigation controller for temporary sheets and guarded transitions, and render compact or wide navigation from that model. Financial components and idempotent creation remain unchanged.
**Tech stack:** Existing React/TypeScript, React Router, Radix Sheet/Dialog, Tailwind and Playwright; no new dependencies.
**Spec:** Navigation follow-up design proposal and proposed defaults immediately above.
**Execution:** Native inline implementation; checkbox ledger follows each task's RED/GREEN evidence and focused commit. Existing unrelated changes stay unstaged.

Global constraints: same codex/business-billing-end-to-end branch; compact below1024CSSpx; preserve all route IDs, billing_view and valid environment state; no app renames/merges/deletes, migrations, PR or deployment; only one existing local Compose cluster, telemetry disabled and Mailpit retained. Reuse current labels Subscribers/Notifications for compatibility; simplify Home/Business billing wording where context is explicit.

Review focus: duplicated app names; stale account/app state while requests resolve; dirty forms across every navigation path; Back/forward with a temporary sheet and changed viewport; long/short screens with zoom, keyboard and bottom safe areas. Tasks29,28,30,28and32 respectively own these checks.

### Task 26: Accessible workspace drawer controls (phase1a)
Files: ui/src/components/ui/sidebar.tsx, ui/src/components/Sidebar.tsx; e2e/navigation.spec.ts and e2e/mocked.config.ts.
Interfaces: existing useSidebar toggleSidebar/openMobile; retain its public API.
- [x] Add failing browser checks for a labeled44px workspace opener and Close navigation button; close/reopen at390px must work without navigation or writes.
- [x] Run headed navigation selection; observe expected inaccessible-control failures.
- [x] Give the trigger a clear Menu icon/name and44px target; distinguish mobile Close navigation from desktop Collapse sidebar. Keep native Sheet focus behavior.
- [x] Run selection GREEN and commit only this control fix/tests.

### Task 27: Respect explicit contextual-sidebar collapse (phase1b)
Files: ui/src/components/Sidebar.tsx; e2e/navigation.spec.ts.
Interfaces: reuse existing sidebar state; no new persistence.
- [x] Add failing test: on an app or docs page at1280px, collapse remains collapsed after settling and after repeated toggles.
- [x] Observe RED; remove the effect that forces contextual navigation open on every collapsed state.
- [x] Verify GREEN and commit separately.

### Task 28: Visible collapsed-sidebar recovery (phase1c)
Files: ui/src/components/Sidebar.tsx; e2e/navigation.spec.ts.
Interfaces: existing state/setOpen; labeled Expand sidebar action.
- [x] Add failing checks for visible, keyboard-operable Expand sidebar on workspace and app pages, including768px before the compact-shell change.
- [x] Observe RED; retain a visible expand control in the rail, preserve the logo link's normal meaning, and avoid duplicate hidden controls.
- [x] Verify GREEN, commit separately. Later compact tablet behavior supersedes the768px rail expectation with a reachable drawer.

### Task 29: Compact application shell and guarded navigation (phase2)
Files: create ui/src/components/navigation/NavigationProvider.tsx and AppNavigation.tsx; modify ui/src/config/appDetailNav.tsx, layouts/DashboardLayout.tsx, components/Topbar.tsx, components/Sidebar.tsx, hooks/use-mobile.ts, pages/AppDetail.tsx; e2e/navigation.spec.ts.
Interfaces: provider exposes appID, overlay(applications|billing|null), openOverlay, closeOverlay, navigateTo(url,{replace?}), and leave guard; AppNavigation derives primary/More entries from ALL_TABS. Consumers use the same controller, not independent modal state.
- [x] Add failing cases for five primary links and searchable More below1024px; all existing app destinations, both credit/business billing links and global workspace access; unchanged1280px sidebar; no horizontal overflow.
- [x] Add failing Back/forward/same-page and dirty-settings cancellation checks. Unresolved creation must survive navigation with its original key.
- [x] Observe RED. Introduce route-backed transient menu state, shared billing:before-navigate guard, compact bottom bar/More view and app-context header. Keep account bell distinct. Preserve query fields for same-app destinations and clear unrelated object selection when switching views.
- [x] Make compact threshold1024 consistent in hook/sidebar/layout classes. Bottom bar uses safe-area spacing and main content reserves its height; avoid duplicate mobile/wide landmarks and expensive rerenders.
- [x] Verify navigation selection plus application-create cases GREEN; production TypeScript/build; commit the compact-shell feature.

### Task 30: Searchable application switcher with isolated context (phase3)
Files: create ui/src/components/navigation/ApplicationSwitcher.tsx; modify NavigationProvider.tsx, Topbar.tsx and existing AppsContext/api list only if needed for complete paging; e2e/navigation.spec.ts.
Interfaces: switcher consumes current appID and existing app summaries; navigateTo target /apps/:id?tab=overview. Lists use app_id as key and a short ID for duplicate names; never persist credentials.
- [x] Add failing tests for duplicate-name selection, search/paging, no-results, loading/failure, account isolation and delayed app-name updates. App switching drops source environment/entity parameters and honors dirty guards.
- [x] Observe RED. Implement one accessible modal sheet with search, selected state, All applications, Workspace/account and Help destinations. Reuse scoped summaries; fail closed rather than showing another account's stale apps.
- [x] Verify GREEN; commit separately. No new backend behavior is required: retain existing paginated GET contract and report list-load failures honestly.

### Task 31: Responsive business-billing section navigation (phase4)
Files: create ui/src/components/navigation/BillingSectionNavigation.tsx; modify components/AppBizBilling.tsx and NavigationProvider.tsx; e2e/navigation.spec.ts and existing billing UI specs as needed.
Interfaces: reuse existing nine View identifiers and labels; pass current view, navigate(view) and labels to the section-navigation component.
- [x] Add failing compact picker/all-nine-destinations tests, selected page, Back/forward/Close/Escape, short-height reachability, query preservation, dirty settings and read-only access without writes.
- [x] Observe RED. Replace wrapped buttons with width-aware section navigation and the shared modal sheet. Keep all financial views/settings behavior intact. Use URL-backed selection, no duplicate page entries, and one overlay at a time; wider navigation follows existing app section styling.
- [x] Verify navigation + complete billing browser suite GREEN; commit separately.

### Task 32: Compatibility, visible walkthrough and final review (phase5)
Files: existing master plan and UI documentation affected by changed navigation; fix-specific files only if review exposes defects.
- [x] Run full mocked and billing/docs browser suites in CI, plus the local TypeScript/production UI build and meaningful existing compatibility checks. Local UI verification uses only the visible inbuilt browser per the subsequent user override; do not launch separate Chrome/headless fixtures. Do not count discovery or skips as executed tests.
- [x] Fresh review of this navigation commit range, including all five Review Focus cases; repair important findings using RED/GREEN and separate commits.
- [x] Rebuild/restart only the saved local project's UI if backend unchanged; preserve all volumes, three saved applications, other projects and Mailpit isolation.
- [x] Verify the rebuilt app in the visible built-in browser at phone/tablet/desktop dimensions. Do not perform financial writes or reset accounts for navigation tests.
- [x] Update master feedback statuses/evidence and UI/API documentation only where navigation changed; scan secrets, push same branch and check non-deploying CI. No PR or production deployment.


### Navigation execution status and visual correction — 2026-11-29

Final navigation checkpoint: [CI46205400125](https://github.com/the-monkeys/freerangenotify/actions/runs/46205400125) completed SUCCESS on implementation76aa5560dcd31dd1d3a314523db3eeb92ed3a1d4. All eight jobs passed: unit, integration, messaging race, documentation/public UI, required business billing, coverage and both image builds. Required billing summary345passed/0skipped; all70financial browser cases passed, including the unchanged360px read-only containment case. Navigation/mocked suite66passed/1configuration skip, documentation browser suite34passed and the separate configured legacy-signup case1passed. These suites run more than once in the workflow; do not add repeated executions into a unique-test count. Both9-case migration/restore rehearsals passed with0skips. Local production/UI-image builds passed with existing bundle-size warnings. Actual inbuilt-browser final capture48frames at390x844 retained card width and heading x/y with0fallback frames;360px containment and keyboard selection plus768px original-row behavior passed visibly. Six local services and all three applications remain; original duplicates, foreign containers/volumes and IBI were verified preserved. No financial writes, external sends, PR, merge, published image or production deployment. Two minor history follow-ups remain deferred, and all unrelated walkthrough feedback is retained. Final handoff-only documentation is separate from the tested implementation.

360px compatibility correction: CI46203375857 exposed the Sales tablist overflowing the newly padded billing card. Visible inbuilt-browser reproduction measured327.6px of tabs inside a279px fieldset; Retainers was clipped. Sales and Operations now reuse their existing TabsList with a two-column phone layout and the original single row at640px and wider. No new component/dependency, state, endpoint, or financial behavior. Added a360px regression checking all three Advanced panels' tablist bounds, keyboard End selection and zero write actions; the original read-only360px regression remains unchanged. Local production build and saved-project UI-image rebuild passed; visible360px acceptance measured tablist/fieldset both279px, no page overflow, all four labels visible, and keyboard selection reached Retainers/Connectors/Customer. At768px the original32px-high flex row remains. Full browser execution remains CI-only per user instruction; fresh CI is pending, not inferred from test discovery.

Advanced first-load follow-up: reviewing the actual phone recording exposed a second, separate cause of the reported shake: the broad Suspense fallback briefly replaced the already visible Advanced panel when Operations or Insights code first loaded. Advanced selection now uses a React transition to retain the current panel until the next module is ready; stale panel actions are disabled while pending and an accessible loading status is announced. No financial requests, routes or saved data formats changed. A delayed-module regression holds the Operations chunk and checks that all three navigation controls and the existing panel remain visible at unchanged bounds, then checks successful completion after release. Local production and owned UI-image builds passed. Inbuilt-browser capture at390x844 showed no fallback flash in48frames, stable card width/heading position;768x1024 and1280x844 also retained heading/card width with no horizontal overflow. All six saved-project services are healthy, all three applications and foreign projects/volumes preserved. Full CI for this additional fix is still pending; earlier CI unit/integration/race/docs/coverage jobs passed on11d9ff1, with the billing job still running at the time of this entry. Actual final clip is private local evidence, assembled from timed screenshots of the inbuilt tab rather than a browser video recorder.

Tasks26–32 have scoped local/CI acceptance, with implementation and review repairs in separate commits. Initial responsive acceptance used the visible inbuilt browser at390x844,768x1024 and1920x1080 without financial writes. All three saved applications and foreign Docker resources were verified preserved. Historical execution entries below retain the superseded design decisions and observed failures; the final checkpoint above is authoritative for current delivery status.

The user clarified feedback12 with Templates and Billing screenshots: Templates is the visual standard. Reuse its existing Card, CardHeader and CardContent, matching title/description spacing and a compact section selector at the right. The selector will serve every width; this supersedes the earlier wide nine-section strip. Keep all nine sections and route identifiers. This styling correction gets its own commit; the original six billing phases and remaining feedback are unchanged.

Subsequent user correction supersedes the selector-at-every-width proposal above: desktop must expose all nine destinations as one-click buttons, right aligned in that same card header, using the existing Templates Button size, variants and spacing. No desktop dropdown or bottom/full-screen sheet. Compact-screen section selection remains available below1024px. Preserve URLs, browser history, unsaved-setting protection, permissions and existing records. Local browser verification must use the visible inbuilt browser only; do not start separate Chrome or headless browser runs. Automated browser regressions remain for CI; report unexecuted suites honestly.

Final review identified four important repairs: central dirty-route blocking (including Back and command palette), obsolete app-refresh ownership, short-screen app-switcher scrolling and short workspace-drawer scrolling. Each repair requires a reproducing regression and a separate commit. Two smaller history follow-ups are recorded: documentation drawer selection reopens the old sheet on Back; widening an open workspace drawer retains an invisible sheet history entry. These are recorded follow-ups, not silently counted as fixed.

Desktop direct-navigation correction validation: observed RED in the visible inbuilt browser (no direct section navigation; desktop selector present), then replaced the selector with the existing small Button component inside the Templates-style card header. Rebuilt the UI successfully (existing large-bundle warnings remain), rebuilt/refreshed only the owned UI container, and exercised all nine destinations and browser Back visibly. The 1100 CSS-pixel desktop layout retains all nine buttons without horizontal overflow. Phone390x844 and tablet768x1024 retain the compact picker, all nine choices, and working section selection without overflow; tablet section touch targets measure48px. Canceling a dirty-business-name discard prompt retained the settings route and unsaved name; discarded that test edit without saving. No financial records or account settings were submitted. All three saved applications, six running project containers, other projects and foreign volumes verified preserved. Updated mocked suite discovery succeeds (60 tests); this is compilation/discovery evidence, not a new automated browser-suite pass. Earlier interrupted suites remain interrupted. Task32 and the two short-screen important repairs remain pending.

### Short-screen switcher review repair

Reproduced the important switcher finding in the visible inbuilt browser at768x320: all three applications loaded but the list viewport measured0px high. Wrapped the existing search/list/footer in a scrollable body and bounded the application list height; preserved the API paging, identifiers, permissions, selection/history and focus handling. Rebuilt the owned UI, then verified a128px application-list viewport, three choices, and successful Help & documentation navigation from the short sheet. Added a regression for current-app selection and reaching Help at the same viewport. UI production build and updated test discovery passed; this does not count as automated browser execution. This repair is committed separately. Workspace scrolling verification remains active; two minor history follow-ups remain documented.

### Short-screen workspace review repair

Reproduced the important workspace finding at768x320: the menu content viewport was66.6px high with overflow:hidden, while the lower Billing & Licensing link sat below the screen. The compact workspace body now scrolls all existing content, keeps its header/Close control sticky, preserves the normal-height footer position, and excludes horizontal overflow. After rebuilding the owned UI, verified a320px scrolling viewport with590px content, successful lower-link navigation to/billing, and the reachable account menu at the bottom. Close remained fully visible while scrolled. The underlying Applications heading geometry also stayed unchanged when opening the modal with the stable scrollbar rule. Production UI build passed with existing large-bundle warnings. Added a short-height destination/account-access regression; automated browser execution awaits CI. Desktop sidebar behavior, routes and account actions are retained. All four important final-review findings now have native reproductions and verified repairs; the two minor history follow-ups remain deferred as recorded.

### CI integration consistency repair

First final CI run46200359428 onae25a34 passed unit, messaging-race and documentation/public-UI jobs. Actual browser evidence:34documentation tests passed,64mocked tests passed/1configuration-dependent skip, and the separately configured legacy-signup case passed. Integration exposed TestResourceLinkingSuite/TestListUsers_AfterUnlink_CountDecreases: unlink returned200 but the next list still counted2users instead of1. BaseRepository's bulk query methods converted RefreshWaitFor to refresh=false; [the matching Elasticsearch API](https://www.elastic.co/guide/en/elasticsearch/reference/8.19/docs-delete-by-query.html) accepts a boolean rather than wait_for. Added focused request-contract regressions for both bulk methods, all refresh policies, and target/resource-scoped unlink. Observed three RED cases for wait-for delete/update and unlink, then mapped both synchronous policies to refresh=true. Default/eventual policies remainfalse, including high-throughput credit writes. Focused GREEN plus existing credit-counter performance regression passed locally using disposable HTTP servers (0.357s); no saved database was used. Strengthened the existing real-store integration test to assert unlink success and immediate list visibility, removing its one-second sleep. Separate fix commit and fresh full CI required; do not report the first run as green.

### Additional walkthrough finding: Advanced panel layout movement

User reported shaking while selecting Sales, Operations and Insights and requested video evidence. Reproduced in the already-open inbuilt-browser tab: the long Insights panel introduces a classic scrollbar, reducing the available card/heading width by17.037CSS pixels; returning to Sales removes it. Captured48frames of the real phone switches and assembled a short local before clip. Reserve root scrollbar space with screen-only scrollbar-gutter:stable; print styling is excluded. Added responsive geometry regressions at390,768 and1280px. After rebuilding/refreshing only the owned UI, a repeated48-frame phone capture measured0px change in card/heading width and fixed heading x/y; tablet768px and desktop1280px checks also measured0px width change and no horizontal overflow. Before/after clips and measurements remain in the ignored local evidence directory, outside production assets. UI build passed with existing bundle-size warnings; browser-test discovery63passed compilation only, not execution. Native browser verification was visible, with no financial writes. This fix receives its own commit; the earlier navigation correction and original plan remain intact. Full browser CI and the two short-screen review repairs remain pending. A broad lazy-loading boundary was considered during source investigation; the measured cause in this reproduction was scrollbar-induced reflow, so no speculative loading refactor was bundled into this fix.
