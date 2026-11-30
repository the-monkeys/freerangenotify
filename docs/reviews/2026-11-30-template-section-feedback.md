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
