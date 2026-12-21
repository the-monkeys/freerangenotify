# Queued template-section refinement — 2026-11-30

Status: queued for later work; no template UI, backend or saved template changes made for this feedback.

The user reports an existing customer application with more than80 templates. This is a user-reported compatibility scenario, not an independently verified production count. The current large template cards expose extensive content/actions and occupy too much space for that collection size.

## Requested scope

- Refine the section into a compact, scannable collection on desktop, tablet and mobile; keep full content and detailed actions accessible when needed.
- Add useful search and channel filtering, including email and the other supported channels. Confirm filters and pagination can reach the full collection rather than only filtering the currently loaded page.
- Refine HTML/source editing while preserving template-variable placeholders and declared variables. The current component already has an Edit handler and templatesAPI.update; evaluate that existing path before proposing new functionality.
- Retain preview, comparison, testing, controls and version/history capabilities, with clear distinctions between updating source and saving a version.

## Compatibility and acceptance

Preserve existing template IDs/references, names, channel identity, subjects, HTML/text bodies, variable syntax, version history, application ownership and authorization. Treat current API contracts and existing integrations as supported. Existing data must remain readable/editable; do not rewrite or migrate a customer's collection merely to change its presentation.

Use a representative local fixture with80+ existing templates across channels, realistic long names, HTML, variables and version histories. Test finding templates across the full list, editing HTML with placeholders, saving/reloading, preview/version behavior and failure recovery. Verify applicable creation/update actions against duplicate submission, and check readable, accessible layouts in all three viewport classes and both themes. Keep local test messages within the owned Mailpit setup.

Follow the current branch and one-fix-per-commit agreement with TDD and visible inbuilt-browser verification when implementation begins. Account-level notification billing consolidation is separately queued in the adjacent billing-navigation feedback record; prior master-plan/audit feedback remains intact. No implementation or production verification is claimed here.

## Collection phase — 2026-11-30

The original queued text above is retained as history. The compact collection and server-side filters are now implemented and locally verified; source-editor compatibility is a separate next commit, so this feedback item is not yet fully closed.

- Existing shared card header, theme and controls retained; compact rows show name/channel/version, direct Preview/Edit, and a Details disclosure for IDs, source, variables and advanced actions. No navigation dropdown or new UI dependency.
- List reads stay bounded at 20 per page. Optional literal, case-insensitive name-substring search and the existing channel filter apply server-side before pagination/count. Existing exact name, owner/environment/linked-resource/status filters and unfiltered wire contracts remain. Search input is capped at 128 characters and wildcard characters are escaped. No index/data migration.
- TDD: client request filtering tests failed before implementation. Server query tests reproduced missing search/filtered-count clauses, then passed after implementation. Focused database/HTTP template-search tests and existing template service regressions pass; four collection helper tests pass, alongside the preceding 28 focused checks. Production UI and owned backend image builds passed; pre-existing shared-chunk warnings remain. Eight new browser cases are discovered for CI; discovery is not a browser-test pass.
- Inbuilt browser: separate local application `be8ef8d8-3c5a-5342-873e-8f226e0023e7` was created through the UI and populated with 85 synthetic, create-only fixtures. Existing application collections were not used for test writes. Actual API/UI walkthrough found the oldest template with uppercase substring search, combined with SMS to yield no matches, traversed to the second page, reset pagination on filtering and treated `*` literally. Existing details/source/variable/action access was exercised without changing protected templates.
- Desktop/tablet/mobile in both themes inspected. After independent visual review, mobile heading/filter space was reduced, separators/control boundaries strengthened and version text made larger; more than three complete rows fit above the bottom navigation at 390px. Current screenshots and the pre-change baseline are in `output/template-refinement/` (local evidence, not committed).
- Original production registration/active-user/paying-customer/revenue counts remain unverified; the 85 fixtures are local test data, not production users or customer templates. No production deployment, outreach, real message send, financial operation or cleanup occurred. WhatsApp Upcoming and other master-plan/audit items remain queued.

## Source-editor compatibility phase — 2026-11-30

Existing email templates now open directly as HTML source, avoiding automatic entry through the block parser; new templates retain their builder default. Editor identity resets when switching templates. Original markup/whitespace/conditionals and bare/dotted placeholders are retained, along with unused declared variables. One in-flight save is allowed per form, with disabled fields/submit/edit controls; failed saves retain the draft. No template ID, name, channel, ownership or version endpoint contract changes.

