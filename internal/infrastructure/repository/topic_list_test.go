package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestTopicListMatchesLinkedDocumentIDsWithinEnvironment(t *testing.T) {
	client, err := elasticsearch.NewClient(elasticsearch.Config{
		DisableRetry: true,
		Transport: fileListTransport(func(r *http.Request) (*http.Response, error) {
			require.Equal(t, "/topics/_search", r.URL.Path)
			var query json.RawMessage
			require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
			require.JSONEq(t, `{
				"query":{"bool":{"must":[
					{"bool":{"should":[{"term":{"app_id":"target-app"}},{"ids":{"values":["linked-topic"]}}],"minimum_should_match":1}},
					{"bool":{"minimum_should_match":1,"should":[{"term":{"environment_id":"development"}},{"term":{"environment_id.keyword":"development"}}]}}
				]}},
				"from":0,"size":20,"sort":[{"created_at":{"order":"desc"}}]
			}`, string(query))
			return fileListResponse(r, 200, `{"hits":{"total":{"value":1,"relation":"eq"},"hits":[{"_id":"linked-topic","_source":{"id":"linked-topic","app_id":"source-app","name":"Shared topic","environment_id":"development"}}]}}`), nil
		}),
	})
	require.NoError(t, err)
	repo := NewTopicRepository(client, zap.NewNop())
	rows, total, err := repo.List(context.Background(), "target-app", "development", []string{"linked-topic"}, 20, 0)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, rows, 1)
	require.Equal(t, "linked-topic", rows[0].ID)
	require.Equal(t, "source-app", rows[0].AppID)
}
