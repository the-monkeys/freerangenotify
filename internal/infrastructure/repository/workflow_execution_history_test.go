package repository

import (
	"context"
	"encoding/json"
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"go.uber.org/zap"
	"io"
	"net/http"
	"strings"
	"testing"
)

type workflowHistoryTransport func(*http.Request) (*http.Response, error)

func (f workflowHistoryTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func workflowHistoryResponse(r *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"X-Elastic-Product": {"Elasticsearch"}, "Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}
}
func workflowHistoryRepository(t *testing.T, fn workflowHistoryTransport) *WorkflowRepository {
	t.Helper()
	client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: fn})
	require.NoError(t, err)
	return NewWorkflowRepository(client, zap.NewNop()).(*WorkflowRepository)
}
func TestWorkflowExecutionHistoryQueryScopesAllAndFilteredPages(t *testing.T) {
	for _, workflowID := range []string{"", "owned-workflow"} {
		t.Run("filter="+workflowID, func(t *testing.T) {
			repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
				require.Equal(t, "/workflow_executions/_search", r.URL.Path)
				var q map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&q))
				filters := q["query"].(map[string]interface{})["bool"].(map[string]interface{})["filter"].([]interface{})
				require.Equal(t, map[string]interface{}{"term": map[string]interface{}{"app_id": "owned-app"}}, filters[0])
				index := 1
				if workflowID != "" {
					require.Equal(t, map[string]interface{}{"term": map[string]interface{}{"workflow_id": workflowID}}, filters[index])
					index++
				}
				require.Len(t, filters, index+1)
				scope := filters[index].(map[string]interface{})["bool"].(map[string]interface{})
				require.Equal(t, float64(1), scope["minimum_should_match"])
				should := scope["should"].([]interface{})
				require.Equal(t, map[string]interface{}{"term": map[string]interface{}{"environment_id": "default"}}, should[0])
				require.Equal(t, map[string]interface{}{"term": map[string]interface{}{"environment_id": ""}}, should[1])
				require.Equal(t, map[string]interface{}{"bool": map[string]interface{}{"must_not": []interface{}{map[string]interface{}{"exists": map[string]interface{}{"field": "environment_id"}}}}}, should[2])
				require.Equal(t, float64(2), q["from"])
				require.Equal(t, float64(1), q["size"])
				require.Equal(t, true, q["track_total_hits"])
				require.Equal(t, []interface{}{map[string]interface{}{"started_at": map[string]interface{}{"order": "desc"}}}, q["sort"])
				return workflowHistoryResponse(r, 200, `{"hits":{"total":{"value":12001,"relation":"eq"},"hits":[{"_id":"owned-execution","_source":{"id":"owned-execution","app_id":"owned-app","workflow_id":"owned-workflow","status":"completed"}}]}}`), nil
			})
			rows, total, err := repo.ListExecutionsByApp(context.Background(), "owned-app", workflowID, "", 1, 2)
			require.NoError(t, err)
			require.EqualValues(t, 12001, total)
			require.Len(t, rows, 1)
			require.Equal(t, "owned-execution", rows[0].ID)
			require.Equal(t, "owned-app", rows[0].AppID)
		})
	}
}
func TestWorkflowExecutionHistoryQueryKeepsSelectedEnvironment(t *testing.T) {
	repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
		var q map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&q))
		filters := q["query"].(map[string]interface{})["bool"].(map[string]interface{})["filter"].([]interface{})
		require.Equal(t, []interface{}{
			map[string]interface{}{"term": map[string]interface{}{"app_id": "owned-app"}},
			map[string]interface{}{"term": map[string]interface{}{"status": "failed"}},
			map[string]any{"bool": map[string]any{"minimum_should_match": float64(1), "should": []any{map[string]any{"term": map[string]any{"environment_id": "development"}}, map[string]any{"term": map[string]any{"environment_id.keyword": "development"}}}}},
		}, filters)
		require.EqualValues(t, 1, q["size"])
		require.EqualValues(t, 2, q["from"])
		require.Equal(t, true, q["track_total_hits"])
		return workflowHistoryResponse(r, 200, `{"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`), nil
	})
	rows, total, err := repo.ListExecutionsByApp(channelconnection.WithEnvironment(context.Background(), "development"), "owned-app", "", workflow.ExecStatusFailed, 1, 2)
	require.NoError(t, err)
	require.Empty(t, rows)
	require.Zero(t, total)
}
func TestWorkflowExecutionHistoryQueryRefusesMissingApplication(t *testing.T) {
	calls := 0
	repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
		calls++
		return workflowHistoryResponse(r, 200, `{}`), nil
	})
	_, _, err := repo.ListExecutionsByApp(context.Background(), "", "", "", 20, 0)
	require.Error(t, err)
	require.Zero(t, calls)
}
func TestWorkflowExecutionHistoryLegacyFilteredQueryRemainsAvailable(t *testing.T) {
	repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
		var q map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&q))
		require.Equal(t, map[string]interface{}{"term": map[string]interface{}{"workflow_id": "owned-workflow"}}, q["query"])
		return workflowHistoryResponse(r, 200, `{"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`), nil
	})
	_, _, err := repo.ListExecutions(context.Background(), "owned-workflow", 20, 0)
	require.NoError(t, err)
}
