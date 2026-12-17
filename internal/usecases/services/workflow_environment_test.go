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

func TestWorkflowReorderKeepsLegacyReferencesAndVersions(t *testing.T) {
	send := workflow.Step{ID: "send", Type: workflow.StepTypeChannel, Config: workflow.StepConfig{Channel: "email", TemplateID: "existing"}}
	wait := workflow.Step{ID: "wait", Type: workflow.StepTypeDelay, Config: workflow.StepConfig{Duration: "2m"}}
	branch := workflow.Step{ID: "branch", Type: workflow.StepTypeCondition, OnSuccess: "retry", Config: workflow.StepConfig{Condition: &workflow.Condition{Field: "send", Operator: workflow.OpNotRead}}}
	retry := workflow.Step{ID: "retry", Type: workflow.StepTypeDelay, Config: workflow.StepConfig{Duration: "10m"}}
	for _, environment := range []string{"", "development"} {
		t.Run("scope="+environment, func(t *testing.T) {
			ctx := channelconnection.WithEnvironment(context.Background(), environment)
			repo := &workflowDigestValidationRepo{current: &workflow.Workflow{
				ID: "wf", AppID: "app", EnvironmentID: environment, Version: 8,
				Steps: []workflow.Step{wait, send, branch, retry},
			}}
			before, err := repo.current.StepsHash()
			require.NoError(t, err)
			svc := NewWorkflowService(repo, nil, zap.NewNop())
			got, err := svc.Update(ctx, "wf", "app", &workflow.UpdateRequest{Steps: []workflow.Step{send, wait, branch, retry}})
			require.NoError(t, err)
			require.Equal(t, 9, got.Version)
			require.Equal(t, environment, got.EnvironmentID)
			for i, step := range []workflow.Step{send, wait, branch, retry} {
				step.Order = i + 1
				require.Equal(t, step, got.Steps[i])
			}
			after, err := got.StepsHash()
			require.NoError(t, err)
			require.NotEqual(t, before, after)
			notes := "Updated instructions"
			got, err = svc.Update(ctx, "wf", "app", &workflow.UpdateRequest{Description: &notes})
			require.NoError(t, err)
			require.Equal(t, 9, got.Version)
			unchanged, err := got.StepsHash()
			require.NoError(t, err)
			require.Equal(t, after, unchanged)
			require.Equal(t, 2, repo.updates)
		})
	}
}
