package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"go.uber.org/zap"
)

func TestWorkflowEnvironmentBoundary(t *testing.T) {
	ctx := channelconnection.WithEnvironment(context.Background(), "development")
	repo := &workflowDigestValidationRepo{current: &workflow.Workflow{ID: "wf", AppID: "app"}}
	svc := NewWorkflowService(repo, nil, zap.NewNop())
	_, err := svc.Get(context.Background(), "wf", "app")
	require.NoError(t, err)
	_, err = svc.Get(ctx, "wf", "app")
	require.Error(t, err)
	_, err = svc.Update(ctx, "wf", "app", &workflow.UpdateRequest{})
	require.Error(t, err)
	require.Zero(t, repo.updates)
	require.Error(t, svc.Delete(ctx, "wf", "app"))
	_, _, err = svc.ListExecutions(ctx, "wf", "app", "", 20, 0)
	require.Error(t, err)
	repo.current.EnvironmentID = "development"
	_, err = svc.Get(ctx, "wf", "app")
	require.NoError(t, err)
	_, err = svc.Get(context.Background(), "wf", "app")
	require.Error(t, err)
	runs := &cancelTransitionRepo{current: &workflow.WorkflowExecution{AppID: "app", EnvironmentID: "development", Status: workflow.ExecStatusRunning}}
	svc = NewWorkflowService(runs, nil, zap.NewNop())
	_, err = svc.GetExecution(context.Background(), "run", "app")
	require.Error(t, err)
	require.Error(t, svc.CancelExecution(context.Background(), "run", "app"))
	require.Zero(t, runs.conditionalWrites)
}
