package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"go.uber.org/zap"
)

func TestWorkflowDigestDoesNotReportSuccessfulNoopWithoutStorage(t *testing.T) {
	exec, wf, _ := workflowDigestInputs("one")
	exec.StepResults = map[string]workflow.StepResult{}
	r := &workflowDigestEngineRepo{executions: map[string]*workflow.WorkflowExecution{exec.ID: exec}, definition: wf}
	q := &fakeWorkflowQueue{}
	e := &Engine{workflowRepo: r, wfQueue: q, logger: zap.NewNop()}
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: exec.ID, StepID: "digest"}, zap.NewNop())
	stored, err := r.GetExecution(context.Background(), exec.ID)
	require.NoError(t, err)
	require.Equal(t, workflow.ExecStatusFailed, stored.Status, "a Digest without durable storage cannot report aggregation success")
	require.Empty(t, q.main, "a Digest placeholder must not admit the following channel")
}

type workflowDigestEngineRepo struct {
	workflow.Repository
	mu                  sync.Mutex
	executions          map[string]*workflow.WorkflowExecution
	definition          *workflow.Workflow
	alternateDefinition *workflow.Workflow
	failOnce            bool
	cancelBeforeWriteID string
	failWorkflow        bool
	budgetEnabled       bool
	readBudget          int
}

func digestClone[T any](value T) T {
	var out T
	raw, _ := json.Marshal(value)
	_ = json.Unmarshal(raw, &out)
	return out
}
func (r *workflowDigestEngineRepo) GetExecution(_ context.Context, id string) (*workflow.WorkflowExecution, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.budgetEnabled {
		if r.readBudget <= 0 {
			return nil, errors.New("synthetic bounded read budget exhausted")
		}
		r.readBudget--
	}

	value := r.executions[id]
	if value == nil {
		return nil, errors.New("missing execution")
	}
	return digestClone(value), nil
}
func (r *workflowDigestEngineRepo) GetWorkflow(_ context.Context, id string) (*workflow.Workflow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.alternateDefinition != nil && r.alternateDefinition.ID == id {
		return digestClone(r.alternateDefinition), nil
	}
	if r.failWorkflow {
		return nil, errors.New("workflow unavailable")
	}

	return digestClone(r.definition), nil
}
func (r *workflowDigestEngineRepo) UpdateExecution(_ context.Context, value *workflow.WorkflowExecution) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.executions[value.ID] = digestClone(value)
	return nil
}
func (r *workflowDigestEngineRepo) UpdateExecutionIfCurrent(_ context.Context, expected, replacement *workflow.WorkflowExecution) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancelBeforeWriteID == expected.ID {
		r.cancelBeforeWriteID = ""
		r.executions[expected.ID].Status = workflow.ExecStatusCancelled
		return false, nil
	}
	if r.failOnce {
		r.failOnce = false
		return false, errors.New("synthetic repository outage")
	}
	if !reflect.DeepEqual(digestClone(expected), r.executions[expected.ID]) {
		return false, nil
	}
	r.executions[replacement.ID] = digestClone(replacement)
	return true, nil
}
func (r *workflowDigestEngineRepo) setStatus(id string, status workflow.ExecutionStatus) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.executions[id].Status = status
}

type workflowDigestSends struct {
	notification.Service
	mu       sync.Mutex
	requests []notification.SendRequest
}

