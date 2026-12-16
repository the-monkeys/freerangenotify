package usecases

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/environment"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

type environmentService struct {
	envRepo   environment.Repository
	tmplRepo  template.Repository
	wfRepo    workflow.Repository
	logger    *zap.Logger
	promoting sync.Map // application IDs with a promotion running in this service
}

// NewEnvironmentService creates a new environment service.
func NewEnvironmentService(
	envRepo environment.Repository,
	tmplRepo template.Repository,
	wfRepo workflow.Repository,
	logger *zap.Logger,
) environment.Service {
	return &environmentService{
		envRepo:  envRepo,
		tmplRepo: tmplRepo,
		wfRepo:   wfRepo,
		logger:   logger,
	}
}

func (s *environmentService) Create(ctx context.Context, req environment.CreateRequest) (*environment.Environment, error) {
	// Check for duplicate environment name within the app
	existing, _ := s.envRepo.ListByApp(ctx, req.AppID)
	for _, e := range existing {
		if e.Name == req.Name {
			return nil, errors.Conflict(fmt.Sprintf("environment %q already exists for this app", req.Name))
		}
	}

	slug := slugFromName(req.Name)
	env := &environment.Environment{
		ID:        uuid.New().String(),
		AppID:     req.AppID,
		Name:      req.Name,
		Slug:      slug,
		APIKey:    fmt.Sprintf("frn_%s_%s", slug, generateEnvKey(24)),
		IsDefault: req.Name == "production",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if err := s.envRepo.Create(ctx, env); err != nil {
		return nil, errors.Internal("failed to create environment", err)
	}

	s.logger.Info("Environment created",
		zap.String("env_id", env.ID),
		zap.String("app_id", env.AppID),
		zap.String("name", env.Name),
	)
	return env, nil
}

func (s *environmentService) Get(ctx context.Context, id string) (*environment.Environment, error) {
	env, err := s.envRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if env == nil {
		return nil, errors.NotFound("Environment", id)
	}
	return env, nil
}

func (s *environmentService) GetByAPIKey(ctx context.Context, apiKey string) (*environment.Environment, error) {
	env, err := s.envRepo.GetByAPIKey(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	if env == nil {
		return nil, errors.NotFound("Environment", "api_key")
	}
	return env, nil
}

func (s *environmentService) ListByApp(ctx context.Context, appID string) ([]environment.Environment, error) {
	return s.envRepo.ListByApp(ctx, appID)
}

func (s *environmentService) Delete(ctx context.Context, id string) error {
	env, err := s.envRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if env == nil {
		return errors.NotFound("Environment", id)
	}
	if env.IsDefault {
		return errors.BadRequest("cannot delete the default (production) environment")
	}
	return s.envRepo.Delete(ctx, id)
}

func (s *environmentService) Promote(ctx context.Context, appID string, req environment.PromoteRequest) (*environment.PromoteResult, error) {
	// Validate source and target belong to the same app
	source, err := s.envRepo.GetByID(ctx, req.SourceEnvID)
	if err != nil || source == nil {
		return nil, errors.NotFound("Environment", req.SourceEnvID)
	}
	target, err := s.envRepo.GetByID(ctx, req.TargetEnvID)
	if err != nil || target == nil {
		return nil, errors.NotFound("Environment", req.TargetEnvID)
	}
	if source.AppID != appID || target.AppID != appID {
		return nil, errors.BadRequest("source and target environments must belong to the same app")
	}

	if source.ID == target.ID || len(req.Resources) == 0 {
		return nil, errors.BadRequest("choose distinct environments and at least one resource")
	}
	var copyTemplates, copyWorkflows bool
	for _, resource := range req.Resources {
		switch resource {
		case "templates":
			copyTemplates = true
		case "workflows":
			copyWorkflows = true
		default:
			return nil, errors.BadRequest("unknown resource type: " + resource)
		}
	}

	// A second request must not plan against an unfinished copy. Serialize
	// per app (including reverse promotions) without blocking other apps.
	if _, busy := s.promoting.LoadOrStore(appID, struct{}{}); busy {
		return nil, errors.Conflict("A promotion is already running for this application. Check the destination when it finishes.")
	}
	defer s.promoting.Delete(appID)

	// Resolve the entire graph before writing. Request order must not change the
	// target IDs, and a missing dependency must not leave a partially copied graph.
	plan := &promotionPlan{}
	if copyWorkflows {
		if err := plan.loadWorkflows(ctx, s.wfRepo, appID, source.ID, target.ID); err != nil {
			return nil, err
		}
	}
	if copyTemplates || plan.needsTemplates() {
		if err := plan.bindTemplates(ctx, s.tmplRepo, appID, source.ID, target.ID, copyTemplates); err != nil {
			return nil, err
		}
	}

	result := &environment.PromoteResult{}
	for _, op := range plan.templates {
		var writeErr error
		if op.update {
			writeErr = s.tmplRepo.Update(ctx, op.item)
		} else {
			writeErr = s.tmplRepo.Create(ctx, op.item)
		}
		if writeErr != nil {
			return nil, promotionWriteError(result, writeErr)
		}
		result.TemplatesPromoted++
	}
	for _, wf := range plan.workflows {
		if err := s.wfRepo.CreateWorkflow(ctx, wf); err != nil {
			return nil, promotionWriteError(result, err)
		}
		result.WorkflowsPromoted++
	}

	s.logger.Info("Environment promotion completed",
		zap.String("app_id", appID),
		zap.String("source", source.Name),
		zap.String("target", target.Name),
		zap.Int("templates", result.TemplatesPromoted),
		zap.Int("workflows", result.WorkflowsPromoted),
	)

	return result, nil
}

// A failed write can have committed before its acknowledgement was lost.
// Report only confirmed writes and never automatically replay or delete them.
func promotionWriteError(done *environment.PromoteResult, cause error) error {
	failure := errors.Internal(fmt.Sprintf("Promotion stopped. Confirmed templates: %d. Confirmed workflows: %d. Check the destination before trying again.", done.TemplatesPromoted, done.WorkflowsPromoted), cause)
	failure.Retryable = false
	failure.Metadata = map[string]interface{}{
		"templates_promoted": done.TemplatesPromoted,
		"workflows_promoted": done.WorkflowsPromoted,
	}
	return failure
}

type promotionPlan struct {
	workflows []*workflow.Workflow
	templates []promotionTemplate
}
type promotionTemplate struct {
	item   *template.Template
	update bool
}

// A partial page cannot establish uniqueness. Fail before writing if the
// repository omits records from the existing promotion window.
const promotionLimit = 1000

func (p *promotionPlan) loadWorkflows(ctx context.Context, repo workflow.Repository, appID, source, target string) error {
	if repo == nil {
		return errors.BadRequest("workflow promotion is unavailable")
	}
	triggers := make(map[string]bool)
	for _, env := range []string{target, source} {
		rows, total, err := repo.ListWorkflows(ctx, appID, env, nil, promotionLimit, 0)
		if err != nil {
			return errors.Internal("failed to list workflows for promotion", err)
		}
		if int64(len(rows)) != total {
			return errors.BadRequest("incomplete workflow list for promotion")
		}
		for _, wf := range rows {
			if wf == nil || wf.AppID != appID || wf.EnvironmentID != env {
				return errors.BadRequest("workflow outside promotion scope")
			}
			if env == source {
				if triggers[wf.TriggerID] {
					return errors.BadRequest("a workflow already uses this trigger in the destination: " + wf.TriggerID)
				}
				clone := *wf
				clone.Steps = append([]workflow.Step(nil), wf.Steps...)
				clone.ID, clone.EnvironmentID, clone.Version = uuid.NewString(), target, 1
				clone.CreatedAt = time.Now().UTC()
				clone.UpdatedAt = clone.CreatedAt
				p.workflows = append(p.workflows, &clone)
			}
			triggers[wf.TriggerID] = true
		}
	}
	return nil
}

func (p *promotionPlan) needsTemplates() bool {
	for _, wf := range p.workflows {
		for _, step := range wf.Steps {
			if step.Config.TemplateID != "" {
				return true
			}
		}
	}
	return false
}

type promotionKey struct{ name, locale string }

func promotionInventory(ctx context.Context, repo template.Repository, appID, env string) (map[promotionKey]*template.Template, error) {
	rows, total, err := repo.List(ctx, template.Filter{AppID: appID, EnvironmentID: env, Limit: promotionLimit})
	if err != nil {
		return nil, errors.Internal("failed to list templates for promotion", err)
	}
	if int64(len(rows)) != total {
		return nil, errors.BadRequest("incomplete template list for promotion")
	}
	result := make(map[promotionKey]*template.Template, len(rows))
	for _, t := range rows {
		if t == nil || t.ID == "" || t.AppID != appID || t.EnvironmentID != env {
			return nil, errors.BadRequest("template outside promotion scope")
		}
		key := promotionKey{t.Name, t.Locale}
		if result[key] != nil {
			return nil, errors.BadRequest("multiple active templates share a name and locale: " + t.Name)
		}
		result[key] = t
	}
	return result, nil
}

func (p *promotionPlan) bindTemplates(ctx context.Context, repo template.Repository, appID, source, target string, copyTemplates bool) error {
	if repo == nil {
		return errors.BadRequest("template promotion is unavailable")
	}
	sources, err := promotionInventory(ctx, repo, appID, source)
	if err != nil {
		return err
	}
	targets, err := promotionInventory(ctx, repo, appID, target)
	if err != nil {
		return err
	}

	bindings := make(map[string]*template.Template, len(sources))
	for key, src := range sources {
		dst := targets[key]
		if !copyTemplates {
			if dst != nil && dst.Channel == src.Channel {
				bindings[src.ID] = dst
			}
			continue
		}
		var next template.Template
		now := time.Now().UTC()
		if dst == nil {
			next = *src
			next.ID, next.EnvironmentID, next.Version = uuid.NewString(), target, 1
			next.CreatedAt = now
		} else {
			if src.Channel != dst.Channel {
				return errors.BadRequest("destination template uses a different channel: " + src.Name)
			}
			// Preserve target identity, history and target-specific delivery settings.
			next = *dst
			next.Subject, next.Body, next.Variables = src.Subject, src.Body, src.Variables
			next.Metadata, next.Controls, next.ControlValues = src.Metadata, src.Controls, src.ControlValues
		}
		next.UpdatedAt = now
		bindings[src.ID] = &next
		p.templates = append(p.templates, promotionTemplate{item: &next, update: dst != nil})
	}
	for _, wf := range p.workflows {
		for i := range wf.Steps {
			config := &wf.Steps[i].Config
			if config.TemplateID == "" {
				continue
			}
			dst := bindings[config.TemplateID]
			if dst == nil || config.Channel != "" && config.Channel != dst.Channel {
				return errors.BadRequest(fmt.Sprintf("workflow %q needs a matching active template in the destination. Include templates or check the step reference", wf.Name))
			}
			config.TemplateID = dst.ID
		}
	}
	return nil
}

// slugFromName converts an environment name to a short slug.
func slugFromName(name string) string {
	switch name {
	case "development":
		return "dev"
	case "staging":
		return "stg"
	case "production":
		return "prod"
	default:
		return name
	}
}

// generateEnvKey generates a URL-safe random string of the given byte length.
func generateEnvKey(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)[:n]
}
