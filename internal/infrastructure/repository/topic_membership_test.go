package repository

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestTopicMembershipCreateOnly(t *testing.T) {
	client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: workflowHistoryTransport(func(req *http.Request) (*http.Response, error) {
		b, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		require.Contains(t, string(b), `"create":`)
		require.NotContains(t, string(b), `"index":`)
		return workflowHistoryResponse(req, 200, `{"errors":true,"items":[{"create":{"_id":"desk_freya","status":409}},{"create":{"_id":"desk_anika","status":201}}]}`), nil
	})})
	require.NoError(t, err)
	repo := NewTopicRepository(client, zap.NewNop())
	require.NoError(t, repo.AddSubscribers(context.Background(), "desk", "cedar", []string{"freya", "anika", "freya"}))
}