func (s *workflowDigestSends) Send(_ context.Context, req notification.SendRequest) (*notification.Notification, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, digestClone(req))
	return &notification.Notification{NotificationID: uuid.NewString()}, nil
}
func workflowDigestEngineFixture(t *testing.T, cap int, terminal bool) (*Engine, *workflowDigestEngineRepo, *workflowDigestSends, *workflowDigestStore, context.Context) {
	store, client, ctx := workflowDigestStoreFixture(t)
	_, wf, _ := workflowDigestInputs("unused")
	wf.Steps[0].Config.MaxBatch = cap
	if terminal {
		wf.Steps = wf.Steps[:1]
	}
	repo := &workflowDigestEngineRepo{executions: map[string]*workflow.WorkflowExecution{}, definition: wf}
	sends := &workflowDigestSends{}
	engine := &Engine{workflowRepo: repo, notifService: sends, wfQueue: queue.NewRedisQueue(client, zap.NewNop()), redisClient: client, logger: zap.NewNop()}
	return engine, repo, sends, store, ctx
}
func workflowDigestAdmit(t *testing.T, e *Engine, r *workflowDigestEngineRepo, ctx context.Context, id, user, group string) {
	t.Helper()
	exec, _, _ := workflowDigestInputs(id)
	exec.UserID = user
	exec.Payload["project"] = group
	exec.Payload["title"] = id
	exec.StepResults = map[string]workflow.StepResult{}
	r.mu.Lock()
	r.executions[id] = digestClone(exec)
	r.mu.Unlock()
	e.executeStep(ctx, &queue.WorkflowQueueItem{ExecutionID: id, StepID: "digest"}, zap.NewNop())
	stored, err := r.GetExecution(ctx, id)
	require.NoError(t, err)
	require.Equal(t, workflow.ExecStatusRunning, stored.Status)
	require.Equal(t, workflow.StepStatusRunning, stored.StepResults["digest"].Status)
}
func workflowDigestConsume(t *testing.T, e *Engine, store *workflowDigestStore, ctx context.Context) int {
	t.Helper()
	count := 0
	for {
		raw, err := store.client.LPop(ctx, "frn:queue:workflow").Result()
		if err != nil {
			break
		}
		var item queue.WorkflowQueueItem
		require.NoError(t, json.Unmarshal([]byte(raw), &item))
		e.executeStep(ctx, &item, zap.NewNop())
		count++
		require.Less(t, count, 20, "queue must settle")
	}
	return count
}
func TestWorkflowDigestEngineWaitsThenContinuesOneAggregate(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
	workflowDigestAdmit(t, e, r, ctx, "one", "user", "group")
	workflowDigestAdmit(t, e, r, ctx, "two", "user", "group")
	require.EqualValues(t, 0, store.client.LLen(ctx, "frn:queue:workflow").Val())
	e.processWorkflowDigestsOnce(ctx, time.Now())
	require.EqualValues(t, 0, store.client.LLen(ctx, "frn:queue:workflow").Val())
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
	require.EqualValues(t, 1, store.client.LLen(ctx, "frn:queue:workflow").Val())
	require.Equal(t, 1, workflowDigestConsume(t, e, store, ctx))
	require.Len(t, sends.requests, 1)
	req := sends.requests[0]
	require.Equal(t, float64(2), req.Data["event_count"])
	require.Len(t, req.Data["events"], 2)
	require.Equal(t, "group", req.Data["project"])
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(time.Minute))
	for _, id := range []string{"one", "two"} {
		exec, err := r.GetExecution(ctx, id)
		require.NoError(t, err)
		require.Equal(t, workflow.ExecStatusCompleted, exec.Status)
		require.Equal(t, 2, exec.StepResults["digest"].DigestCount)
		require.Equal(t, "one", exec.StepResults["digest"].DigestExecutionID)
	}
	require.EqualValues(t, 0, store.client.LLen(ctx, "frn:queue:workflow").Val())
}
func TestWorkflowDigestEngineCapRetainsEveryEvent(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 2, false)
	for _, id := range []string{"one", "two", "three"} {
		workflowDigestAdmit(t, e, r, ctx, id, "user", "group")
	}
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
	require.Equal(t, 2, workflowDigestConsume(t, e, store, ctx))
	require.Len(t, sends.requests, 2)
	require.Equal(t, float64(2), sends.requests[0].Data["event_count"])
	require.Equal(t, float64(1), sends.requests[1].Data["event_count"])
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(time.Minute))
	for _, id := range []string{"one", "two", "three"} {
		exec, err := r.GetExecution(ctx, id)
		require.NoError(t, err)
		require.Equal(t, workflow.ExecStatusCompleted, exec.Status)
	}
}
func TestWorkflowDigestEngineCancellationAndTerminalDigest(t *testing.T) {
	for _, kind := range []string{"first cancelled", "all cancelled", "terminal"} {
		t.Run(kind, func(t *testing.T) {
			e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, kind == "terminal")
			workflowDigestAdmit(t, e, r, ctx, "one", "user", "group")
			workflowDigestAdmit(t, e, r, ctx, "two", "user", "group")
			if kind != "terminal" {
				r.setStatus("one", workflow.ExecStatusCancelled)
			}
			if kind == "all cancelled" {
				r.setStatus("two", workflow.ExecStatusCancelled)
			}
			e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
			workflowDigestConsume(t, e, store, ctx)
			e.processWorkflowDigestsOnce(ctx, time.Now().Add(time.Minute))
			if kind == "first cancelled" {
				require.Len(t, sends.requests, 1)
				require.Equal(t, float64(1), sends.requests[0].Data["event_count"])
				first, _ := r.GetExecution(ctx, "one")
				require.Equal(t, workflow.ExecStatusCancelled, first.Status)
			} else {
				require.Empty(t, sends.requests)
			}
			second, _ := r.GetExecution(ctx, "two")
			want := workflow.ExecStatusCompleted
			if kind == "all cancelled" {
				want = workflow.ExecStatusCancelled
			}
			require.Equal(t, want, second.Status)
		})
	}
}
func TestWorkflowDigestEngineSeparatesSubscriberAndGroupingValue(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
	workflowDigestAdmit(t, e, r, ctx, "one", "first", "group")
	workflowDigestAdmit(t, e, r, ctx, "two", "second", "group")
	workflowDigestAdmit(t, e, r, ctx, "three", "first", "other")
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
	require.Equal(t, 3, workflowDigestConsume(t, e, store, ctx))
	require.Len(t, sends.requests, 3)
	for _, req := range sends.requests {
		require.Equal(t, float64(1), req.Data["event_count"])
	}
}
func TestWorkflowDigestEngineDefinitionChangeFailsWithoutDispatch(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
	workflowDigestAdmit(t, e, r, ctx, "one", "user", "group")
	r.mu.Lock()
	r.definition.Version++
	r.definition.Steps[1].Config.TemplateID = "changed"
	r.mu.Unlock()
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
	require.Equal(t, 0, workflowDigestConsume(t, e, store, ctx))
	require.Empty(t, sends.requests)
	exec, _ := r.GetExecution(ctx, "one")
	require.Equal(t, workflow.ExecStatusFailed, exec.Status)
	require.NotEmpty(t, exec.StepResults["digest"].Error)
}
func TestWorkflowDigestEngineRetriesUnfinishedRepositoryPreparation(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
	workflowDigestAdmit(t, e, r, ctx, "one", "user", "group")
	r.mu.Lock()
	r.failOnce = true
	r.mu.Unlock()
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
	require.EqualValues(t, 0, store.client.LLen(ctx, "frn:queue:workflow").Val())
	due, err := store.due(ctx, time.Now().Add(time.Minute), 50)
	require.NoError(t, err)
	require.Len(t, due, 1)
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(12*time.Second))
	require.Equal(t, 1, workflowDigestConsume(t, e, store, ctx))
	require.Len(t, sends.requests, 1)
}

