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

## Remaining work and usability feedback at the initial checkpoint

Continue the approved plan in order: complete Overview's role, validation, pending-submit, failure-state, leave/reload and performance cases; then Subscribers and its dependencies. Do not mark all application tabs tested from this navigation smoke.

Investigate the first-visit Billing Overview delay separately, distinguishing Vite cold compilation from API latency. Test actual production assets before accepting production-style loading budgets. The form currently has no visible saving state; duplicate-submit behavior needs a controlled reproduction before choosing a repair. The backend update path appears to ignore an empty description; verify that clearing a saved description persists before claiming that field's complete edit flow works.

For nontechnical customers, prioritize familiar task names and amounts formatted in the selected currency. Billing's raw `arr paisa`/`mrr paisa` fields and analytics JSON need readable customer-facing presentation. Keep basic application details ahead of developer setup; avoid making integration code a prerequisite for ordinary UI tasks. These are queued usability changes, not silently implemented redesigns.

Technical-documentation coverage now explicitly tracks each tested API flow's credentials, prerequisites, examples, errors, pagination, retries/idempotency and compatibility. The API guide's account/application authentication and logout guidance was corrected and independently reviewed; remaining guide sections are not claimed fully verified. Missing capabilities, confirmed defects and usability improvements must stay separate in the inventory, with an acceptance case and individual commit for each repair.

Production registrations, active users, paying customers and revenue remain unknown/unverified. No distribution or outreach action occurred during this local quality batch. The defect/feature inventory is still incomplete.

## Continuation: Overview and Subscribers

This section supersedes the initial checkpoint's pending Overview items where evidence is listed below. The branch remains `codex/business-billing-end-to-end`. Every repair has its own local commit. There was no push, PR, GitHub Actions run or production deployment.

### Repairs and evidence

- `467af20`: prevent overlapping Overview saves, disable the pending form, and release it on success or failure. Actual-handler regression failed with two writes and passes with one; browser pending/error/retry/save/reload checks passed.
- `234a3a1`: protect unsaved Overview edits when leaving the application, retain drafts between its tabs, and preserve a draft against a delayed settings refresh. The existing billing warning remains covered. Browser Stay, Discard, clean navigation and saved-name readback passed. The delayed-response case is tested at the actual handler boundary with current draft state changed while awaiting the response.
- `26f1754`: persist an explicitly empty description. Actual HTTP-handler tests cover replace/clear/omit/null, validation, owner/admin success and editor/viewer/nonmember denial. These tests inject identity and mock persistence; they are not real browser sessions for every role. Real API replace/omit/null/clear readbacks and inbuilt-browser clear/save/reload passed. Application ownership, tenant and API reference were retained. Only the owned smoke application's description was deliberately cleared.
- `a233a07`: preserve category subscriptions, optional channels, throttles and quiet-hour details during basic subscriber edits. A failing actual-handler test and a browser reproduction established the loss; the repair passed browser editing and full preference readback on synthetic records.
- `889f811`: an empty optional phone stays empty until the user supplies a number. Mount, country-change, clearing and existing-number regressions passed; a real name-only edit retained the empty phone.
- `f324b8b`: associate Language/Timezone labels with their selectors and name subscriber row actions. Browser label/action assertions and saved language/timezone readback passed.
- `23fead3`: reject concurrent create/update submissions while preserving deliberate later actions and failure recovery. Actual-handler tests cover both operations and retry. The browser showed disabled pending controls and one created subscriber after the repeated-click case.
- `4dfb88f`: retain null/omitted channel overrides instead of converting them to enabled settings during a name edit. The browser and API retained `email_enabled:null`, `push_enabled:false`, `sms_enabled:null`, categories, throttles and other channel preferences.
- `05a20df`: show a dash for the inherited checkbox state. Visual review caught a tick despite correct mixed semantics. Controlled/uncontrolled regressions failed before the repair, then passed. The browser verified visible dash/hidden tick for mixed, visible tick for checked, no glyph for unchecked, and restored inheritance after cancelling the unsaved test. Light and dark screenshots were recaptured after correction.
- `c7e876c`: support multiword subscriber names without reindexing. Query regressions, existing app/linked-user query tests and an opt-in query against the owned Elasticsearch fixture passed. Browser full-name, email, internal-ID and phone searches returned their expected different records. A literal `*` produced no matches rather than every subscriber.
- `ee807ad`: single and bulk creation use atomic create-only writes for existing internal identities, retaining the billing admission/credit checks and explicit update/upsert paths. Fake Elasticsearch transport tests first reproduced legacy replacement, then verified same-app/cross-app conflict and unchanged documents. Service conflicts remain typed instead of becoming database errors. The final rebuilt API returned 409 for same-app and cross-app duplicate creates; bulk reported one failed item and zero creates, with the complete original subscriber unchanged. The inbuilt browser demonstrated the duplicate-ID error and retained the original row.

