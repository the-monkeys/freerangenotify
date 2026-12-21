package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"go.uber.org/zap"
	"testing"
	"time"
)

func delayCompletionFixture(hasNext bool, startedAt *time.Time) (*Engine, *phase5ExecutionRepo, *fakeWorkflowQueue) {
	step := workflow.Step{ID: "delay", Name: "Wait", Type: workflow.StepTypeDelay, Order: 1, Config: workflow.StepConfig{Duration: "1h"}}
	steps := []workflow.Step{step}
	if hasNext {
		steps = append(steps, workflow.Step{ID: "next", Name: "Next", Type: workflow.StepTypeChannel, Order: 2, Config: workflow.StepConfig{Channel: "email", TemplateID: "owned-template"}})
	}
	results := map[string]workflow.StepResult{}
	if startedAt != nil {
		results[step.ID] = workflow.StepResult{StepID: step.ID, Status: workflow.StepStatusRunning, StartedAt: startedAt}
	}
	repo := &phase5ExecutionRepo{execution: &workflow.WorkflowExecution{ID: "owned-execution", WorkflowID: "owned-workflow", AppID: "owned-app", UserID: "owned-user", CurrentStepID: step.ID, Status: workflow.ExecStatusRunning, StepResults: results}, definition: &workflow.Workflow{ID: "owned-workflow", AppID: "owned-app", Status: workflow.WorkflowStatusActive, Steps: steps}}
	q := &fakeWorkflowQueue{}
	return &Engine{workflowRepo: repo, wfQueue: q, logger: zap.NewNop()}, repo, q
}
func TestWorkflowDelayFirstEntrySchedulesSameStep(t *testing.T) {
	e, r, q := delayCompletionFixture(true, nil)
	before := time.Now()
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}, zap.NewNop())
	require.Len(t, q.delayed, 1)
	require.Equal(t, "delay", q.delayed[0].item.StepID, "resume must complete waiting step before dispatching next")
	require.Empty(t, q.main)
	result := r.execution.StepResults["delay"]
	require.Equal(t, workflow.StepStatusRunning, result.Status)
	require.NotNil(t, result.StartedAt)
	require.True(t, q.delayed[0].executeAt.After(before.Add(59*time.Minute)))
	require.True(t, q.delayed[0].executeAt.Before(time.Now().Add(time.Hour+time.Second)))
}
func TestWorkflowDelayElapsedCompletesLastStep(t *testing.T) {
	started := time.Now().Add(-2 * time.Hour)
	e, r, q := delayCompletionFixture(false, &started)
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}, zap.NewNop())
	require.Equal(t, workflow.ExecStatusCompleted, r.execution.Status, "last delay must finish rather than schedule itself forever")
	require.Equal(t, workflow.StepStatusCompleted, r.execution.StepResults["delay"].Status)
	require.Equal(t, &started, r.execution.StepResults["delay"].StartedAt)
	require.NotNil(t, r.execution.StepResults["delay"].CompletedAt)
	require.Empty(t, q.delayed)
	require.Empty(t, q.main)
}
func TestWorkflowDelayElapsedAdvancesAndCompletesTimeline(t *testing.T) {
	started := time.Now().Add(-2 * time.Hour)
	e, r, q := delayCompletionFixture(true, &started)
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}, zap.NewNop())
	require.Equal(t, workflow.StepStatusCompleted, r.execution.StepResults["delay"].Status)
	require.Equal(t, "next", r.execution.CurrentStepID)
	require.Len(t, q.main, 1)
	require.Equal(t, "next", q.main[0].StepID)
	require.Empty(t, q.delayed)
}
func TestWorkflowDelayEarlyRecoveryRetainsOriginalDeadline(t *testing.T) {
	started := time.Now().Add(-5 * time.Minute)
	e, r, q := delayCompletionFixture(true, &started)
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}, zap.NewNop())
	require.Equal(t, &started, r.execution.StepResults["delay"].StartedAt)
	require.Len(t, q.delayed, 1)
	require.Equal(t, "delay", q.delayed[0].item.StepID)
	require.WithinDuration(t, started.Add(time.Hour), q.delayed[0].executeAt, time.Millisecond)
	require.Empty(t, q.main)
}
func TestWorkflowDelayCancelledResumeDoesNothing(t *testing.T) {
	started := time.Now().Add(-2 * time.Hour)
	e, r, q := delayCompletionFixture(true, &started)
	r.execution.Status = workflow.ExecStatusCancelled
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}, zap.NewNop())
	require.Equal(t, workflow.ExecStatusCancelled, r.execution.Status)
	require.Empty(t, q.main)
	require.Empty(t, q.delayed)
}

