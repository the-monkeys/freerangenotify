package repository

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fileListTransport func(*http.Request) (*http.Response, error)

func (f fileListTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func fileListResponse(r *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"X-Elastic-Product": {"Elasticsearch"}, "Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}
}

func TestFileListBeforeFirstUploadIsEmptyWithoutCreatingIndex(t *testing.T) {
	requests := 0
	client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: fileListTransport(func(r *http.Request) (*http.Response, error) {
		requests++
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/files/_search", r.URL.Path)
		return fileListResponse(r, 404, `{"error":{"type":"index_not_found_exception","reason":"no such index [files]","index":"files"},"status":404}`), nil
	})})
	require.NoError(t, err)
	repo := NewFileRepository(client, zap.NewNop())
	files, total, err := repo.List(context.Background(), "owned-app", 20, 0)
	require.NoError(t, err, "a fresh file store must list as empty before the first upload")
	require.NotNil(t, files)
	require.Empty(t, files)
	require.Zero(t, total)
	require.Equal(t, 1, requests, "listing must not create an index or probe with another request")
}

func TestFileListDoesNotHideOtherSearchFailures(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 429, 500, 503} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: fileListTransport(func(r *http.Request) (*http.Response, error) {
				return fileListResponse(r, status, `{"error":{"type":"search_failure","reason":"controlled failure"}}`), nil
			})})
			require.NoError(t, err)
			_, _, err = NewFileRepository(client, zap.NewNop()).List(context.Background(), "owned-app", 20, 0)
			require.Error(t, err)
		})
	}
}

func TestOrdinarySearchKeepsMissingIndexFailure(t *testing.T) {
	client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: fileListTransport(func(r *http.Request) (*http.Response, error) {
		return fileListResponse(r, 404, `{"error":{"type":"index_not_found_exception","index":"files"},"status":404}`), nil
	})})
	require.NoError(t, err)
	_, err = NewBaseRepository(client, "files", zap.NewNop()).Search(context.Background(), map[string]interface{}{})
	require.Error(t, err, "the Files empty-store exception must not change other repository searches")
}

func TestFileListRejectsUnrelatedOrMalformedMissingIndexResponses(t *testing.T) {
	for name, body := range map[string]string{
		"different index":        `{"error":{"type":"index_not_found_exception","index":"another-index"}}`,
		"closed index":           `{"error":{"type":"index_closed_exception","index":"files"}}`,
		"missing index identity": `{"error":{"type":"index_not_found_exception"}}`,
		"malformed response":     `{"error":`,
	} {
		t.Run(name, func(t *testing.T) {
			client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: fileListTransport(func(r *http.Request) (*http.Response, error) {
				return fileListResponse(r, 404, body), nil
			})})
			require.NoError(t, err)
			_, _, err = NewFileRepository(client, zap.NewNop()).List(context.Background(), "owned-app", 20, 0)
			require.Error(t, err)
		})
	}
}

func TestFileListRetainsOwnerFilterPaginationAndStoredMetadata(t *testing.T) {
	client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: fileListTransport(func(r *http.Request) (*http.Response, error) {
		var query map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
		require.Equal(t, float64(20), query["size"])
		require.Equal(t, float64(40), query["from"])
		must := query["query"].(map[string]interface{})["bool"].(map[string]interface{})["must"].([]interface{})
		require.Equal(t, "owned-app", must[0].(map[string]interface{})["term"].(map[string]interface{})["app_id.keyword"])
		return fileListResponse(r, 200, `{"hits":{"total":{"value":41},"hits":[{"_source":{"file_id":"existing-file","app_id":"owned-app","name":"original.txt","size":12,"mime_type":"text/plain","sha256":"existing-hash","created_at":"2026-01-01T00:00:00Z"}}]}}`), nil
	})})
	require.NoError(t, err)
	files, total, err := NewFileRepository(client, zap.NewNop()).List(context.Background(), "owned-app", 20, 40)
	require.NoError(t, err)
	require.EqualValues(t, 41, total)
	require.Len(t, files, 1)
	require.Equal(t, "owned-app", files[0].AppID)
	require.Equal(t, "original.txt", files[0].Name)
	require.Equal(t, "existing-hash", files[0].SHA256)
}