`a47062f` separately adds CSV regression coverage; `8bcc183` updates API documentation. These are test/documentation commits, not additional completed product features. Independent read-only review found no important regression in the identity protection changes and related API guidance.

### Subscriber journeys and dependencies

- Created synthetic subscribers through the UI, edited basic details, exercised language/timezone and quiet-hour controls, and checked persistence. For native time inputs, ordinary automation fill did not update React state; native key input was used for the successful quiet-hour save/readback. The owned preference fixture was then restored to its documented baseline.
- Imported 22 synthetic CSV rows. Repeating the same file reported zero created, zero updated, 22 skipped and zero failed. Pagination returned 20+6 distinct records at that stage; the final read check returned 20+7 after adding the owned identity fixture, with no duplicate IDs between pages.
- A CSV with a valid first row and invalid later email was rejected with its row number. API lookup confirmed that the earlier valid row was not partly created. Parser checks also cover quoted names, BOM input, ambiguous headers, column mismatches and 501-row batch attribution.
- Delete confirmation and cancellation retained the selected subscriber. Permanent deletion was not exercised.
- The CSV Template control was clicked, but the inbuilt-browser download-capture operation failed. No newly downloaded artifact was verified. This is an outstanding check, not evidence that the application's download is broken or working.
- Created one isolated email template. Its original UI submission timed out during local service contention; a later scoped API lookup found the saved template, so it was not resubmitted. The reloaded UI listed it once. Desktop/Tablet/Mobile preview controls and a supplied `customer_name` rendered correctly.
- Selected the existing UI-created subscriber and stored template through Notifications → Create Notification → Quick Send. One email was accepted, persisted as Sent after refresh, and captured once in the owned Mailpit service with the correct recipient, subject and rendered body. The recipient was `ui-subscriber-review@example.test`; the stored notification is `82e52f2e-6d1c-47d0-8295-beecc3780175`. Global SMTP routing to Mailpit and the absence of an app email override were verified before sending. No external recipient or paid provider was used.

### Verification boundaries and follow-ups

The final UI production build passed in 30.23s with the existing large-chunk warnings. The combined focused Node suite passed 24/24 tests. Actual Go handler, service-conflict, repository billing/identity/query tests and the owned live search check passed. Static rendering and extracted handlers supplement browser checks; they do not replace a complete mounted lifecycle or security audit.

Direct API checks returned 401 for missing/invalid credentials and 404 for a subscriber requested through another application's scoped credential. The earlier non-owner application read returned 403. No unauthorized mutation was attempted against protected customer records.

After local services recovered, 20 sequential authenticated reads per endpoint measured: Overview p50 14ms/p95 25ms/max 40ms; Subscribers p50 54ms/p95 88ms/max 89ms. Earlier startup/search timeouts, Elasticsearch 503s and shared-host CPU pressure remain recorded failures. The initial cold backend compilation took 3101.5s; the warmed API-only rebuild completed afterward. These steady-state samples do not establish production performance or resolve cold-start/resource-contention behavior.

The subscriber editor was inspected in light/dark themes at measured CSS widths 390,768,1440. Reflow observations also covered smaller/intermediate widths; rapidly queued viewport changes sometimes returned an earlier size, so intended sizes were not counted as evidence without actual measurements. No document-wide horizontal overflow was observed at the verified primary widths; tables retain their own horizontal scroll. Name→Email keyboard focus and selected/mixed control semantics were checked. Real devices, full contrast/zoom/screen-reader checks and universal 44px touch targets are not certified.

Screenshots and private verification outputs remain under `output/smoke-overview/` and the existing ignored local test folder. The inbuilt browser was used throughout; theme and viewport were restored. Protected application hashes, financial fixtures (including the INR90 refund and INR100 credit) and three original templates passed the final preservation checks. The large template fixture contains 87 stored version documents: all 85 seeded IDs remain present, plus its pre-existing v2/v3 records; the first template's v1/v2/v3 history is intact. An initial assertion of 85 physical documents was corrected after inspecting those version records. Production usage/growth metrics remain unknown, and synthetic records are excluded.