func TestWorkflowDelayRecoveryUsesStableTimerIdentity(t *testing.T) {
	e, r, q := delayCompletionFixture(true, nil)
	item := &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}
	e.executeStep(context.Background(), item, zap.NewNop())
	require.Len(t, q.delayed, 1)
	first := q.delayed[0]
	e.executeStep(context.Background(), item, zap.NewNop())
	require.Len(t, q.delayed, 2)
	require.Equal(t, first.item, q.delayed[1].item, "same Redis ZSET member must be reused instead of accumulating timers")
	require.Equal(t, first.executeAt, q.delayed[1].executeAt)
}
func TestWorkflowDelayStaleResumeAfterAdvanceDoesNothing(t *testing.T) {
	started := time.Now().Add(-2 * time.Hour)
	e, r, q := delayCompletionFixture(true, &started)
	r.execution.CurrentStepID = "next"
	done := time.Now().Add(-time.Hour)
	r.execution.StepResults["delay"] = workflow.StepResult{StepID: "delay", Status: workflow.StepStatusCompleted, StartedAt: &started, CompletedAt: &done}
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}, zap.NewNop())
	require.Equal(t, "next", r.execution.CurrentStepID)
	require.Equal(t, workflow.StepStatusCompleted, r.execution.StepResults["delay"].Status)
	require.Empty(t, q.main)
	require.Empty(t, q.delayed)
}
func TestWorkflowDelayLegacyNextStepQueueItemRemainsExecutable(t *testing.T) {
	started := time.Now().Add(-2 * time.Hour)
	e, r, q := delayCompletionFixture(true, &started)
	sends := &phase5NotificationCapture{}
	e.notifService = sends
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "next"}, zap.NewNop())
	require.Equal(t, workflow.ExecStatusCompleted, r.execution.Status)
	require.Equal(t, workflow.StepStatusCompleted, r.execution.StepResults["next"].Status)
	require.Equal(t, "owned-app", sends.request.AppID)
	require.Equal(t, "owned-template", sends.request.TemplateID)
	require.Empty(t, q.main)
	require.Empty(t, q.delayed)
}

func TestWorkflowDelayTimerIdentitySurvivesStoredExecutionRoundTrip(t *testing.T) {
	e, r, q := delayCompletionFixture(true, nil)
	item := &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}
	e.executeStep(context.Background(), item, zap.NewNop())
	require.Len(t, q.delayed, 1)
	first, err := json.Marshal(q.delayed[0].item)
	require.NoError(t, err)
	stored, err := json.Marshal(r.execution)
	require.NoError(t, err)
	var restored workflow.WorkflowExecution
	require.NoError(t, json.Unmarshal(stored, &restored))
	r.execution = &restored
	e.executeStep(context.Background(), item, zap.NewNop())
	require.Len(t, q.delayed, 2)
	second, err := json.Marshal(q.delayed[1].item)
	require.NoError(t, err)
	require.JSONEq(t, string(first), string(second))
	require.Equal(t, q.delayed[0].executeAt.UnixNano(), q.delayed[1].executeAt.UnixNano())
}

type failedDelayPersistRepo struct{ *phase5ExecutionRepo }

func (r *failedDelayPersistRepo) UpdateExecution(context.Context, *workflow.WorkflowExecution) error {
	return errors.New("local persistence failure")
}
func TestWorkflowDelayDoesNotScheduleBeforePersistingWait(t *testing.T) {
	e, r, q := delayCompletionFixture(true, nil)
	e.workflowRepo = &failedDelayPersistRepo{r}
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}, zap.NewNop())
	require.Empty(t, q.delayed)
	require.Empty(t, q.main)
}
func TestWorkflowDelayLegacyNonpositiveDurationsFinish(t *testing.T) {
	for _, duration := range []string{"0s", "-1s"} {
		t.Run(duration, func(t *testing.T) {
			e, r, q := delayCompletionFixture(false, nil)
			r.definition.Steps[0].Config.Duration = duration
			e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: r.execution.ID, StepID: "delay"}, zap.NewNop())
			require.Equal(t, workflow.ExecStatusCompleted, r.execution.Status)
			require.Equal(t, workflow.StepStatusCompleted, r.execution.StepResults["delay"].Status)
			require.Empty(t, q.delayed)
			require.Empty(t, q.main)
		})
	}
}
