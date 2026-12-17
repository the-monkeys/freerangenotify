# Local application quality test plan

> Execution: use superpowers:executing-plans for the approved native workflow. Test one application tab and its dependent journeys at a time; each confirmed defect gets its own TDD cycle and local commit.

**Goal:** Verify the application locally for correct behavior, API security, backward compatibility, readable and accessible UI, responsive layouts and measured performance.

**Architecture:** Use the existing owned local stack and isolated synthetic fixtures. Run API/service tests through the real local middleware and stores; conduct visible UI walkthroughs in the inbuilt browser. Keep evidence tied to the exact source, fixture, role and screen size.

**Tech stack:** Existing Go tests and profiling/benchmarks, repository JavaScript checks, TypeScript/Vite build, owned Elasticsearch/Redis/mock payment provider/Mailpit, inbuilt-browser DOM/keyboard/screenshot inspection.

**Spec:** User's tab-by-tab/dependency testing instructions and original business-billing plan/audit. Baseline source: `4e087c1`; branch `codex/business-billing-end-to-end`. FIN-01 subscription retry and TAX-01 have separate local repair commits; historical audit findings must be reconciled with these records rather than treating the original unfixed count as current.

## Constraints and evidence

- Local only: no push, PR, GitHub Actions, production tests or deployment. Stay on this branch; preserve unrelated dirty work.
- Existing IDs, ownership, duplicates, templates, subscriptions, issued invoices, payments, credits and integrations remain intact. No global database reset, volume deletion or historical cleanup.
- Validate fixture ownership before any write. Use new synthetic application/customer records for mutations, mock money and local Mailpit. Existing customer data is read-only.
- Snapshot protected records and settled financial representations before testing; compare after each mutation-heavy batch. Document permitted volatile differences explicitly, never ignore money or ownership changes.
- No new navigation pattern or theme redesign during testing. Keep desktop destinations directly accessible; verify the approved compact layouts and current-section indicators.
- Reuse existing test helpers; run focused checks per fix and broader local smoke at area checkpoints. One heavy compilation/build at a time; reuse caches. Do not blindly run the umbrella verifier, which also launches separate automated browsers.
- Findings use PASS / FAIL / BLOCKED / NOT TESTED, with role, viewport, reproduction, expected/actual result and evidence. Missing fixtures or unavailable provider/device tests are not passes.
- Review each flow twice: a clear task-oriented UI for nontechnical customers, and a documented API journey for integrators. Update the existing technical documentation with credential type, setup prerequisites, request/response examples, validation/errors, pagination, retry/idempotency and version/compatibility notes as the corresponding flow is verified. Do not claim undocumented or untested functionality works.
- Keep a separate inventory of confirmed defects, missing capabilities and usability improvements. Repair broken flows first. Implement missing capabilities against explicit acceptance cases, preserve existing contracts and give every fix its own commit; do not silently add a new design or API contract.

## 1. Preflight and local smoke

- [x] Record commit, branch, working-tree state, owned service identities, health and fixture baselines. Confirm mock gateway, local mail destination and protection of other projects.
- [ ] Sign in through the existing test account; open the application list and an existing application; verify correct owner/context. Separately exercise session expiry, refresh, logout and return navigation.
- [ ] Open every visible application tab, every business-billing subsection and account Billing & Licensing. Check expected heading/data or an honest empty state, no unhandled console error, failed required request or indefinite spinner.
- [ ] Verify direct deep links, reload, Back/Forward, application switching and old saved routes. Account billing remains one account entry; WhatsApp remains visible, disabled and Upcoming.
- [ ] Run existing relevant local unit/service/API checks and TypeScript/build checks as appropriate to the changed area. Test actual built assets for final performance acceptance; report development-server cold compilation separately.

Expected result: the basic authenticated journey works without data changes; unavailable capabilities explain their state. A smoke failure is recorded and repaired before deep testing the affected journey.

## 2. Tab order and dependent journeys

### Release priority override — user direction, 2026-12-01

This order supersedes the execution order of the numbered inventory below: **Overview → Subscribers → Templates/Library → Notifications → Files → Digest Rules → Workflows → Schedules → Topics → Team → Providers → Import → Settings → Integration → Billing Setup → Account Billing & Licensing**. Billing Setup is a critical release area and needs the complete financial/customer journey, not just destination loading.

For each release area, inventory and exercise every button, click path, link, validation/loading/error state and the plan's measured responsive sizes. A navigation smoke is not complete feature acceptance. Retain completed evidence; resume outstanding cases rather than repeating all checkpoints without cause. Make one local commit per verified fix on the existing branch. No push, CI, PR or production changes.

Full Environments feature testing and repair is deferred to the next release at the user's explicit direction. The user separately authorized the annotated Add Environment selector sizing repair now. Keep known environment-isolation and legacy-schema failures open and recorded; the deferral does not turn them into passes or a production-readiness claim. Do not expand that small UI repair into more environment feature work during this release campaign.

For each row below, inventory every visible control and state, then apply the security, accessibility, responsive and performance checks in sections3–5 before marking that tab verified. Dependencies may be prepared as fixtures first; exercise their real connected journey before completion.

