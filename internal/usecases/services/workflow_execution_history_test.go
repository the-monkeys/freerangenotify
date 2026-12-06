package services

import (
	"context"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"go.uber.org/zap"
	"testing"
)

type workflowHistoryRepo struct {
	workflow.Repository
	legacyCalls, scopedCalls       int
	appID, workflowID, environment string
	limit, offset                  int
	status                         workflow.ExecutionStatus
}

func (r *workflowHistoryRepo) GetWorkflow(context.Context, string) (*workflow.Workflow, error) {
	return &workflow.Workflow{ID: "owned-workflow", AppID: "owned-app"}, nil
}
func (r *workflowHistoryRepo) ListExecutions(context.Context, string, int, int) ([]*workflow.WorkflowExecution, int64, error) {
	r.legacyCalls++
	return nil, 0, nil
}
func (r *workflowHistoryRepo) ListExecutionsByApp(ctx context.Context, appID, workflowID string, status workflow.ExecutionStatus, limit, offset int) ([]*workflow.WorkflowExecution, int64, error) {
	r.scopedCalls++
	r.appID = appID
	r.workflowID = workflowID
	r.environment = channelconnection.EnvironmentID(ctx)
	r.limit = limit
	r.offset = offset
	r.status = status
	if appID != "owned-app" {
		return []*workflow.WorkflowExecution{}, 0, nil
	}
	return []*workflow.WorkflowExecution{{ID: "owned-execution", AppID: appID, WorkflowID: "owned-workflow"}}, 1, nil
}
func TestWorkflowExecutionHistoryAllUsesApplicationScope(t *testing.T) {
	for _, appID := range []string{"owned-app", "other-app"} {
		t.Run(appID, func(t *testing.T) {
			r := &workflowHistoryRepo{}
			s := NewWorkflowService(r, nil, zap.NewNop())
			rows, total, err := s.ListExecutions(channelconnection.WithEnvironment(context.Background(), "development"), "", appID, "", 1000, 15)
			if err != nil {
				t.Fatal(err)
			}
			expected := int64(0)
			if appID == "owned-app" {
				expected = 1
			}
			if total != expected || int64(len(rows)) != expected || r.legacyCalls != 0 || r.scopedCalls != 1 || r.appID != appID || r.workflowID != "" || r.environment != "development" || r.limit != 100 || r.offset != 15 {
				t.Fatalf("wrong scoped history total=%d legacy=%d scoped=%d app=%s", total, r.legacyCalls, r.scopedCalls, r.appID)
			}
		})
	}
}
func TestWorkflowExecutionHistoryFilteredKeepsOwnershipGuard(t *testing.T) {
	for _, appID := range []string{"owned-app", "other-app"} {
		t.Run(appID, func(t *testing.T) {
			r := &workflowHistoryRepo{}
			s := NewWorkflowService(r, nil, zap.NewNop())
			_, _, err := s.ListExecutions(context.Background(), "owned-workflow", appID, workflow.ExecStatusCompleted, 0, 0)
			if appID == "other-app" {
				if err == nil || r.scopedCalls != 0 || r.legacyCalls != 0 {
					t.Fatal("foreign workflow reached history search")
				}
				return
			}
			if err != nil || r.scopedCalls != 1 || r.legacyCalls != 0 || r.workflowID != "owned-workflow" || r.status != workflow.ExecStatusCompleted || r.limit != 20 {
				t.Fatalf("owned filtered history lost scope: scoped=%d legacy=%d", r.scopedCalls, r.legacyCalls)
			}
		})
	}
}
func TestWorkflowExecutionHistoryRefusesMissingApplication(t *testing.T) {
	r := &workflowHistoryRepo{}
	s := NewWorkflowService(r, nil, zap.NewNop())
	_, _, err := s.ListExecutions(context.Background(), "", "", "", 20, 0)
	if err == nil || r.scopedCalls != 0 || r.legacyCalls != 0 {
		t.Fatal("unscoped history must fail before repository access")
	}
}

func TestWorkflowExecutionHistoryRejectsUnknownStatus(t *testing.T) {
	r := &workflowHistoryRepo{}
	s := NewWorkflowService(r, nil, zap.NewNop())
	_, _, err := s.ListExecutions(context.Background(), "", "owned-app", "unknown", 20, 0)
	if err == nil || r.scopedCalls != 0 {
		t.Fatal("unsupported status must fail before repository access")
	}
}
