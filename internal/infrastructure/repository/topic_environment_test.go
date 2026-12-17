package repository

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"go.uber.org/zap"
)

func TestTopicEnvironmentQueries(t *testing.T) {
	for _, env := range []string{"default", "dev"} {
		calls := 0
		client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: workflowHistoryTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			b, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			require.Contains(t, string(b), `"app_id":"cedar"`)
			if env == "dev" {
				require.Contains(t, string(b), `"environment_id.keyword":"dev"`)
				require.NotContains(t, string(b), `"must_not"`)
			} else {
				require.Contains(t, string(b), `"environment_id":"default"`)
				require.Contains(t, string(b), `"must_not"`)
			}
			return workflowHistoryResponse(req, 200, `{"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`), nil
		})})
		require.NoError(t, err)
		r := NewTopicRepository(client, zap.NewNop())
		ctx := channelconnection.WithEnvironment(context.Background(), env)
		_, _, err = r.List(ctx, "cedar", env, nil, 10, 0)
		require.NoError(t, err)
		_, err = r.GetByKey(ctx, "cedar", "dispatch")
		require.Error(t, err)
		require.Equal(t, 2, calls)
	}
}
