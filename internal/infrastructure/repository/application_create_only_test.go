package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"go.uber.org/zap"
)

func TestApplicationCreateCannotOverwriteAnExistingApplication(t *testing.T) {
	var mu sync.Mutex
	var saved *application.Application
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()
		if saved != nil && r.URL.Query().Get("op_type") == "create" {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":{"type":"version_conflict_engine_exception"},"status":409}`))
			return
		}
		var a application.Application
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			w.WriteHeader(400)
			return
		}
		saved = &a
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"result":"created","_id":"existing-app"}`))
	}))
	defer server.Close()
	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
	require.NoError(t, err)
	repo := NewApplicationRepository(client, zap.NewNop())
	original := &application.Application{AppID: "existing-app", AppName: "Original", AdminUserID: "owner", APIKey: "fixture-original-key"}
	require.NoError(t, repo.Create(context.Background(), original))
	err = repo.Create(context.Background(), &application.Application{AppID: "existing-app", AppName: "Replacement", AdminUserID: "different-owner", APIKey: "fixture-replacement-key"})
	require.Error(t, err, "a conflicting create must not replace the existing application or its credentials")
	require.Equal(t, "Original", saved.AppName)
	require.Equal(t, "owner", saved.AdminUserID)
	require.Equal(t, "fixture-original-key", saved.APIKey)
}
