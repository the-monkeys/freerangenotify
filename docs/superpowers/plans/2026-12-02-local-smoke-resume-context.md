# Local smoke campaign: restart context

## 2026-12-02 03:43 UTC: Files list error and retry recovery

- Confirmed render regression: a failed Files list only produced a toast while showing false empty-store guidance or previous-page rows. Added recoverable inline alert/Retry, hid stale page actions while loading/failed, and announced Loading files instead of the literal escaped ellipsis text. Successful lists retain their original upload/actions/empty/filter behavior. No API/storage contract changed.
- Initial focused render/handler tests failed on actual missing error/loading behavior.16 focused Files/download/delete-dialog tests now pass (`files-list-state-verified-green.log`); UI build20.48s (`files-list-state-ui-build.log`). Native deliberately invalid local environment scope yielded Environment unavailable plus inline error, no false empty state; Retry repeated the safe denied read and retained the alert. At390/768/1440 CSS widths no document overflow; Retry44px. Normal default-environment Files navigation restored the exact two retained rows and removed alert/Retry. No service was stopped to simulate failure, no environment created, no file uploaded/deleted, and no notification action executed.
- Preservation03:42:41.411Z (`files-list-state-preservation-phase01-snapshot.json`) retains all59 main notification records,3 profiles,4 app template documents,59 Mailpit IDs,2 file records and provider config against the saved checkpoint. Separate boundary receipt remains Failed; capture sidecars remain stopped. This is a verified Files recovery repair, not full Files acceptance: positive deletion/retention, roles, limits and the complete device/keyboard/performance matrix remain open. Overall core count3/16, inventory incomplete, production/growth data unknown, local synthetic accounts excluded; no outreach/push/CI/production/paid send.


## 2026-12-02 03:39 UTC: hide server-ineligible Snooze actions

- Row/detail Snooze controls now share the server's existing status policy: pending/queued/processing/sent keep Snooze, snoozed keeps Unsnooze, Delivered/Read/Failed/Cancelled/Archived/Digested and unknown states show neither. Added explicit accessible names and44px targets. No server eligibility, queue, send or API contract changed. Earlier characterization of the visible Sent button itself as a confirmed defect is superseded: NotificationService.Snooze uses IsFinal(), which excludes Sent. Product-policy changes beyond that existing contract were not inferred.
-37 focused UI action/read tests pass (`notification-snooze-actions-green.log`), build22.15s (`notification-snooze-actions-ui-build.log`). New component contract initially failed absent-component; observed old browser rows supplied the UI mismatch evidence. Native first page7 Cancelled rows and Cancelled detail had no Snooze; Read-filter20 rows had none; Sent rows retained the named action. Filters reset, detail closed, no action executed. Full eligible Snooze/Unsnooze delivery and concurrency remain unverified.
- Read-only preservation03:38:48.521Z (`notification-snooze-preservation-phase01-snapshot.json`) matched all59 main notifications, profiles/templates/mail/config/file state against the saved provider fanout checkpoint. Main statuses23Read/26Sent/10Cancelled; Mailpit59,3 profiles,4 template docs,2 retained files/providers. Separate boundary app still1 Failed receipt, capture services remain stopped. Core checkpoints3/16; no production/growth evidence changed and no outreach/push/CI/production/paid delivery.


## 2026-12-02 03:34 UTC: provider dialog semantics and touched copy

- Wired the existing signing-key guidance through DialogDescription, resolving the Radix dialog aria-describedby reference without changing key generation, display, clipboard or API behavior. Real Radix primitives with only the SSR Portal boundary rendered inline verified both title and description IDs resolve (`provider-dialog-description-render-result.json`); uses a synthetic render-only key. Actual live key-dialog reopen was not repeated, so no new credential was created/rotated for this check and no clean-browser-console claim is made.
- Replaced the Upcoming navigation item's unnecessary em dash with a colon; visible disabled WhatsApp behavior unchanged. First parenthesized aria-label failed the existing navigation regression, so wording was adjusted without weakening it.15 focused checks passed (`provider-dialog-copy-final-green.log`); included in final84-check run/build22.28s. No data/runtime change. Scope is a semantic/copy repair, not completed keyboard/screen-reader certification.


## 2026-12-02 03:33 UTC: provider routing checkpoint and review repair

