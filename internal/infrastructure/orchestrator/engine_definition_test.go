package orchestrator

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	"go.uber.org/zap"
)

type admissionRepo struct{ *phase5ExecutionRepo }

func (r admissionRepo) GetWorkflowByTrigger(context.Context, string, string) (*workflow.Workflow, error) {
	return r.definition, nil
}
func (r admissionRepo) CreateExecution(_ context.Context, exec *workflow.WorkflowExecution) error {
	data, err := json.Marshal(exec)
	if err != nil {
		return err
	}
	r.execution = &workflow.WorkflowExecution{}
	return json.Unmarshal(data, r.execution)
}
func (r admissionRepo) UpdateExecution(_ context.Context, exec *workflow.WorkflowExecution) error {
	r.execution = exec
	return nil
}

func TestWorkflowDelayDefinitionChange(t *testing.T) {
	for _, change := range []string{"append", "replace", "remove", "description"} {
		t.Run(change, func(t *testing.T) {
			ctx := context.Background()
			e, r, q := delayCompletionFixture(false, nil)
			repo := admissionRepo{r}
			e.workflowRepo = repo
			svc := services.NewWorkflowService(repo, q, zap.NewNop())
			_, err := svc.Trigger(ctx, r.definition.AppID, &workflow.TriggerRequest{TriggerID: "parcel", UserID: "freya"})
			require.NoError(t, err)
			item, err := q.DequeueWorkflow(ctx)
			require.NoError(t, err)
			e.executeStep(ctx, item, zap.NewNop())
			require.Len(t, q.delayed, 1)
			start := time.Now().Add(-2 * time.Hour)
			result := r.execution.StepResults["delay"]
			result.StartedAt = &start
			r.execution.StepResults["delay"] = result
			r.definition.Version++
			switch change {
			case "append":
				r.definition.Steps = append(r.definition.Steps, workflow.Step{ID: "unexpected", Type: workflow.StepTypeChannel, Order: 2})
			case "replace":
				r.definition.Steps[0].Config.Duration = "3h"
			case "remove":
				r.definition.Steps = nil
			case "description":
				r.definition.Description = "Only the notes changed"
			}
			q.delayed = nil
			e.executeStep(ctx, item, zap.NewNop())
			require.Empty(t, q.main)
			require.Empty(t, q.delayed)
			if change == "description" {
				require.Equal(t, workflow.ExecStatusCompleted, r.execution.Status)
				return
			}
			require.Equal(t, workflow.ExecStatusFailed, r.execution.Status)
			result = r.execution.StepResults["delay"]
			require.Equal(t, workflow.StepStatusFailed, result.Status)
			require.Contains(t, result.Error, "changed")
			require.Equal(t, &start, result.StartedAt)
			require.NotNil(t, result.CompletedAt)
		})
	}
}
