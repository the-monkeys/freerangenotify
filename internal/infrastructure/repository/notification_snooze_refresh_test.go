package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"go.uber.org/zap"
)

func TestNotificationSnoozeIsSearchVisibleBeforeReturning(t *testing.T) {
	until := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	client, err := elasticsearch.NewClient(elasticsearch.Config{
		DisableRetry: true,
		Transport: fileListTransport(func(r *http.Request) (*http.Response, error) {
			require.Equal(t, "/notifications/_update/test-notification", r.URL.Path)
			require.Equal(t, "wait_for", r.URL.Query().Get("refresh"))
			var payload struct {
				Doc struct {
					Status       notification.Status `json:"status"`
					SnoozedUntil time.Time           `json:"snoozed_until"`
				} `json:"doc"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
			require.Equal(t, notification.StatusSnoozed, payload.Doc.Status)
			require.Equal(t, until, payload.Doc.SnoozedUntil)
			return fileListResponse(r, 200, `{"result":"updated"}`), nil
		}),
	})
	require.NoError(t, err)
	repo := NewNotificationRepository(client, zap.NewNop())

	require.NoError(t, repo.UpdateSnooze(context.Background(), "test-notification", notification.StatusSnoozed, &until))
}
