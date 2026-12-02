# Workflow Digest aggregation

Status: user explicitly chose implementation before release on 2026-12-02. Existing session authorizes native execution without repeated design permission. This document records engineering choices against documents/IMPLEMENTATION_PLAN.md sections3.1.4/3.2 and the current builder. Local branch only; no push, production or external paid delivery.

## Result and existing contract

A Digest step waits for its configured positive window, collects workflow-trigger payloads for one subscriber/group, then continues the existing workflow once per batch. A following channel step uses the normal notification service and configured template. It must no longer report immediate successful aggregation with count0. Standalone Digest Rules stay separate.

Preserve digest_key, window, max_batch, existing step IDs/branches, saved definitions and legacy execution reads. max_batch0 means unlimited; a positive cap splits a sealed window into chunks, including the final remainder. Invalid empty key/window, nonpositive window or negative cap fails before registration and must not dispatch. No default-hour fallback.

Digest key is the configured group name, optionally partitioned by the exact top-level payload value of that name (matching the original field/group intent). Missing value forms one group for that key. Values use canonical JSON, avoiding delimiter collisions. No dotted-path interpretation is introduced. Document this clearly in the existing builder help and API guide.

## Approaches and engineering ruling

1. Reuse standalone notification DigestManager. Rejected: its inputs are already-created notifications and rule/template configuration, whereas workflow inputs are executions and the delivery template belongs to the following step. Reusing it would create fake intermediate notification receipts or change the saved workflow contract.
2. One independent timer per execution. Rejected: timers alone cannot coordinate one aggregate continuation, cancellation, caps, late arrivals and worker recovery.
3. Dedicated Redis workflow accumulator coordinated by Engine (chosen): use the existing Redis/worker lifecycle and normal workflow continuation; keep durable registration, sealed batch plans and handoff receipts in a separate namespace. No new service/dependency/customer navigation.

These are implementer decisions under the user's instruction to continue, not claims that the user selected internal architecture.

## Grouping, window and durability

Scope includes application, normalized environment, workflow ID, version/definition fingerprint, Digest step ID, subscriber ID, configured key and canonical grouping value. Hash structured scope rather than concatenating customer-controlled delimiters. Definitions with different continuation graphs must never coalesce.

Register each execution/step at most once atomically in Redis. The first member starts the deadline. Retries/recovery reuse that registration and never reset the window. Keep payloads and membership IDs until durable handoff and history updates finish. Identical payloads from distinct executions count separately. Registering after sealing creates a fresh generation/window even if the previous flush is still finishing.

Use Lua for register/seal transitions. A dedicated due index lets a new worker recover pending groups without relying on a particular member remaining Running. Poll using the Engine's existing start/shutdown discipline. Serialize flush ownership using a token-based renewable Redis lease; verify ownership before progress mutations and atomic queue handoff. Bound I/O and batch processing so an expired lease cannot silently write another owner's progress.

Persistence has the same configured Redis durability as the existing workflow queue; Redis data loss is not a supported exactly-once guarantee. Do not delete pending state on transient Redis/repository/queue errors. Successful receipt retirement may expire after a documented retention period, but unfinished groups and execution registrations must remain recoverable.

## Flush, continuation and history

At the deadline atomically seal membership and detach the open bucket. Load and verify each execution's app/environment/workflow/subscriber and current Digest step. Exclude cancelled/failed/otherwise terminal contributions when freezing a chunk for admission. Do not mutate those executions or any historical fixture. A cancelled first member must not strand the group; choose the first remaining admitted member as leader.

Persist a deterministic sealed chunk plan before scheduling any continuation. Each chunk has a stable ID, ordered execution IDs, leader, original event payloads, count and continuation step. Every original accepted payload appears in exactly one planned chunk or an explicitly cancelled/rejected contribution; never discard overflow.

The aggregate payload is frozen from its first planned event, independent of later leader replacement, plus events, event_count, digest_group and compatible Events/Count/FirstEvent/LastEvent aliases. Preserve each complete original payload inside events. Existing top-level template variables remain available. Record DigestCount and optional shared execution/batch references on the Digest result so contributing histories identify the continuing execution. New history fields are optional and old records remain readable; refresh local API and worker together if serialization fields are added, so Cancel/Get/Update preserve them.

Persist leader continuation state before enqueue. Add an optional queue capability for atomic enqueue-with-receipt under a stable chunk token, using the same queue Redis client and private queue key. On ambiguous acknowledgement, retry that operation with the same token. Do not bypass queue abstraction or duplicate RPUSH in the orchestrator. Followers become Completed after the durable handoff, with their Digest result completed and linked to the leader. This means aggregation completed; delivery status belongs to the leader's subsequent channel result/notification. A terminal Digest completes all members without sending.

Cancellation policy: the last execution-state validation immediately before freezing a chunk is its membership cutoff. Cancellations observed there are excluded. Frozen payloads/counts become immutable; later cancellations do not retract already-aggregated events. A leader cancelled before handoff cannot be overwritten or queued as Running. Abandon its unhanded-off attempt and select another active member using a NEW attempt/receipt token with the SAME frozen payload/count. If no active member remains, retire the chunk without dispatch and retain its cancelled disposition. Normal execution cancellation still prevents a cancelled leader's queued step from running. Cancellation concurrent with the cutoff is ordered by the conditional execution transition, not a claim of a transaction across Redis/Elasticsearch/provider delivery. The UI/API help must state the collection-window cutoff.

