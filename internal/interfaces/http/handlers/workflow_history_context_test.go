package handlers

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
	"net/http/httptest"
	"testing"
)

type workflowHistoryContextService struct {
	workflow.Service
	appID, environment string
	status             workflow.ExecutionStatus
}

func (s *workflowHistoryContextService) ListExecutions(ctx context.Context, workflowID, appID string, status workflow.ExecutionStatus, limit, offset int) ([]*workflow.WorkflowExecution, int64, error) {
	s.appID = appID
	s.environment = channelconnection.EnvironmentID(ctx)
	s.status = status
	return []*workflow.WorkflowExecution{}, 0, nil
}
func TestWorkflowHistoryHandlerKeepsEnvironmentContext(t *testing.T) {
	for _, env := range []string{"", "development"} {
		t.Run("environment="+env, func(t *testing.T) {
			s := &workflowHistoryContextService{}
			h := NewWorkflowHandler(s, nil, validator.New(), zap.NewNop())
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error {
				c.Locals("app_id", "owned-app")
				c.Locals("environment_id", env)
				return c.Next()
			})
			app.Get("/executions", h.ListExecutions)
			res, err := app.Test(httptest.NewRequest("GET", "/executions?status=failed", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			expected := env
			if expected == "" {
				expected = "default"
			}
			if res.StatusCode != 200 || s.appID != "owned-app" || s.environment != expected || s.status != workflow.ExecStatusFailed {
				t.Fatalf("lost history filters: HTTP status=%d app=%s env=%s execution status=%s", res.StatusCode, s.appID, s.environment, s.status)
			}
		})
	}
}
