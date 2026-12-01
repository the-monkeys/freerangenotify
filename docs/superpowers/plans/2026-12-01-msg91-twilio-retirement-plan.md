# MSG91 and Twilio Retirement Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans in the existing session. The user already selected local implementation with one commit per verified fix; no additional execution-method question is needed.

**Goal:** Replace active Twilio SMS/WhatsApp integrations with MSG91 ordinary SMS and SMS OTP, preserving historical data and preventing unverified sender admissions or legacy rerouting.

**Architecture:** Extend the existing connection revisions, admission, provider dispatch and OTP service. Freeze registered-template mappings and encrypt admitted MSG91 payloads for worker use; retain retired Twilio records without runtime Twilio traffic. Keep phone bootstrap separate from customer admission.

**Tech stack:** Go, existing Redis/Elasticsearch, authenticated connection codec, local HTTP contract servers, React/TypeScript, focused Node tests and inbuilt-browser checks.

**Spec:** `docs/superpowers/specs/2026-12-01-msg91-twilio-retirement-design.md`, including Builder-check decisions.

## Global constraints

- Stay on `codex/business-billing-end-to-end`; preserve unrelated dirty changes and all stored data. Local commits as GorillaGigabytes only. No push, PR, CI or production changes.
- No paid/live SMS, OTP, Twilio or WhatsApp requests. MSG91 account access currently authorizes read-only documentation/configuration inspection, not provisioning or messages.
- Keep the owned stack's final `core-no-billing-jobs.override.yml` override and business-billing-disabled flags. Do not restart/reset Elasticsearch/Redis or delete volumes. Original invoice preservation failure remains unresolved and visible.
- Review contract/local tests separately from live provider delivery. Missing templates/credentials are BLOCKED, never PASS. Do not copy secrets into tracked files, results or public errors.
- One heavy compilation at a time. Host Go runs use cached dependencies (`GOPROXY=off`, `GOMAXPROCS=2`, `-p 1`); use the existing local Linux test setup for race checks when needed.

## Review focus

1. Frozen MSG91 purpose/template/variables must affect the admitted payload digest; config/profile edits cannot redirect an old send. Test in Task 2.
2. Legacy queued/retried SMS with absent snapshots must not be admitted under a new default provider. Test in Task 4 and worker recovery checks.
3. A timeout or malformed receipt may follow provider acceptance; never retry it as a deliberate new delivery or leak the query OTP. Test in Tasks 1/3.
4. An unverified app member and a verified app owner are different identities; bootstrap must still work for an unverified account. Test in Tasks 3/5.
5. Unsupported SMS OTP length/alphabet must reject before proof replacement and leave email behavior intact. Test in Task 3.

## Task 1: MSG91 transport contract

**Files:** Create `internal/infrastructure/providers/msg91_provider.go` and `msg91_provider_test.go`; create `internal/domain/channelconnection/msg91.go` for private payload validation, exercised through the provider constructor/send tests. Template-binding structures belong to Task2 connection admission. Keep the adapter unregistered until admission wiring is verified.

**Interfaces:** Produce `channelconnection.MSG91Payload` (purpose, notification ID, provider template ID, E.164 phone, variable map, canonical rendered body, OTP/expiry when applicable), `providers.MSG91Config` (common Config, AuthKey, bound payload and credential source), and `NewMSG91Provider(MSG91Config, *zap.Logger) (Provider, error)`. No global credentials or mutable per-send overrides.