type workflowDigestFaultQueue struct {
	queue.WorkflowQueue
	handoff             queue.WorkflowHandoffQueue
	failBefore, loseAck bool
}

func (q *workflowDigestFaultQueue) CommitWorkflowHandoff(ctx context.Context, h queue.WorkflowHandoff) (string, error) {
	if q.failBefore {
		q.failBefore = false
		return "", errors.New("synthetic enqueue unavailable before admission")
	}
	receipt, err := q.handoff.CommitWorkflowHandoff(ctx, h)
	if err == nil && q.loseAck {
		q.loseAck = false
		return "", errors.New("synthetic lost acknowledgement after atomic admission")
	}
	return receipt, err
}
func TestWorkflowDigestEngineRecoveryAndUncertainQueueAdmission(t *testing.T) {
	for _, kind := range []string{"before admission", "lost acknowledgement", "lost dequeue"} {
		t.Run(kind, func(t *testing.T) {
			e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
			workflowDigestAdmit(t, e, r, ctx, "one", "user", "group")
			workflowDigestAdmit(t, e, r, ctx, "two", "user", "group")
			faults := &workflowDigestFaultQueue{WorkflowQueue: e.wfQueue, handoff: e.wfQueue.(queue.WorkflowHandoffQueue), failBefore: kind == "before admission", loseAck: kind == "lost acknowledgement"}
			e.wfQueue = faults
			e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
			leader, _ := r.GetExecution(ctx, "one")
			require.Equal(t, "digest", leader.CurrentStepID, "preparation must not expose the next step to ordinary recovery")
			if kind == "before admission" {
				require.EqualValues(t, 0, store.client.LLen(ctx, "frn:queue:workflow").Val())
				e.executeStep(ctx, &queue.WorkflowQueueItem{ExecutionID: "one", StepID: "email"}, zap.NewNop())
				require.Empty(t, sends.requests, "ordinary recovery cannot bypass a receipt")
				e.executeStep(ctx, &queue.WorkflowQueueItem{ExecutionID: "one", StepID: "digest"}, zap.NewNop())
				require.Empty(t, sends.requests)
			}
			restarted := &Engine{workflowRepo: r, notifService: sends, wfQueue: faults, redisClient: e.redisClient, logger: zap.NewNop()}
			if kind == "lost dequeue" {
				raw, err := store.client.LPop(ctx, "frn:queue:workflow").Result()
				require.NoError(t, err)
				var stale queue.WorkflowQueueItem
				require.NoError(t, json.Unmarshal([]byte(raw), &stale))
				restarted.executeStep(ctx, &queue.WorkflowQueueItem{ExecutionID: "one", StepID: "digest"}, zap.NewNop())
				restarted.executeStep(ctx, &stale, zap.NewNop())
				require.Len(t, sends.requests, 1)
			} else {
				restarted.processWorkflowDigestsOnce(ctx, time.Now().Add(12*time.Second))
				require.EqualValues(t, 1, store.client.LLen(ctx, "frn:queue:workflow").Val())
				require.Equal(t, 1, workflowDigestConsume(t, restarted, store, ctx))
				require.Len(t, sends.requests, 1)
			}
			restarted.processWorkflowDigestsOnce(ctx, time.Now().Add(time.Minute))
			for _, id := range []string{"one", "two"} {
				exec, _ := r.GetExecution(ctx, id)
				require.Equal(t, workflow.ExecStatusCompleted, exec.Status)
			}
		})
	}
}
func TestWorkflowDigestEngineCancellationCannotBeOverwrittenByPreparation(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
	workflowDigestAdmit(t, e, r, ctx, "one", "user", "group")
	r.mu.Lock()
	r.cancelBeforeWriteID = "one"
	r.mu.Unlock()
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(12*time.Second))
	require.Equal(t, 0, workflowDigestConsume(t, e, store, ctx))
	require.Empty(t, sends.requests)
	exec, _ := r.GetExecution(ctx, "one")
	require.Equal(t, workflow.ExecStatusCancelled, exec.Status)
}
func TestWorkflowDigestEngineReassignsUnadmittedCancelledLeaderWithFrozenEvents(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
	workflowDigestAdmit(t, e, r, ctx, "one", "user", "group")
	workflowDigestAdmit(t, e, r, ctx, "two", "user", "group")
	faults := &workflowDigestFaultQueue{WorkflowQueue: e.wfQueue, handoff: e.wfQueue.(queue.WorkflowHandoffQueue), failBefore: true}
	e.wfQueue = faults
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
	first, _ := r.GetExecution(ctx, "one")
	require.NotNil(t, first.DigestContinuation)
	oldAttempt := first.DigestContinuation.AttemptID
	r.setStatus("one", workflow.ExecStatusCancelled)
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(12*time.Second))
	second, _ := r.GetExecution(ctx, "two")
	require.NotNil(t, second.DigestContinuation)
	require.NotEqual(t, oldAttempt, second.DigestContinuation.AttemptID)
	require.Equal(t, 1, workflowDigestConsume(t, e, store, ctx))
	require.Len(t, sends.requests, 1)
	require.Equal(t, float64(2), sends.requests[0].Data["event_count"], "membership frozen before cancellation must remain immutable")
}

