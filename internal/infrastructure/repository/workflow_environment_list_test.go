package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWorkflowListMatchesSelectedEnvironmentOnLegacyAndNewIndexes(t *testing.T) {
	const appID = "test-app"
	const environmentID = "ebf80e3e-8ad0-476d-ac0d-24028d2c2130"
	repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
		require.Equal(t, "/workflows/_search", r.URL.Path)
		var query struct {
			Query struct {
				Bool struct {
					Must []json.RawMessage `json:"must"`
				} `json:"bool"`
			} `json:"query"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
		require.Len(t, query.Query.Bool.Must, 2)
		require.JSONEq(t, `{"term":{"app_id":"test-app"}}`, string(query.Query.Bool.Must[0]))
		require.JSONEq(t, `{
			"bool": {
				"should": [
					{"term": {"environment_id": "ebf80e3e-8ad0-476d-ac0d-24028d2c2130"}},
					{"term": {"environment_id.keyword": "ebf80e3e-8ad0-476d-ac0d-24028d2c2130"}}
				],
				"minimum_should_match": 1
			}
		}`, string(query.Query.Bool.Must[1]))
		return workflowHistoryResponse(r, 200, `{"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`), nil
	})
	_, _, err := repo.ListWorkflows(context.Background(), appID, environmentID, nil, 20, 0)
	require.NoError(t, err)
}