- [x] Write `TestMSG91FlowContract` and `TestMSG91OTPContract`: local transport captures HTTPS host/path/method, header-only authkey, Flow template/recipients/variables, OTP supplied code/expiry, canonical phone without `+`, and exactly one request. Assert literal receipts `flow-request-a` and `otp-request-a` from valid success responses.
- [x] Write rejection/unknown/redaction tests for absent configuration, invalid phone, reserved recipient variable, 401/403/429, 200 error, 500, malformed/empty/missing-ID success, redirect, timeout and cancellation. Assert no OTP/authkey in errors or logs, and no automatic second request. Test concurrent distinct app credentials.
- [x] Run `go test -p 1 ./internal/infrastructure/providers ./internal/domain/channelconnection -run MSG91 -count=1`; expect failures for missing types/implementation.
- [x] Implement `Send`, `GetName`, `GetSupportedChannel`, `IsHealthy`, `Close` through the existing Provider interface. Use fixed documented HTTPS endpoints, bounded timeout/body reads, no redirects, sanitized errors and separate ordinary-SMS/OTP receipt parsing.
- [x] Re-run focused tests; expect all PASS. Run existing provider/domain tests. Commit only this verified adapter/contract unit.

## Task 2: Immutable connection admission, quotes and budgets

**Files:** Modify `internal/domain/channelconnection/models.go`, `delivery.go`; `internal/config/config.go`; `internal/container/container.go`; `internal/usecases/notification_service.go`; `internal/usecases/services/channel_connection_service.go`, `channel_connection_validation.go`, `channel_dispatch_service.go`, `channel_quote_service.go`, `channel_delivery_budget.go`; create focused MSG91 admission tests alongside these services.

**Interfaces:** Add optional `MSG91 *MSG91ConnectionConfig` to Connection/Patch/Snapshot, with explicit `MSG91TemplateBinding` entries (`purpose`, `frn_template_id`, `template_id`, canonical body and variable names) and `DeliveryLimits`. Add private `PreparedDelivery.MSG91 *MSG91Payload`. Produce server-only `WithMSG91Admission(context.Context)` and codec-backed `SealMSG91Delivery`/`OpenMSG91Delivery` methods; envelope metadata key `msg91_delivery` contains ciphertext only. Add system `Providers.MSG91` configuration, default disabled/unconfigured.

- [x] Write tests proving missing mapping/credentials/policy reject before persistence/enqueue; customer secrets never borrow platform fields; sealed payload/quote digest bind app/environment/revision/notification/purpose/template/variables/phone. Alter each field independently and assert refusal without provider requests.
- [x] Write frozen-revision tests: new default/config/profile edits cannot alter an admitted request; changed phone or body/mapped data fails reconciliation. Concurrent apps retain separate credentials. MSG91 policy actually enforces shared sender/account message/segment/daily spend ceilings atomically.
- [x] Run focused tests and observe RED. Implement bindings and validation, encrypted payload preparation, quote digest and canonical SMSUnits use, explicit MSG91 budget branch, and dispatch to Task 1 adapter. Never serialize private payload/code into snapshots, quote responses or logs.
- [x] Run focused/service/domain/provider tests plus local Linux race checks for changed concurrency paths; expect PASS. Independently review the security/admission changes. Commit verified changes without enabling live provider traffic.

Verified2026-12-01: full affected usecases/services/config/providers/repository/worker/container suites and domain compilation passed; focused shared-credential Redis budget race passed1.057s. Local captures and isolated ephemeral Redis only; no runtime default or service changed. API entry-point regression failed against caf68ab source in an isolated build copy, then passed current source. See campaign results and ignored ledger for exact evidence. Additional Task2 files include worker preflight/deferral and repository policy persistence, required by review and storage-boundary findings. Operator templates use templates_json to preserve case through Viper; limits remain typed.

## Task 3: Customer OTP and account phone verification

**Files:** Modify `internal/usecases/services/otp_service.go`, `otp_delivery.go`, `phone_otp_dispatch.go`, `channel_dispatch_service.go`; add `msg91_otp_dispatch_test.go`; modify OTP/notification DTO response mapping for redaction and add handler tests.

**Interfaces:** Introduce private `WithMSG91OTP(context.Context, code string, expiresAt time.Time)` for trusted OTP-service use. Customer OTP uses the encrypted admitted Task 2 payload. Bootstrap dispatches the dedicated platform OTP binding directly and retains existing internal phone proof/atomic verification contracts. Backend owner verification applies to customer SMS/OTP with either credential source.

