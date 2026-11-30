# Legacy subscription creation idempotency implementation plan

> **For agentic workers:** Use superpowers:executing-plans to implement this focused fix with TDD and one final independent review.

**Goal:** Replaying one keyed customer-subscription creation must return its original result without creating a second subscription, first invoice, gateway order, portal credential, revenue schedule, or notification intent.

**Architecture:** Keep the upgraded journal path and unkeyed legacy requests intact. For keyed legacy requests, atomically reserve the subscription ID using an additive creation receipt, freeze the accepted request/price and original response, and recover deterministic local projections. A pending creation is not active and cannot renew or mutate. Claim gateway dispatch durably before the one provider call; an uncertain response requires reconciliation rather than another call. Use the existing notification outbox with a stable intent and completion readiness.

**Tech stack:** Go, Elasticsearch conditional create/CAS, existing billing services and React UI.

**Spec:** FIN-01 remaining subscription repair in `2026-11-11-business-billing-end-to-end.md`, plus the user's local-only, existing-data and same-branch instructions of 2026-11-30.

## Global constraints

- Stay on `codex/business-billing-end-to-end`; one local fix commit; no push, GitHub Actions, PR, cleanup, or deployment.
- Do not change existing IDs, invoices, payments, subscriptions, templates, or ownership. No deduplication of historical records.
- Missing idempotency key retains the historical API contract. V2 subscription creation remains on the existing journal.
- Use only owned local test fixtures, mock gateway and Mailpit. Do not send real paid messages or move funds.
- Keep existing navigation and responsive design. Demonstrate the working UI in the visible inbuilt browser.

## Review focus

1. Reused key with changed details must conflict; distinct actor/app/key must be independent.
2. Concurrent and interrupted requests must not repeat external effects; unknown provider dispatch stays blocked.
3. Recovery must preserve accepted price/time, later lifecycle changes, revoked portal credentials and issued invoice history.
4. Pending creation must not be renewed, edited, dispatched as complete or silently upgraded during migration.
5. A completed legacy receipt must replay after cutover without writing legacy records again.

## Task 1: Repair the remaining FIN-01 writer

**Files:**
- Add `internal/usecases/services/bizbilling_legacy_subscription_test.go` and `bizbilling_legacy_subscription.go`.
- Add an optional receipt in `internal/domain/bizbilling/subscription.go` with its focused domain file.
- Modify `bizbilling_lifecycle_service.go` only at keyed creation routing and pending read/write guards; leave no-key behavior unchanged.
- Extend existing outbox readiness/payload handling and migration review for these receipts; add targeted tests.
- Add local acceptance evidence and status to the existing repair record.

**Interfaces:** Existing `CreateSubscription(ctx, appID, request)` continues returning `*BizSubscription, error`. `Idempotency-Key` and actor already enter through `GuardMutations`. Use existing typed store `CreateIfAbsent`, `GetVersioned` and `ReplaceVersioned`; perform no external calls inside retrying CAS callbacks.

- [x] Write regression cases for retry, concurrency, changed input, unknown gateway outcome, and lost committed responses.
- [x] Confirm the original duplicate with a failing owned local HTTP regression before implementation. The original Go startup run did not complete and is not counted as a RED result.
- [x] Implement additive receipt/projection recovery and pending-operation guards.
- [x] Add recovery, compatibility, cutover, notification-readiness and ownership regression cases; observe the review-specific failures before their fixes.
- [x] Run the focused suite and relevant previous financial/subscription tests locally; inspect results for skips. All eleven new subscription functions passed. The broader run's cleanup failures/interrupted renewal were covered by a green ten-function focused rerun, retaining the failed-run history.
- [x] Rebuild only the owned local backend, use a new isolated review app/customer/plan, and visibly demonstrate one subscription and first invoice after repeated submit/retry in the inbuilt browser.
- [x] Verify protected original fixture data remains unchanged; obtain one independent correctness review.
- [x] Commit only this fix as GorillaGigabytes after the staged scope/check gate. Do not push or trigger CI.

## Evidence and state

Initial source inspection: the legacy path uses a new UUID per request and directly issues its first invoice, irrespective of the operation key. The upgraded path already journals keyed creation.

RED observed before implementation: the local HTTP assertion replayed the exact same keyed trial-creation request in isolated app `4681393d-fd64-5c85-aaa5-60f669ccb1e4`. It returned IDs `c6b0b430-a97f-4bca-8445-a43c0abe6c0b` and `929273ca-f9e8-44fb-82ca-8ee87f943004`; the original-ID assertion failed. Both records are retained. The Go regression runner had not started its tests after several minutes; it was stopped before source edits to avoid testing a changing source tree. It is not counted as a completed RED run.

Production growth baseline, registrations, active users and revenue remain unverified. Local fixture users are excluded; this repair is engineering work, not evidence of production growth.

GREEN runtime acceptance: identical keyed POSTs returned `bb0d68f9-743f-5c58-b26d-eaedff795b16` twice and exactly one first invoice. The visible inbuilt browser showed one verified plan subscription and `INV-000001`; the two pre-fix trials remained untouched. Refresh and fresh navigation retained the counts. Desktop/mobile/tablet walkthrough completed; temporary viewport sizing reset. Protected-data checks passed. Detailed verification history, including the interrupted broad run and successful focused rerun, remains in `docs/reviews/2026-11-30-subscription-retry-feedback.md`.