- Unified new webhook composition committed857c6d4. Fresh whole-scope review found one material issue: the new Providers link dropped the current environment. Regression reproduced the exact missing query parameter; fixed by retaining only the environment for the same application, excluding unrelated query/credential data and another application's environment.84 focused UI tests passed (`provider-review-verified-green.log`); build22.28s (`provider-review-ui-build.log`). Native Templates → Providers → Templates round trip on the existing development environment4695d378-9660-4e5c-976f-a06f5da9d14f retained it throughout. No template/provider save/send occurred on the protected Overview app. Main default-environment Notifications restored. Full Environments feature remains deferred.
- Local SDK boundary receipt `4b3bd07c-eabf-4fc2-8ed2-ac78bf55a1fc` retained in separate account app `7f25f8a0-e23a-4ce5-a1f1-ff0b196962df`. B's API key ignored a forged body app_idA; A-only provider name was accepted202 then became Failed insideB (`webhook delivery failed at send (invalid_request)`). Neither capture received a request. This verifies the observed isolation case, while documenting asynchronous unknown-target failure; it does not prove every tenant/role/organization policy. Ten existing TestCustomProviderHandler tests passed in isolated no-network Docker; verified evidence archived under `provider-api-handler-verified-evidence/`, previous admission evidence preserved separately. Runtime services unchanged.
- One native Bulk UI submission selected both owned saved providers. Receipts `3f229517-97e4-4006-a498-c2c0f9949e4a` (local-provider-notifications-20261202, /selected) and `4b786a3d-75cd-4cc3-b01e-73a2ccb63e04` (local-provider-cache-20261202, /wrong) both Sent, each captured once. /wrong is the intentionally distinct second endpoint, not a routing error. All57 previous main notification documents and full profiles/templates/mail/config remained exact; no resend. First readback helper used guessed short service names and failed after reads; corrected to actual notification-service/notification-worker names and observed without replay.
- **Current restart baseline:** ignored `provider-final-state-phase01-snapshot.json` at03:30:35.679Z. Main app59 notifications (23Read,26Sent,10Cancelled),3 profiles,4 template documents,2 providers,2 exact file records; global Mailpit59 IDs. Separate boundary app retains1 Failed notification. Global app count13; templates130, subscriptions20, invoices51, payments71. Prior54/55/56/57-notification and57-mail snapshots remain historical evidence, not a current write baseline.
- Both capture sidecars frozen/exported/stopped; final API capture1, worker5. `provider-notification-sidecars-phase01-stop-verified-result.json` proves capture IDs absent and all104 pre-existing container identities/images/mounts/ports/running states match. Original stop helper compared raw JSON object-key order across full/formatted Docker representations and reported a mismatch after stopping; canonical investigation confirmed no actual difference. Do not replay stop or restart captures. Saved provider localhost18080 endpoints are now offline; old subscriber fallback18767 is also offline. Evidence retained, no volumes/images/original service deleted or restarted.
- Protected original comparison03:30:02.319Z retains the known invoice48a344... reminder discrepancy only; all other original protected fields exact and no additional delta. No rebaseline/restore. Full role matrix, live platform rendering, real SMS/OTP, positive UI rotate/remove, all-device/theme/keyboard/performance sweeps and remaining Notifications/Files actions remain open. Core area checkpoint count still3/16, with Notifications/Files/Providers in progress; ten later areas await full acceptance. Exact case/backlog inventory incomplete. Production-user and growth measures remain unknown; synthetic account excluded and no distribution action performed. No push, CI, production change or paid/live delivery.


## 2026-12-02 03:23 UTC: unified webhook composition and live API ownership checks