1. **Overview:** app identity/details, save/reload, selected-section marker, lazy panel loading, API-key secrecy, unsaved-change protection. Preserve retired organization assignments without restoring the removed UI.
2. **Subscribers:** search, pagination, customer create/update, duplicate submit/retry, validation and ownership. Include more than one page of records and matching names across different applications.
3. **Templates and Library:** 85+ templates, channel/name filtering, pagination, compact rows, import, HTML/variable editing, preview sizes, test delivery, versions/history, compare and save/reload. Preserve IDs, variables, versions and delivery references. Use synthetic disposable templates for destructive branches.
4. **Providers and Environments:** availability, masked credentials, environment selection/isolation, safe validation/error states; no paid provider calls.
5. **Notifications and Files:** subscriber + template + provider/environment → send → Mailpit/status/history; retries must not duplicate intended delivery. Check safe preview/download/upload behavior and cross-app access.
6. **Topics, Workflows, Schedules and Digest Rules:** membership → trigger → workflow → scheduled/digested output → delivery history. Check time zones, boundaries, disabled rules, retries, cancellation and persisted reload state.
7. **Team:** existing owner/admin/editor/viewer policy, invitation/member state, read-only experiences and denied mutations. Do not invent new permissions while testing.
8. **Import:** valid/invalid CSV, size/format boundaries, partial errors, repeated import, export/download contents and row ownership. Check formula/HTML injection handling without executing untrusted files.
9. **Settings and Integration:** valid/invalid input, save/reload, defaults versus historical data, snippet language/channel switching, correct endpoints, copy/reveal permissions and secrets masking.
10. **Billing Setup:** Setup → Business settings → Catalog → customer subscription → invoice/preview/issue → offline payment → partial/full refund → receipts → overview/reports. Exercise Advanced tools and permissions separately. Cover all nine billing destinations, keyed retries/concurrency, explicit0% tax, currency, period-end cancellation, quantity changes, accepted prices, renewal, excess credit and frozen issued records. Financial changes use synthetic data only.
11. **Account Billing & Licensing:** shared plan/credits, usage application filter and all pages, original app-scoped links, renewal/payment-history display and correct unavailable states. Keep customer-business billing distinct from the account subscription.

Run legacy and reviewed billing fixtures where relevant. Locally seeded legacy-format data is not a substitute for genuine historical/grandfathered production fixtures; record that gap explicitly when no authorized fixture exists.

## 3. API security checks for each tab

- [ ] Build an endpoint/action permission matrix from existing policy. Direct requests must enforce it even when UI buttons are hidden or disabled.
- [ ] Missing, invalid, expired and tampered credentials: correct denial with no side effects. Test session refresh/revocation/logout contracts and rate limits with bounded local traffic.
- [ ] Cross-user, cross-application, cross-organization and cross-environment IDs: no read, mutation, file download, portal access or enumeration of another owner's records. Viewer/editor restrictions must hold for forged request bodies too.
- [ ] Input boundaries: empty/oversized/malformed JSON, unsupported fields, negative and overflowing money/quantity, invalid currency/tax/state/GSTIN, malformed IDs and pagination. Rejections must not partly write data.
- [ ] Template/HTML/URL/upload boundaries: stored/script injection, sandboxing/escaping, unsafe URLs, server-side request destinations and file paths; run only controlled local payloads.
- [ ] Secret exposure in API responses, URLs, logs, downloaded artifacts and UI. Check CORS, relevant cookie/CSRF protections, error detail and security headers against the application's actual auth model.
- [ ] Financial/webhook security: signature and event-scope checks, duplicate/reordered events, amount/currency mismatch, revoked/expired portal credentials, unknown provider outcomes and concurrent idempotent requests. Reusing a key with different details conflicts; a deliberate new action remains possible.

Expected result: no unauthorized disclosure or financial/data mutation; denied requests have verified unchanged state. Public/SDK endpoints are evaluated against their intended contract rather than assumed private.

## 4. Accessibility, readability and screen coverage

- [ ] Every tab and important dialog: light/dark themes, readable hierarchy and empty/loading/error/success states; familiar labels, no ambiguous destructive action or unnecessary click.
- [ ] Keyboard-only navigation, visible/unobscured focus, logical order, no trap, dialog Escape and return focus, labels/accessibility names, selected/expanded/disabled states, validation messages and status announcements. Inspect semantics; do not claim a real screen-reader walkthrough unless actually performed.
- [ ] Target WCAG2.2 AA checks, including text contrast4.5:1 (large text3:1), control/focus visibility and reflow. Retain the user's stronger44px touch-target goal; it is not claimed to be the WCAG AA minimum. Check zoom200%/400%, text enlargement, reduced-motion preference and non-color status cues.
- [ ] Core journeys at measured CSS widths390,768,1440. Sweep every tab's layout at320,360,414,820,1024,1280 and1920, plus immediately around actual breakpoints; include phone/tablet portrait and landscape and shorter viewport heights.
- [ ] Long names, validation text, large balances, empty lists, many records, open menus, modal/keyboard space, sticky headers/bottom bars and scrolling: no clipped content, overlapping controls, inaccessible final row or unwanted document-wide horizontal scroll. Data grids may scroll intentionally within their container.
- [ ] Capture real inbuilt-browser evidence and restore temporary viewport/theme changes. Resizing the desktop browser does not certify real Safari/iOS/Android behavior; list real-device checks as not tested when unavailable.

