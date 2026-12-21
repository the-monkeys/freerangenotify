# Payment account environment arrow

Feedback: the Billing Setup payment environment selector's native arrow touches its right edge.

Reused the account billing selector's existing presentation: native select with appearance disabled, 40px right padding, and a non-interactive, accessibility-hidden ChevronDown inset 12px from the right. The Test/Live options and change handler remain unchanged. No backend or data changes.

Local verification on 2026-11-30:
- Before: native appearance, 12px text padding, no inset icon.
- After: computed appearance none, 40px right padding, 11.998px measured arrow inset.
- Inbuilt browser: Test -> Live -> Test works; final selection restored to Test.
- Desktop (1189px), tablet (754px) and mobile (376px) checked; tablet/mobile have no horizontal document overflow. Temporary viewport override reset; desktop left open.
- TypeScript check passed; eight existing account navigation/subscription UI regression checks passed.
- Screenshots: output/payment-environment-arrow/desktop.jpg and mobile.jpg (local, ignored).

Scope: separate local UI fix on codex/business-billing-end-to-end. No GitHub Actions, push, deployment or production changes. The separate subscription idempotency work remains uncommitted and needs final acceptance. Production growth metrics remain unverified; local test activity is not production growth.
