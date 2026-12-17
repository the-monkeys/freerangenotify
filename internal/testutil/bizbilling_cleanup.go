package testutil

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
)

// CleanupBizDocuments removes only a generated fixture's application records.
// Callers must supply the client admitted by RequireOwnedBizFixture. Never use
// this for saved applications or wildcard indices.
func CleanupBizDocuments(t testing.TB, es *elasticsearch.Client, appID string, indices ...string) {
	t.Helper()
	if appID == "" || len(indices) == 0 {
		t.Fatal("fixture cleanup needs an application and explicit indices")
	}
	for _, index := range indices {
		if index == "" || index == "_all" || strings.ContainsAny(index, "*?") {
			t.Fatal("fixture cleanup cannot use wildcard indices")
		}
	}
	query, _ := json.Marshal(map[string]any{"query": map[string]any{"term": map[string]string{"app_id": appID}}})
	deadline, err := bizFixtureCleanupTimeout()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()
	for attempt := 0; attempt < 8; attempt++ {
		// Projection writes may use refresh=false. Make their latest versions
		// visible before each delete snapshot, not only after deletion.
		response, err := es.Indices.Refresh(es.Indices.Refresh.WithContext(ctx), es.Indices.Refresh.WithIndex(indices...), es.Indices.Refresh.WithIgnoreUnavailable(true))
		if err != nil {
			t.Fatalf("fixture cleanup refresh: %v", err)
		}
		var refreshed struct {
			Shards struct {
				Failed int `json:"failed"`
			} `json:"_shards"`
		}
		err = json.NewDecoder(response.Body).Decode(&refreshed)
		response.Body.Close()
		if err != nil || response.IsError() || refreshed.Shards.Failed != 0 {
			t.Fatalf("fixture cleanup refresh failed: HTTP %d, decode %v, failed shards %d", response.StatusCode, err, refreshed.Shards.Failed)
		}
		response, err = es.DeleteByQuery(indices, strings.NewReader(string(query)), es.DeleteByQuery.WithContext(ctx), es.DeleteByQuery.WithRefresh(true), es.DeleteByQuery.WithIgnoreUnavailable(true), es.DeleteByQuery.WithConflicts("proceed"))
		if err != nil {
			t.Fatalf("fixture cleanup deletion: %v", err)
		}
		var result struct {
			TimedOut         bool              `json:"timed_out"`
			VersionConflicts int               `json:"version_conflicts"`
			Failures         []json.RawMessage `json:"failures"`
		}
		err = json.NewDecoder(response.Body).Decode(&result)
		response.Body.Close()
		if err != nil || response.IsError() || result.TimedOut || len(result.Failures) != 0 {
			t.Fatalf("fixture cleanup deletion failed: HTTP %d, decode %v, timed out %t, failures %d", response.StatusCode, err, result.TimedOut, len(result.Failures))
		}
		if result.VersionConflicts == 0 {
			return
		}
		// Let an in-flight worker finish its conditional update before taking
		// another snapshot. Do not hide conflicts or leave fixture rows behind.
		if attempt < 7 {
			select {
			case <-time.After(time.Duration(1<<min(attempt, 4)) * 50 * time.Millisecond):
			case <-ctx.Done():
				t.Fatal("fixture cleanup deadline exceeded")
			}
		}
	}
	t.Fatal("fixture cleanup did not settle")
}
