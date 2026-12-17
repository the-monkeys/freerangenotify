package repository_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/repository"
	"go.uber.org/zap"
)

func bulkUpdateResponse(ids []string) map[string]any {
	items := make([]any, len(ids))
	for i, id := range ids {
		items[i] = map[string]any{"update": map[string]any{"_id": id, "_index": "fixture-v1", "status": 200}}
	}
	return map[string]any{"errors": false, "items": items}
}

func exerciseBulkUpdate(t *testing.T, documents map[string]any, response func([]string) string) (error, int) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		scanner := bufio.NewScanner(r.Body)
		var ids []string
		for scanner.Scan() {
			var action struct {
				Update struct {
					ID string `json:"_id"`
				} `json:"update"`
			}
			_ = json.Unmarshal(scanner.Bytes(), &action)
			ids = append(ids, action.Update.ID)
			scanner.Scan()
		}
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response(ids)))
	}))
	defer server.Close()
	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
	require.NoError(t, err)
	err = repository.NewBaseRepository(client, "fixture", zap.NewNop()).BulkUpdate(context.Background(), documents)
	return err, int(calls.Load())
}

func TestBulkUpdateValidatesEveryStorageOutcome(t *testing.T) {
	for _, cause := range []string{"item failure", "errors flag", "missing items", "duplicate ID", "foreign ID", "missing status", "wrong operation", "missing errors flag", "malformed JSON", "trailing JSON"} {
		t.Run(cause, func(t *testing.T) {
			err, calls := exerciseBulkUpdate(t, map[string]any{"a": map[string]any{"status": "read"}, "b": map[string]any{"status": "read"}}, func(ids []string) string {
				response := bulkUpdateResponse(ids)
				items := response["items"].([]any)
				last := items[1].(map[string]any)["update"].(map[string]any)
				switch cause {
				case "item failure":
					last["status"] = 409
					last["error"] = map[string]any{"reason": "private document bytes"}
				case "errors flag":
					response["errors"] = true
				case "missing items":
					response["items"] = items[:1]
				case "duplicate ID":
					last["_id"] = ids[0]
				case "foreign ID":
					last["_id"] = "unrequested"
				case "missing status":
					delete(last, "status")
				case "wrong operation":
					items[1] = map[string]any{"index": last}
				case "missing errors flag":
					delete(response, "errors")
				case "malformed JSON":
					return "{"
				}
				wire, _ := json.Marshal(response)
				if cause == "trailing JSON" {
					return string(wire) + "{}"
				}
				return string(wire)
			})
			require.Error(t, err, "HTTP200 alone cannot confirm the requested status updates")
			require.NotContains(t, err.Error(), "private document bytes")
			require.Equal(t, 1, calls, "unknown/failed writes must not be automatically retried")
		})
	}
}

func TestBulkUpdateRetainsSuccessfulAliasResponse(t *testing.T) {
	err, calls := exerciseBulkUpdate(t, map[string]any{"a": map[string]any{"status": "read"}, "b": map[string]any{"status": "read"}}, func(ids []string) string { wire, _ := json.Marshal(bulkUpdateResponse(ids)); return string(wire) })
	require.NoError(t, err)
	require.Equal(t, 1, calls, "a concrete backing index in the response must remain compatible with an alias request")
}

func TestBulkUpdateRejectsInvalidDocumentBeforeRequest(t *testing.T) {
	err, calls := exerciseBulkUpdate(t, map[string]any{"a": func() {}}, func(ids []string) string { wire, _ := json.Marshal(bulkUpdateResponse(ids)); return string(wire) })
	require.Error(t, err)
	require.Zero(t, calls)
}

func TestBulkUpdateEmptyIsNoOperation(t *testing.T) {
	err, calls := exerciseBulkUpdate(t, nil, func(ids []string) string { wire, _ := json.Marshal(bulkUpdateResponse(ids)); return string(wire) })
	require.NoError(t, err)
	require.Zero(t, calls)
}
