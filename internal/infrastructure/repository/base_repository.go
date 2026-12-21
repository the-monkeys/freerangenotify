package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

// RefreshPolicy controls Elasticsearch index refresh behavior after writes.
type RefreshPolicy string

const (
	RefreshTrue    RefreshPolicy = "true"     // Force immediate refresh (slowest, strongest consistency)
	RefreshWaitFor RefreshPolicy = "wait_for" // Wait for next refresh cycle (balanced)
	RefreshFalse   RefreshPolicy = ""         // No refresh, accept near-real-time (fastest)
)

// BaseRepository provides common Elasticsearch operations
type BaseRepository struct {
	client         *elasticsearch.Client
	indexName      string
	logger         *zap.Logger
	defaultRefresh RefreshPolicy
}

// NewBaseRepository creates a new base repository
func NewBaseRepository(client *elasticsearch.Client, indexName string, logger *zap.Logger, opts ...RefreshPolicy) *BaseRepository {
	refresh := RefreshFalse
	if len(opts) > 0 {
		refresh = opts[0]
	}
	return &BaseRepository{
		client:         client,
		indexName:      indexName,
		logger:         logger,
		defaultRefresh: refresh,
	}
}

// QueryResult represents a search result
type QueryResult struct {
	Total    int64                    `json:"total"`
	Hits     []map[string]interface{} `json:"hits"`
	LastSort []interface{}            `json:"last_sort,omitempty"`
}

// Create creates a new document
func (r *BaseRepository) Create(ctx context.Context, id string, document interface{}) error {
	data, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      r.indexName,
		DocumentID: id,
		Body:       strings.NewReader(string(data)),
		Refresh:    string(r.defaultRefresh),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to create document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}

	r.logger.Debug("Document created",
		zap.String("index", r.indexName),
		zap.String("id", id))

	return nil
}

// GetByID retrieves a document by its ID
func (r *BaseRepository) GetByID(ctx context.Context, id string) (map[string]interface{}, error) {
	req := esapi.GetRequest{
		Index:      r.indexName,
		DocumentID: id,
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return nil, errors.NotFound(r.indexName, id)
	}

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Extract the source document
	if source, exists := result["_source"]; exists {
		if sourceMap, ok := source.(map[string]interface{}); ok {
			return sourceMap, nil
		}
	}

	return result, nil
}

// Update updates an existing document
func (r *BaseRepository) Update(ctx context.Context, id string, document interface{}) error {
	return r.updateWithRefresh(ctx, id, document, r.defaultRefresh)
}

func (r *BaseRepository) updateWithRefresh(ctx context.Context, id string, document interface{}, refresh RefreshPolicy) error {
	data, err := json.Marshal(map[string]interface{}{
		"doc": document,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	req := esapi.UpdateRequest{
		Index:      r.indexName,
		DocumentID: id,
		Body:       strings.NewReader(string(data)),
		Refresh:    string(refresh),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}

	r.logger.Debug("Document updated",
		zap.String("index", r.indexName),
		zap.String("id", id))

	return nil
}

// Replace performs a full-document upsert via the Elasticsearch _index API.
//
// Unlike Update (which uses the _update endpoint with a partial {"doc": ...}
// merge), Replace overwrites the stored document with the provided one in a
// single atomic operation. Use this when the caller has loaded the full
// domain object, mutated it, and needs every field — including ones that
// have become empty/nil/zero — to be persisted exactly as given.
//
// The partial-update path silently drops fields tagged `omitempty` once they
// become empty, which means clearing the last element of a slice or unsetting
// a pointer never reaches the index. Replace avoids that class of bug.
func (r *BaseRepository) Replace(ctx context.Context, id string, document interface{}) error {
	data, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      r.indexName,
		DocumentID: id,
		Body:       strings.NewReader(string(data)),
		Refresh:    string(r.defaultRefresh),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to replace document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}

	r.logger.Debug("Document replaced",
		zap.String("index", r.indexName),
		zap.String("id", id))

	return nil
}

// Delete deletes a document by its ID
func (r *BaseRepository) Delete(ctx context.Context, id string) error {
	req := esapi.DeleteRequest{
		Index:      r.indexName,
		DocumentID: id,
		Refresh:    string(r.defaultRefresh),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return errors.NotFound(r.indexName, id)
	}

	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}

	r.logger.Debug("Document deleted",
		zap.String("index", r.indexName),
		zap.String("id", id))

	return nil
}

// DeleteByQuery deletes multiple documents matching a query
func (r *BaseRepository) DeleteByQuery(ctx context.Context, query map[string]interface{}) error {
	return r.deleteByQuery(ctx, query, nil)
}

