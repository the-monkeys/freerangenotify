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