- New compose/template choices use Webhook with saved Providers configuration. Existing Discord/Slack/Teams/Push template channel values remain available where those templates exist; API enums, handlers, stored records and routing were not rewritten. New WhatsApp composition stays disabled. Historical filters remain.
- Removed the template Payload Kind selector: its extra form field was not persisted by the server. Guidance now explains that the saved provider chooses the payload format. Quick/Bulk forms link directly to this application's Providers tab and distinguish loading/error from an empty provider list. Broadcast guidance directs webhook destinations to Quick/Bulk.
- Added associated labels, full-width 44px selectors and wrapping provider choices. Native browser checked390/768/1440 CSS widths with no document overflow; actual new channel menu contained Email/SMS/disabled WhatsApp/Webhook/In-App/SSE. Quick selector showed both saved providers, the management link navigated to the correct application, and a new unsaved webhook template showed guidance without Payload Kind; draft cancelled without creating a template. No send was repeated.
- Verification:79 focused tests passed (`webhook-compose-final-green.log`), final UI build20.02s (`webhook-compose-final-ui-build.log`). New component contracts first failed because components did not yet exist; this was feature-contract RED, not reproduction of an existing browser defect. Real legacy-platform template selection remains unit-tested only. Existing key-dialog description warning remains open.
- Separate local owner/account and app `7f25f8a0-e23a-4ce5-a1f1-ff0b196962df` (`Provider API Boundary20261202`) retained for API isolation. Missing/invalid JWT list401. Cross-owner list/test/rotate/remove403, reverse-owner list403, mismatched app-path test403. Owner B testing A's provider ID through B's app returned400 `custom provider not found`, the existing contract. The first harness expected401/403/404 for this final case; response was inspected and observation finalized without replaying mutation requests. This was an expectation mismatch, not a successful cross-app access.
- Main app settings and capture payloads remained exact. Main app still57 notifications (23Read,24Sent,10Cancelled),3 profiles,2 files,4 templates,2 providers. All previous57 captured email IDs retained; fixture registration added1 verification email and verification added1 welcome email, so Mailpit now59. Account/app data intentionally retained. Previous57-mail snapshots are historical, not the current global mail baseline. Boundary artifacts: ignored `provider-api-boundary-phase01-*`; credentials/OTP/JWT not printed or tracked. Live SDK cross-app destination send and role matrix remain unverified.
- Capture sidecars remain running pending remaining local routing checks; stop/export only those two owned sidecars afterward. Backend/worker source3bf31ca unchanged. Key rotation/removal positive mutation, live Slack/Discord rendering and SMS/OTP delivery remain open/blocked as recorded. Overall checkpoint count remains3/16; inventory denominator incomplete. Production-user/growth metrics remain unknown and unchanged; local synthetic registrations do not count as production growth. No outreach, push, CI or production action.


Last reconciled: 2026-12-02 03:33UTC /09:03IST, after provider routing, API isolation and capture teardown. Update this guide at checkpoints; preserve the dated evidence in the results log. This guide is a restart index, not a replacement for test evidence.

## Start here after an interruption

1. Read this guide, [full plan](2026-11-30-local-application-quality-plan.md), and the newest entries in [results](2026-11-30-local-smoke-overview-results.md).
2. Verify branch, HEAD and dirty/staged paths before edits. Preserve unrelated work listed below. Do not resend an existing journey merely because its browser state was lost.
3. Inspect owned runtime identities/health and retained fixture snapshots before writes. Billing background jobs must remain disabled on the retained database.
4. Resume Providers with Notifications under the new scoped plan below, then remaining Notifications/Files acceptance. Prior Quick/Bulk/Broadcast journeys are verified; do not replay their sends. Continue independent checks when an external prerequisite blocks a case.
5. Record PASS / FAIL / BLOCKED / NOT TESTED, actual evidence paths and remaining gaps. Keep one local commit per verified fix. Update this guide when the current task or baseline changes.

## Scope and authorization

- Workspace: `C:\Users\Dave\the_monkeys\FreeRangeNotify`.
- Branch: `codex/business-billing-end-to-end`; Quick Send slice `d6d7294`, documentation checkpoint `3692fb4`, Bulk receipt/history repair `9fb13d8`, then the Broadcast history repair below (resolve its exact commit from the local Git log). Always inspect current HEAD; later checkpoints may follow.
- Local only: no push, PR, CI, production operation, paid/live provider delivery or unrelated service change. Preserve all data, histories, secrets and unrelated/staged work. Commit identity: GorillaGigabytes.
- User order: Overview, Subscribers, Templates/Library, Notifications, Files, Digest Rules, Workflows, Schedules, Topics, Team, Providers, Import, Settings, Integration, Billing Setup, account Billing/Licensing.
- Test controls, links, validations, errors, persistence, roles, keyboard and responsive phone/tablet/desktop. A navigation check is not feature completion.
- Environments isolation/legacy issues explicitly deferred to the next release. The separately annotated Add Environment selector repair was authorized and handled. Cross-application privacy remains in scope.
- WhatsApp remains Upcoming, excluded from live testing. Retire Twilio from both SMS and WhatsApp while preserving stored history/data. MSG91 uses separate SMS and OTP APIs; require the sending application's owner's verified phone.
- MSG91 live SMS/OTP is BLOCKED pending approved provider templates/configuration, designated handset and paid-send authorization. The user clarified no redesign was requested; the migration code changes are authorized. Real Slack/Discord access is still pending.