Continue the approved tab order for detailed coverage. Carry the download-artifact gap and permanent-delete case forward explicitly. The Notifications dependency passed its main email journey; its full button/role/device audit remains separate. Visible follow-ups include unnamed quick-send selectors, the webhook-oriented rich-content presentation while composing email, and the distinction between an accepted/queued toast and completed delivery. These observations have not been silently counted as repaired features.

## Recovery checkpoint: Templates and Library, 2026-12-01

Resumed on `codex/business-billing-end-to-end` from `1d6b6a3` with the existing email preview changes and their tests in the working tree.

- Passed 17 focused Node tests for preview safety, variable editing, responsive preview sizing, and Template Library behavior.
- Passed 22 additional Node regressions covering template source compatibility, application query caching, CSV import, account billing navigation, subscription controls, WhatsApp navigation, and the documentation verifier.
- The production UI build passed. Vite still warns about large client chunks.
- The mock-data Playwright setup timed out before running any browser cases. A retry serving prebuilt output reached Vite startup, but the test harness still timed out. A separate local HTTP probe could not reach the prebuilt preview.
- The Go template and orchestrator packages passed short tests. The broader handler, service, and provider run failed, with repeated Windows socket access-denied errors when tests connected to their local fixtures. Rerun that batch in a session that permits test sockets before classifying the remaining failures.
- Live application acceptance is blocked in this session. The inbuilt browser connection failed, the usual local UI and API ports were unreachable, and Docker Desktop denied access to its engine pipe. The other development chat's crash reason could not be read.

Resume with the inbuilt-browser walkthrough of Templates and Template Library, including editable variables, desktop/tablet/mobile previews, and save/reload on a disposable template. Continue with Providers and Environments as a separate batch. Keep the existing local changes and verify the template fix before committing it.

## Live continuation: Templates and Library, 2026-12-01

The inbuilt browser is available. The owned Compose stack remains running at ports 18761/18762; no containers or volumes were reset. Restricted-shell Docker inventory failed with engine-pipe permission denied, but an authorized unsandboxed read succeeded. The current workspace production UI build (newer than the preview source) was served at `http://127.0.0.1:3002`, proxying `/v1` only to that owned stack. The first dev-server navigation on port 3000 timed out and remained blank; this is a recorded cold-start failure, not an accepted performance result. The built UI signed in successfully after a delay. Health samples: owned proxy 200/551ms, built proxy 200/89ms; these are single samples, not percentiles.

### Templates and Template Library

- **PASS, synthetic owner:** created `template_live_review_20261201` through the UI in the owned Overview Smoke Review application. Its initial ID is `3ba316bf-c276-4220-8757-f3e80b893071`. Both `{{.customer_name}}` and legacy `{{invoice_number}}` were detected. Edited source and subject, saved once, reloaded, and read back the exact table/style/placeholders and changed heading.
- **PASS:** changed variables through the form and re-rendered. Native browser input into the sandboxed inline variable changed Customer Name to `Ada Local`; the form reflected it. Save Defaults followed by full reload rendered `Ada Local` and `LOCAL-001`. Initial Playwright iframe fill/press attempts failed with clipboard-target/deadline errors; native input succeeded, so those attempts are tooling limitations, not a remaining failed application edit.
- **PASS:** Desktop/Tablet/Mobile controls selected iframe widths 1024/768/390. Editable email remains `sandbox="allow-scripts"`; Library email remains `sandbox=""` with no script. Library welcome preview, search, SMS channel filtering, combined-filter empty state, and importing `welcome_email` into the owned application succeeded. The imported row appeared once and returned to Templates.
- **PASS:** Save Version created v2 (`a21ccc6c-00b7-40a7-b00d-58e7154449de`); History showed v1/v2; Compare correctly reported no content differences for that snapshot. This does not certify restore/delete or immutable-history behavior after later edits.
- **PASS:** controlled existing SMS safety fixture rendered without its `onerror` handler, body probe or execution marker. No delivery was sent in this batch. Display sanitization does not rewrite stored template HTML.
- **PASS, limited responsive inspection:** real screenshots of editable preview at measured CSS widths 390/768/1440 and Library at 390; no document-wide horizontal overflow. Requested viewport settings differed from measured CSS widths, so requests were adjusted to obtain those actual widths; this does not establish a browser zoom setting. Light/dark editable preview was inspected, then theme and viewport restored. Full contrast/keyboard/zoom/reduced-motion/device coverage and the complete breakpoint sweep remain **NOT TESTED**.
- **PASS:** 20 focused Node tests covering security, preview viewport, Library, template collection and editor compatibility. Isolated tests against the pre-fix HEAD components reproduce three failures: executable SMS/WhatsApp handlers and email template script execution. Current components pass. Independent read-only security review found no important defect; no dependency vulnerability audit was performed.

