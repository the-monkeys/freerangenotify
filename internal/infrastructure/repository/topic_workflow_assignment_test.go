package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/topic"
	"go.uber.org/zap"
)

func TestTopicUpdateSendsEmptyWorkflowToElasticsearch(t *testing.T) {
	client, err := elasticsearch.NewClient(elasticsearch.Config{
		DisableRetry: true,
		Transport: fileListTransport(func(r *http.Request) (*http.Response, error) {
			require.Equal(t, "/topics/_update/test-topic", r.URL.Path)
			var payload struct {
				Doc map[string]interface{} `json:"doc"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
			require.Equal(t, "", payload.Doc["on_subscribe_trigger_id"])
			require.Equal(t, "test-app", payload.Doc["app_id"])
			return fileListResponse(r, 200, `{"result":"updated"}`), nil
		}),
	})
	require.NoError(t, err)
	repository := NewTopicRepository(client, zap.NewNop())

	require.NoError(t, repository.Update(context.Background(), &topic.Topic{
		ID: "test-topic", AppID: "test-app",
	}))
}
