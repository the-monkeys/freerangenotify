package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"go.uber.org/zap"
)

func TestWorkflowDelayAdmission(t *testing.T) {
	for _, duration := range []string{"7d", "tomorrow", "", " 1m", "2.3", "999999999999h"} {
		for _, action := range []string{"create", "update"} {
			t.Run(action+"/"+duration, func(t *testing.T) {
				r := &workflowDigestValidationRepo{current: &workflow.Workflow{ID: "w", AppID: "owned", Name: "Original", Version: 3}}
				svc := NewWorkflowService(r, nil, zap.NewNop())
				steps := []workflow.Step{{Type: workflow.StepTypeDelay, Config: workflow.StepConfig{Duration: duration}}}
				var err error
				if action == "create" {
					_, err = svc.Create(context.Background(), "owned", &workflow.CreateRequest{Name: "New", TriggerID: "review", Steps: steps})
				} else {
					name := "Edited"
					_, err = svc.Update(context.Background(), "w", "owned", &workflow.UpdateRequest{Name: &name, Steps: steps})
				}
				require.ErrorContains(t, err, "delay")
				require.Zero(t, r.creates+r.updates)
				require.Empty(t, steps[0].ID)
				require.Equal(t, "Original", r.current.Name)
				require.Equal(t, 3, r.current.Version)
			})
		}
	}
}

func TestWorkflowDelayLegacyAndCompoundTimes(t *testing.T) {
	for _, d := range []string{"0", "0s", "-1s", "1h30m", "1.25s", "168h"} {
		t.Run(d, func(t *testing.T) {
			r := &workflowDigestValidationRepo{current: &workflow.Workflow{ID: "w", AppID: "owned", Name: "Original", Version: 3}}
			svc := NewWorkflowService(r, nil, zap.NewNop())
			steps := []workflow.Step{{ID: "delay", Type: workflow.StepTypeDelay, Config: workflow.StepConfig{Duration: d}}}
			got, err := svc.Update(context.Background(), "w", "owned", &workflow.UpdateRequest{Steps: steps})
			require.NoError(t, err)
			require.Equal(t, d, got.Steps[0].Config.Duration)
		})
	}
}