## Honest progress and release estimate

- Core area checkpoints: 3/16 = 18.75% (19% rounded);13/16 remain open. Overview, Subscribers and Templates/Library checkpointed; Notifications, Files and Providers now in progress; ten others await full passes. Providers was promoted by direct user instruction; completion count is unchanged.
- This is an equal-area milestone count, not weighted effort or individual-case completion. A complete test-case denominator has not been inventoried. Device/role/provider gaps remain explicit in the results.
- Last provisional forecast given to the user: roughly 6–8 more calendar days, a conditional 8–10 December 2026 planning window. It is not a release commitment. Billing acceptance, privacy defects, provider prerequisites and new failures can move it.

## Current work and findings

### Current task: Providers with Notifications and neutral SMS copy

- User delegated webhook UI/API design and asked work to continue while away. [Scoped plan](2026-12-02-provider-notification-experience-plan.md): Providers owns saved renderer/destination configuration; Notifications chooses those saved destinations through Webhook. Preserve all legacy API enums, routing, records and templates while simplifying new UI choices. No extra approval round needed; user said to decide.
- User forbids customer-facing internal SMS vendor branding and unnecessary em dashes. Neutral display/error/link cleanup committed83494b1,46 focused tests/build24.34s and browser390/768/1440 pass. Internal wire identifiers remain compatible; stored fixture/customer names were not rewritten. Exact source/logs in latest results.
- New provider `414f526b-a04c-46b5-9b39-32c94d9b6441`, `local-provider-notifications-20261202`, Generic/webhook/V2, localhost18080/selected and synthetic X-Local-Smoke header. Registered once via UI; one-time key copy verified without output, clipboard cleared, reload/list hide key. Keep it. Rotate/Remove Cancel passed, actual mutation branches not certified.
- New webhook template `5e09b986-a5a0-4639-9af6-21a0ba254d3f`, `local_provider_webhook_20261202_01`, subject Local provider webhook {{.name}}, body Hello {{.name}}, one name variable, locale en. Keep it.
- Provider Test UI sent once to API-side capture;54 notifications unchanged, no history record by design. Quick Send name LocalProviderQuick20261202 sent once through saved provider; receipt `39aaba2d-4397-4d84-9a53-9c4ec3f51ae7` Sent in history/storage and received once by worker-side capture; total55. Evidence `provider-notification-journey-phase01-*`. Never replay.
- Historical bulk baseline `provider-notification-journey-phase01-bulk-after-snapshot.json`:56 notifications,3 profiles,57 mail IDs,2 files,4 app template documents. All55 older full records exact; app settings changed only by the one authorized provider registration/updated_at.
- Bulk UI name LocalProviderBulk20261202 sent once to the same selected provider and created `0bc24fdb-f6bf-4639-a59a-4c129107b19a`, Sent in history/storage and captured once. Do not rerun journey modes or resend.
- Provider filter/load empty-state repair committed7138e49: distinguish no matches from no providers/error, Clear filter, aria-pressed,44px controls/wrapped toolbar.21 focused tests/build23.84s/browser390/768/1440 pass.
- Shared provider-cache repair now verified: all three views use useAppProviders; fetched data is app-bound, stale app data hidden, special names retained, late refetches fenced after switch/unmount.100 focused tests and final build20.23s pass (`provider-cache-verified-*`). Three page-binding REDs, three scope/map REDs and three actual refetch REDs retained. Pending scoped commit at this checkpoint.
- New second provider `22133624-d733-4e55-a319-0a8be31fc0b7`, local-provider-cache-20261202, Generic/webhook/V2, localhost18080/wrong (intentional separate endpoint). Registered once; without any reload, navigated to Notifications, selected it and sent name LocalProviderCacheNew20261202 once. Receipt `a318dab8-6bfd-4b02-a4ff-4948691a435e` Sent, capture once at /wrong, total57. Existing provider and all56 earlier records exact. Do not replay.
- NEWEST baseline `provider-cache-live-phase01-after-snapshot.json`,03:04:14.438Z:57 notifications,3 profiles,57 Mailpit IDs,2 files,4 app templates,2 custom providers. API capture1/worker3 events. Older55/56 baselines below are historical. Helper `provider-cache-live.phase01.mjs` completed; private signing keys stay ignored.
- Open: signing-key dialog emitted Missing Description/aria-describedby warning at02:37:53Z. No clean-console claim. Positive rotate/remove not verified. Next implement new webhook UI choice consolidation with legacy compatibility, then tenant/principal API boundaries and broader keyboard/platform cases. No second account/application has been created yet; any new local role fixture must have its own intent and preserve previous mailbox IDs.
- TWO TEMPORARY CAPTURES STILL RUNNING: see `provider-notification-sidecars-phase01-run-result.json`; imagea870a51,64MiB/0.25CPU each, no host ports/volumes, share only owned API/worker network namespaces. Local endpoint http://127.0.0.1:18080/selected. After delivery checks, export/stop only these using `provider-notification-sidecars.phase01.mjs stop`. The earlier failed host-alias receiver is already stopped (zero events). No original services changed.
- Harness corrections are recorded, not product failures: safe Docker inventory after output-buffer error; generic payload content envelope; template400 for missing required app_id followed by separate guarded corrected request; routing readback content.data versus metadata. No notification delivery was replayed.