func TestWorkflowDigestReviewDefinitionChangeDuringPreparedRetry(t *testing.T) {
	for _, terminal := range []bool{false, true} {
		t.Run(fmt.Sprint(terminal), func(t *testing.T) {
			e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, terminal)
			workflowDigestAdmit(t, e, r, ctx, "one", "user", "group")
			workflowDigestAdmit(t, e, r, ctx, "two", "user", "group")
			faults := &workflowDigestFaultQueue{WorkflowQueue: e.wfQueue, handoff: e.wfQueue.(queue.WorkflowHandoffQueue), failBefore: true}
			e.wfQueue = faults
			e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
			r.mu.Lock()
			r.definition.Version++
			r.mu.Unlock()
			e.processWorkflowDigestsOnce(ctx, time.Now().Add(12*time.Second))
			require.Equal(t, 0, workflowDigestConsume(t, e, store, ctx))
			require.Empty(t, sends.requests)
			for _, id := range []string{"one", "two"} {
				exec, _ := r.GetExecution(ctx, id)
				require.Equal(t, workflow.ExecStatusFailed, exec.Status)
			}
		})
	}
}
func TestWorkflowDigestReviewFrozenPayloadSurvivesLeaderReplacement(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
	workflowDigestAdmit(t, e, r, ctx, "first", "user", "group")
	workflowDigestAdmit(t, e, r, ctx, "second", "user", "group")
	faults := &workflowDigestFaultQueue{WorkflowQueue: e.wfQueue, handoff: e.wfQueue.(queue.WorkflowHandoffQueue), failBefore: true}
	e.wfQueue = faults
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(11*time.Second))
	r.setStatus("first", workflow.ExecStatusCancelled)
	e.processWorkflowDigestsOnce(ctx, time.Now().Add(12*time.Second))
	workflowDigestConsume(t, e, store, ctx)
	require.Len(t, sends.requests, 1)
	require.Equal(t, "first", sends.requests[0].Data["title"], "frozen top-level fields cannot drift to the replacement leader")
}
func TestWorkflowDigestReviewBlockedGroupsDoNotStarveHealthyGroup(t *testing.T) {
	e, r, sends, store, ctx := workflowDigestEngineFixture(t, 0, false)
	for i := 0; i < 50; i++ {
		id := fmt.Sprint(i)
		workflowDigestAdmit(t, e, r, ctx, id, "blocked-"+id, "group")
	}
	healthy, wf, _ := workflowDigestInputs("healthy")
	wf.ID = "healthy-workflow"
	healthy.WorkflowID = wf.ID
	healthy.UserID = "healthy-user"
	healthy.StepResults = map[string]workflow.StepResult{}
	r.mu.Lock()
	r.alternateDefinition = wf
	r.executions[healthy.ID] = healthy
	r.mu.Unlock()
	e.executeStep(ctx, &queue.WorkflowQueueItem{ExecutionID: healthy.ID, StepID: "digest"}, zap.NewNop())
	now := time.Now().Add(11 * time.Second)
	r.mu.Lock()
	r.failWorkflow = true
	r.mu.Unlock()
	e.processWorkflowDigestsOnce(ctx, now)
	e.processWorkflowDigestsOnce(ctx, now.Add(100*time.Millisecond))
	require.EqualValues(t, 1, store.client.LLen(ctx, "frn:queue:workflow").Val(), "blocked earlier groups cannot monopolize due polling")
	workflowDigestConsume(t, e, store, ctx)
	require.Len(t, sends.requests, 1)
	require.Equal(t, "healthy-user", sends.requests[0].UserID)
}