### Providers

**PASS, limited smoke:** honest empty state, provider type selection, generic form, missing-required-field and malformed-URL native validation. No paid provider call or external webhook delivery. **FAIL:** visible provider labels are not associated with name/URL/headers/signature inputs; browser and DOM inspection confirm unnamed controls. Registration persistence, credential masking, JSON validation, other provider kinds, roles and responsive coverage remain unverified.

### Environments

**PASS:** created a development environment only on the owned synthetic application (`4695d378-9660-4e5c-976f-a06f5da9d14f`); the one-time key dialog appeared, and reload retained the row with the key hidden. **FAIL:** selecting development updates the URL and shows a success toast, but Templates still lists the four default-environment templates, including after full reload. Source inspection shows ordinary panels still receive the default application reference; the selected environment reference is used only for messaging panels. No template mutation was attempted while this incorrect environment scope was selected. Isolation, promotion, role enforcement and dependent writes are not accepted yet.

### Protection and inventory

Before mutations, captured all existing owned-cluster application/template/subscription/invoice/payment documents in the ignored campaign workspace (11/122/20/51/71 records). The next checkpoint records the final comparison and additional synthetic fixtures. Production registrations, activity, paying users and revenue remain unknown/unverified; local synthetic fixtures are excluded. No outreach/distribution action occurred, per this local-only plan.

## Local repairs and remaining-plan checkpoint, 2026-12-01

### Verified local commits

- `e2c4a46`: preview display sanitization and current-frame/declared-string variable message validation. Includes the previously uncommitted preview fix, its dependency lock and regressions. The browser exercised both form and inline editing, defaults/source save/reload, preview widths, Library import and a controlled unsafe SMS preview. An isolated pre-fix rendering run reproduced executable markup before the repair.
- `a5f6276`: associate all five provider forms' visible labels with their controls. Five actual-render regressions failed before the fix and passed afterward. The rebuilt browser generic form resolved one control each for Provider Name, Webhook URL, Custom Headers and Signature Version.
- `8cd6d66`: explain malformed/wrong-shaped header JSON instead of silently returning. Generic/Custom forms reject malformed JSON, arrays, null and non-string values; empty and string-valued objects remain accepted. Twelve rendering cases cover invalid semantics, associated alert and disabled submission. In the rebuilt browser, `{invalid` showed the associated error and disabled Register; valid string headers restored submission.
- `4bccb9f`: retain the selected dashboard environment across eight key-bound resource panels, template caches, Library navigation and workflow editor routes. Sixteen actual page-binding cases include selected/default routes, plus cache/Library cases and four workflow route/context/security cases. The original selected-scope cases and workflow route/editor cases failed before their repairs. Backend authentication remains authoritative; raw API credentials never enter workflow URLs. Independent focused review caught the workflow navigation gap before this commit; the follow-up regression and browser route/save/readback use the selected environment reference.

The final combined UI regression run passed **62/62** tests; another **14/14** account-billing/subscription/WhatsApp/documentation checks passed. The final `npm run build` passed (Vite 47.15s), retaining the existing large index/Prism chunk warnings. No new Go source was changed or broader Go pass claimed. Earlier socket-restricted Go failures remain unresolved evidence from the previous recovery checkpoint.

### Providers

Registered only `local-provider-review-20261201` on the synthetic smoke app, with `https://freerangenotify-local-review.invalid/webhook` and a synthetic header. The one-time signing key dialog appeared; close/reload retained the row and hid the key. Provider filters/actions loaded. No Send Test, key rotation, provider deletion, external delivery or paid provider call was performed. Other provider kinds have label regressions but no full live registration/delivery coverage.

### Environments and workflow dependency

After the UI repair, the rebuilt browser showed **0** development templates instead of the four default templates, and retained the environment through Browse Library. The active environment is matched by ID rather than a hidden key. A draft workflow was created through New Workflow with one delay step, using the selected reference; its edit/Back routes retained scope. The stored document is `b0db5411-5c0c-4412-93af-79c749db27b6`, `environment_id=4695d378-9660-4e5c-976f-a06f5da9d14f`, `status=draft`. It was never activated or triggered.

