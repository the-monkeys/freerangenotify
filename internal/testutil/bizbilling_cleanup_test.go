package testutil

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
)

func TestBizFixtureCleanupRetriesWorkerConflicts(t *testing.T) {
	var refreshes, deletions atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		if strings.HasSuffix(r.URL.Path, "/_refresh") {
			refreshes.Add(1)
			_, _ = w.Write([]byte(`{"_shards":{"failed":0}}`))
			return
		}
		var query struct {
			Query struct {
				Term map[string]string `json:"term"`
			} `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&query); err != nil || query.Query.Term["app_id"] != "generated-fixture-app" || r.URL.Query().Get("conflicts") != "proceed" {
			t.Error("cleanup did not retain its application scope and conflict policy")
		}
		conflicts := 1
		if deletions.Add(1) > 4 {
			conflicts = 0
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"version_conflicts": conflicts, "failures": []any{}})
	}))
	defer server.Close()
	es, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
	if err != nil {
		t.Fatal(err)
	}
	CleanupBizDocuments(t, es, "generated-fixture-app", "owned-fixture")
	if deletions.Load() != 5 || refreshes.Load() != 5 {
		t.Fatalf("worker conflicts were ignored or retried without a fresh snapshot: refreshes=%d deletions=%d", refreshes.Load(), deletions.Load())
	}
}