- [x] Test numeric 4–9 SMS codes, reject length 10/alphanumeric before active proof change/enqueue, and retain all existing email OTP cases. Test wrong/expired/replayed code, resend/concurrent admission, unknown acceptance and worker expiry.
- [x] Test phone bootstrap without prior verification, missing platform template/credentials, prefix/rate/spend limits and valid/invalid proof. Existing pending proofs remain locally verifiable without migration.
- [x] Test owner verification with system/customer credentials and direct HTTP calls. Test no raw new MSG91 code in notification body/data/DTO/logs or URL-bearing errors; private ciphertext opens only in bound worker context.
- [x] Observe RED, implement using Tasks 1/2, then run OTP/auth/repository/worker regressions and appropriate race checks; expect PASS. Independently review and commit.

Verified2026-12-01: full affected packages including HTTP/DTO and existing phone Redis fixtures passed. OTP service race1.116s; concurrent phone proof rollback race1.053s; targeted expired-proof plus rollback race1.072s; sender budget race also passed. Independent rejected-resend proof-loss finding reproduced and fixed. Customer Verify remains idempotent for the same verified code; bootstrap consumes proof once. Trusted default OTP uses registered body, computed SMS ttl and private absolute expiry. Email behavior retained; unsupported new SMS formats reject before proof/rate/send state. Source still awaits Twilio retirement/UI/runtime acceptance. See results/ledger for exact scope and known live-provider blockers.

## Task 4: Retire active Twilio integrations

**Files:** `cmd/worker/main.go`, `processor.go`; `internal/container/container.go`; provider registry/manager and Twilio/WhatsApp adapters; HTTP routes and Twilio handlers/DTOs; channel validators/sender resolver/template services; config aliases; `go.mod`/`go.sum`. Keep storage-only legacy model/index/repository fields.

**Interfaces:** Produce a stable retired-provider error with no HTTP call. Remote-only Twilio operations return explicit retired/unavailable responses. Local stored notifications/templates/connections remain readable with masked secrets. Do not reinterpret retired snapshots or absent legacy admissions under MSG91.

- [x] Add tests for legacy queued/retried/recovered SMS/WhatsApp, snapshot absent/present, old BYOC credentials and remote-only Twilio template operations. Assert zero Twilio/MSG91/Meta requests and no record mutation.
- [x] Observe RED. Remove active factory registrations, provider construction, callback/onboarding/template routes and SDK usage; keep only representations needed to decode stored history. Default SMS becomes MSG91 only through verified admission. Remove Twilio dependency once no executable import remains.
- [x] Run affected worker/provider/channel/Meta/email regressions and offline preservation comparisons; expect PASS except the already documented original invoice delta. Search remaining Twilio references and classify each as retained historical representation or test/history prose, not runtime integration. Commit.

Verified2026-12-01: expanded local usecases/services/config/provider/repository/HTTP/worker/CLI/router/container suites passed; budget, OTP and phone proof race checks passed. Authenticated remote-template URLs are HTTP410 tombstones; public Twilio callbacks, provider factories/constructors, global aliases and the SDK were removed. Historical fields/readers remain, with explicit retirement and masked secret flags. Old queued/retried/recurring work cannot reroute; pending retired callbacks are excluded without rewriting records. Existing Meta/email paths passed. Source checkpoint only: UI/capability advertisements, setup/forms and guides are Task5; running API/worker image refresh and delivery acceptance are Task6. Protection still fails against the original invoice baseline for the previously documented reminder delta, with no additional protected changes.

## Task 5: MSG91 setup UI, consistent owner gate and documentation

**Files:** `ui/src/components/SetupWizard.tsx`, `AppNotifications.tsx`, `VerifyPhoneDialog.tsx`, `whatsapp/ChannelConnections.tsx`; application capability/connection HTTP handlers; `ui/src/services/api.ts`, `ui/src/types/index.ts`; remove active Twilio template page/imports from `ui/src/pages/AppDetail.tsx` and related active forms; update SMS/OTP/provider technical guides and example configuration.