The following are **FAIL**, not passes or fixes:

1. **Template ID isolation:** `GET /v1/templates/a21ccc6c-00b7-40a7-b00d-58e7154449de` returned **200** with both the development dashboard reference plus owner JWT and the newly created development SDK key without JWT. That disposable template belongs to default scope. Reading by known ID therefore crosses the selected environment. Missing JWT with only a dashboard reference correctly returned **401**. No cross-environment mutation was attempted.
2. **Library environment import:** importing `welcome_email` in development failed with `template with name 'welcome_email' already exists for this app and locale`, although development listing was empty and default had that name. Source inspection additionally finds that CloneFromLibrary does not set CreateRequest.EnvironmentID. A successful clone's destination under nondefault scope was not tested. The backend name check is app/locale-wide. This is not fixed by preserving the UI reference.
3. **Legacy workflow list compatibility:** creation persisted the correct environment, but `GET /v1/workflows?limit=100` with the matching development reference returned **200**, `data:null,total:0`. A full browser reload still showed No workflows yet, disproving an initial cache-only hypothesis. The owned `workflows` index maps `environment_id` as analyzed `text` with `.keyword`; ListWorkflows uses a term on `environment_id` with a full UUID. This is a confirmed incompatibility with the existing local schema. No mapping rewrite, reindex, data reset or speculative cache repair was performed.

Promotion, cross-environment mutations, resource consumption through notifications and end-to-end workflow execution remain **BLOCKED by these failed isolation/compatibility checks**. Corrected UI reference wiring is locally committed; complete environment isolation is not accepted. Role variants, key revocation and default-environment UX still need coverage.

### Notifications and Files

Notifications All/Scheduled filtering, the Scheduled empty state and the previously delivered synthetic email's detail loaded. The detail retained the correct subscriber/template IDs and Sent status. No resend, snooze, archive, mark-read mutation or new delivery was performed. Earlier one-message Mailpit evidence remains separate from this read-only check.

**FAIL:** Files shows `Failed to load files: internal error`; Refresh does not resolve it. Direct `GET /v1/files?limit=20` returned **500** with `FIBER_ERROR / internal error`. The table's concurrent No files uploaded yet text is not proof of an empty store. Upload, content preview, signed download, expiry and cross-app file access remain **BLOCKED/NOT TESTED**; no file was uploaded or deleted.

### Topics, Schedules, Digest Rules and Team

- **PASS, limited synthetic journey:** created `Local topic review 20261201` / key `local-topic-review-20261201` with no on-subscribe workflow. Added the existing owned `ui-subscriber-review@example.test` subscriber. Count became one; full reload retained the topic and count. This does not certify idempotent subscribe/unsubscribe, triggering, cross-app IDs or topic deletion.
- **PASS, form smoke:** Schedules showed its timezone/default cron guidance and rejected an empty submission with `Name, Workflow, and Cron are required`. Digest Rules rejected an empty submission with `Name, Digest Key, and Template are required`. Both were cancelled. No schedule/rule was created; boundaries, DST, retry, cancellation and output delivery remain unverified.
- **PASS, read-only owner smoke:** Team empty state and invitation panel loaded, with admin/editor/viewer choices and viewer selected. Closed without sending an invitation. Real member sessions, denied direct mutations, invitation acceptance and revocation remain unverified. Several workflow/topic/schedule/digest/team controls still lack programmatic labels; this broader accessibility inventory is incomplete.

### Import, Settings and Integration

Import loaded three other owned source applications. Selecting Zero Tax Review exposed six resource categories and an honest Active Links empty state; nothing was linked. This is the cross-application resource-link screen, distinct from subscriber CSV import. Prior CSV coverage and download-artifact gap remain unchanged. Settings loaded the saved core values and global email routing; Twilio Auth Token is a password input and empty in this fixture. Integration kept the application key hidden. No settings/credential save, reveal, rotation or application deletion was performed. Complete validation, roles, retries and save/reload remain unverified in these tabs.

### Business billing and Account Billing & Licensing

Read-only navigation revisited all nine business billing destinations, including Advanced Sales/Operations/Insights. Overview finished loading; invoices/payments/messages and advanced tools showed their expected synthetic empty/data states. Raw `arr paisa`/`mrr paisa` presentation remains a queued usability issue. Account Billing & Licensing remained a single separate account entry; its application filter updated `app_id` in the URL and explained the shared plan/wallet. Usage correctly reported inactive metering. Trial credits and zero values shown in this synthetic account are not production usage or revenue measurements. No invoice, payment, refund, credit, plan, connector or account credential was changed. The full financial/role/legacy/idempotency matrix is still not rerun by this navigation smoke.