func (r *BaseRepository) deleteByQuery(ctx context.Context, query map[string]interface{}, deleted *int) error {
	data, err := json.Marshal(query)
	if err != nil {
		return fmt.Errorf("failed to marshal query: %w", err)
	}

	// Bulk query APIs do not accept wait_for; refresh synchronously for either
	// policy that promises search visibility before returning.
	refresh := r.defaultRefresh == RefreshTrue || r.defaultRefresh == RefreshWaitFor
	req := esapi.DeleteByQueryRequest{
		Index:   []string{r.indexName},
		Body:    strings.NewReader(string(data)),
		Refresh: &refresh,
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to execute delete by query: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}

	if deleted != nil {
		var result struct {
			Deleted   *int              `json:"deleted"`
			TimedOut  bool              `json:"timed_out"`
			Conflicts int               `json:"version_conflicts"`
			Failures  []json.RawMessage `json:"failures"`
		}
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			return fmt.Errorf("decode deletion result: %w", err)
		}
		if result.Deleted == nil || result.TimedOut || result.Conflicts != 0 || len(result.Failures) > 0 {
			return fmt.Errorf("incomplete deletion result")
		}
		*deleted = *result.Deleted
	}

	r.logger.Debug("Delete by query completed",
		zap.String("index", r.indexName))

	return nil
}

// Search performs a search query
func (r *BaseRepository) Search(ctx context.Context, query map[string]interface{}) (*QueryResult, error) {
	return r.search(ctx, query, false)
}

// search optionally treats a missing index as an empty store. Only repositories
// whose index is created by their first write should opt into that behavior.
func (r *BaseRepository) search(ctx context.Context, query map[string]interface{}, missingIndexIsEmpty bool) (*QueryResult, error) {
	data, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{r.indexName},
		Body:  strings.NewReader(string(data)),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		if missingIndexIsEmpty && res.StatusCode == 404 {
			body, readErr := io.ReadAll(res.Body)
			if readErr != nil {
				return nil, fmt.Errorf("failed to read search error: %w", readErr)
			}
			var failure struct {
				Error struct {
					Type  string `json:"type"`
					Index string `json:"index"`
				} `json:"error"`
			}
			if json.Unmarshal(body, &failure) == nil && failure.Error.Type == "index_not_found_exception" && failure.Error.Index == r.indexName {
				return &QueryResult{}, nil
			}
			return nil, fmt.Errorf("elasticsearch error: [%s] %s", res.Status(), body)
		}
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Extract hits
	hits, ok := result["hits"].(map[string]interface{})
	if !ok {
		return &QueryResult{}, nil
	}

	total := int64(0)
	if totalObj, exists := hits["total"]; exists {
		if totalMap, ok := totalObj.(map[string]interface{}); ok {
			if value, exists := totalMap["value"]; exists {
				if totalFloat, ok := value.(float64); ok {
					total = int64(totalFloat)
				}
			}
		}
	}

	var documents []map[string]interface{}
	var lastSort []interface{}
	if hitsList, exists := hits["hits"]; exists {
		if hitsArray, ok := hitsList.([]interface{}); ok {
			for _, hit := range hitsArray {
				if hitMap, ok := hit.(map[string]interface{}); ok {
					if source, exists := hitMap["_source"]; exists {
						if sourceMap, ok := source.(map[string]interface{}); ok {
							documents = append(documents, sourceMap)
						}
					}
					if sortVals, exists := hitMap["sort"]; exists {
						if sortArr, ok := sortVals.([]interface{}); ok {
							lastSort = sortArr
						}
					}
				}
			}
		}
	}

	return &QueryResult{
		Total:    total,
		Hits:     documents,
		LastSort: lastSort,
	}, nil
}

// BulkUpdate updates multiple documents in a single request (partial update)
func (r *BaseRepository) BulkUpdate(ctx context.Context, documents map[string]interface{}) error {
	return r.BulkUpdateWithRefresh(ctx, documents, r.defaultRefresh)
}

// BulkUpdateWithRefresh overrides search consistency for this call only.
func (r *BaseRepository) BulkUpdateWithRefresh(ctx context.Context, documents map[string]interface{}, refresh RefreshPolicy) error {
	if len(documents) == 0 {
		return nil
	}
	var body strings.Builder
	ids := make([]string, 0, len(documents))
	for id := range documents {
		if id == "" {
			return fmt.Errorf("bulk update document IDs must be nonempty")
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		document := documents[id]
		// Add update action
		action := map[string]interface{}{
			"update": map[string]interface{}{
				"_index": r.indexName,
				"_id":    id,
			},
		}
		actionData, _ := json.Marshal(action)
		body.Write(actionData)
		body.WriteString("\n")

		// Add document wrapper for update
		updateDoc := map[string]interface{}{
			"doc": document,
		}
		docData, err := json.Marshal(updateDoc)
		if err != nil {
			return fmt.Errorf("invalid bulk update document")
		}
		body.Write(docData)
		body.WriteString("\n")
	}

	req := esapi.BulkRequest{
		Body:    strings.NewReader(body.String()),
		Refresh: string(refresh),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("bulk update outcome unknown")
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk update request rejected (status %d)", res.StatusCode)
	}
	var result struct {
		Errors *bool `json:"errors"`
		Items  []map[string]struct {
			ID     string          `json:"_id"`
			Status int             `json:"status"`
			Error  json.RawMessage `json:"error"`
		} `json:"items"`
	}
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&result); err != nil {
		return fmt.Errorf("invalid bulk update response; outcome unknown")
	}
	var extra interface{}
	if decoder.Decode(&extra) != io.EOF || result.Errors == nil || len(result.Items) != len(ids) {
		return fmt.Errorf("incomplete bulk update response; outcome unknown")
	}
	for i, item := range result.Items {
		write, ok := item["update"]
		if !ok || len(item) != 1 || write.ID != ids[i] || write.Status == 0 {
			return fmt.Errorf("invalid bulk update item; outcome unknown")
		}
		if write.Status < 200 || write.Status >= 300 || (len(write.Error) > 0 && strings.TrimSpace(string(write.Error)) != "null") {
			return fmt.Errorf("bulk update row rejected (status %d)", write.Status)
		}
	}
	if *result.Errors {
		return fmt.Errorf("bulk update contains failed rows")
	}

	r.logger.Debug("Bulk update completed",
		zap.String("index", r.indexName),
		zap.Int("count", len(documents)))

	return nil
}

