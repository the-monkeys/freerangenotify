package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"go.uber.org/zap"
)

type cancelTransitionRepo struct {
	workflow.Repository
	current                                       *workflow.WorkflowExecution
	conflicts                                     int
	becomeTerminal                                bool
	transitionErr                                 error
	reads, conditionalWrites, unconditionalWrites int
}

func (r *cancelTransitionRepo) GetExecution(context.Context, string) (*workflow.WorkflowExecution, error) {
	r.reads++
	n := *r.current
	return &n, nil
}
func (r *cancelTransitionRepo) UpdateExecution(_ context.Context, n *workflow.WorkflowExecution) error {
	r.unconditionalWrites++
	r.current = n
	return nil
}
func (r *cancelTransitionRepo) UpdateExecutionIfCurrent(_ context.Context, expected, replacement *workflow.WorkflowExecution) (bool, error) {
	r.conditionalWrites++
	if r.transitionErr != nil {
		return false, r.transitionErr
	}
	if r.conflicts > 0 {
		r.conflicts--
		r.current.UpdatedAt = r.current.UpdatedAt.Add(time.Second)
		if r.becomeTerminal {
			r.current.Status = workflow.ExecStatusCompleted
		}
		return false, nil
	}
	requireScope := expected.AppID == r.current.AppID && expected.Status == r.current.Status && expected.UpdatedAt.Equal(r.current.UpdatedAt)
	if !requireScope {
		return false, nil
	}
	n := *replacement
	r.current = &n
	return true, nil
}
func cancelRepo() *cancelTransitionRepo {
	return &cancelTransitionRepo{current: &workflow.WorkflowExecution{ID: "e", AppID: "owned-app", Status: workflow.ExecStatusRunning, UpdatedAt: time.Now()}}
}
func TestWorkflowCancelUsesFreshConditionalTransition(t *testing.T) {
	r := cancelRepo()
	r.conflicts = 1
	s := NewWorkflowService(r, nil, zap.NewNop())
	require.NoError(t, s.CancelExecution(context.Background(), "e", "owned-app"))
	require.Equal(t, workflow.ExecStatusCancelled, r.current.Status)
	require.Equal(t, 2, r.conditionalWrites)
	require.Equal(t, 2, r.reads)
	require.Zero(t, r.unconditionalWrites)
}
func TestWorkflowCancelCannotOverwriteConcurrentTerminalState(t *testing.T) {
	r := cancelRepo()
	r.conflicts = 1
	r.becomeTerminal = true
	s := NewWorkflowService(r, nil, zap.NewNop())
	require.Error(t, s.CancelExecution(context.Background(), "e", "owned-app"))
	require.Equal(t, workflow.ExecStatusCompleted, r.current.Status)
	require.Equal(t, 1, r.conditionalWrites)
	require.Zero(t, r.unconditionalWrites)
}
func TestWorkflowCancelTransitionErrorsAndOwnership(t *testing.T) {
	for _, kind := range []string{"foreign", "already cancelled", "conflict exhausted", "repository error"} {
		t.Run(kind, func(t *testing.T) {
			r := cancelRepo()
			app := "owned-app"
			switch kind {
			case "foreign":
				app = "other"
			case "already cancelled":
				r.current.Status = workflow.ExecStatusCancelled
			case "conflict exhausted":
				r.conflicts = 10
			case "repository error":
				r.transitionErr = errors.New("synthetic unavailable")
			}
			s := NewWorkflowService(r, nil, zap.NewNop())
			require.Error(t, s.CancelExecution(context.Background(), "e", app))
			require.Zero(t, r.unconditionalWrites)
			if kind != "already cancelled" {
				require.Equal(t, workflow.ExecStatusRunning, r.current.Status)
			}
			if kind == "foreign" || kind == "already cancelled" {
				require.Zero(t, r.conditionalWrites)
			}
			if kind == "conflict exhausted" {
				require.Equal(t, 3, r.conditionalWrites)
			}
		})
	}
}

type legacyCancelRepo struct {
	workflow.Repository
	execution *workflow.WorkflowExecution
	updates   int
}

func (r *legacyCancelRepo) GetExecution(context.Context, string) (*workflow.WorkflowExecution, error) {
	return r.execution, nil
}
func (r *legacyCancelRepo) UpdateExecution(_ context.Context, execution *workflow.WorkflowExecution) error {
	r.updates++
	r.execution = execution
	return nil
}
func TestWorkflowCancelLegacyRepositoryAndPausedExecution(t *testing.T) {
	original := &workflow.WorkflowExecution{ID: "e", AppID: "a", Status: workflow.ExecStatusPaused}
	r := &legacyCancelRepo{execution: original}
	s := NewWorkflowService(r, nil, zap.NewNop())
	require.NoError(t, s.CancelExecution(context.Background(), "e", "a"))
	require.Equal(t, workflow.ExecStatusCancelled, r.execution.Status)
	require.NotNil(t, r.execution.CompletedAt)
	require.Equal(t, workflow.ExecStatusPaused, original.Status, "do not mutate a fetched object before write")
	require.Equal(t, 1, r.updates)
}
