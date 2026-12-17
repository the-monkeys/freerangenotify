# Workflow Digest Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use superpowers:executing-plans for the user's approved native continuous workflow. No agent per task. A fresh whole-feature review follows implementation.

**Goal:** Replace the successful no-op Digest step with recoverable, tenant-scoped window aggregation and normal workflow delivery.

**Architecture:** Engine delegates Digest waiting/flush to a Redis coordinator. Atomic registration, sealing and queue receipts preserve progress; conditional Elasticsearch execution transitions protect cancellation. Existing channel delivery and optional backwards-compatible history fields are retained.

**Tech Stack:** Existing Go1.26, go-redis/v8, Elasticsearch/v8, Lua, React/TypeScript, local isolated Redis/Mailpit, inbuilt browser.

**Spec:** ../specs/2026-12-02-workflow-digest-design.md, including the three builder-check resolutions. The user chose implementation before release and instructed continuous local execution. Internal implementation choices are recorded as rulings; no repeated scope approval.

## Global constraints

- Existing codex/business-billing-end-to-end branch, local commits only; no push/PR/CI/production/paid or external webhook sends.
- Preserve all original data, unrelated dirty/staged work, step IDs/branches, legacy records/enums and current layout.
- API12/worker14 and workflow-read-condition-phase01-cleanup-after.json72notifications/67mail/5inactive workflows/7terminal executions are the starting runtime/baseline. Never replay completed exclusive fixtures.
- One heavy build at a time. Actual isolated Redis tests required separately from short-suite skips. No unsupported exactly-once provider promise.
- User copy uses neutral SMS terms and plain punctuation. Full Environments/WhatsApp remain deferred.

## Review focus

- Recovery while leader is prepared but not admitted: cannot bypass a queue receipt (Task4).
- Cancel racing a stale repository write: terminal status cannot be resurrected (Task1/4).
- Lost enqueue acknowledgement: one immutable attempt/chunk admission; no new leader until resolved (Task2/3/4).
- Late arrivals during a capped flush: new generation, final remainder preserved (Task3/4).
- Changed definition while waiting: explicit failure/no dispatch through changed graph (Task4).

## Task1: conditional execution transitions

Files: internal/domain/workflow/repository.go (optional ExecutionTransitionRepository interface), internal/infrastructure/repository/workflow_execution_transition.go (new), workflow_execution_transition_test.go (new), internal/usecases/services/workflow_service_impl.go and focused cancellation tests.

Interface: UpdateExecutionIfCurrent(ctx context.Context, expected, replacement *workflow.WorkflowExecution) (bool,error). Do not extend the mandatory Repository interface. Concrete implementation reads source with seq_no/primary_term, compares deserialized current with expected, and writes with both optimistic-concurrency parameters. Conflict/no-longer-current is false,nil; malformed/scope-changing input is an error. Preserve unknown source fields by document update. Refresh behavior unchanged. Replacement UpdatedAt assigned by implementation only after validating expected; caller input must not be mutated on failure. Cancel uses this capability with3 bounded fresh-read retries, preserving ownership/state checks and legacy optional-interface fallback.

- [x] RED transport tests: stale status never writes; update has exact seq/term;409 returns false; source scope cannot change; transport errors propagate.
- [x] Implement and GREEN actual repository transport plus existing history regressions.
- [x] RED service cancellation conflict retries fresh state, foreign execution denied, completed/Cancelled not overwritten; implement and GREEN.
- [x] Commit this independently verified concurrency fix with its evidence, without claiming full Digest functionality.

## Task2: atomic workflow handoff capability

Files: internal/infrastructure/queue/workflow_queue.go, workflow_handoff.go (new), workflow_handoff_test.go (new).

Optional interface WorkflowHandoffQueue exposes CommitWorkflowHandoff(ctx context.Context, handoff WorkflowHandoff) (string,error). WorkflowHandoff includes ReceiptKey, ReceiptValue (immutable JSON including attempt/leader/step/payload hash), LeaseKey, LeaseToken and optional Item *WorkflowQueueItem. Lua verifies current lease token, returns an existing chunk receipt unchanged, or writes the receipt and RPUSHes item atomically; nil Item records a terminal/no-dispatch receipt. Queue key stays private to queue package. No expiration of unfinished receipt; coordinator expires completed state after7days. Add optional DigestAttemptID field to WorkflowQueueItem for admitted continuation identification, omit for legacy items.

