# Customer-subscription creation retry repair

## Issue and scope

This affects an application's **Billing Setup → Subscriptions**, where a business subscribes its customers to product plans. Account-level **Billing & Licensing** is a separate feature and is unchanged.

Before implementation, two identical local HTTP creation requests with the same `Idempotency-Key` created different trial subscriptions: `c6b0b430-a97f-4bca-8445-a43c0abe6c0b` and `929273ca-f9e8-44fb-82ca-8ee87f943004`. The original-ID assertion failed. Both records remain in the isolated `Subscription Retry Review` app (`4681393d-fd64-5c85-aaa5-60f669ccb1e4`). This confirms a server retry defect even though the existing UI already guards double submission.

## Implementation

- Newly keyed legacy creation reserves a stable subscription ID scoped to application, actor and operation key. Changed details conflict; separate keys/actions remain independent.
- An additive receipt preserves the accepted price, dates, original response and deterministic first invoice, portal credential, revenue schedule and notification intents. Retries do not overwrite later subscription changes or restore revoked credentials.
- A pending creation cannot be managed, renewed, processed as an operational invoice, or activated through migration. Its notification admission waits for completion.
- Legacy gateway dispatch is durably claimed once. An unknown order response requires reconciliation and never authorizes another provider call.
- Existing customized notification channels are retained. Unkeyed legacy clients and the upgraded journal path retain their respective contracts. Historical records are not deduplicated or migrated.

Idempotency applies to actions accepted by this implementation. A historical request that never stored a receipt cannot retrospectively be associated with one of its old random IDs.

## Verification status

TDD evidence includes the original failing HTTP check, the pending-state UI failure, and the two independent-review failures (configured SMS channel overridden by email; pending invoice incorrectly operational). Their corresponding fixes were verified locally. All eleven new subscription test functions passed in the broader real-store run, covering concurrent requests, interrupted persistence, unknown dispatch, trial/no-key behavior, actor/application isolation, accepted prices, cutover replay, portal revocation, notification readiness and pending invoice guards. Independent re-review found no remaining critical or important findings.

The broader run hit three fixture cleanup deadlines and its 15-minute runtime budget during a renewal check. A bounded, explicit local cleanup timeout was added separately as `611e173`; ownership/deletion assertions and the default deadline remain unchanged. The focused rerun passed all ten affected/unfinished test functions in 199.090 seconds, including the pending-migration guard, upgraded atomic creation, accepted trial pricing, durable renewal and expired-cursor recovery. The earlier interrupted run remains recorded rather than being called green. No GitHub Actions or pushes were triggered.

UI and compatibility checks passed: pending subscriptions expose an explanatory status and disable inappropriate actions; existing active subscription controls remain available. The account-billing navigation checks, verification-helper checks and TypeScript checks passed. A fresh combined Node run passed sixteen tests with no failures or skips. The full-workspace native documentation-generator check completed with exit zero before the arrow fix; no subscription source changed afterward. Two unnecessary repeat invocations stalled before producing output and were stopped; these are not additional passing checks. The final Linux backend image built successfully. An intermediate diagnostic docs step failed because production Docker context intentionally excludes documentation fixtures; that extra step was removed rather than weakening the exclusions.

Read-only preservation checks retained the three protected application source hashes, two invoices, two payments, INR90 refunded and INR100 customer credit; the three protected templates also remain unchanged.

## Rebuilt runtime acceptance

The owned local API and worker were restored using the final image `sha256:82eb43b1158401f636dc782a2b511f058a3dd70486bad4b106661cbb45fdabd8`. Only the synthetic review application's payment terms were set to net 30, with a distinct `Retry-verified monthly membership` plan for the after-fix check.

Two identical HTTP requests with key `after-fix-active-retry` both returned subscription `bb0d68f9-743f-5c58-b26d-eaedff795b16`. Their local durations were 8351ms and 490ms; these are observations, not a production performance guarantee. Exactly one first invoice was found for that subscription.

The visible inbuilt browser showed one verified subscription after refresh and again after a fresh sign-in/page navigation. Both pre-fix trial duplicates remained visible. Invoices showed one row, `INV-000001`. Desktop, tablet (754px) and mobile (376px) subscription views were inspected; the smaller views had no root horizontal overflow. Temporary viewport overrides were reset and the working desktop subscription list was left open. Screenshots are local ignored artifacts under `output/subscription-retry/`.

Final read-only checks again confirmed all three protected application source hashes, existing invoices/payments, INR90 refund, INR100 credit and three protected templates. The first financial read timed out; the retry passed without modifying data.

The subscription repair is ready for its separate local commit. This is local work, not a production deployment. The original plan and feedback inventory remain intact and incomplete; production-user, activity and revenue baselines remain unverified. Local test registrations and fixtures are excluded from growth counts.
