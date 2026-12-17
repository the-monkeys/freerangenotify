package services

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"go.uber.org/zap"
)

type workflowDigestValidationRepo struct {
	workflow.Repository
	current          *workflow.Workflow
	creates, updates int
}

func (r *workflowDigestValidationRepo) GetWorkflow(context.Context, string) (*workflow.Workflow, error) {
	return r.current, nil
}
func (r *workflowDigestValidationRepo) GetWorkflowByTrigger(context.Context, string, string) (*workflow.Workflow, error) {
	return nil, nil
}
func (r *workflowDigestValidationRepo) CreateWorkflow(context.Context, *workflow.Workflow) error {
	r.creates++
	return nil
}
func (r *workflowDigestValidationRepo) UpdateWorkflow(context.Context, *workflow.Workflow) error {
	r.updates++
	return nil
}
func TestWorkflowDigestValidationRejectsBeforeMutation(t *testing.T) {
	for _, kind := range []string{"empty key", "empty window", "zero", "negative", "malformed", "day syntax", "negative cap"} {
		t.Run(kind, func(t *testing.T) {
			config := workflow.StepConfig{DigestKey: "project", Window: "10s"}
			switch kind {
			case "empty key":
				config.DigestKey = " "
			case "empty window":
				config.Window = ""
			case "zero":
				config.Window = "0s"
			case "negative":
				config.Window = "-1m"
			case "malformed":
				config.Window = "soon"
			case "day syntax":
				config.Window = "1d"
			case "negative cap":
				config.MaxBatch = -1
			}
			for _, action := range []string{"create", "update"} {
				t.Run(action, func(t *testing.T) {
					r := &workflowDigestValidationRepo{current: &workflow.Workflow{ID: "w", AppID: "owned", Name: "Original", Version: 2}}
					before := *r.current
					steps := []workflow.Step{{Type: workflow.StepTypeDigest, Config: config}}
					reqSteps := append([]workflow.Step(nil), steps...)
					service := NewWorkflowService(r, nil, zap.NewNop())
					if action == "create" {
						_, err := service.Create(context.Background(), "owned", &workflow.CreateRequest{Name: "New", TriggerID: "key", Steps: steps})
						require.Error(t, err)
					} else {
						name := "Changed"
						_, err := service.Update(context.Background(), "w", "owned", &workflow.UpdateRequest{Name: &name, Steps: steps})
						require.Error(t, err)
					}
					require.Zero(t, r.creates)
					require.Zero(t, r.updates)
					require.Equal(t, before, *r.current, "validation must precede any fetched-object mutation")
					require.True(t, reflect.DeepEqual(reqSteps, steps), "invalid requests must not receive new IDs")
				})
			}
		})
	}
}
func TestWorkflowDigestValidationKeepsStatusOnlyLegacyAndValidSteps(t *testing.T) {
	for _, kind := range []string{"legacy status only", "valid digest", "non digest"} {
		t.Run(kind, func(t *testing.T) {
			r := &workflowDigestValidationRepo{current: &workflow.Workflow{ID: "w", AppID: "owned", Name: "Original", Steps: []workflow.Step{{ID: "legacy", Type: workflow.StepTypeDigest, Config: workflow.StepConfig{Window: "0s"}}}}}
			service := NewWorkflowService(r, nil, zap.NewNop())
			status := workflow.WorkflowStatusInactive
			req := &workflow.UpdateRequest{Status: &status}
			if kind == "valid digest" {
				req.Steps = []workflow.Step{{ID: "retained", Type: workflow.StepTypeDigest, Config: workflow.StepConfig{DigestKey: "project", Window: "1.5s", MaxBatch: 2}}}
			}
			if kind == "non digest" {
				req.Steps = []workflow.Step{{ID: "retained", Type: workflow.StepTypeDelay, Config: workflow.StepConfig{Duration: "0s"}}}
			}
			_, err := service.Update(context.Background(), "w", "owned", req)
			require.NoError(t, err)
			require.Equal(t, 1, r.updates)
			if kind == "legacy status only" {
				require.Equal(t, "0s", r.current.Steps[0].Config.Window)
			} else {
				require.Equal(t, "retained", r.current.Steps[0].ID)
			}
		})
	}
}