### Quick Send: verified scoped repair

- `d6d7294`: actual accepted receipt ID, truthful acceptance message, bounded direct detail reads, merge only the newly created row, cache revision fencing, cancellation and scope cleanup. No fabricated optimistic IDs or automatic write retry.
- Final 50 affected tests passed; final TypeScript/Vite build 21.24s; focused review cleared. Preview at port3002 serves these assets. API/worker source stays `3bf31ca`.
- Live immediate SSE receipt `07276eec-dca0-4ace-8b6f-4987fc464016` delivered rendered content. Final scheduled receipt `74949c53-275a-4233-9b87-3dba200027a0` appeared automatically with its real ID and was cancelled/retained before delivery. Earlier intermediate scheduled fixture `f3edb3ea-48be-4f92-974c-035ba283acfb` also cancelled/retained.
- Evidence: `quick-feedback-*`, `quick-history-*`, `sse-quick-ui-settled-*`. Older intermediate failures remain evidence, not final proof.

### Bulk SSE: transport and history repair verified

- One UI Bulk Send selected exactly A/B using search `msg91-local-`, selected the saved SSE template, edited Preview variable to `LocalSSEBulkUIEditedAB20261202`, re-rendered and sent once.
- Actual A record `abfee28b-a2af-477c-bfc4-3a549f93f1ae`; B `4e894b61-402b-4348-9fd7-728803713944`. Both scoped observers received correct rendered content; stored status Sent at 00:42:15.793Z. All previous44 complete notifications and other fixture data exact.
- Original FAIL: immediate UI invented `0a37cb07-c126-4499-8314-96dc8c3670f3` and `c79363f3-31e5-41db-9a95-29125b6c37bd`, Untitled/Queued. Reload showed real receipts/Sent. Do not resend this journey.
- Verified repair: advanced single/Bulk/webhook paths reconcile actual receipt IDs through bounded serial detail reads, preserve older acknowledged rows, stop on scope/cache changes and retain the overlap/allSettled/rich/recurrence behavior. Repeated polls track matching receipts beyond the visible page to avoid inflating totals. Zero/partial Bulk acceptance warns with the actual count and retains the draft. Accepted webhook siblings reconcile even when another endpoint fails. No automatic delivery replay.
- RED evidence: initial six failures; two additional count/stop failures; review found zero/partial success wording, reproduced by two further REDs. Final79 focused checks passed; final UI build21.44s; final narrow review cleared. Logs `bulk-feedback-*`.
- Live built UI scheduled exactly two A/B SSE records for2030-12-17T06:30Z: `3387a841-581d-4789-858a-09d4655fdddd` and `ed8bf636-bef8-4427-b4ae-1808fe1183f0`. Real Pending IDs appeared automatically, total48 stable. The acceptance toast was not captured live; wording has source/handler evidence. Pending title was blank in the stored receipt; no rendered-title claim for this future fixture.
- Both cancelled/retained01:09:40.200Z, all46 previous complete notifications, profiles, mail, files and templates exact. First helper cloned a stale POST-cancel route and received explicit404 before cancellation; separate recovery verified that rejection, both Pending states and the documented DELETE route, then cancelled only these two. Original failed evidence retained; never rerun either helper. Evidence `bulk-feedback-live-phase01-*` and `-recovery-*`.
- Reload verified both Cancelled and total48 at390/768/1440CSS, no document overflow; default1189/dark/form closed restored, no console errors/warnings. This is history layout/persistence coverage, not every control/role/theme certification. Non-first-page history waits for ordinary navigation/Refresh.
- Separate accessibility gaps: three Bulk select buttons unnamed and about32px; recipient dialog checkboxes unnamed. Not repaired yet.
- Evidence: `live-sse-bulk-ui-*`, `observe-sse-bulk-ui.mjs` (completed; do not rerun).

