# Template collection refinement

User-approved pipeline continuation on `codex/business-billing-end-to-end`. Preserve the original master plan and queued feedback. Existing production template IDs, integrations, bodies, variables, ownership and versions are the compatibility baseline; no migration or automatic source rewriting.

## Direction and scope

For administrators with 80+ templates, retain the existing Templates card header, buttons, typography and navy/orange tokens. Use compact responsive rows with name/channel/version and direct Preview/Edit buttons. Details expands the existing source, variable and advanced action controls. This keeps frequent actions one click away and reduces vertical space without a new navigation system or dependency. A dense desktop-only table was rejected because it would require a second mobile presentation; leaving large expanded cards would not solve collection scanning. No new animation: immediate expansion, existing button feedback, stable filter/header during loading, explicit empty/error/retry states.

### Fix 1: compact collection and complete-collection filters

- Add backward-compatible optional name-substring `search` to the existing paged template API. Existing exact `name`, channel, ownership, linked-template, environment, status and version rules remain. Escape literal wildcard input and cap search length. No index change.
- Keep normal page reads bounded at 20 templates. Search/channel are applied by the server before pagination and count; do not download the full collection to search it. Keep the existing pagination and reset page on filter change. Old three-argument `templatesAPI.list` callers remain valid.
- Retain all old detailed capabilities, IDs and copy-ID, history, preview, version comparison, test, controls, snapshot, edit and delete flows. Compact rendering is presentation only. No automated delivery or financial operations in visible acceptance.
- TDD request serialization and server query/validation first. CI browser fixture: 85 templates with mixed channels, long names, HTML/variables and history; find an item beyond the first page, combined filtering, pagination reset, empty/error recovery, details and direct actions. Verify all three viewport classes and both themes in the inbuilt browser. Tests and implementation in one scoped commit.

### Fix 2: source-edit compatibility

- Inspect and test the existing editor's handling of arbitrary saved HTML and placeholders before changes. Preserve declared variables and original source when opening/cancelling. Keep update versus version snapshot explicit and guard double submission. Keep editor improvements and regressions in a separate commit.
- Test existing HTML and both placeholder forms, edit/save/reload, failure retention, history/preview access and repeated submit. No claim of complete idempotency for unrelated template endpoints.

## Verification and handoff

### Additional preview feedback — 2026-11-30

User requested directly visible Desktop, Tablet and Mobile controls in the email preview panel to inspect responsive delivery layout. Implement viewport-width simulation without rewriting stored/rendered HTML or changing sample variables, defaults or non-email previews; keyboard/current-state semantics and short/narrow-screen fit must remain. Keep this preview enhancement in a separate commit after the current compatibility fixes and verify all three modes in the visible inbuilt browser. This simulates viewport widths, not every email-client rendering engine.

Use the visible inbuilt browser only locally; automated browser suites execute in CI. Preserve protected local applications and financial records and all foreign Docker projects. Keep commits scoped; push the current branch, no PR/deployment. Record local, committed and CI status separately. Template/WhatsApp backlog items and the existing compact Ctrl+B defect remain individually tracked. Production/growth counts remain unknown/unverified and local fixtures are excluded; no outreach or deployment is authorized by this engineering task.
