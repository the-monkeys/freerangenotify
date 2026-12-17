package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	appErrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

type workflowHTTPService struct {
	workflow.Service
	err         error
	updateCalls int
}

func (s *workflowHTTPService) Create(context.Context, string, *workflow.CreateRequest) (*workflow.Workflow, error) {
	return &workflow.Workflow{ID: "owned-workflow"}, s.err
}
func (s *workflowHTTPService) Get(context.Context, string, string) (*workflow.Workflow, error) {
	return &workflow.Workflow{ID: "owned-workflow"}, s.err
}
func (s *workflowHTTPService) Update(context.Context, string, string, *workflow.UpdateRequest) (*workflow.Workflow, error) {
	s.updateCalls++
	return &workflow.Workflow{ID: "owned-workflow"}, s.err
}
func (s *workflowHTTPService) Delete(context.Context, string, string) error { return s.err }
func (s *workflowHTTPService) List(context.Context, string, string, []string, int, int) ([]*workflow.Workflow, int64, error) {
	return []*workflow.Workflow{}, 0, s.err
}
func (s *workflowHTTPService) Trigger(context.Context, string, *workflow.TriggerRequest) (*workflow.WorkflowExecution, error) {
	return &workflow.WorkflowExecution{ID: "owned-execution"}, s.err
}
func (s *workflowHTTPService) TriggerByTopic(context.Context, string, *workflow.TriggerByTopicRequest) (*workflow.TriggerByTopicResult, error) {
	return &workflow.TriggerByTopicResult{}, s.err
}
func (s *workflowHTTPService) ListExecutions(context.Context, string, string, workflow.ExecutionStatus, int, int) ([]*workflow.WorkflowExecution, int64, error) {
	return []*workflow.WorkflowExecution{}, 0, s.err
}
func (s *workflowHTTPService) GetExecution(context.Context, string, string) (*workflow.WorkflowExecution, error) {
	return &workflow.WorkflowExecution{ID: "owned-execution"}, s.err
}
func (s *workflowHTTPService) CancelExecution(context.Context, string, string) error { return s.err }

const workflowHTTPCreate = `{"name":"Owned workflow","trigger_id":"owned-trigger","steps":[{"name":"Send email","type":"channel","order":1,"config":{"channel":"email","template_id":"owned-template"}}]}`

var workflowHTTPCases = []struct {
	method, path, body string
	status             int
}{
	{"POST", "/workflows", workflowHTTPCreate, 201},
	{"GET", "/workflows", "", 200},
	{"GET", "/workflows/known", "", 200},
	{"PUT", "/workflows/known", `{"status":"inactive"}`, 200},
	{"DELETE", "/workflows/known", "", 200},
	{"POST", "/workflows/trigger", `{"trigger_id":"owned-trigger","user_id":"owned-user"}`, 202},
	{"POST", "/workflows/trigger-by-topic", `{"trigger_id":"owned-trigger","topic_id":"owned-topic"}`, 202},
	{"GET", "/workflows/executions", "", 200},
	{"GET", "/workflows/executions/known", "", 200},
	{"POST", "/workflows/executions/known/cancel", `{}`, 200},
}

func workflowHTTPRequest(t *testing.T, s *workflowHTTPService, method, path, body string) (int, map[string]any) {
	t.Helper()
	h := NewWorkflowHandler(s, workflowReaders{reader: &user.User{AppID: "owned-app", UserID: "owned-user"}}, validator.New(), zap.NewNop())
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", "owned-app"); return c.Next() })
	app.Post("/workflows", h.Create)
	app.Get("/workflows", h.List)
	app.Post("/workflows/trigger", h.Trigger)
	app.Post("/workflows/trigger-by-topic", h.TriggerByTopic)
	app.Get("/workflows/executions", h.ListExecutions)
	app.Get("/workflows/executions/:id", h.GetExecution)
	app.Post("/workflows/executions/:id/cancel", h.CancelExecution)
	app.Get("/workflows/:id", h.Get)
	app.Put("/workflows/:id", h.Update)
	app.Delete("/workflows/:id", h.Delete)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var decoded map[string]any
	if err := json.NewDecoder(res.Body).Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, decoded
}
func TestWorkflowHandlerTypedErrorsRetainStatusAndStringEnvelope(t *testing.T) {
	for _, route := range workflowHTTPCases {
		for _, c := range []struct {
			name   string
			err    error
			status int
		}{{"not-found", appErrors.NotFound("workflow", "known"), 404}, {"bad-request", appErrors.BadRequest("workflow is inactive"), 400}, {"wrapped-not-found", fmt.Errorf("private lookup: %w", appErrors.NotFound("workflow", "known")), 404}} {
			t.Run(route.method+route.path+"/"+c.name, func(t *testing.T) {
				status, body := workflowHTTPRequest(t, &workflowHTTPService{err: c.err}, route.method, route.path, route.body)
				if status != c.status {
					t.Fatalf("status=%d want=%d", status, c.status)
				}
				message, ok := body["error"].(string)
				if !ok || message == "" || strings.Contains(message, "private lookup") {
					t.Fatal("expected safe existing error:string envelope")
				}
			})
		}
	}
}
func TestWorkflowHandlerUnexpectedErrorsRemainPrivate(t *testing.T) {
	for _, route := range workflowHTTPCases {
		t.Run(route.method+route.path, func(t *testing.T) {
			status, body := workflowHTTPRequest(t, &workflowHTTPService{err: errors.New("private-database-sentinel")}, route.method, route.path, route.body)
			message, ok := body["error"].(string)
			if status != 500 || !ok || strings.Contains(message, "private-database-sentinel") {
				t.Fatalf("unexpected service detail exposed or wrong status=%d", status)
			}
		})
	}
}
func TestWorkflowHandlerSuccessContracts(t *testing.T) {
	for _, route := range workflowHTTPCases {
		t.Run(route.method+route.path, func(t *testing.T) {
			status, body := workflowHTTPRequest(t, &workflowHTTPService{}, route.method, route.path, route.body)
			if status != route.status || body["success"] != true {
				t.Fatalf("success contract changed: status=%d", status)
			}
		})
	}
}
func TestWorkflowHandlerUpdateValidatesBeforeService(t *testing.T) {
	s := &workflowHTTPService{}
	status, _ := workflowHTTPRequest(t, s, "PUT", "/workflows/known", `{"name":"x"}`)
	if status != 400 || s.updateCalls != 0 {
		t.Fatalf("invalid name reached service: status=%d calls=%d", status, s.updateCalls)
	}
}
