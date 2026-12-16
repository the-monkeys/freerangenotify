package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"strings"
)

// Only an explicit create conflict proves that a document already exists.
var errBulkAlreadyExists = errors.New("storage rejected row (status 409)")

// BulkDocument keeps request and response order stable, including repeated payload values.
type BulkDocument struct {
	CreateOnly bool
	ID         string
	Document   any
}

// BulkCreateResults returns one error per item. A request/decode error has an unknown
// write outcome; callers must not publish, trigger hooks, or automatically retry it.
func (r *BaseRepository) BulkCreateResults(ctx context.Context, documents []BulkDocument) ([]error, error) {
	if len(documents) == 0 {
		return nil, nil
	}
	var body strings.Builder
	seen := make(map[string]bool, len(documents))
	for _, doc := range documents {
		if doc.ID == "" || seen[doc.ID] {
			return nil, fmt.Errorf("bulk document IDs must be nonempty and unique")
		}
		seen[doc.ID] = true
		operation := "index"
		if doc.CreateOnly {
			operation = "create"
		}
		action, _ := json.Marshal(map[string]any{operation: map[string]string{"_index": r.indexName, "_id": doc.ID}})
		data, err := json.Marshal(doc.Document)
		if err != nil {
			return nil, fmt.Errorf("marshal bulk document: %w", err)
		}
		body.Write(action)
		body.WriteByte('\n')
		body.Write(data)
		body.WriteByte('\n')
	}
	req := esapi.BulkRequest{Body: strings.NewReader(body.String()), Refresh: string(r.defaultRefresh)}
	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("bulk write outcome unknown: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return nil, fmt.Errorf("bulk request rejected (status %d)", res.StatusCode)
	}
	var result struct {
		Items []map[string]struct {
			ID     string          `json:"_id"`
			Status int             `json:"status"`
			Error  json.RawMessage `json:"error"`
		} `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("bulk response outcome unknown: %w", err)
	}
	if len(result.Items) != len(documents) {
		return nil, fmt.Errorf("incomplete bulk response: write outcome unknown")
	}
	outcomes := make([]error, len(documents))
	for i, item := range result.Items {
		operation := "index"
		if documents[i].CreateOnly {
			operation = "create"
		}
		write, ok := item[operation]
		if !ok || write.ID != documents[i].ID || write.Status == 0 {
			return nil, fmt.Errorf("invalid bulk item response: write outcome unknown")
		}
		if documents[i].CreateOnly && write.Status == 409 {
			outcomes[i] = errBulkAlreadyExists
			continue
		}
		if write.Status < 200 || write.Status >= 300 || (len(write.Error) > 0 && string(write.Error) != "null") {
			outcomes[i] = fmt.Errorf("storage rejected row (status %d)", write.Status)
		}
	}
	return outcomes, nil
}
