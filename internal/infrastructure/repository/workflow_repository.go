package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"go.uber.org/zap"
)

// WorkflowRepository implements workflow.Repository using Elasticsearch.
type WorkflowRepository struct {
	workflows  *BaseRepository
	executions *BaseRepository
}

// NewWorkflowRepository creates a new workflow repository.
func NewWorkflowRepository(client *elasticsearch.Client, logger *zap.Logger) workflow.Repository {
	return &WorkflowRepository{
		workflows:  NewBaseRepository(client, "workflows", logger, RefreshWaitFor),
		executions: NewBaseRepository(client, "workflow_executions", logger),
	}
}

// --- Workflow CRUD ---

func (r *WorkflowRepository) CreateWorkflow(ctx context.Context, wf *workflow.Workflow) error {
	wf.CreatedAt = time.Now()
	wf.UpdatedAt = time.Now()
	return r.workflows.Create(ctx, wf.ID, wf)
}

func (r *WorkflowRepository) GetWorkflow(ctx context.Context, id string) (*workflow.Workflow, error) {
	doc, err := r.workflows.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var wf workflow.Workflow
	if err := mapToStruct(doc, &wf); err != nil {
		return nil, fmt.Errorf("failed to map document to workflow: %w", err)
	}
	return &wf, nil
}

func (r *WorkflowRepository) GetWorkflowByTrigger(ctx context.Context, appID, triggerID string) (*workflow.Workflow, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{"term": map[string]interface{}{"app_id": appID}},
					{"term": map[string]interface{}{"trigger_id": triggerID}},
				},
			},
		},
		"size": 1,
	}

	env := channelconnection.EnvironmentID(ctx)
	var scope map[string]interface{}
	if env == "default" {
		scope = map[string]interface{}{"bool": map[string]interface{}{"minimum_should_match": 1, "should": []interface{}{map[string]interface{}{"term": map[string]interface{}{"environment_id": "default"}}, map[string]interface{}{"term": map[string]interface{}{"environment_id": ""}}, map[string]interface{}{"bool": map[string]interface{}{"must_not": []interface{}{map[string]interface{}{"exists": map[string]interface{}{"field": "environment_id"}}}}}}}}
	} else {
		scope = map[string]interface{}{"term": map[string]interface{}{"environment_id": env}}
	}
	b := query["query"].(map[string]interface{})["bool"].(map[string]interface{})
	b["must"] = append(b["must"].([]map[string]interface{}), scope)
	result, err := r.workflows.Search(ctx, query)
	if err != nil {
		return nil, err
	}
	if result.Total == 0 {
		return nil, fmt.Errorf("workflow not found for trigger %s in app %s", triggerID, appID)
	}

	var wf workflow.Workflow
	if err := mapToStruct(result.Hits[0], &wf); err != nil {
		return nil, fmt.Errorf("failed to map document to workflow: %w", err)
	}
	return &wf, nil
}

func (r *WorkflowRepository) UpdateWorkflow(ctx context.Context, wf *workflow.Workflow) error {
	wf.UpdatedAt = time.Now()
	return r.workflows.Update(ctx, wf.ID, wf)
}

func (r *WorkflowRepository) DeleteWorkflow(ctx context.Context, id string) error {
	return r.workflows.Delete(ctx, id)
}

func (r *WorkflowRepository) ListWorkflows(ctx context.Context, appID, environmentID string, linkedIDs []string, limit, offset int) ([]*workflow.Workflow, int64, error) {
	var filters []map[string]interface{}
	if len(linkedIDs) > 0 {
		filters = append(filters, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{"term": map[string]interface{}{"app_id": appID}},
					{"terms": map[string]interface{}{"id": linkedIDs}},
				},
				"minimum_should_match": 1,
			},
		})
	} else {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{"app_id": appID},
		})
	}
	if environmentID != "" && environmentID != "default" {
		// Existing indexes may store environment_id as text with a keyword subfield.
		// Use a complete ID match on either mapping.
		filters = append(filters, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{"term": map[string]interface{}{"environment_id": environmentID}},
					{"term": map[string]interface{}{"environment_id.keyword": environmentID}},
				},
				"minimum_should_match": 1,
			},
		})
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": filters,
			},
		},
		"sort": []map[string]interface{}{
			{"created_at": map[string]interface{}{"order": "desc"}},
		},
		"from": offset,
		"size": limit,
	}

	result, err := r.workflows.Search(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var workflows []*workflow.Workflow
	for _, hit := range result.Hits {
		var wf workflow.Workflow
		if err := mapToStruct(hit, &wf); err != nil {
			r.workflows.logger.Error("Failed to map document to workflow", zap.Error(err))
			continue
		}
		workflows = append(workflows, &wf)
	}

	return workflows, result.Total, nil
}

// CountAll returns the total number of workflows across all apps.
func (r *WorkflowRepository) CountAll(ctx context.Context) (int64, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
		},
	}
	return r.workflows.Count(ctx, query)
}

// CountByAppIDs returns the count of workflows belonging to the specified apps.
func (r *WorkflowRepository) CountByAppIDs(ctx context.Context, appIDs []string) (int64, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"terms": map[string]interface{}{
				"app_id": appIDs,
			},
		},
	}
	return r.workflows.Count(ctx, query)
}

// --- Execution CRUD ---

