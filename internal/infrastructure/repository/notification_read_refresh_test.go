package repository_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/repository"
	"go.uber.org/zap"
)

func TestNotificationReadStatusHasSearchConsistency(t *testing.T) {
	for _, status := range []notification.Status{notification.StatusRead, notification.StatusQueued, notification.StatusCancelled, notification.StatusSent} {
		t.Run(string(status), func(t *testing.T) {
			refresh := make(chan string, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				refresh <- r.URL.Query().Get("refresh")
				body, _ := io.ReadAll(r.Body)
				var ids []string
				for _, line := range strings.Split(string(body), "\n") {
					var action struct {
						Update struct {
							ID string `json:"_id"`
						} `json:"update"`
					}
					if json.Unmarshal([]byte(line), &action) == nil && action.Update.ID != "" {
						ids = append(ids, action.Update.ID)
					}
				}
				w.Header().Set("X-Elastic-Product", "Elasticsearch")
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(bulkUpdateResponse(ids))
			}))
			defer server.Close()
			client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
			require.NoError(t, err)
			repo := repository.NewNotificationRepository(client, zap.NewNop())
			require.NoError(t, repo.BulkUpdateStatus(context.Background(), []string{"a", "b"}, status))
			want := ""
			if status == notification.StatusRead {
				want = "wait_for"
			}
			require.Equal(t, want, <-refresh, "read acknowledgments must reach search without changing queue/cancel/send refresh defaults")
			if status == notification.StatusRead {
				require.NoError(t, repo.BulkUpdateStatus(context.Background(), []string{"c"}, notification.StatusQueued))
				require.Empty(t, <-refresh, "a read override must not mutate this repository's later write policy")
			}
		})
	}
}
