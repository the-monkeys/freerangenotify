# Local smoke and Overview checkpoint — 2026-11-30

## Scope and environment

Branch: `codex/business-billing-end-to-end`. Starting source: `4e087c1`. Local only: no push, PR, GitHub Actions, deployment, paid-provider delivery or production mutation.

Owned fixture: Overview Smoke Review (`3d8528fe-1f8b-51b5-8767-d9a010b5a059`), created for this campaign. The save test deliberately renamed it to `Overview Smoke Review — saved`. This is synthetic data, not a production registration or customer.

The existing protected applications, payment-review invoices/payments, INR90 refund, INR100 credit and three protected templates were checked before and after this batch. All protection checks passed; those records were not edited.

## Completed repairs

- `2e15826`: authentication pages reuse the established product logo. Actual component-render regression failed before the fix and passed afterward; browser confirmed the SVG loaded.
- `2680d4d`: removed the unavailable Monkeys Identity login option. Actual login-render regression failed before the fix and passed afterward. Credential sign-in, password visibility and recovery/register links were exercised in the inbuilt browser.
- `03fad94`: logout calls the existing JWT-protected `/v1/admin/logout`, rather than nonexistent `/v1/auth/logout`. Regression observed the wrong route, then passed after the fix. Local credential cleanup still passes on request failure. Inbuilt-browser sign-out returned to Login with no new console error. Direct API checks: missing credentials 401, authenticated logout 200, replay of the previous refresh token 401. Existing access-token expiry semantics are unchanged.
- `7a5ee16`: gave the Overview ID-copy button an accessible name and tooltip. Inbuilt-browser assertion for one `Copy application ID` button failed before the fix and passed afterward; the copied text matched the existing fixture ID.
- `3e77995`: associated the integration channel label with its selector and gave it an accessible name. The inbuilt-browser assertion for one named `Code sample channel` selector failed before the fix and passed afterward; choosing Email worked.
- `ee81801`: reset the inner example-step state when changing channel. Reproduction: Go → InApp/SSE → Auth → Email left the code area empty because `auth` was still selected. The assertion for a visible Go code example failed before the fix and passed afterward. All35 channel/language combinations were then checked, plus Auth/Publish transitions for all seven SSE languages and a copied example matching its visible code. Examples retain placeholder credentials. This is display/copy verification, not compilation of all seven languages or delivery through real providers.
- `f54180e`: repaired responsive example buttons. The phone layout clipped later languages. Initial wrapping also exposed the shared tab-list's fixed-height rule, caught by screenshot review before commit. Final checks require all seven buttons inside the viewport, 44px button height and no overlap with the next step row. These pass at CSS widths 320,390,768 and1440. No new menu or dropdown was introduced for language selection.

The control-level UI assertions above ran against the real inbuilt-browser page, first failing and then passing. They are not represented as new automated CLI interaction tests. The six focused Node tests cover authentication rendering/logout behavior and the existing deferred application-entry dependencies.

## Initial navigation smoke

Loaded expected headings, controls and data/empty states for Subscribers, Templates, Notifications, Files, Digest Rules, Workflows, Schedules, Topics, Team, Providers, Import, Environments, Settings and Integration. WhatsApp remains visible, disabled and Upcoming. Account Billing & Licensing loaded with the application usage options.

All nine business-billing destinations loaded: Setup, Overview, Catalog, Subscriptions, Invoices, Payments, Messages/receipts, Business settings and Advanced. Sales, Operations and Insights were opened within Advanced. **Billing Overview exceeded 20 seconds on its first development-server visit**; this remains a performance investigation, not a pass. The initial logout failure was repaired above.

These are navigation smoke results only. They do not certify each tab's buttons, permissions, validation, delivery, financial mutations or dependent journeys. The Template Library journey was not rerun in this batch. Closed-drawer accessibility needs a targeted visibility/focus test before it can be classified as a defect.

## Overview checks and limits

- Selected Overview link exposes `aria-current="page"`.
- Edited the isolated fixture name, saved, reloaded and confirmed persistence. An unsaved name survived a Subscribers → Overview round trip. Leaving the application, full reload and error/retry draft protection remain unverified.
- Copied the fixture application ID and one generated example through their real buttons, checking clipboard contents.
- Tested 35 language/channel combinations, including repeated switching back to SSE. These did not reveal or rotate a real integration key.
- One warm application entry took 786ms from card click to visible name field, including browser automation overhead. This single development-server sample is not a percentile, production measurement or completed performance acceptance.
- 20 sequential authenticated Overview API reads: median 22ms, p95 91ms. Missing, invalid and tampered credentials each returned 401. Reading another owner's existing application with the valid test account returned 403. No forged write was sent to protected customer data. This is a limited read-security check, not a complete role/security audit.
- Responsive language-row bounds/reflow passed at320/390/768/1440. Authentication layouts were also checked at these widths. Real devices, full contrast/zoom/screen-reader coverage, every breakpoint and all other panels remain untested in this batch.
- Local TypeScript checking and six focused Node regressions passed. The final UI production build passed after the row-height refinement (Vite 24.53s). The existing index/Prism chunks still exceed 500 kB; these remain a performance follow-up, not a new performance claim.

Evidence is in `output/smoke-overview/`: initial smoke JSON, API timing JSON, language/channel checks, responsive checks, real browser screenshots and the latest build log. This output directory is not staged because it contains unrelated existing artifacts; the repository records above describe the actual scope.

## Remaining work and usability feedback

Continue the approved plan in order: complete Overview's role, validation, pending-submit, failure-state, leave/reload and performance cases; then Subscribers and its dependencies. Do not mark all application tabs tested from this navigation smoke.

Investigate the first-visit Billing Overview delay separately, distinguishing Vite cold compilation from API latency. Test actual production assets before accepting production-style loading budgets. The form currently has no visible saving state; duplicate-submit behavior needs a controlled reproduction before choosing a repair. The backend update path appears to ignore an empty description; verify that clearing a saved description persists before claiming that field's complete edit flow works.

For nontechnical customers, prioritize familiar task names and amounts formatted in the selected currency. Billing's raw `arr paisa`/`mrr paisa` fields and analytics JSON need readable customer-facing presentation. Keep basic application details ahead of developer setup; avoid making integration code a prerequisite for ordinary UI tasks. These are queued usability changes, not silently implemented redesigns.

Technical-documentation coverage now explicitly tracks each tested API flow's credentials, prerequisites, examples, errors, pagination, retries/idempotency and compatibility. The API guide's account/application authentication and logout guidance was corrected and independently reviewed; remaining guide sections are not claimed fully verified. Missing capabilities, confirmed defects and usability improvements must stay separate in the inventory, with an acceptance case and individual commit for each repair.

Production registrations, active users, paying customers and revenue remain unknown/unverified. No distribution or outreach action occurred during this local quality batch. The defect/feature inventory is still incomplete.