func (r *WorkflowRepository) CreateExecution(ctx context.Context, exec *workflow.WorkflowExecution) error {
	exec.StartedAt = time.Now()
	exec.UpdatedAt = time.Now()
	return r.executions.Create(ctx, exec.ID, exec)
}

func (r *WorkflowRepository) GetExecution(ctx context.Context, id string) (*workflow.WorkflowExecution, error) {
	doc, err := r.executions.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var exec workflow.WorkflowExecution
	if err := mapToStruct(doc, &exec); err != nil {
		return nil, fmt.Errorf("failed to map document to workflow execution: %w", err)
	}
	return &exec, nil
}

func (r *WorkflowRepository) UpdateExecution(ctx context.Context, exec *workflow.WorkflowExecution) error {
	exec.UpdatedAt = time.Now()
	return r.executions.Update(ctx, exec.ID, exec)
}

func (r *WorkflowRepository) ListExecutions(ctx context.Context, workflowID string, limit, offset int) ([]*workflow.WorkflowExecution, int64, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"workflow_id": workflowID,
			},
		},
		"sort": []map[string]interface{}{
			{"started_at": map[string]interface{}{"order": "desc"}},
		},
		"from": offset,
		"size": limit,
	}

	return r.searchExecutionPage(ctx, query)
}

// ListExecutionsByApp supports optional workflow and status filters inside a mandatory
// application and environment boundary. The older filtered method is retained
// for internal compatibility; HTTP service reads use this scoped entry point.
func (r *WorkflowRepository) ListExecutionsByApp(ctx context.Context, appID, workflowID string, status workflow.ExecutionStatus, limit, offset int) ([]*workflow.WorkflowExecution, int64, error) {
	if appID == "" {
		return nil, 0, fmt.Errorf("application scope is required")
	}
	filters := []interface{}{map[string]interface{}{"term": map[string]interface{}{"app_id": appID}}}
	if workflowID != "" {
		filters = append(filters, map[string]interface{}{"term": map[string]interface{}{"workflow_id": workflowID}})
	}
	if status != "" {
		filters = append(filters, map[string]interface{}{"term": map[string]interface{}{"status": string(status)}})
	}
	env := channelconnection.EnvironmentID(ctx)
	if env == "default" {
		filters = append(filters, map[string]interface{}{"bool": map[string]interface{}{
			"minimum_should_match": 1,
			"should": []interface{}{
				map[string]interface{}{"term": map[string]interface{}{"environment_id": "default"}},
				map[string]interface{}{"term": map[string]interface{}{"environment_id": ""}},
				map[string]interface{}{"bool": map[string]interface{}{"must_not": []interface{}{map[string]interface{}{"exists": map[string]interface{}{"field": "environment_id"}}}}},
			},
		}})
	} else {
		filters = append(filters, map[string]interface{}{"term": map[string]interface{}{"environment_id": env}})
	}
	query := map[string]interface{}{
		"query":            map[string]interface{}{"bool": map[string]interface{}{"filter": filters}},
		"sort":             []map[string]interface{}{{"started_at": map[string]interface{}{"order": "desc"}}},
		"from":             offset,
		"size":             limit,
		"track_total_hits": true,
	}
	return r.searchExecutionPage(ctx, query)
}

func (r *WorkflowRepository) searchExecutionPage(ctx context.Context, query map[string]interface{}) ([]*workflow.WorkflowExecution, int64, error) {
	result, err := r.executions.Search(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var executions []*workflow.WorkflowExecution
	for _, hit := range result.Hits {
		var exec workflow.WorkflowExecution
		if err := mapToStruct(hit, &exec); err != nil {
			r.executions.logger.Error("Failed to map document to workflow execution", zap.Error(err))
			continue
		}
		executions = append(executions, &exec)
	}

	return executions, result.Total, nil
}

func (r *WorkflowRepository) GetActiveExecutions(ctx context.Context, userID, workflowID string) ([]*workflow.WorkflowExecution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{"term": map[string]interface{}{"user_id": userID}},
					{"term": map[string]interface{}{"workflow_id": workflowID}},
					{"term": map[string]interface{}{"status": string(workflow.ExecStatusRunning)}},
				},
			},
		},
		"size": 100,
	}

	result, err := r.executions.Search(ctx, query)
	if err != nil {
		return nil, err
	}

	var executions []*workflow.WorkflowExecution
	for _, hit := range result.Hits {
		var exec workflow.WorkflowExecution
		if err := mapToStruct(hit, &exec); err != nil {
			r.executions.logger.Error("Failed to map document to workflow execution", zap.Error(err))
			continue
		}
		executions = append(executions, &exec)
	}

	return executions, nil
}

func (r *WorkflowRepository) GetStaleExecutions(ctx context.Context, staleSince time.Time, limit int) ([]*workflow.WorkflowExecution, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{"term": map[string]interface{}{"status": string(workflow.ExecStatusRunning)}},
					{"range": map[string]interface{}{
						"updated_at": map[string]interface{}{
							"lt": staleSince.Format(time.RFC3339),
						},
					}},
				},
			},
		},
		"size": limit,
	}

	result, err := r.executions.Search(ctx, query)
	if err != nil {
		return nil, err
	}

	var executions []*workflow.WorkflowExecution
	for _, hit := range result.Hits {
		var exec workflow.WorkflowExecution
		if err := mapToStruct(hit, &exec); err != nil {
			r.executions.logger.Error("Failed to map document to workflow execution", zap.Error(err))
			continue
		}
		executions = append(executions, &exec)
	}

	return executions, nil
}
