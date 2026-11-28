package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

// ApplicationRepository implements the application domain repository interface
type ApplicationRepository struct {
	*BaseRepository
}

// NewApplicationRepository creates a new application repository
func NewApplicationRepository(client *elasticsearch.Client, logger *zap.Logger) application.Repository {
	return &ApplicationRepository{
		BaseRepository: NewBaseRepository(client, "applications", logger, RefreshWaitFor),
	}
}

// Create creates a new application
func (r *ApplicationRepository) Create(ctx context.Context, app *application.Application) error {
	app.CreatedAt = time.Now()
	app.UpdatedAt = time.Now()
	data, err := json.Marshal(app)
	if err != nil {
		return err
	}
	res, err := r.client.Index(r.indexName, bytes.NewReader(data), r.client.Index.WithDocumentID(app.AppID), r.client.Index.WithOpType("create"), r.client.Index.WithRefresh(string(r.defaultRefresh)), r.client.Index.WithContext(ctx))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	if res.StatusCode == 409 {
		return apperrors.Conflict("Application already exists")
	}
	if res.IsError() {
		return fmt.Errorf("application creation HTTP %d", res.StatusCode)
	}
	return nil
}

// GetByID retrieves an application by ID
func (r *ApplicationRepository) GetByID(ctx context.Context, appID string) (*application.Application, error) {
	doc, err := r.BaseRepository.GetByID(ctx, appID)
	if err != nil {
		return nil, err
	}

	var app application.Application
	if err := mapToStruct(doc, &app); err != nil {
		return nil, fmt.Errorf("failed to map document to application: %w", err)
	}

	return &app, nil
}

// GetByAPIKey retrieves an application by API key
func (r *ApplicationRepository) GetByAPIKey(ctx context.Context, apiKey string) (*application.Application, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"api_key": apiKey,
			},
		},
	}

	result, err := r.BaseRepository.Search(ctx, query)
	if err != nil {
		return nil, err
	}

	if result.Total == 0 {
		return nil, fmt.Errorf("application not found")
	}

	var app application.Application
	if err := mapToStruct(result.Hits[0], &app); err != nil {
		return nil, fmt.Errorf("failed to map document to application: %w", err)
	}

	return &app, nil
}

// Update updates an existing application.
//
// Uses Replace (full-document upsert) rather than the partial _update path.
// Application Settings contains many slice / pointer / map fields tagged
// `omitempty` (CustomProviders, ProviderFallbacks, Slack, Discord, WhatsApp,
// SMS, EmailConfig, etc). With a partial update those fields are silently
// dropped from the request body when they become empty, leaving the stale
// previous value in Elasticsearch — e.g. deleting the last custom provider
// would appear to succeed but the provider would resurrect on the next read.
// Replace persists the full document, including cleared fields.
func (r *ApplicationRepository) Update(ctx context.Context, app *application.Application) error {
	app.UpdatedAt = time.Now()
	return r.BaseRepository.Replace(ctx, app.AppID, app)
}

// Delete deletes an application
func (r *ApplicationRepository) Delete(ctx context.Context, appID string) error {
	return r.BaseRepository.Delete(ctx, appID)
}

// List lists applications with pagination
func (r *ApplicationRepository) List(ctx context.Context, filter application.ApplicationFilter) ([]*application.Application, error) {
	query := r.buildApplicationQuery(filter)

	result, err := r.BaseRepository.Search(ctx, query)
	if err != nil {
		return nil, err
	}

	var applications []*application.Application
	for _, hit := range result.Hits {
		var app application.Application
		if err := mapToStruct(hit, &app); err != nil {
			r.logger.Error("Failed to map document to application", zap.Error(err))
			continue
		}
		applications = append(applications, &app)
	}

	return applications, nil
}

// buildApplicationQuery builds Elasticsearch query from filter
func (r *ApplicationRepository) buildApplicationQuery(filter application.ApplicationFilter) map[string]interface{} {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
		},
	}

	var filters []map[string]interface{}

	// Always filter by admin_user_id if provided
	if filter.AdminUserID != "" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"admin_user_id": filter.AdminUserID,
			},
		})
	}
	if filter.TenantID != "" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"tenant_id": filter.TenantID,
			},
		})
	}
	if len(filter.TenantIDs) > 0 {
		filters = append(filters, map[string]interface{}{
			"terms": map[string]interface{}{
				"tenant_id": filter.TenantIDs,
			},
		})
	}

	if filter.AppName != "" {
		filters = append(filters, map[string]interface{}{
			"match": map[string]interface{}{
				"app_name": filter.AppName,
			},
		})
	}

	if len(filters) > 0 {
		query["query"] = map[string]interface{}{
			"bool": map[string]interface{}{
				"must": filters,
			},
		}
	}

	// Add pagination
	if filter.Offset > 0 {
		query["from"] = filter.Offset
	}
	if filter.Limit > 0 {
		query["size"] = filter.Limit
	}

	// Add sorting
	query["sort"] = []map[string]interface{}{
		{
			"created_at": map[string]interface{}{
				"order": "desc",
			},
		},
	}

	return query
}

// RegenerateAPIKey regenerates the API key for an application
func (r *ApplicationRepository) RegenerateAPIKey(ctx context.Context, appID string) (string, error) {
	// This would typically generate a new API key
	// For now, we'll create a simple implementation
	newAPIKey := fmt.Sprintf("frn_%d", time.Now().Unix())

	updateDoc := map[string]interface{}{
		"api_key":    newAPIKey,
		"updated_at": time.Now(),
	}

	if err := r.BaseRepository.Update(ctx, appID, updateDoc); err != nil {
		return "", err
	}

	return newAPIKey, nil
}