Three component regressions cover source preservation, the new-template builder default and plain-text placeholder preservation (two failed before the change, all three pass afterward). Three additional CI browser regressions cover opening/cancelling, failure/retry/reload and synchronous repeated submit. Actual inbuilt-browser testing edited only synthetic `local-template-review-000`, double-clicked Update, reloaded and reopened the same template: the exact edited HTML and both declared variables were retained; the collection remained 85 templates. Existing protected collections are excluded from test writes. Production/all-email-client compatibility is not inferred from these local fixtures.

Email Desktop/Tablet/Mobile preview controls were requested during this work and remain a separate next change. Template Library refinement is separately recorded in `2026-11-30-template-library-feedback.md`; the broader feedback item is not closed merely by these source and collection changes.

## Active snapshot identity repair — 2026-11-30

Compatibility walkthrough reproduced an existing defect: Save Version returned a new active ID, but the UI only incremented the version number on its old ID. The old document was already inactive. Subsequent Edit could therefore target the saved snapshot instead of the active template. The UI now adopts the server's complete snapshot response and ID, keeps Details expanded, and guards simultaneous snapshot submissions. An older response without an ID triggers a real list refresh instead of inventing an ID/version. Existing server version/ID behavior is unchanged.

All cached filter/page reads for the same application are marked stale after template writes; the current view is updated, other applications' caches are retained. This prevents a previously visited filter from reintroducing an archived ID. New regressions failed before helper implementation and now pass for snapshot replacement and cache isolation. A browser regression asserts that the next update targets the returned active ID rather than the archived ID.

Actual local UI: original `local-template-review-000` became inactive v1, server v2 had a new ID while the old UI still showed v1's ID (RED). After the fix, saving v3 immediately adopted its new server ID. Updating v3 changed only v3; read-only store verification retained both prior bodies, and the active collection still represents the same template name. Protected customer-review collections were not edited. Comparison history also reproduced a separate empty-choice defect and is repaired separately; responsive preview and Library feedback remain separately tracked.

## Independent comparison history repair — 2026-11-30

Compare previously reused the History dialog's shared version array and did not load its own selected-template history. Actual UI reproduction found zero choices without first opening History. The viewer now reads the selected application's/template's versions on open, handles loading/error/retry explicitly and labels both version controls. Closing/unmounting prevents stale request results from being reused for another template. Existing diff requests and history APIs are unchanged.

Actual inbuilt-browser acceptance opened Compare directly, selected v1 and v3 of the synthetic template and rendered their real body difference (Welcome versus Thank you), with placeholders retained. The new browser regression opens Compare without History, selects versions and checks the rendered field-level diff without update requests. Type checking passed; automated browser execution is reserved for CI. This repair is a separate commit from active-ID preservation, source editing and preview-device controls.

## Email preview device controls — 2026-11-30

User requested Desktop, Tablet and Mobile preview options, then refined the request to icon-only controls. Three directly visible icon buttons now provide accessible names, hover titles and pressed-state indication. Email iframe viewports are 1024×768, 768×1024 and 390×844 respectively. The frame scales to its available panel width while retaining the real iframe viewport for responsive CSS; a stable scrollbar gutter prevents fit-width feedback loops. Controls do not rewrite stored HTML, replace the rendered source, trigger render/default-save calls or remove variable values. Non-email previews retain their renderer. The variable pane stacks on narrow screens and controls/inputs remain reachable.

Two sizing regressions failed before implementation; all three now pass. Four CI browser cases cover the three outer viewport sizes and non-email compatibility, including responsive CSS, frame containment, unchanged source/sandbox, retained inline/sidebar edits, no extra render/write calls and stable background heading bounds. These are pending CI execution until the pushed run completes.

Actual inbuilt browser: applied synthetic values Aarav Sharma / INV-2026-0085, rendered once, then switched all three icons. Each iframe width matched its requested viewport, rendered source remained identical and the customer variable was retained. Desktop mode captures and phone containment are in `output/template-refinement/email-*.jpg`. These are viewport simulations, not certification of every email-client rendering engine. No email was sent or default saved.

## CI reference correction — 2026-11-30

The first pushed template run (`46337795785`, head `f0bf2a6`) passed all 40 focused Node checks but failed `TestGeneratedSpecifications` and the documentation gate: the additive search annotation had not been regenerated into public API references. Regenerated the existing reference outputs; the semantic diff adds only the optional `search` parameter to template listing. This correction is a separate commit, and a new CI run is required before claiming browser automation passed. No API behavior or backend data changes are part of the reference correction.