### Broadcast: three-recipient delivery and history repair verified

- Previous draft: SSE, template below, name `LocalSSEBroadcastUIABC20261202`; Preview rendered correctly, then closed. No Yes/Broadcast confirmation clicked. Reload for Bulk assets cleared that draft; current form is closed.
- Earlier observation missed confirmation. Fresh full accessibility/DOM state found the inline confirmation visible; Cancel removed it and preserved the draft. One subsequent semantic Send Broadcast click reproduced visible confirmation immediately, and Cancel removed it again. No confirmed submit defect; the positive delivery proof follows below.
- Source/compiled review: forms are siblings, Button forwards submit type, handler sets confirming state. Isolated React/JSDOM check with actual handler/Button/confirmation passes with zero deliveries. Confirmation is inline beneath the submit row, not a dialog; check whole DOM and below-fold visibility first.
- One subsequent guarded Yes/Broadcast delivered SSE to A/B/C, rendered title/body, all three stored/search Sent01:12:59.405Z. IDs A `b4fba130-4bab-4101-a280-d50afea55e32`, B `0bbdc58b-3dae-4a6b-8d9d-3316ba5e75f7`, C `8499c88b-4872-41bb-ad42-9866f41a8957`. All48 prior full records/profiles/mail/files/templates exact. Evidence `live-sse-broadcast-ui-*`; observer completed and closed. Do not resend.
- Original FAIL: after success the list stayed48 with no new rows until manual page Refresh/reload showed all three Sent/total51. No transport failure. Verified repair uses bounded current-page reads, scope/cache fencing and captured acknowledgements; no automatic send retry. Workflow and legacy webhook refresh behavior retained. Actual backend full success need not emit recipient outcomes; partial samples may be capped1000, so all ordinary Broadcasts reconcile actual scoped pages/totals.
- Review corrected two uncommitted candidate mistakes: assuming full recipient receipts; protecting all older rows froze worker progress and lost a Read value if its row left the page. Contract REDs and separate forward-progress/reentry REDs retained. Final93 focused tests pass (`broadcast-feedback-reviewed-green.log`), final build20.23s (`broadcast-feedback-reviewed-ui-build.log`), focused final source review cleared. Earlier84/89/91-case passes/builds are not final proof. Captured Read/Cancelled/Archived/Snoozed/archived_at survives page omission; Pending/Queued/Processing can progress. Scope/cache mutations fence polling; delayed indexing beyond the four reads still requires Refresh.
- Final source-matched UI proof: one confirmed three-recipient schedule for2030-12-18T06:30Z, name `LocalSSEBroadcastHistoryABC20261202`. Real Pending IDs `12cd2623-9278-46d4-82c9-5fbe6d29fa17`, `17be3f8d-417b-429c-870c-1d43d522eab9`, `9fdd3afa-95c3-42cd-aaf4-029bf5c8b683` appeared automatically, stable total54. Initiation toast observed. All cancelled/retained01:24:03.980Z; all51 previous complete records and other fixtures exact. Reload verified Cancelled at390/768/1440 with no document overflow. Default1189/dark/form closed restored, no console errors/warnings. Evidence `broadcast-feedback-live-phase01-*`, `broadcast-feedback-browser-final-result.json`. Helper completed; never rerun or resend.
- No React internal state inspection or API bypass presented as UI proof. Full outcome/retry and responsive/role matrix remains open.
- Review artifact: `broadcast-submit-source-diagnostic.review.mjs`. Reviewer `msg91_setup_review` completed this scoped source check.
- Earlier checkpoint: all46 notification documents unchanged after confirmation attempts. This proves no new notification document, not necessarily no API request/job. Later totals48/51/54 are explained by the subsequent verified Bulk/Broadcast fixtures below.
- Before a real Broadcast: verify all three owned recipients, exclusive intent and three scoped observers; execute one confirmed send only. No external/paid channels.

## Retained fixture and read-only baseline

Ignored evidence root: `.superpowers/sdd/2026-12-01-msg91-twilio-retirement-plan/`. Do not commit credentials, tokens, capability URLs or these private artifacts. Reuse established local bootstrap without printing secrets.

