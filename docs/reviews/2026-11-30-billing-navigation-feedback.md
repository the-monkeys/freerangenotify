# Queued account billing navigation feedback — 2026-11-30

User identified the root Billing & Licensing entry and the application Notification credits/Billing entry as duplicate/confusing UI. The current application view describes usage drawn from the shared workspace wallet; the root view manages the plan/payment account. User requested one account-level Billing & Licensing UI governing the logged-in administrator's applications, without backend-logic changes.

User explicitly queued this feedback after the current loading/selection/light-boundary work. No billing navigation implementation is included in those fixes. Next work should consolidate the duplicate notification-platform billing entry at account level, retain useful per-application usage through that central UI, and preserve existing route/API compatibility, authorization, balances and historical records. Customer Business billing (products/invoices/payments for the application's own customers) is a separate feature and is not implicitly removed by this request. Do not change backend ownership, billing calculations or entitlements as part of this UI task.

Status: queued; not implemented or verified. Keep its eventual fix and tests in their own commit on the current branch. Prior master-plan/audit items remain open until individually verified.

## Implementation update — 2026-11-30

The original queued entry above is retained as history. This feedback is now implemented and locally verified; production deployment is not part of this change.

- One account-level `/billing` entry in the shared desktop sidebar, also reachable from compact application More navigation. The duplicate notification Billing application tool is removed. Customer Business billing remains in the application.
- Legacy `?tab=billing` bookmarks replace-forward to `/billing?app_id=...`, retaining scoped usage while account plan, credits and checkout remain shared. No backend logic, authorization or persisted financial records changed.
- Existing usage breakdown API supports the application filter. Application summaries are loaded through every page, with cancellation and retry on failure. Stale breakdown responses cannot replace the current selection. Failed usage reads display an error rather than disabled metering.
- TDD: duplicate navigation and missing route mapping failed before implementation; pagination and page-error tests failed before their correction. All 28 focused Node regression checks and the production UI build passed. Six browser regression cases are included for CI; discovery is not an execution pass.
- Visible inbuilt browser: desktop account link opens `/billing`; old application billing bookmark forwards with the same selected application; All applications clears the filter. Mobile 390px and tablet 768px More each expose one account destination and open the same page. Duplicate notification credits entry is absent; customer Business billing remains. Screenshots: `output/account-billing-navigation/` (local evidence, not committed).
- Local metering remains disabled by the existing runtime setting. No payment, checkout, deletion, account recreation or migration was performed. A temporary local HTTP stall was diagnosed separately; the UI then responded with HTTP 200 and the browser flows completed. No claim of production performance or charged usage is made.
- Follow-up annotation: inset the application-filter chevron; keep that visual correction in a separate commit. Template refinement and WhatsApp Upcoming feedback remain queued, not implemented here. Prior audit inventory is not closed by this fix.
- Growth record unchanged: production registrations, active users, paying customers and revenue remain unverified; local demo accounts are excluded. No outreach or production deployment occurred in this work.

### Separate arrow-spacing follow-up

The filter now uses a decorative, non-interactive chevron inset 12px from the right edge, with reserved text padding. The native select and its accessible name are retained. Confirmed absent before the change; measured approximately 11.998px after the change on desktop, 390px mobile and 768px tablet in the visible inbuilt browser. Changing the selected application and returning to All applications still updates the URL correctly. The production build passed. The three responsive CI cases now assert chevron geometry and non-interference with clicks. Screenshot: `output/account-billing-navigation/mobile-filter-arrow.jpg`.
