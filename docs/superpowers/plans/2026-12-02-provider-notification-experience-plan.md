# Providers and Notifications integration, customer-facing language

User direction: 2026-12-02. Continue the existing local smoke campaign on `codex/business-billing-end-to-end`. No push, CI, production change, paid delivery or unrelated data change.

## Design and rulings

The user delegated the UI/API design decision and asked work to continue while away. Ruling: proceed without another design approval round; the delegated direction supplies authority. Preserve the approved navigation and existing REST contracts.

Providers owns saved webhook destinations, including the Discord, Slack, Teams and Generic renderer types. Notifications selects saved destinations within Webhook delivery. Avoid offering provider brands as competing new channel choices. Preserve historical channel enums, templates, API payloads and saved routing; never silently rewrite stored data. Legacy channel/template compatibility must be explicit and tested before removing an existing entry point.

Customer-facing SMS/OTP labels, onboarding, help, errors and public copy must use neutral service wording without exposing the internal SMS vendor or linking to its console. Keep internal configuration keys, transport implementation and backward-compatible API enums intact. Do not rename customer-created content merely because a fixture contains a vendor name. Hide vendor-specific operational facts from display when they expose the internal service; keep safe readiness and ownership information.

Replace unnecessary em dashes in touched customer-facing copy with sentences, colons or parentheses. Preserve intentional data, identifiers, API examples and code syntax.

Use existing components and responsive styles. API operations remain scoped to the authenticated application/tenant, with ownership checked server-side. Only owned synthetic fixtures may be changed. Live SMS/OTP and platform webhook rendering remain blocked by their recorded prerequisites; use bounded local captures.

## Implementation and acceptance

1. **Neutral SMS language.** Add actual-render/error regressions for Settings connection, SMS/OTP template fields, setup wizard/public copy and validation errors. Observe failures before source edits. Change only display text/links and display sanitization. Verify credential masking, mapping/purpose validation, owner gate and unchanged configuration serialization. Build, inspect phone/tablet/desktop and make one local commit with evidence.
2. **Webhook composition.** Inventory present channel/template/provider mappings. Test saved-provider discovery, active filtering, selected target payloads, missing destination guidance, legacy template compatibility and app switching. Observe failing UI/API cases before changes. Consolidate new UI choices around Webhook and saved destinations while retaining old API/record compatibility. Add directly usable Providers navigation and accessible labels/targets where changed.
3. **Local connected journey.** Snapshot the main owned app, all54 retained notification documents,3 profiles,57 captured emails,2 files and3 app templates. Register one owned local provider; confirm safe list response, key secrecy and reload. Test only the local endpoint. Select that provider from Notifications and verify actual accepted ID, worker delivery, captured rendered payload and history. Never replay uncertain writes.
4. **Boundaries and layout.** Check missing/invalid JWT and unauthorized/cross-app provider IDs without external calls. Exercise provider kind/URL/JSON validation, filter/empty states and cancel branches. Measure390/768/1440 CSS widths, inspect screenshots, keyboard labels/focus and restore defaults. Record permanent deletion/key rotation branches accurately rather than treating Cancel as a positive mutation.
5. **Checkpoint.** Update the full results and restart guide, including exact tested/pending cases, fixture IDs, source/runtime revisions and remaining blockers. Stop only the owned temporary capture containers after exporting evidence. Compare original protected data; preserve the known invoice discrepancy without rebaselining it.

## Runtime and fixture preparation notes

- Backend/worker remains source3bf31ca; UI sourcec4cbd05 at task start. Unrelated dirty paths are listed in the restart guide and must not be staged.
- First temporary receiver using `host.docker.internal` failed DNS in the existing internal network. It received no events and was stopped with all preexisting services unchanged. This is a fixture prerequisite failure, not an application regression.
- Two bounded capture sidecars now share only the existing API/worker network namespaces, serving `http://127.0.0.1:18080/selected` independently. No service mount, port or network setting changed. Imagea870a51 reused,64MiB/0.25CPU each, no volumes/host ports, read-only and auto-remove.
- Initial batch Docker inventory exceeded the command output buffer before any sidecar or fixture write. Inventory now requests only identity/mount/port/running fields, avoiding environment output. Do not repeat raw full-container dumps.
- Private preparation artifacts use the existing authorized MSG91 campaign evidence folder with unique `provider-notification-*` filenames. Do not commit tokens, signing keys, credential snapshots or private artifacts.

## Progress

- Neutral SMS copy83494b1, provider filter7138e49 and shared app-scoped provider cached9f707a verified and committed. Unified new webhook choices/guidance now verified with79 focused tests, build20.02s and native390/768/1440. See newest results for exact scope and open cases.
- Live separate-owner API provider management denials passed; owner-local unknown provider returns existing400 contract. SDK cross-app send boundary and full role matrix remain unverified. Synthetic boundary app/account retained; local Mailpit now59 (two expected auth emails).
- Core release checkpoints remain3/16. Providers is now being tested alongside Notifications and Files; all three are in progress, ten later areas await their full pass. Exact testcase denominator/backlog inventory remains incomplete.
- Production registrations/activity/payers/revenue remain unknown. Local fixtures do not count as production growth. No outreach/distribution action authorized or performed.

### Final scoped review and acceptance state (03:33UTC)

Neutral SMS copy and unified new webhook composition are locally committed/verified. One fresh whole-scope review identified the environment-dropping link; RED regression, GREEN84 checks, UI build22.28s and native round trip now verify the correction. No additional material finding was reported. Connected Provider Test/Quick/Bulk including two distinct saved endpoints and SDK cross-owner isolation observed locally; full matrices and external prerequisites remain open. Capture sidecars exported/stopped with all104 original container identities unchanged. Current snapshot is provider-final-state-phase01-snapshot.json (59 main notifications,59 mail,1 separate-app Failed boundary receipt). Read newest results/context before any further write. No full feature/release sign-off inferred.

Ruling: accept/document the existing API's202 then Failed behavior for an unknown application-scoped webhook target as the observed asynchronous contract; do not invent a cross-tenant disclosure or silently redesign admission during the UI consolidation. Earlier fast-fail covers absent destination only. Future fail-fast validation can be triaged separately against API backward compatibility.

Public-copy follow-up04:08UTC: public Channels/OTP docs and a visible legacy-template provider label also exposed vendor naming. Corrected without altering internal API identifiers, stored records or examples; three RED content boundaries then final52 GREEN checks/build1m26s and native public-document verification passed. See newest results. WhatsApp live feature remains excluded.