- App `8b0f07a8-76ee-563e-81ea-d07231a57a71`, MSG91 Local Setup Review20261201.
- Owner `960861c9-6e24-4486-864c-48cbf9895c4b`; owner phone unverified.
- Subscriber A `70ddd513-10cc-4eab-a22a-58a9a812c10c`, `msg91-local-a@example.test`.
- Subscriber B `988b894d-4cf4-4389-8b37-b023c2a443fd`, `msg91-local-b@example.test`.
- Subscriber C `b83b50cd-9ab4-4d12-9703-04d8b2656a72`, `msg91-webhook-c@example.test`, external ID `local-webhook-c-20261202`. Its old local webhook receiver is stopped; do not call it or edit A/B routing.
- SSE template `69918818-d56e-4679-ae40-516e5f60ccba`, `local_sse_template_journey_20261202_01`, subject `Local SSE Template {{.name}} 20261202`, body `Hello {{.name}}`, locale en. Retain it.
- Email template `43155e6f-969f-4621-971f-bc652fef768e`; SMS template `7790e9be-e9e0-48b7-bbf1-939fdbd462aa`.
- KEEP files `file_cf382f0e39114be28cde72e29d9055a9` (61bytes) and `file_88fcc48406684a1eaa69cef02ed4d4b4` (41bytes). Native downloads/hash checks passed. Do not delete/reupload them to repeat tests.
- Read-only checkpoint `smoke-resume-checkpoint-01-result.json` and `-snapshot.json`, 00:54:07.256Z: 46 notifications (23Read,18Sent,5Cancelled), 3 full subscriber profiles, 57 Mailpit IDs, 2 file metadata records, 3 main-app template documents. Notifications exactly match Bulk-after snapshot; templates exactly match template-journey snapshot; profiles/mail/files exact.
- Bulk baseline `bulk-feedback-live-phase01-recovery-after-snapshot.json`,01:09:40.200Z:48 notifications (23Read,18Sent,7Cancelled), same3 profiles/57 mail IDs/2 files/3 app template documents. All46 earlier records exact.
- Earlier settled baseline `live-sse-broadcast-ui-after-snapshot.json`,01:12:59.405Z:51 notifications (23Read,21Sent,7Cancelled), same3 profiles/57 mail IDs/2 files/3 app templates. All48 earlier records exact.
- Newest settled baseline `broadcast-feedback-live-phase01-after-snapshot.json`,01:24:03.980Z:54 notifications (23Read,21Sent,10Cancelled), same3 profiles/57 mail IDs/2 files/3 app templates. All51 earlier records exact. Use this for the next guarded journey.
- `checkpoint-smoke-state-20261202-01.mjs` completed, no notification writes. Exclusive evidence files: do not rerun/overwrite. Use a new checkpoint name for subsequent read-only reconciliation.
- Eight ended Count2 recurrence records are protected against `live-rich-webhook-after-snapshot.json`. Never mark them read/cancel/archive or silently replace that guard baseline.
- CSV partial-send fixtures and cancelled future fixtures remain retained. Never rerun an existing exclusive send helper.

## Runtime and containment

- Owned project `frn-biz-9148443b4bbc45709f66d4309a25fc7e`, container prefix `frn-biz-ui-9148443b4bbc45709f66d4309a25fc7e-`.
- API18761, Docker UI18762, Elasticsearch18763, Redis18764, Mailpit18765; current built frontend preview3002.
- Active seventh backend source `3bf31ca61f674792e913af8ce47f662924d65a55`, activated 2026-12-01 23:46:31.961Z. API image `sha256:c30a95a61d4a406776e566e89d92f96c6ee3a37e90cb2fc23cf6d8e78ad13e04`; worker `sha256:a5b655bc9c8842a61ffb2717abdce5d956970b5d73d1e0aa70a122ac14140f54`.
- Latest inspector 00:54:05.754Z: API healthy, worker running. Current evidence `runtime-seventh-prerequisites.json`; prior archived as `runtime-seventh-prerequisites-before-resume-checkpoint-01.json`.
- SMTP is local Mailpit; payment provider mock; both billing flags/jobs OFF. Required final compose override `.superpowers/sdd/2026-11-30-local-application-quality-plan/core-no-billing-jobs.override.yml`. Preserve mounts/ports/env identities and unrelated services.
- State file `.superpowers/sdd/2026-11-11-business-billing-end-to-end/local-compose-state.json`.
- Seventh build/refresh helpers pin sixth-generation preimages and are stale for another refresh. Any eighth refresh needs new artifact names, expected current images, reviewed guards, preflight and committed Go source. UI-only fixes do not need API/worker refresh.
- Earlier temporary resource pause was authorized coordination, restored 2026-12-01 17:01:11Z; not an application regression.

