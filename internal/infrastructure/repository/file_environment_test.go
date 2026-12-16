package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	domainfile "github.com/the-monkeys/freerangenotify/internal/domain/file"
	"go.uber.org/zap"
)

func TestFileEnvironmentMetadataAndList(t *testing.T) {
	legacy := `{"found":true,"_source":{"app_id":"cedar","file_id":"harbor"}}`
	var query map[string]any
	client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: fileListTransport(func(req *http.Request) (*http.Response, error) {
		body := legacy
		if req.URL.Path == "/files/_search" {
			require.NoError(t, json.NewDecoder(req.Body).Decode(&query))
			body = `{"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`
		} else {
			require.Equal(t, http.MethodGet, req.Method)
		}
		return fileListResponse(req, http.StatusOK, body), nil
	})})
	require.NoError(t, err)
	repo := NewFileRepository(client, zap.NewNop())
	def := context.Background()
	dev := channelconnection.WithEnvironment(def, "development")
	_, err = repo.GetByID(def, "cedar", "harbor")
	require.NoError(t, err)
	_, err = repo.GetByID(dev, "cedar", "harbor")
	require.ErrorIs(t, err, domainfile.ErrFileNotFound)
	require.ErrorIs(t, repo.Delete(dev, "cedar", "harbor"), domainfile.ErrFileNotFound)
	for _, ctx := range []context.Context{def, dev} {
		_, _, err = repo.List(ctx, "cedar", 10, 0)
		require.NoError(t, err)
		b, _ := json.Marshal(query["query"])
		require.Contains(t, string(b), `"app_id.keyword":"cedar"`)
		if ctx == dev {
			require.Contains(t, string(b), `"environment_id.keyword":"development"`)
			require.NotContains(t, string(b), "must_not")
		} else {
			require.Contains(t, string(b), "must_not")
			require.Contains(t, string(b), `"environment_id":"default"`)
		}
	}
}
