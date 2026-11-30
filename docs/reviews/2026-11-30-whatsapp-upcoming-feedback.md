# Queued WhatsApp upcoming-state feedback — 2026-11-30

Status: queued; no WhatsApp behavior changed as part of the current billing-navigation fix.

User requested that WhatsApp remain visible in application navigation, be labeled Upcoming, and be disabled for clicking until its user-facing integration is properly planned after higher-priority features go live. Apply the same understandable state to desktop, tablet and mobile navigation with appropriate disabled semantics and explanatory text.

This is a requested UI availability state, not evidence that existing backend delivery support is absent. Preserve existing configured integrations, credentials, stored data, API/SDK compatibility and delivery behavior; do not remove code or disable existing backend services merely to label navigation as upcoming. The current page also contains SMS controls, so evaluate shared surfaces carefully and keep the requested scope to WhatsApp. Resolve bookmarked-route behavior explicitly when this queued task is implemented.

Plan the eventual WhatsApp integration separately. Keep the upcoming-state fix in its own commit on the current branch, verify visibly in the inbuilt browser and retain all previous pipeline feedback.
