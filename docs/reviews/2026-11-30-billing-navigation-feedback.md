# Queued account billing navigation feedback — 2026-11-30

User identified the root Billing & Licensing entry and the application Notification credits/Billing entry as duplicate/confusing UI. The current application view describes usage drawn from the shared workspace wallet; the root view manages the plan/payment account. User requested one account-level Billing & Licensing UI governing the logged-in administrator's applications, without backend-logic changes.

User explicitly queued this feedback after the current loading/selection/light-boundary work. No billing navigation implementation is included in those fixes. Next work should consolidate the duplicate notification-platform billing entry at account level, retain useful per-application usage through that central UI, and preserve existing route/API compatibility, authorization, balances and historical records. Customer Business billing (products/invoices/payments for the application's own customers) is a separate feature and is not implicitly removed by this request. Do not change backend ownership, billing calculations or entitlements as part of this UI task.

Status: queued; not implemented or verified. Keep its eventual fix and tests in their own commit on the current branch. Prior master-plan/audit items remain open until individually verified.