- [x] RED actual isolated Redis: repeated same/competing attempt produces one queue entry; lost-response retry returns existing immutable receipt; wrong/expired lease enqueues nothing; terminal handoff produces no item; legacy queue unchanged.
- [x] Implement Lua/capability and GREEN. No shared workflow queue traffic in test Redis.

## Task3: persistent group coordinator storage

Files: internal/infrastructure/orchestrator/workflow_digest_store.go and workflow_digest_store_test.go (new).

Use private frn:workflow:digest namespace; canonical structured scope hash includes app/env/workflow/definition hash/step/user/key/group value. Store metadata, ordered execution-ID membership and exact original payloads, durable execution-step registration mapping, open-group pointer, due index, sealed chunk plans and progress. Register(ctx,exec,wf,step) returns existing/new group ID+deadline atomically. Seal(ctx,groupID,leaseToken) detaches open pointer iff it still points to this generation, freezes membership once and retains it for retry. New arrivals get a fresh UUID generation. Lease operations use UUID tokens and compare-before-renew/release; any progress mutation verifies lease ownership. Expose deterministic time arguments in private methods for tests rather than long sleeps.

- [x] RED/GREEN: exact two-event membership, duplicate admission idempotency, identical payload separate IDs, all isolation dimensions/delimiters/missing grouping value, deadline unchanged on recovery, late arrivals after seal, cap2 yields2+1, negative/zero duration and negative cap rejection.
- [x] RED/GREEN restart uses a fresh coordinator over same isolated Redis and sees due groups/plans; lease loss cannot admit or retire another owner's group.

## Task4: Engine aggregation and recovery

Files: engine.go, workflow_digest.go and workflow_digest_engine_test.go (new), internal/domain/workflow/models.go (optional continuation/reference fields).

Engine Start launches coordinator poller with existing wg/stop/context shutdown. Digest entry validates configuration, records waiting result using conditional repository capability, registers once and returns without advanceToNext. Nil/unsupported stores fail explicitly without false completion. A stale Digest queue item after a completed step is ignored.

At due time lock/seal group, load verified current definitions/executions and create immutable chunk plans. Before freeze, remove terminal/cancelled contributions and compute cap chunks. Prepared leader stays CurrentStepID=Digest, has optional digest_continuation identifiers, exact aggregate payload (original leader top-level values plus events/event_count/digest_group and Events/Count/FirstEvent/LastEvent aliases), running Digest result. Freeze event count/payload forever; a cancelled unadmitted leader changes attempt/token only, not frozen contents. Use conditional execution updates throughout, with fresh reads on conflicts. Optional StepResult DigestBatchID/DigestExecutionID identify shared result; old records omit them.

Call queue handoff with current lease and stable chunk receipt. Ambiguous errors retain the exact attempt. Existing receipt decides admission before new attempts. Accepted leaders' actual continuation item carries DigestAttemptID; executeStep verifies receipt and conditionally promotes from Digest to next step before normal dispatch. Ordinary recovery requeues the Digest current step; it can reconcile an admitted receipt and requeue the matching continuation after a lost dequeue. Completed/current-step guards ignore stale duplicate Digest items; existing at-least-once channel recovery limitations remain explicit.

After accepted handoff, conditionally complete follower execution/Digest results with count and leader link. Terminal Digest records no-dispatch receipt and completes all admitted members. Retire only finished chunks; retain pending plans/errors across restarts. Definition fingerprint mismatch fails pending members without taking a changed branch. All-cancelled groups retire with no dispatch. Delivery failure belongs to leader's actual channel result; aggregation followers have no individual Sent receipt.

- [x] RED real Engine placeholder test waits/no next channel; implement integration only after Store/Queue primitives GREEN.
- [x] RED/GREEN normal2events→1continuation, capped3→2+1, per-user/group isolation, terminal Digest, cancelled first/all, changed graph, repository/queue error and first-chunk progress, queue lost response, restart at prepare/receipt/follower checkpoints, ordinary recovery cannot bypass receipt, cancellation never resurrected.
- [x] Full orchestrator short and actual isolated Redis suites; meaningful race check where available. Record skipped/unavailable honestly.

