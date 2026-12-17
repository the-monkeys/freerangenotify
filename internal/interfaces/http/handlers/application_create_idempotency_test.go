package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	httpmiddleware "github.com/the-monkeys/freerangenotify/internal/interfaces/http/middleware"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

// Enforce the repository's create-only contract while exercising the real
// handler, validation, service, credential generation and response projection.
type creationApps struct {
	application.Repository
	mu                  sync.Mutex
	rows                map[string]application.Application
	reads               int
	loseAcknowledgement bool
}

func (r *creationApps) Create(_ context.Context, a *application.Application) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.rows[a.AppID]; exists {
		return apperrors.Conflict("application already exists")
	}
	r.rows[a.AppID] = *a
	if r.loseAcknowledgement {
		r.loseAcknowledgement = false
		return apperrors.New(apperrors.ErrCodeDatabaseError, "fixture acknowledgement lost after commit")
	}
	return nil
}

func (r *creationApps) GetByID(_ context.Context, id string) (*application.Application, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reads++
	a, ok := r.rows[id]
	if !ok {
		return nil, apperrors.NotFound("application", id)
	}
	return &a, nil
}

func creationHTTP() (*fiber.App, *creationApps) {
	r := &creationApps{rows: make(map[string]application.Application)}
	return creationHTTPWithRepo(r), r
}

func creationHTTPWithRepo(r *creationApps) *fiber.App {
	s := services.NewApplicationService(r, zap.NewNop())
	h := NewApplicationHandler(s, nil, nil, r, validator.New(), zap.NewNop())
	a := fiber.New(fiber.Config{ErrorHandler: httpmiddleware.ErrorHandler(zap.NewNop())})
	a.Use(func(c *fiber.Ctx) error {
		// Match JWTAuth's owned user ID. Fiber's header strings borrow pooled
		// request buffers and must not escape into the in-memory repository.
		c.Locals("user_id", strings.Clone(c.Get("X-Test-Actor")))
		return c.Next()
	})
	a.Post("/apps", h.Create)
	return a
}

type creationResult struct {
	Status int
	Data   map[string]interface{}
}

func createHTTP(t *testing.T, a *fiber.App, actor, key, body string) creationResult {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/apps", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Actor", actor)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	res, err := a.Test(req, -1)
	require.NoError(t, err)
	defer res.Body.Close()
	var envelope struct {
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&envelope))
	return creationResult{Status: res.StatusCode, Data: envelope.Data}
}

const creationBody = `{"app_name":"Aarav Textiles","description":"Customer billing"}`

func TestApplicationCreationRetryReturnsOneApplication(t *testing.T) {
	a, repo := creationHTTP()
	first := createHTTP(t, a, "owner", "create-one", creationBody)
	second := createHTTP(t, a, "owner", "create-one", creationBody)
	require.Equal(t, http.StatusCreated, first.Status)
	require.Equal(t, http.StatusCreated, second.Status)
	require.Equal(t, 1, len(repo.rows), "repeating one creation must not allocate a second application")
	require.Equal(t, first.Data["app_id"], second.Data["app_id"])
	if first.Data["api_key"] == "" || first.Data["api_key"] != second.Data["api_key"] {
		t.Fatal("retry lost or replaced the original creation credentials")
	}
	require.Equal(t, first.Data["created_at"], second.Data["created_at"])
	require.NotContains(t, second.Data, "creation_request_hash", "internal retry metadata must not enter public responses")
}

func TestApplicationCreationConcurrentRetriesAllocateOnce(t *testing.T) {
	a, repo := creationHTTP()
	const requests = 12
	results := make(chan creationResult, requests)
	var wg sync.WaitGroup
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- createHTTP(t, a, "owner", "concurrent-create", creationBody) }()
	}
	wg.Wait()
	close(results)
	var id interface{}
	for result := range results {
		require.Equal(t, http.StatusCreated, result.Status)
		if id == nil {
			id = result.Data["app_id"]
		}
		require.Equal(t, id, result.Data["app_id"])
	}
	require.Equal(t, 1, len(repo.rows))
}

func TestApplicationCreationKeyBindsPayloadAndActor(t *testing.T) {
	a, repo := creationHTTP()
	first := createHTTP(t, a, "owner", "same-key", creationBody)
	changed := createHTTP(t, a, "owner", "same-key", `{"app_name":"Different Business"}`)
	require.Equal(t, http.StatusCreated, first.Status)
	require.Equal(t, http.StatusConflict, changed.Status, "one retry key must not accept a different creation intent")
	require.Equal(t, 1, len(repo.rows))
	other := createHTTP(t, a, "another-owner", "same-key", creationBody)
	require.Equal(t, http.StatusCreated, other.Status)
	require.NotEqual(t, first.Data["app_id"], other.Data["app_id"])
	require.Equal(t, 2, len(repo.rows))
}

func TestApplicationCreationLegacyRequestsRemainDistinct(t *testing.T) {
	a, repo := creationHTTP()
	first := createHTTP(t, a, "owner", "", creationBody)
	second := createHTTP(t, a, "owner", "", creationBody)
	require.Equal(t, http.StatusCreated, first.Status)
	require.Equal(t, http.StatusCreated, second.Status)
	require.NotEqual(t, first.Data["app_id"], second.Data["app_id"])
	require.Equal(t, 2, len(repo.rows), "existing clients must not acquire a new name-uniqueness constraint")
}

func TestApplicationCreationRejectsInvalidKeyBeforeWriting(t *testing.T) {
	for _, key := range []string{"contains spaces", strings.Repeat("a", 257)} {
		t.Run(key[:8], func(t *testing.T) {
			a, repo := creationHTTP()
			result := createHTTP(t, a, "owner", key, creationBody)
			require.Equal(t, http.StatusBadRequest, result.Status)
			require.Zero(t, len(repo.rows))
		})
	}
}

func TestApplicationCreationLostWriteAcknowledgementRecovers(t *testing.T) {
	a, repo := creationHTTP()
	repo.loseAcknowledgement = true
	first := createHTTP(t, a, "owner", "lost-ack", creationBody)
	second := createHTTP(t, a, "owner", "lost-ack", creationBody)
	require.Equal(t, http.StatusCreated, first.Status)
	require.Equal(t, http.StatusCreated, second.Status)
	require.Equal(t, first.Data["app_id"], second.Data["app_id"])
	require.Equal(t, 1, len(repo.rows))
}

func TestApplicationCreationCanonicalJSONAndServiceRestart(t *testing.T) {
	a, repo := creationHTTP()
	first := createHTTP(t, a, "owner", "durable-intent", creationBody)
	afterRestart := creationHTTPWithRepo(repo)
	second := createHTTP(t, afterRestart, "owner", "durable-intent", `{"description":"Customer billing", "app_name":"Aarav Textiles"}`)
	require.Equal(t, http.StatusCreated, first.Status)
	require.Equal(t, http.StatusCreated, second.Status)
	require.Equal(t, first.Data["app_id"], second.Data["app_id"])
	require.Equal(t, 1, len(repo.rows))
}

func TestApplicationCreationFreshWriteAvoidsExtraRead(t *testing.T) {
	a, repo := creationHTTP()
	first := createHTTP(t, a, "owner", "fast-path", creationBody)
	require.Equal(t, http.StatusCreated, first.Status)
	require.Zero(t, repo.reads, "normal creation must not add a database lookup")
	second := createHTTP(t, a, "owner", "fast-path", creationBody)
	require.Equal(t, http.StatusCreated, second.Status)
	require.Equal(t, 1, repo.reads, "a replay reads the already-created application once")
	require.Equal(t, 1, len(repo.rows))
}
