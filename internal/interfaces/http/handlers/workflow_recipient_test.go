package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

const workflowReaderID = "00000000-0000-4000-8000-000000000001"

type workflowReaders struct {
	user.Repository
	reader *user.User
	err    error
}

func (r workflowReaders) GetByID(context.Context, string) (*user.User, error) { return r.reader, r.err }
func (r workflowReaders) GetByExternalID(context.Context, string, string) (*user.User, error) {
	return r.reader, r.err
}
func (r workflowReaders) GetByEmail(context.Context, string, string) (*user.User, error) {
	return r.reader, r.err
}

type readerTrigger struct {
	workflow.Service
	users []string
}

func (s *readerTrigger) Trigger(_ context.Context, _ string, req *workflow.TriggerRequest) (*workflow.WorkflowExecution, error) {
	s.users = append(s.users, req.UserID)
	return &workflow.WorkflowExecution{ID: "fictional-run"}, nil
}

func TestWorkflowRecipientScope(t *testing.T) {
	for _, tc := range []struct {
		name, app, stored, requested, ref string
		want                              int
	}{
		{"legacy default", "willow", "", "default", workflowReaderID, 202},
		{"development", "willow", "development", "development", workflowReaderID, 202},
		{"external", "willow", "", "", "reader-03", 202},
		{"email", "willow", "", "", "rhea@example.com", 202},
		{"other app", "cedar", "", "", workflowReaderID, 404},
		{"other environment", "willow", "development", "default", workflowReaderID, 404},
		{"legacy in development", "willow", "", "development", workflowReaderID, 404},
		{"unknown", "", "", "", workflowReaderID, 404},
		{"outage", "down", "", "", workflowReaderID, 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := workflowReaders{}
			if tc.app == "down" {
				repo.err = errors.New("private lookup detail")
			} else if tc.app != "" {
				repo.reader = &user.User{AppID: tc.app, EnvironmentID: tc.stored, UserID: workflowReaderID}
			}
			svc := &readerTrigger{}
			h := NewWorkflowHandler(svc, repo, validator.New(), zap.NewNop())
			app := fiber.New()
			app.Post("/trigger", func(c *fiber.Ctx) error {
				c.Locals("app_id", "willow")
				c.Locals("environment_id", tc.requested)
				return h.Trigger(c)
			})
			req := httptest.NewRequest(http.MethodPost, "/trigger", strings.NewReader(`{"trigger_id":"reading","user_id":"`+tc.ref+`"}`))
			req.Header.Set("Content-Type", "application/json")
			res, err := app.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, tc.want, res.StatusCode)
			if tc.want == 202 {
				require.Equal(t, []string{workflowReaderID}, svc.users)
			} else {
				require.Empty(t, svc.users)
			}
		})
	}
}