## Task5: UI, API documentation and compatibility

Files: existing WorkflowStepEditor.tsx, execution timeline/history, ui/src/types/index.ts, focused existing UI test scripts and relevant operation guide.

- [ ] RED validation for positive Go-compatible windows/nonnegative integer cap, unchanged saved IDs/branches, grouping help and batching references. Use existing duration parser if applicable; no new dependency.
- [ ] Implement readable cutoff/group/template help, optional linked aggregate history, neutral copy. Preserve old step wire fields and current layout.
- [ ] UI focused checks, TypeScript and built Vite exit0; native390/768/1440 labels/keyboard/overflow/save/reload on disposable definition. Existing history/Email/delay/cancel checks remain valid unless code changes their behavior.
- [ ] Add API guide with fields/aliases/scoping/cancellation cutoff/config errors/pagination/at-least-once limits and a concrete SDK-key example without secrets. Review old execution JSON and legacy queue decoding.

## Task6: local end-to-end acceptance and final review

- [ ] Commit verified source feature locally after diff/targeted/broader relevant checks, author GorillaGigabytes. Guard source-pinned API+worker refresh only, mandatory billing-off override and full protection before/after; retain all other services/data.
- [ ] New exclusive fixtures: Digest→Email, owned summary template,2events/window→1 rendered summary; cap2/3events→2+1; separate subscriber/group and cancel cases. Preserve prior72notifications/67mail and all other documents. Do not resend uncertain intent; reconcile IDs/receipts. Deactivate fixtures and quiet-check.
- [ ] Native history and builder matrix, fresh whole-feature review under executing-plans skill; repair material findings with RED/GREEN. No new reviewer per primitive.
- [ ] Reconcile results/resume context/remaining blockers. Full Workflow/core counts change only after all required tab acceptance, not by test or commit count. Growth unknown/unverified unchanged.

Self-review: spec grouping/window/caps/isolation/history/cancellation/recovery/compatibility/device cases each map to tasks above; no additional review-focus gaps intentionally omitted. Exact serializer/transport/helper details remain implementer decisions within these invariants. Execution continues in this session as already requested.

## Native execution ledger

2026-12-02 11:43UTC Task1: repository RED4top/24including cases on missing guarded capability; service RED3top with cancellation races/error handling. Initial GREEN compile caught Elasticsearch SDK uses *int revision parameters, corrected before rerun. Focused repository/service GREEN then combined selected `TestWorkflow|TestDelayed|TestSchedule` in repository/orchestrator/services:33top/75including passed,0fail/0skip. This selection does not run Redis Digest integration cases or full service/repository suites. Optional capability preserves existing Repository implementations; Cancel fallback validated with paused execution and no premutation. No API/runtime/data writes. Source fix checkpoint before later feature runtime refresh; API12/worker14 unchanged. No full Digest or cancellation race live claim yet.

2026-12-02 11:50UTC Task2: missing new handoff API/wire field compiled RED; actual private Redis queue tests GREEN6top/18including with -race (1.114s),20 concurrent identical attempts produce1queue item, existing receipt survives expired lease/competing leader, missing/foreign lease rejected, terminal no-dispatch, wrong queue type checked before receipt write, invalid internal arguments denied, legacy JSON identical. Runtime unchanged. Task3 Store RED missing capability; actual isolated Redis/-race GREEN6top/26including (1.293s): duplicate/identical events,20concurrent admissions, all scope dimensions, restart, first deadline, seal/late arrival, leases, immutable plan and retirement/invalid config. Cap chunking belongs to Task4 Engine (not yet implemented/tested). Task4 actual placeholder RED: no-storage Digest wrongly advances/runs rather than failing; queue primitive/store alone do not fix production engine. e2131d1 source-only guarded cancellation commit, runtime API12/worker14 unchanged.

