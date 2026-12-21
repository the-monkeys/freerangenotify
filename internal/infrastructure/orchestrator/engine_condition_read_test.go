package orchestrator

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"go.uber.org/zap"
)

type workflowConditionReadService struct {
	notification.Service
	record             *notification.Notification
	err                error
	calls              int
	appID, environment string
}

func (s *workflowConditionReadService) Get(ctx context.Context, id, appID string) (*notification.Notification, error) {
	s.calls++
	s.appID = appID
	s.environment = channelconnection.EnvironmentID(ctx)
	return s.record, s.err
}
func TestWorkflowConditionNotReadUsesOwningNotificationState(t *testing.T) {
	now := time.Now()
	for _, c := range []struct {
		name   string
		status notification.Status
		readAt *time.Time
		want   string
	}{{"unread sent", notification.StatusSent, nil, "unread"}, {"read", notification.StatusRead, &now, "read"}, {"read timestamp retained", notification.StatusDelivered, &now, "read"}} {
		t.Run(c.name, func(t *testing.T) {
			r := &phase5ExecutionRepo{execution: &workflow.WorkflowExecution{ID: "e", WorkflowID: "wf", AppID: "owned-app", EnvironmentID: "stage", UserID: "owned-user", CurrentStepID: "check", Status: workflow.ExecStatusRunning, StepResults: map[string]workflow.StepResult{"email": {StepID: "email", Status: workflow.StepStatusCompleted, NotificationID: "owned-notification"}}}, definition: &workflow.Workflow{ID: "wf", AppID: "owned-app", EnvironmentID: "stage", Steps: []workflow.Step{{ID: "check", Type: workflow.StepTypeCondition, OnSuccess: "unread", OnFailure: "read", Config: workflow.StepConfig{Condition: &workflow.Condition{Field: "email", Operator: workflow.OpNotRead}}}}}}
			s := &workflowConditionReadService{record: &notification.Notification{NotificationID: "owned-notification", AppID: "owned-app", EnvironmentID: "stage", UserID: "owned-user", Status: c.status, ReadAt: c.readAt}}
			q := &fakeWorkflowQueue{}
			e := &Engine{workflowRepo: r, notifService: s, wfQueue: q, logger: zap.NewNop()}
			e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: "e", StepID: "check"}, zap.NewNop())
			require.Len(t, q.main, 1)
			require.Equal(t, c.want, q.main[0].StepID)
			require.Equal(t, 1, s.calls)
			require.Equal(t, "owned-app", s.appID)
			require.Equal(t, "stage", s.environment)
		})
	}
}
func TestWorkflowConditionUnknownReadStateDoesNotChooseAnOutboundBranch(t *testing.T) {
	for _, name := range []string{"lookup failed", "wrong app", "wrong environment", "missing record"} {
		t.Run(name, func(t *testing.T) {
			r := &phase5ExecutionRepo{execution: &workflow.WorkflowExecution{ID: "e", WorkflowID: "wf", AppID: "owned-app", UserID: "owned-user", CurrentStepID: "check", Status: workflow.ExecStatusRunning, Payload: map[string]interface{}{}, StepResults: map[string]workflow.StepResult{"email": {StepID: "email", Status: workflow.StepStatusCompleted, NotificationID: "n"}}}, definition: &workflow.Workflow{ID: "wf", AppID: "owned-app", Steps: []workflow.Step{{ID: "check", Type: workflow.StepTypeCondition, OnSuccess: "unread", OnFailure: "read", Config: workflow.StepConfig{Condition: &workflow.Condition{Field: "email", Operator: workflow.OpNotRead}}}}}}
			record := &notification.Notification{NotificationID: "n", AppID: "owned-app", UserID: "owned-user", Status: notification.StatusSent}
			s := &workflowConditionReadService{record: record}
			switch name {
			case "lookup failed":
				s.err = errors.New("private lookup detail")
			case "wrong app":
				record.AppID = "other-app"
			case "missing record":
				s.record = nil
			case "wrong environment":
				record.EnvironmentID = "other-env"
			}
			q := &fakeWorkflowQueue{}
			e := &Engine{workflowRepo: r, notifService: s, wfQueue: q, logger: zap.NewNop()}
			e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: "e", StepID: "check"}, zap.NewNop())
			require.Equal(t, workflow.ExecStatusFailed, r.execution.Status)
			require.Empty(t, q.main)
			require.NotContains(t, r.execution.StepResults["check"].Error, "private lookup detail")
		})
	}
}

func TestWorkflowConditionReadLookupPreservesRecipientAliases(t *testing.T) {
	svc := &workflowConditionReadService{record: &notification.Notification{NotificationID: "n", AppID: "a", UserID: "canonical-user", Status: notification.StatusRead}}
	engine := &Engine{notifService: svc}
	execution := &workflow.WorkflowExecution{AppID: "a", UserID: "legacy-external-alias", StepResults: map[string]workflow.StepResult{"email": {StepID: "email", Status: workflow.StepStatusCompleted, NotificationID: "n"}}}
	matched, err := engine.evaluateCondition(context.Background(), &workflow.Condition{Field: "email", Operator: workflow.OpNotRead}, execution)
	require.NoError(t, err)
	require.False(t, matched)
	require.Equal(t, "a", svc.appID)
	require.Equal(t, "default", svc.environment)
}
func TestWorkflowConditionReadLegacyMissingAndUnsentSteps(t *testing.T) {
	e := &Engine{}
	for _, c := range []struct {
		name    string
		results map[string]workflow.StepResult
		want    bool
	}{{"missing step", map[string]workflow.StepResult{}, true}, {"failed step", map[string]workflow.StepResult{"email": {Status: workflow.StepStatusFailed}}, false}, {"no notification", map[string]workflow.StepResult{"email": {Status: workflow.StepStatusCompleted}}, false}} {
		t.Run(c.name, func(t *testing.T) {
			matched, err := e.evaluateCondition(context.Background(), &workflow.Condition{Field: "email", Operator: workflow.OpNotRead}, &workflow.WorkflowExecution{AppID: "a", StepResults: c.results})
			require.NoError(t, err)
			require.Equal(t, c.want, matched)
		})
	}
}

func TestWorkflowSkipIfReadLookupFailureDoesNotSend(t *testing.T) {
	r := &phase5ExecutionRepo{execution: &workflow.WorkflowExecution{ID: "e", WorkflowID: "wf", AppID: "a", Status: workflow.ExecStatusRunning, CurrentStepID: "reminder", StepResults: map[string]workflow.StepResult{"email": {Status: workflow.StepStatusCompleted, NotificationID: "n"}}}, definition: &workflow.Workflow{ID: "wf", AppID: "a", Steps: []workflow.Step{{ID: "reminder", Type: workflow.StepTypeChannel, SkipIf: &workflow.Condition{Field: "email", Operator: workflow.OpNotRead}}}}}
	s := &workflowConditionReadService{err: errors.New("private lookup details")}
	q := &fakeWorkflowQueue{}
	e := &Engine{workflowRepo: r, notifService: s, wfQueue: q, logger: zap.NewNop()}
	e.executeStep(context.Background(), &queue.WorkflowQueueItem{ExecutionID: "e", StepID: "reminder"}, zap.NewNop())
	require.Equal(t, workflow.ExecStatusFailed, r.execution.Status)
	require.Empty(t, q.main)
	require.Equal(t, "Unable to evaluate workflow condition", r.execution.StepResults["reminder"].Error)
}
