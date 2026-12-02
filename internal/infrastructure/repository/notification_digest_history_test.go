package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"go.uber.org/zap"
)

type digestHistoryTransport func(*http.Request) (*http.Response, error)

func (f digestHistoryTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func digestHistoryResponse(r *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"X-Elastic-Product": {"Elasticsearch"}, "Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}
}

func digestHistoryRepo(t *testing.T, transport digestHistoryTransport) notification.Repository {
	t.Helper()
	client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: transport})
	require.NoError(t, err)
	return NewNotificationRepository(client, zap.NewNop())
}

func digestHistoryTerm(value interface{}, field string, expected interface{}) bool {
	switch v := value.(type) {
	case map[string]interface{}:
		if term, ok := v["term"].(map[string]interface{}); ok && term[field] == expected {
			return true
		}
		for _, child := range v {
			if digestHistoryTerm(child, field, expected) {
				return true
			}
		}
	case []interface{}:
		for _, child := range v {
			if digestHistoryTerm(child, field, expected) {
				return true
			}
		}
	}
	return false
}

func digestHistorySourceLookup(query map[string]interface{}, key string) bool {
	fields, _ := query["runtime_mappings"].(map[string]interface{})
	for name, raw := range fields {
		field, _ := raw.(map[string]interface{})
		script, _ := field["script"].(map[string]interface{})
		source, _ := script["source"].(string)
		if field["type"] == "keyword" && strings.Contains(source, "_source") && strings.Contains(source, "digest_key") && digestHistoryTerm(query["query"], name, key) {
			return true
		}
	}
	return false
}

func TestNotificationDigestHistoryListsRetainedUnindexedMetadata(t *testing.T) {
	key := `owned-key'"emit('other-app')`
	repo := digestHistoryRepo(t, func(r *http.Request) (*http.Response, error) {
		require.Equal(t, "/notifications/_search", r.URL.Path)
		var query map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
		require.True(t, digestHistoryTerm(query, "app_id", "owned-app"))
		require.True(t, digestHistoryTerm(query, "status", "digested"))
		require.True(t, digestHistoryTerm(query, "user_id", "owned-user"))
		require.Equal(t, float64(1), query["from"], "page two must retain its offset")
		if !digestHistorySourceLookup(query, key) {
			// metadata.enabled=false: a term on metadata.digest_key cannot match.
			return digestHistoryResponse(r, 200, `{"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`), nil
		}
		fields := query["runtime_mappings"].(map[string]interface{})
		for _, raw := range fields {
			field := raw.(map[string]interface{})
			script := field["script"].(map[string]interface{})["source"].(string)
			require.NotContains(t, script, key, "customer key must be a literal filter value, never script text")
		}
		return digestHistoryResponse(r, 200, `{"hits":{"total":{"value":2,"relation":"eq"},"hits":[{"_id":"owned-2","_source":{"notification_id":"owned-2","app_id":"owned-app","user_id":"owned-user","status":"digested"}}]}}`), nil
	})
	rows, err := repo.List(context.Background(), &notification.NotificationFilter{AppID: "owned-app", UserID: "owned-user", Status: notification.StatusDigested, DigestKey: key, Page: 2, PageSize: 1})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "owned-2", rows[0].NotificationID)
}

func TestNotificationDigestHistoryCountsWithExactRuntimeSearch(t *testing.T) {
	repo := digestHistoryRepo(t, func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/notifications/_search" {
			return digestHistoryResponse(r, 400, `{"error":"count API cannot evaluate runtime mappings"}`), nil
		}
		var query map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
		require.True(t, digestHistorySourceLookup(query, "owned-key"))
		require.Equal(t, float64(0), query["size"])
		require.Equal(t, true, query["track_total_hits"])
		require.NotContains(t, query, "from")
		require.NotContains(t, query, "sort")
		return digestHistoryResponse(r, 200, `{"hits":{"total":{"value":25001,"relation":"eq"},"hits":[]}}`), nil
	})
	total, err := repo.Count(context.Background(), &notification.NotificationFilter{AppID: "owned-app", Status: notification.StatusDigested, DigestKey: "owned-key", Page: 4, PageSize: 20})
	require.NoError(t, err)
	require.EqualValues(t, 25001, total)
}

func TestNotificationDigestHistoryKeepsCombinedLegacyProviderLookup(t *testing.T) {
	repo := digestHistoryRepo(t, func(r *http.Request) (*http.Response, error) {
		var query map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
		require.True(t, digestHistorySourceLookup(query, "owned-key"))
		fields, _ := query["runtime_mappings"].(map[string]interface{})
		require.GreaterOrEqual(t, len(fields), 2, "legacy provider and digest source lookups must coexist")
		require.True(t, digestHistoryTerm(query, "app_id", "owned-app"))
		require.True(t, digestHistoryTerm(query, "channel", "webhook"))
		return digestHistoryResponse(r, 200, `{"hits":{"total":{"value":2,"relation":"eq"},"hits":[]}}`), nil
	})
	total, err := repo.Count(context.Background(), &notification.NotificationFilter{AppID: "owned-app", Channel: notification.ChannelWebhook, DigestKey: "owned-key", ProviderMessageID: "legacy-id"})
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
}

func TestNotificationDigestHistoryRequiresApplicationScope(t *testing.T) {
	for _, count := range []bool{false, true} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			requests := 0
			repo := digestHistoryRepo(t, func(r *http.Request) (*http.Response, error) {
				requests++
				return digestHistoryResponse(r, 200, `{"count":0,"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`), nil
			})
			filter := &notification.NotificationFilter{DigestKey: "owned-key", Page: 1, PageSize: 20}
			var err error
			if count {
				_, err = repo.Count(context.Background(), filter)
			} else {
				_, err = repo.List(context.Background(), filter)
			}
			require.Error(t, err)
			require.Zero(t, requests, "do not scan another application's metadata")
		})
	}
}

func TestNotificationDigestHistoryDoesNotChangeOrdinaryCounts(t *testing.T) {
	repo := digestHistoryRepo(t, func(r *http.Request) (*http.Response, error) {
		require.Equal(t, "/notifications/_count", r.URL.Path)
		return digestHistoryResponse(r, 200, `{"count":7}`), nil
	})
	total, err := repo.Count(context.Background(), &notification.NotificationFilter{AppID: "owned-app"})
	require.NoError(t, err)
	require.EqualValues(t, 7, total)
}