**Interfaces:** Authorized application context exposes owner phone-verification status without contact details. UI uses that status for customer SMS/OTP, not the member's personal status. Connection UI submits MSG91 credentials/template bindings/policy to Task 2 contracts. Historical Twilio data shows retired status without actionable remote controls. WhatsApp remains Upcoming.

- [x] Write behavior tests for verified owner/unverified member, unverified owner, absent status (fail closed), MSG91 setup validation/save/reload and no Twilio selection/request. Observe RED, implement minimal existing-design UI and guidance, then run focused and full Node tests and production build.
- [ ] Inbuilt browser: phone/tablet/desktop, keyboard, dark/light, setup fields, error/loading/success, secret masking, phone gate/bootstrap and all supported notification modes. No external send/account write. Commit each independently verified fix.

Owner-verification subcheckpoint2026-12-01: authorized application Get/Create/Update responses now expose only owner_phone_verified, omitted on lookup failure. SMS UI uses that owner status and never the member's personal flag; absent status fails closed. Successful phone proof refreshes profile/app state, with a reload message if refresh fails. WhatsApp compose is blocked as Upcoming. Eight focused handler tests, all157 Node tests, the expanded backend suites/races and UI build passed. Build retained existing large-chunk warnings. Browser acceptance requires the source-matched API image in Task6; this is a source checkpoint, not live delivery or finished MSG91 setup.

Task5 setup/source checkpoint2026-12-01: authkey, separate registered SMS/OTP bindings, case-sensitive drafts and limits now save/read back safely; read-only roles and platform/customer separation tested. Active Twilio UI/client/composer removed; WhatsApp Upcoming, historical shapes retained. SMS wizard guides registered setup rather than an unmapped template. Both independent Task5 minor findings fixed with targeted regression evidence. All170 scripts passed before final narrow review edits;14 setup/retirement tests passed afterward. Expanded backend suites and budget/OTP/phone races passed at13:32:47.637Z (designated-infrastructure integration skips retained). Isolated documentation generation/validation passed, and final UI build passed30.47s with existing chunk warnings. Read-only inbuilt browser fit actual1189/768/390 widths with light/dark phone inspection; connection writes disabled and runtime still old. Populated editing/save/reload, owner/bootstrap browser acceptance, Quick Send inline SMS and source-matched runtime remain pending. This completes the source/test checkbox only, not browser or delivery acceptance. See campaign results for exact logs and unchanged preservation failure.

## Task 6: Contained local integration and handoff

- [x] Build owned API/worker images from verified source. Retain existing volumes; use the final billing-disabled override and current owned image identities. No other containers/services changed.
- [ ] Run MSG91 local capture integration for ordinary SMS Quick/Bulk/Broadcast and customer OTP/bootstrap; prove exact recipient/payload/receipt, history/reload, no duplicate side effects, failures/unknown outcomes and original data preservation. Re-run connected email/file acceptance after provider replacement.
- [ ] Independently review the whole migration, fix important findings with RED→GREEN tests and make local commits. Update campaign results with exact source/runtime/evidence, deferred real provider delivery and incomplete matrix entries.
- [ ] Live MSG91 acceptance/handset delivery stays BLOCKED until designated registered SMS/OTP templates, secret configuration, recipient and paid-send authorization are available. Reading the logged-in account is not those checks. Continue independent notification/webhook/UI tests without inventing passes.

Runtime checkpoint2026-12-01: images from a867292 built17:27:39Z and activated worker-first17:34:00Z. Source-matched API healthy/worker running; final billing-disabled override, original keys/shared file volume/internal network/commands retained. Local connection writes enabled for disposable setup only;102 other container identities/images/mounts/running states unchanged. No data/image/volume deletion or new original protected difference. Synthetic MSG91 business connection in new app8b0f07a8-76ee-563e-81ea-d07231a57a71 passed save/reload, masking/encrypted storage, separate SMS/OTP mappings, duplicate-name/platform rejection, keyboard-only connection save and populated390/768/1440CSSpx fit. Original invoice failure remains open. No real provider send. Full Task5 browser and remaining Task6 integration matrix stay incomplete; see campaign results for exact scope and evidence.
