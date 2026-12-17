package usecases

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/environment"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	appErrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

type promotionEnvironments struct{ environment.Repository }

func (promotionEnvironments) GetByID(_ context.Context, id string) (*environment.Environment, error) {
	return &environment.Environment{AppID: "cedar", ID: id}, nil
}

type promotionTemplates struct {
	template.Repository
	source, target []*template.Template
	writes         []*template.Template
	unavailable    bool
}

func (r *promotionTemplates) List(_ context.Context, f template.Filter) ([]*template.Template, int64, error) {
	items := r.source
	if f.EnvironmentID == "stage" {
		if r.unavailable {
			return nil, 0, fmt.Errorf("offline")
		}
		items = r.target
	}
	return items, int64(len(items)), nil
}
func (r *promotionTemplates) Create(_ context.Context, t *template.Template) error {
	r.writes = append(r.writes, t)
	return nil
}
func (r *promotionTemplates) Update(ctx context.Context, t *template.Template) error {
	return r.Create(ctx, t)
}

type promotionWorkflows struct {
	workflow.Repository
	source, target, writes []*workflow.Workflow
}

func (r *promotionWorkflows) ListWorkflows(_ context.Context, _, env string, _ []string, _, _ int) ([]*workflow.Workflow, int64, error) {
	items := r.source
	if env == "stage" {
		items = r.target
	}
	return items, int64(len(items)), nil
}
func (r *promotionWorkflows) CreateWorkflow(_ context.Context, w *workflow.Workflow) error {
	r.writes = append(r.writes, w)
	return nil
}
func promotionFixture() (*promotionTemplates, *promotionWorkflows, environment.PromoteRequest) {
	templates := &promotionTemplates{source: []*template.Template{{ID: "dev-id", Name: "dispatch", AppID: "cedar", EnvironmentID: "dev", Locale: "en", Channel: "email", Body: "new", Status: "active"}}}
	flows := &promotionWorkflows{source: []*workflow.Workflow{{ID: "welcome", AppID: "cedar", EnvironmentID: "dev", TriggerID: "welcome", Steps: []workflow.Step{
		{ID: "notify", Type: workflow.StepTypeChannel, Config: workflow.StepConfig{TemplateID: "dev-id", Channel: "email"}, OnSuccess: "check"},
		{ID: "check", Type: workflow.StepTypeCondition, Config: workflow.StepConfig{Condition: &workflow.Condition{Field: "notify", Operator: workflow.OpNotRead}}},
	}}}}
	return templates, flows, environment.PromoteRequest{SourceEnvID: "dev", TargetEnvID: "stage", Resources: []string{"workflows", "templates"}}
}
func TestEnvironmentPromotionRemapsWorkflow(t *testing.T) {
	for _, mode := range []string{"new", "update", "workflow only"} {
		t.Run(mode, func(t *testing.T) {
			templates, flows, req := promotionFixture()
			if mode != "new" {
				target := *templates.source[0]
				target.EnvironmentID = "stage"
				target.ID = "existing"
				target.Version = 4
				target.Body = "old"
				templates.target = []*template.Template{&target}
			}
			if mode == "workflow only" {
				req.Resources = []string{"workflows"}
			}
			result, err := NewEnvironmentService(promotionEnvironments{}, templates, flows, zap.NewNop()).Promote(context.Background(), "cedar", req)
			require.NoError(t, err)
			require.Equal(t, 1, result.WorkflowsPromoted)
			require.Len(t, flows.writes, 1)
			got := flows.writes[0]
			require.Equal(t, "stage", got.EnvironmentID)
			require.NotEqual(t, "welcome", got.ID)
			require.Equal(t, "dev-id", flows.source[0].Steps[0].Config.TemplateID)
			require.Equal(t, "check", got.Steps[0].OnSuccess)
			require.Equal(t, "notify", got.Steps[1].Config.Condition.Field)
			want := "existing"
			if mode == "workflow only" {
				require.Empty(t, templates.writes)
			} else {
				require.Len(t, templates.writes, 1)
				target := templates.writes[0]
				require.Equal(t, "new", target.Body)
				require.Equal(t, "stage", target.EnvironmentID)
				if mode == "new" {
					want = target.ID
					require.NotEqual(t, "dev-id", want)
				} else {
					require.Equal(t, 4, target.Version)
				}
			}
			require.Equal(t, want, got.Steps[0].Config.TemplateID)
		})
	}
}