### Preservation, inventory and continuation

The first strict preservation check detected the intentional provider addition in the owned synthetic application's `settings.custom_providers` and `updated_at`. Inspection found no other changed paths. After verifying exactly one provider with the intended synthetic name and `.invalid` URL, the comparison allowed only that addition/timestamp and passed strict comparisons for every other original application field and every original template/subscription/invoice/payment. Final counts were 11 applications, 125 template version documents, 20 subscriptions, 51 invoices and 71 payments. No original record was deleted. Additional new fixtures are one development environment, one draft workflow and one topic/membership. Subscriber fields were not snapshotted in this continuation, so this is not a fresh full subscriber-preservation claim.

Current inventory is **incomplete**: four scoped UI fixes are locally tested and committed; four unresolved confirmed failure groups are template ID isolation, environment Library import, legacy workflow environment listing and Files 500. Deployment/production verification is unperformed. Operational follow-up includes resolving the existing environment field mapping compatibility without losing historical records. Missing capabilities are not inferred from these untested cases.

This continuation order was superseded by the user's release-priority direction below. Existing 85 seeded template IDs and version records are included in the strict preserved baseline, but their large-list UI journey was not rerun under this owner account. Keep all unrelated backend/config/manual-guide/binary/output changes. No push, PR, GitHub Actions or production work occurred. Production registrations/activity/payers/revenue remain unknown, and distribution remains unchanged under this local-only plan.

## Release-priority direction and annotated selector, 2026-12-01

The user explicitly deferred full Environments feature work until the next release. Resume the outstanding release checks in this order: Overview, Subscribers, Templates/Library, Notifications, Files, Digest Rules, Workflows, Schedules, Topics, Team, Providers, Import, Settings, Integration, Billing Setup, Account Billing & Licensing. Billing is a critical release area; every button/link/state and the full measured responsive coverage remain required. Keep one local commit per verified fix, with no push/CI/production changes. Existing environment failures stay open; they are deferred, not accepted as passes.

The user separately authorized one annotated Add Environment form repair. Before repair, the selector measured about 41px wide by 32px high inside a 598px field and displayed no selected text. Its state still selected development after that name was removed from available options. The narrow repair gives this selector full width and at least 44px height, associates its label, supplies an available selection/placeholder, and submits the displayed name. A failing actual-component selection regression observed development instead of staging; selection and handler checks now pass with the existing scope regressions (20 tests). The production UI build passed (Vite 1m15s, existing large-chunk warnings). After local service recovery, rebuilt-browser sizing acceptance passed: full field width, roughly 44px height (43.996px from fractional rendering), and staging visibly selected. Measured CSS widths 390/768/1440 passed; additional measurements covered 320/360/414/639/640/641/767/769/820/1023/1025/1280/1920 without document-wide overflow. A requested 1024 measurement produced 1023/1025 and is not represented as an exact 1024 pass. The open phone menu and normal desktop form were visually inspected; choosing production then staging updated the displayed value. The form was closed without creating another environment. The viewport was restored and measured 1189x921. These checks cover the annotated control, not acceptance of the deferred environment feature.

Reload for the live check returned to Login because the current-user request timed out, not because credentials were unknown. The known local test credentials were reused; no extra account was created. The owned API, Elasticsearch and Mailpit were temporarily unhealthy, with timed-out health-check execution; Redis remained healthy and no OOM kill was reported. Mailpit recovered on its own. The API health endpoint subsequently returned 200 while the database was still unresponsive. Elasticsearch logged long young-generation GC/health delays. Only the owned Elasticsearch container was restarted once using its verified existing persistent volume; no volumes, mappings or data were deleted or reset, and no other project/container was restarted. Database readiness and a fresh post-recovery preservation check are pending.

The owned database recovered all 69 primary shards after one scoped restart using the existing persistent volume. Two single-node replicas remain unassigned as before. No other container was restarted or data reset. Host free memory measured about 430MB during the stall; this is evidence of resource pressure, not a proven complete root cause. The unused port-3000 Vite helper started by this task was stopped; the port-3002 review build stayed available. The existing test account signed in again successfully. The post-recovery preservation comparison passed with the same narrow authorized-provider allowance: 11 applications, 125 templates, 20 subscriptions, 51 invoices and 71 payments. All other original records/fields matched.
