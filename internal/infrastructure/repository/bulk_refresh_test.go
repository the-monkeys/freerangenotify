package repository_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/repository"
	"go.uber.org/zap"
)

func TestBulkQueryRefreshPolicy(t *testing.T) {
	for _, operation := range []string{"delete", "update"} {
		for _, policy := range []struct {
			name string
			opts []repository.RefreshPolicy
			want string
		}{
			{name: "default", want: "false"},
			{name: "eventual", opts: []repository.RefreshPolicy{repository.RefreshFalse}, want: "false"},
			{name: "immediate", opts: []repository.RefreshPolicy{repository.RefreshTrue}, want: "true"},
			{name: "wait_for", opts: []repository.RefreshPolicy{repository.RefreshWaitFor}, want: "true"},
		} {
			t.Run(operation+"/"+policy.name, func(t *testing.T) {
				var method, path, refresh string
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					method, path, refresh = r.Method, r.URL.Path, r.URL.Query().Get("refresh")
					w.Header().Set("X-Elastic-Product", "Elasticsearch")
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"deleted":1,"updated":1}`))
				}))
				defer server.Close()
				client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
				require.NoError(t, err)
				repo := repository.NewBaseRepository(client, "fixture", zap.NewNop(), policy.opts...)
				query := map[string]interface{}{"query": map[string]interface{}{"match_all": map[string]interface{}{}}}
				if operation == "delete" {
					err = repo.DeleteByQuery(context.Background(), query)
				} else {
					_, err = repo.UpdateByQuery(context.Background(), query)
				}
				require.NoError(t, err)
				require.Equal(t, http.MethodPost, method)
				require.Equal(t, "/fixture/_"+operation+"_by_query", path)
				require.Equal(t, policy.want, refresh, "bulk endpoints must preserve the configured search-consistency guarantee")
			})
		}
	}
}

func TestResourceUnlinkUsesSearchRefresh(t *testing.T) {
	var refresh string
	var query map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		refresh = r.URL.Query().Get("refresh")
		_ = json.NewDecoder(r.Body).Decode(&query)
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"deleted":1}`))
	}))
	defer server.Close()
	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
	require.NoError(t, err)
	repo := repository.NewResourceLinkRepository(client, zap.NewNop())
	require.NoError(t, repo.DeleteByTargetAndResource(context.Background(), "target-app", resourcelink.TypeUser, "linked-user"))
	require.Equal(t, "true", refresh, "a successful unlink must be visible to the next user-list search")
	require.Equal(t, map[string]interface{}{
		"query": map[string]interface{}{"bool": map[string]interface{}{"must": []interface{}{
			map[string]interface{}{"term": map[string]interface{}{"target_app_id": "target-app"}},
			map[string]interface{}{"term": map[string]interface{}{"resource_type": "users"}},
			map[string]interface{}{"term": map[string]interface{}{"resource_id": "linked-user"}},
		}}},
	}, query, "unlink must stay scoped to the requested target and resource")
}

func TestResourceUnlinkSingleTarget(t *testing.T) {
	for _, tc := range []struct {
		body            string
		removed, failed bool
	}{
		{`{"deleted":1}`, true, false},
		{`{"deleted":0}`, false, false},
		{`{"deleted":0,"timed_out":true}`, false, true},
		{`{"deleted":0,"version_conflicts":1}`, false, true},
		{`{"deleted":0,"failures":[{}]}`, false, true},
		{`{}`, false, true},
	} {
		t.Run(tc.body, func(t *testing.T) {
			var query map[string]interface{}
			var path, refresh string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path = r.URL.Path
				refresh = r.URL.Query().Get("refresh")
				_ = json.NewDecoder(r.Body).Decode(&query)
				w.Header().Set("X-Elastic-Product", "Elasticsearch")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
			require.NoError(t, err)
			repo := repository.NewResourceLinkRepository(client, zap.NewNop())
			removed, err := repo.DeleteForTarget(context.Background(), "willow", "one-link")
			require.Equal(t, tc.failed, err != nil)
			require.Equal(t, tc.removed, removed)
			require.Equal(t, "/app_resource_links/_delete_by_query", path)
			require.Equal(t, "true", refresh)
			require.Equal(t, map[string]interface{}{"query": map[string]interface{}{"bool": map[string]interface{}{"filter": []interface{}{
				map[string]interface{}{"term": map[string]interface{}{"target_app_id": "willow"}},
				map[string]interface{}{"ids": map[string]interface{}{"values": []interface{}{"one-link"}}},
			}}}}, query)
		})
	}
}