func TestEnvironmentPromotionRejectsBeforeWriting(t *testing.T) {
	for _, mode := range []string{"missing target", "unavailable target", "unresolved step", "duplicate trigger", "same environment", "bad resource", "mixed source", "wrong channel"} {
		t.Run(mode, func(t *testing.T) {
			templates, flows, req := promotionFixture()
			req.Resources = []string{"templates", "workflows"}
			switch mode {
			case "missing target":
				req.Resources = []string{"workflows"}
			case "unavailable target":
				templates.unavailable = true
			case "unresolved step":
				flows.source[0].Steps[0].Config.TemplateID = "other"
			case "duplicate trigger":
				flows.target = []*workflow.Workflow{{AppID: "cedar", ID: "existing", EnvironmentID: "stage", TriggerID: "welcome"}}
			case "same environment":
				req.TargetEnvID = req.SourceEnvID
			case "bad resource":
				req.Resources = []string{"templates", "invalid"}
			case "mixed source":
				templates.source[0].AppID = "other"
			case "wrong channel":
				templates.target = []*template.Template{{ID: "other", AppID: "cedar", EnvironmentID: "stage", Name: "dispatch", Locale: "en", Channel: "sms"}}
			}
			_, err := NewEnvironmentService(promotionEnvironments{}, templates, flows, zap.NewNop()).Promote(context.Background(), "cedar", req)
			require.Error(t, err)
			require.Empty(t, templates.writes)
			require.Empty(t, flows.writes)
		})
	}
}

// Simulate overlapping requests deterministically at the first write, after
// preflight and before the new target record can be read by the second call.
type interceptedPromotion struct {
	*promotionTemplates
	beforeWrite func()
}

func (r *interceptedPromotion) Create(ctx context.Context, item *template.Template) error {
	if next := r.beforeWrite; next != nil {
		r.beforeWrite = nil
		next()
	}
	return r.promotionTemplates.Create(ctx, item)
}

func TestEnvironmentPromotionOverlappingRequests(t *testing.T) {
	templates, flows, req := promotionFixture()
	repo := &interceptedPromotion{promotionTemplates: templates}
	svc := NewEnvironmentService(promotionEnvironments{}, repo, flows, zap.NewNop())
	var overlap error
	repo.beforeWrite = func() { _, overlap = svc.Promote(context.Background(), "cedar", req) }
	_, err := svc.Promote(context.Background(), "cedar", req)
	require.NoError(t, err)
	require.Len(t, templates.writes, 1)
	require.Len(t, flows.writes, 1)
	var conflict *appErrors.AppError
	require.ErrorAs(t, overlap, &conflict)
	require.Equal(t, 409, conflict.GetHTTPStatus())
	require.False(t, conflict.Retryable)
	// A later request reaches ordinary duplicate checking, with no second write.
	flows.target = flows.writes
	_, err = svc.Promote(context.Background(), "cedar", req)
	require.ErrorContains(t, err, "already uses this trigger")
	require.Len(t, templates.writes, 1)
}

type interruptedPromotion struct {
	*promotionWorkflows
}

func (r *interruptedPromotion) CreateWorkflow(ctx context.Context, wf *workflow.Workflow) error {
	if len(r.writes) > 0 {
		return fmt.Errorf("private storage details")
	}
	return r.promotionWorkflows.CreateWorkflow(ctx, wf)
}

func TestEnvironmentPromotionPartialWrite(t *testing.T) {
	templates, flows, req := promotionFixture()
	flows.source = append(flows.source, &workflow.Workflow{ID: "second", AppID: "cedar", EnvironmentID: "dev", TriggerID: "other"})
	svc := NewEnvironmentService(promotionEnvironments{}, templates, &interruptedPromotion{flows}, zap.NewNop())
	result, err := svc.Promote(context.Background(), "cedar", req)
	require.Nil(t, result)
	var failure *appErrors.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, 500, failure.GetHTTPStatus())
	require.Len(t, templates.writes, 1)
	require.Len(t, flows.writes, 1)
	require.False(t, failure.Retryable)
	require.NotContains(t, failure.Message, "private storage")
	require.Contains(t, failure.Message, "Check the destination")
	require.Equal(t, 1, failure.Metadata["templates_promoted"])
	require.Equal(t, 1, failure.Metadata["workflows_promoted"])
	require.Equal(t, "dev-id", flows.source[0].Steps[0].Config.TemplateID)
	templates.target = templates.writes
	flows.target = flows.writes
	_, err = svc.Promote(context.Background(), "cedar", req)
	require.ErrorContains(t, err, "already uses this trigger")
	require.Len(t, templates.writes, 1)
	require.Len(t, flows.writes, 1)
}