2026-12-02 whole-feature source review (read-only, fresh reviewer) requires4repairs before activation: P1oldest50blocked groups starve later tenants; P2completed chunk/member prefix rescans can consume every bounded retry; P2frozen-plan retries miss definition changes; P2cancelled-leader replacement changes frozen top-level fields. Reviewer intentionally excludes arbitrary provider exactly-once/crash guarantees, general non-Digest snapshots and Redis data loss beyond configured persistence; those exclusions remain explicit. Current candidate is UNCOMMITTED/not active. Actual corrected persistence-aware placeholder RED uses committed e2131d1 Engine in isolated build, new Engine/store16top/42including GREEN/-race before review. UI16new cases plus existing regressions39GREEN, TS/Vite28.23s exit0. Selected affected Go source86top/177including passes,18top/33integration skips; not full live integration.

Ruling: persist bounded validation/election/follower cursors and settled chunk markers in a lease-protected Redis progress hash, with an eligible-member list during plan construction. Advance progress after each successfully handled member, so a repository timeout repeats at most unfinished work. Original collection deadline stays in metadata; rescore pending due work one second after each attempt with ZADD XX, including failures, so later groups receive polling opportunities. Revalidate definition on every attempt; a changed graph conditionally fails only owned still-waiting Digest members using a resumable failure cursor. Frozen top-level payload comes from the first planned member, independent of delivery leader. These tighten the existing approved invariants rather than changing user scope. RED/GREEN review regressions required before activation; reviewer receives final evidence, no new agent per fix.

2026-12-02 12:20UTC review repair: corrected actual RED4top/8including reproductions, then actual isolated Redis/-race review-green20top/50including passed in2.964s. Fairness uses50persistently unavailable groups and a distinct healthy definition; bounded retries simulate3repository reads per attempt for cap0/1 and eventually settle all8events, covering initial plan construction as well as follower/chunk work. New first-event frozen title test remains first after cancelled-leader replacement. Prepared terminal/nonterminal definition changes both fail pending contributions without dispatch. Candidate still uncommitted/not activated; final broader suite/live/native remain pending. Additional submillisecond deadline check underway.

2026-12-02 12:24UTC final source gate: deadline-red reproduced an early submillisecond seal caused by millisecond score comparison; exact now.Before(metadata.Deadline) check repairs it. Full orchestrator+queue packages with actual private Workflow Digest Redis and -race verified49top/103including passes,4top/9standalone Redis skips (orchestrator2.337s/queue1.059s). No blanket standalone integration/race certification; its earlier local delivery evidence remains separate. Native built UI Step editor at390/768/1440: field widths328.37/517.92/736.34, height43.996, right352.37/730.55/1402.06 and document scroll widths376/754/1426, no overflow. Mobile0s window and cap1.5 keep Add Step disabled;1h30m/cap2 enables it. Tab→Cancel→Enter removes the unsaved step; Back returns list, viewport reset. Cached pre-build asset navigation initially failed to import the old chunk; documented reload loaded current build successfully, no application mutation. Existing application picker still displays its lazy selected-label placeholder (known separate gap).

Ruling: shared delivery execution is shown as a selectable, wrapping reference in the existing timeline instead of a link that would falsely imply an exact execution deep link; API GET by ID remains available. Full history deep-link convenience remains with outstanding Workflow navigation checks. New positive-duration UI/API validation and existing IDs/branches remain compatible. Source baseline observation workflow-digest-before-phase01-snapshot.json12:22:49.970UTC confirms72full notifications/67mail/5inactive Workflows/7terminal executions and prior profiles/templates/files/providers/rules/runtime/foreign app exact. All new feature source pending its own local commit and source-pinned API+worker15 build/activation; live grouping/cap/cancel/device/save/reload acceptance remains required. No full Workflow/release sign-off.

2026-12-02 12:47UTC93be99b committed and API+worker15 activated with guards; live7negative400 +foreign SDK denial matrix passed. Native disposable base save/reload exactversion2/window35s and allIDs/branches preserved. Actual grouping2→1,cap3→2+1,isolation4→2+1+1,cancel2→1 retained all intended events/recipients and7new rendered Mailpit messages. Full prior data/foreign preserved, all8defs inactive/18terminal,79notifications/74mail. Native history introduced one tablet nowrap overlap; scoped paragraph repair24GREEN/TS+build22.41s/native3sizes verified and separately committed. Live process restart acceptance planned next with new exclusive fixtures; no replay. Full Workflow checkpoint remains open.