func TestWorkflowDigestReviewBoundedRetriesResumeUnfinishedWork(t *testing.T) {
	for _, cap := range []int{0, 1} {
		t.Run(fmt.Sprint(cap), func(t *testing.T) {
			e, r, sends, store, ctx := workflowDigestEngineFixture(t, cap, false)
			for i := 0; i < 8; i++ {
				workflowDigestAdmit(t, e, r, ctx, fmt.Sprint(i), "user", "group")
			}
			now := time.Now().Add(11 * time.Second)
			for retry := 0; retry < 40; retry++ {
				r.mu.Lock()
				r.budgetEnabled = true
				r.readBudget = 3
				r.mu.Unlock()
				e.processWorkflowDigestsOnce(ctx, now.Add(time.Duration(retry)*time.Second))
				r.mu.Lock()
				r.budgetEnabled = false
				r.mu.Unlock()
				workflowDigestConsume(t, e, store, ctx)
				due, err := store.due(ctx, now.Add(time.Hour), 100)
				require.NoError(t, err)
				if len(due) == 0 {
					break
				}
			}
			due, err := store.due(ctx, now.Add(time.Hour), 100)
			require.NoError(t, err)
			require.Empty(t, due, "each bounded attempt must progress beyond completed prefixes")
			want := 1
			if cap == 1 {
				want = 8
			}
			require.Len(t, sends.requests, want)
		})
	}
}