Reference: [W3C WCAG2.2](https://www.w3.org/TR/WCAG22/). These checks guide acceptance, not a claim of complete certification.

## 5. Code and user-perceived performance

- [ ] Record cold application entry, warm tab switches, API duration, request count/payload, long tasks, layout movement, render count and JS bundle/chunk sizes. Separate service startup, first development compilation and steady-state timings; do not hide any of them.
- [ ] Use like-for-like fixtures: empty, typical and large (85+ templates, paginated customers/notifications/invoices). Check that unused panels are deferred, lists are bounded and repeated tab switching does not accumulate requests/listeners/memory.
- [ ] Investigate request waterfalls, duplicate fetching, unnecessary full-list reads, slow queries/index use, excessive re-renders, blocking work and allocations. Use targeted Go benchmarks/profiles only where measurements identify a bottleneck.
- [ ] Initial local budgets after services are ready: warm tab usable within1s and application entry within3s; common API reads p95≤500ms and ordinary local writes p95≤1s. Measure20 repeated samples per selected hot path, report sample count and p50/p95, and investigate failures. External delivery/worker/provider completion is measured separately; do not fake a successful state to meet a budget.
- [ ] Check bounded1/5/10-concurrent local requests on synthetic read/keyed-write paths for error rate, latency, isolation and duplicate effects. No unbounded stress against shared services.
- [ ] Frontend quality targets: LCP≤2.5s, INP≤200ms, CLS≤0.1; report lab measurements and unavailable metrics honestly. A small local sample does not establish production Core Web Vitals at the75th percentile.
- [ ] Recheck measured hot paths after a performance fix using the same build/data/load, and run its dependent functional/security checks. Do not trade data integrity or readable UI for a faster number.

Reference: [Google Web Vitals](https://web.dev/articles/vitals). The local navigation/API budgets above are project acceptance targets, not externally measured current performance or guarantees.

## 6. Repair and completion gate

- [ ] Record each confirmed defect separately, ordered by unauthorized access, data/money integrity, broken user journey, accessibility and performance impact. Reconcile prior audit items; do not report an outdated total as a current count.
- [ ] For each fix: failing regression → smallest implementation → passing regression → relevant dependent/legacy checks → real rebuilt inbuilt-browser proof → one scoped local commit as GorillaGigabytes. No unrelated redesign or staged files.
- [ ] Use an independent focused review for security/financial/complex changes. Run required local race checks in a suitable local Linux setup for concurrency changes; unavailable checks remain blocked, not silently skipped.
- [ ] Re-run affected smoke after each repair, broader area smoke at checkpoints, and the complete local navigation/dependency smoke at final handoff. Cache/reuse builds; broaden tests when changed dependencies or failures justify it.
- [ ] Handoff per tab: tested controls/states/roles/widths, observed timings, failures and limitations, protection checks, screenshots and commit IDs. Mark planned/in-progress/locally verified/committed separately; production verification remains unperformed.

Completion means the explicitly listed required cases have evidence and no unresolved blocker in that scope. It does not mean every conceivable device, data combination or production provider was tested. Production registrations/activity/revenue remain unverified and are not inferred from local testing; no growth/outreach action is part of this plan.

**First execution batch:** service/data preflight → local smoke → Overview. Then Subscribers and its template/notification dependencies. This file records the requested plan; the broader test campaign has not been executed yet.

### Notification expansion — user direction, 2026-12-01

Exercise Quick Send, Bulk Send, Broadcast and Batch CSV separately, with every exposed control, validation, preview, scheduling, confirmation, delivery, persisted history and retry/cancellation state. Cross each applicable mode with email, ordinary SMS, in-app, SSE/push and webhook variants according to the actual supported contract. WhatsApp delivery is excluded. Verify keyboard, light/dark, phone/tablet/desktop and breakpoint coverage; record individual blocked or untested cases instead of clearing a channel after one email.

MSG91 must replace Twilio for both ordinary SMS and SMS OTP. User clarified Twilio retirement includes SMS and WhatsApp while retaining existing stored data. The migration design is `docs/superpowers/specs/2026-12-01-msg91-twilio-retirement-design.md`; transport and admission/quote/budget foundations are locally verified, while OTP/bootstrap/retirement/UI/runtime integration remains in progress. This is not a passing end-to-end migration smoke. Validate sender account phone verification at the backend, including direct API sends. Live MSG91 receipt/handset delivery is blocked until registered templates and authorized provider fixtures are available. Discord/Slack real-webhook access will be provided later; continue local controlled webhook payload, attachment/action/field/poll/style/generic-preview checks independently.