// BulkCreate creates multiple documents in a single request
func (r *BaseRepository) BulkCreate(ctx context.Context, documents map[string]interface{}) error {
	ordered := make([]BulkDocument, 0, len(documents))
	ids := make([]string, 0, len(documents))
	for id := range documents {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		ordered = append(ordered, BulkDocument{ID: id, Document: documents[id]})
	}
	outcomes, err := r.BulkCreateResults(ctx, ordered)
	if err != nil {
		return err
	}
	for _, itemErr := range outcomes {
		if itemErr != nil {
			return itemErr
		}
	}
	return nil
}

// Count returns the number of documents matching a query
func (r *BaseRepository) Count(ctx context.Context, query map[string]interface{}) (int64, error) {
	data, err := json.Marshal(query)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal query: %w", err)
	}

	req := esapi.CountRequest{
		Index: []string{r.indexName},
		Body:  strings.NewReader(string(data)),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return 0, fmt.Errorf("failed to execute count: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return 0, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	if count, exists := result["count"]; exists {
		if countFloat, ok := count.(float64); ok {
			return int64(countFloat), nil
		}
	}

	return 0, nil
}

// CreateWithRefresh creates a new document with an explicit per-call refresh policy.
func (r *BaseRepository) CreateWithRefresh(ctx context.Context, id string, document interface{}, refresh RefreshPolicy) error {
	data, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}
	req := esapi.IndexRequest{
		Index:      r.indexName,
		DocumentID: id,
		Body:       strings.NewReader(string(data)),
		Refresh:    string(refresh),
	}
	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to create document: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}
	r.logger.Debug("Document created",
		zap.String("index", r.indexName),
		zap.String("id", id))
	return nil
}

// UpdateByQuery performs an atomic bulk update using Elasticsearch's _update_by_query API.
func (r *BaseRepository) UpdateByQuery(ctx context.Context, query map[string]interface{}) (int64, error) {
	data, err := json.Marshal(query)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal query: %w", err)
	}
	refresh := r.defaultRefresh == RefreshTrue || r.defaultRefresh == RefreshWaitFor
	req := esapi.UpdateByQueryRequest{
		Index:   []string{r.indexName},
		Body:    strings.NewReader(string(data)),
		Refresh: &refresh,
	}
	res, err := req.Do(ctx, r.client)
	if err != nil {
		return 0, fmt.Errorf("failed to execute update by query: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return 0, fmt.Errorf("elasticsearch error: %s", res.String())
	}
	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}
	updated := int64(0)
	if val, ok := result["updated"].(float64); ok {
		updated = int64(val)
	}
	return updated, nil
}

// ScriptUpdate performs an atomic field update using an Elasticsearch update script.
func (r *BaseRepository) ScriptUpdate(ctx context.Context, id string, script map[string]interface{}) error {
	data, err := json.Marshal(script)
	if err != nil {
		return fmt.Errorf("failed to marshal script: %w", err)
	}
	retry := 5
	req := esapi.UpdateRequest{
		Index:           r.indexName,
		DocumentID:      id,
		Body:            strings.NewReader(string(data)),
		Refresh:         string(r.defaultRefresh),
		RetryOnConflict: &retry,
	}
	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to execute script update: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}
	return nil
}

// Exists checks if a document exists
func (r *BaseRepository) Exists(ctx context.Context, id string) (bool, error) {
	req := esapi.ExistsRequest{
		Index:      r.indexName,
		DocumentID: id,
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}
	defer res.Body.Close()

	return res.StatusCode == 200, nil
}

// SearchWithCursor performs a search and returns results with a cursor for the next page.
func (r *BaseRepository) SearchWithCursor(ctx context.Context, query map[string]interface{}) (*QueryResult, string, error) {
	result, err := r.Search(ctx, query)
	if err != nil {
		return nil, "", err
	}
	cursor := EncodeCursor(result.LastSort)
	return result, cursor, nil
}