Transient storage/queue errors retain the plan and retry only unfinished progress. A completed handoff is not repeated. Channel admission/delivery failures use the existing workflow error behavior and remain visible in the leader timeline; followers do not pretend to have individual Sent notifications. Generic user errors, detailed private logs.

Definitions: registration fingerprints the original graph/config. If the definition changes before handoff, fail the affected pending Digest contribution explicitly and retain evidence; do not silently resume against changed steps or mix versions. Historical definitions remain unchanged. A later feature may add general execution snapshots; this repair does not promise snapshot semantics for all legacy workflow step types.

## Acceptance and validation

- RED on real Engine: Digest must wait and not enqueue a following channel immediately.
- Invalid config produces a recorded failure/no registration/send; valid legacy non-Digest workflows unchanged.
- Actual isolated Redis: two executions/same user/key/window produce one continuation with two exact payloads; duplicate registration remains two; distinct equal payload executions count separately.
- Isolation across app/environment/workflow/version/step/user/group value, including delimiters and missing group value.
- Positive cap2 with3 events yields2+1 with no dropped IDs; cap0 is unlimited.
- Early retry preserves deadline; late arrival during sealed flush starts another window; worker recreation resumes persisted due groups.
- Cancelled first/all members, transient repository failure, transient queue failure, ambiguous enqueue acknowledgement and retry after first successful chunk. No completed receipt replay.
- Definition change before handoff fails safely and dispatches nothing from the changed graph.
- History references/counts persisted and accessible with existing tenant-scoped endpoints; old documents and normal workflow execution still read/cancel correctly.
- Normal local Mailpit delivery with an owned summary template: one summary for2 events; cap2 produces2+1 summaries; separate subscriber/groups remain separate. Exclusive intents and before/after snapshots; deactivate retained fixtures.
- Existing builder edit/save/reload, validation/help/history at390/768/1440 and keyboard. No global theme/navigation redesign. Document exact pending integration or unavailable race checks.

## Non-goals and release limits

No paid SMS, live Slack/Discord or WhatsApp testing; no new cron workflow Digest contract, no global environment repair, no changes to standalone Digest policy, no broad claim of exactly-once provider delivery. Full Workflow tab sign-off still depends on the remaining control/security/device cases in the smoke plan. Growth counts unchanged/unknown; local fixtures excluded.

## Builder-check resolutions (2026-12-02)

1. **Recovery cannot bypass handoff.** Add optional execution `digest_continuation` containing group_id, batch_id, attempt_id, digest_step_id and leader_id, stored with prepared leader state. A prepared leader's CurrentStepID stays at the Digest step until handoff is accepted. Ordinary recovery requeues its Digest step; Digest entry resumes the existing coordinator registration instead of re-registering or calling advanceToNext. The atomic queue method stores the authoritative attempt receipt and enqueues the actual continuation item together. The queue consumer checks the receipt before permitting that prepared continuation and performs a conditional promotion to its next step. Thus a crash before enqueue leaves a recoverable Digest wait, while ambiguous enqueue can be reconciled by the receipt. Recovery after accepted enqueue may recreate work via existing at-least-once recovery; completed-step/current-step guards must reject stale duplicate Digest continuation items. This is not exactly-once channel/provider admission across arbitrary worker crashes.

2. **History writes must not overwrite cancellation.** Add an optional repository capability `UpdateExecutionIfCurrent(ctx, expected, replacement *workflow.WorkflowExecution) (bool, error)`. The concrete Elasticsearch implementation reads current source+sequence/primary term, compares expected execution state, then updates with if_seq_no/if_primary_term; conflict returns false. All Digest transitions use it, refuse a changed scope/status/current step/token, and retry from a fresh record. CancelExecution uses the same capability with bounded conflict retries (retain existing fallback for legacy non-Digest repository implementations; Digest coordinator requires capability). Do not apply unconditional UpdateExecution to a previously read Digest contribution. Compare-and-set protects execution ownership of a transition; Redis lease alone is not an Elasticsearch fencing token. Stale owners cannot change a new token or resurrect terminal executions; only the queue Lua handoff under the current Redis lease can admit work. A repository write completing after lease expiry remains harmless preparation bound to its immutable attempt; it cannot admit a notification by itself.

3. **Immutable attempts and cancellation.** Each sealed chunk has immutable ordered event payloads and count. A prepared handoff attempt has immutable leader+next-step+payload hash and stable receipt token. Before an attempt exists, cancelled members are removed and chunk sizes/counts recomputed. After freeze, membership/count do not change. A cancelled leader before accepted handoff causes a new attempt token/leader over the same frozen events; never reuse a token for different contents. Atomic enqueue verifies lease ownership, checks existing receipt equality, then writes receipt+RPUSH. If its acknowledgement is uncertain, FIRST query/retry the same attempt; never elect a different leader until non-admission is proven. Once any attempt is admitted, later attempts for that chunk are forbidden by an atomic chunk-admission receipt. Followers are conditionally completed only after that chunk receipt exists. Terminal digest chunks use a durable no-dispatch receipt instead of a queue item.

Review focus additions: ordinary recovery between preparation/handoff, cancellation racing preparation, expired flush ownership, and ambiguous enqueue before attempted leader replacement all need actual regression tests, not only mocks of successful paths.
