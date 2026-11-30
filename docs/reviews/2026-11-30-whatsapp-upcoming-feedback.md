# Queued WhatsApp upcoming-state feedback — 2026-11-30

Status: queued; no WhatsApp behavior changed as part of the current billing-navigation fix.

User requested that WhatsApp remain visible in application navigation, be labeled Upcoming, and be disabled for clicking until its user-facing integration is properly planned after higher-priority features go live. Apply the same understandable state to desktop, tablet and mobile navigation with appropriate disabled semantics and explanatory text.

This is a requested UI availability state, not evidence that existing backend delivery support is absent. Preserve existing configured integrations, credentials, stored data, API/SDK compatibility and delivery behavior; do not remove code or disable existing backend services merely to label navigation as upcoming. The current page also contains SMS controls, so evaluate shared surfaces carefully and keep the requested scope to WhatsApp. Resolve bookmarked-route behavior explicitly when this queued task is implemented.

Plan the eventual WhatsApp integration separately. Keep the upcoming-state fix in its own commit on the current branch, verify visibly in the inbuilt browser and retain all previous pipeline feedback.

## Implementation and local acceptance — 2026-11-30

WhatsApp is still present in the shared application tool definitions, marked Upcoming. Both the desktop sidebar and compact More/tools page render the same native disabled button with an accessible Upcoming name, explanatory title and visible badge; there is no WhatsApp navigation href or activation handler. The collapsed sidebar retains the named disabled icon. Searching compact tools for WhatsApp or Upcoming still finds the entry. Settings' WhatsApp-tab shortcut is also disabled and labeled Upcoming. Other tools retain their direct links.

Backward-compatibility decision: saved `?tab=whatsapp` URLs remain valid and show an Upcoming notice above the existing page. Existing WhatsApp and SMS panels, environment selection, configuration writes, APIs/SDKs, delivery services and stored data are untouched. This is a navigation-availability change, not a backend feature flag or access-control restriction; no existing connections are disabled. The environment-persistence browser regression now returns through browser history instead of the intentionally unavailable navigation link, retaining its cross-tab/reload checks.

TDD: the real desktop-sidebar and compact-tools component render tests both failed against the old links and passed after implementation; the saved-route/other-tools compatibility check passes too. All 46 focused Node checks pass. Four new CI browser cases cover phone/tablet/desktop availability, native disabled activation, keyboard skipping, tool search, collapsed sidebar, Settings shortcut, preserved query parameters and saved WhatsApp/SMS connection access without mutations. Existing shell and connection regressions are retained; automated browser execution is reserved for CI.

Actual visible inbuilt-browser acceptance used the isolated local `Library Navigation Review` application: the disabled desktop entry did not navigate on a native pointer click, stayed named/visible when collapsed, and no WhatsApp link remained. Compact search for Upcoming found the disabled entry; Tab skipped it to the next enabled link. Desktop/tablet/phone screenshots in both themes are in `output/template-refinement/whatsapp-upcoming-*.jpg`. Saved URLs showed the Upcoming notice and both existing connection panels; no save, validation, disconnect, signup, template submission or message-send action was performed. The fresh app's existing unconfigured Meta-onboarding load warning was observed; this change does not alter that service response.

Status: locally verified, pending separate commit/push and new CI confirmation. Existing unrelated changes remain untouched. Production registrations, activity, paying customers and revenue remain unverified/unknown; local fixtures are excluded. No production deployment or distribution activity occurred. Other feedback remains in its existing pipeline records; this entry covers only WhatsApp navigation availability.

Read-only preservation checks still match all three protected templates, the protected original applications, both financial-review invoices/payments, the 9000-paisa refund and 10000-paisa balance. The previously pending Library workflow `46347033449` at `a7a1aa8` has now completed successfully, including its required billing recovery job. That result is historical evidence for the prior change, not a substitute for the new navigation run.

The final production UI build passes. Disabling the Settings shortcut left its old tab-navigation callback unused; the strict build caught it and the unused callback was removed. No other callers or backend functionality were removed. Existing large-bundle warnings remain; no new dependency or theme/navigation system was introduced.

## Committed and browser-verified — 2026-11-30

Fix `23eb3bb` is committed and pushed on the same `codex/business-billing-end-to-end` branch. CI run `46350856711` at that code head passed unit tests, messaging race checks and the documentation/public UI job: 46 focused Node checks, 34 documentation browser tests, 109 application browser tests (including the four new Upcoming cases and the retained WhatsApp/SMS runtime/configuration regressions), plus the separate legacy-signup browser case. The broader integration and required billing recovery jobs were still running at this handoff; the whole workflow is not yet claimed green. This document-only status update does not change the tested application code.

WhatsApp navigation availability is implemented and locally/browser verified; production deployment remains unverified/not performed. The visible inbuilt-browser tab is left on the existing local review application with the Upcoming entry. Backend sources, APIs, SDKs, delivery/configuration behavior and stored connections were not modified. Growth metrics remain unknown/unverified and no distribution action occurred. Other pipeline items remain separately tracked.