## Original data protection: unresolved known discrepancy

- Original invoice `48a344a08f81482f481b18f73e94d256113a9c89a525f2e61b6140c46ba5fce0-invoice`, app `7966589d-0b1b-473b-840d-c607ca33cc88`.
- Earlier reminder at06:16:30Z changed billing_sequence4→5, updated_at and dunning metadata. Amount/status/ownership unchanged; previously authorized fake-provider change separately recorded. Never restore/rebaseline silently.
- Latest protection compare01:24:04.346Z: same discrepancy, every other protected field exact, no additional delta. Totals12 protected apps,129 global template documents,20 subscriptions,51 invoices,71 payments.
- Read-only compare helper: `.superpowers/sdd/2026-11-30-local-application-quality-plan/containment-protection.mjs compare`.
- Later billing tests require isolated safe fixtures/database; never re-enable jobs on this retained original database.

## Browser recovery and harness notes

- Inbuilt browser2, main tab11, app Notifications; other preexisting error tab10 untouched. IDs may renumber after reset: inventory if necessary.
- Current Notifications form closed; default1189CSS/dark, no override or history selection. No receiver/observer, clipboard capability or takeover pending. Last browser activity completed; re-read CUA documentation after compaction before use.
- Use browser tools for visible UI; no independent hidden browser/CDP/fetch/React internals. Sanitize scoped SSE token strings in evidence; never store usable connection URLs in tracked docs.
- Browser zoom110%; physical viewport overrides429×928→390CSS,845×1126→768CSS,1584×990→1440CSS,352×704→320CSS. Measure actual inner/document width and reset after cases. First resize snapshot may be animation.
- datetime-local synthetic fill changed property without committing React input. Native six-segment stepper keyboard entry works; verify property and attribute agree. Treat the failed synthetic fill as harness behavior, not a product bug.
- CSV native Space opened chooser; one Return timeout remains unverified. Do not infer a failed chooser implies upload failure.

## Other recent verified slices and open boundaries

- SSE privacy source/runtime: issuance ownership, connection canonical recipient, authenticated principals, scoped routing and transport expiry; functional/race evidence and live denial/control cases retained. Commits42867a2,3981bea,2d94b5f,3bf31ca.
- Receiver/client49a0170,f8b0d28: cancellation/renewal,44px controls/labels, responsive320/390/768/1440, keyboard/connect/copy. Not complete real-device/screen-reader certification.
- In-App API lifecycle send→Sent→unread→Read passed for one owned subscriber; all UI modes/device matrices remain open.
- Files download/auth/tamper/expiry/upload and cancel/focus slices passed. Positive permanent deletion, retention, roles and full matrix remain open. Guide showing API-example HTML comments is an open presentation finding.
- Rich owned HTTP webhook transport/fields passed; real Slack/Discord rendering not verified. Dual raw URL/named-target precedence and Topic recurrence propagation remain open.
- Production registrations, activity, paying customers and revenue unknown; synthetic users excluded. Engineering backlog inventory incomplete. No distribution/outreach action authorized or performed. Review both engineering and growth records at handoff.

## Unrelated dirty paths: preserve

`cmd/frn/admin.go`, `cmd/frn/config.go`, `docker-compose.yml`, untracked `body.json`, `documents/biz-billing-ui-manual-test-guide.md`, `frn`, `output/`. Never use broad add/reset/clean commands.


### Next notification action slice (03:37UTC)

Ruling: match existing server Snooze eligibility in row/detail actions (pending/queued/processing/sent), hide final-state/unknown actions, retain Unsnooze for snoozed records. Server IsFinal intentionally excludes Sent; do not silently alter that policy. Earlier notes calling the visible Sent button itself a confirmed defect are superseded by this source investigation. Actual confirmed UI mismatch is offering Snooze for Delivered/Read/Failed/Cancelled/Archived/Digested. New component contract first fails missing-component; real browser already shows Read/Cancelled rows with Snooze. Preserve59 main records,59 mail and separate Failed boundary receipt; no server/data change planned.
