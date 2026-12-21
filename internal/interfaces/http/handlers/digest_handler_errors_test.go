package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/digest"
	httpmiddleware "github.com/the-monkeys/freerangenotify/internal/interfaces/http/middleware"
	appErrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

type digestHTTPService struct {
	err         error
	updateCalls int
}

func (s *digestHTTPService) Create(_ context.Context, appID string, r *digest.CreateRequest) (*digest.DigestRule, error) {
	return &digest.DigestRule{ID: "owned-rule", AppID: appID, Name: r.Name}, s.err
}
func (s *digestHTTPService) Get(_ context.Context, id, appID string) (*digest.DigestRule, error) {
	return &digest.DigestRule{ID: id, AppID: appID}, s.err
}
func (s *digestHTTPService) List(context.Context, string, string, []string, int, int) ([]*digest.DigestRule, int64, error) {
	return []*digest.DigestRule{}, 0, s.err
}
func (s *digestHTTPService) Update(_ context.Context, id, appID string, r *digest.UpdateRequest) (*digest.DigestRule, error) {
	s.updateCalls++
	rule := &digest.DigestRule{ID: id, AppID: appID}
	if r.Status != nil {
		rule.Status = *r.Status
	}
	return rule, s.err
}
func (s *digestHTTPService) Delete(context.Context, string, string) error { return s.err }

func digestHTTPApp(s *digestHTTPService) *fiber.App {
	logger := zap.NewNop()
	h := NewDigestHandler(s, validator.New(), logger)
	app := fiber.New(fiber.Config{ErrorHandler: httpmiddleware.ErrorHandler(logger)})
	app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", "owned-app"); return c.Next() })
	app.Post("/rules", h.Create)
	app.Get("/rules", h.List)
	app.Get("/rules/:id", h.Get)
	app.Put("/rules/:id", h.Update)
	app.Delete("/rules/:id", h.Delete)
	return app
}

const digestHTTPCreate = `{"name":"Owned rule","digest_key":"owned-key","window":"5m","channel":"email","template_id":"owned-template","max_batch":50}`

func digestHTTPRequest(t *testing.T, svc *digestHTTPService, method, path, body string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := digestHTTPApp(svc).Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, decoded
}

func TestDigestHandlerServiceErrorsPreserveStatusAndStringEnvelope(t *testing.T) {
	for _, c := range []struct {
		name, method, path, body string
		err                      error
		status                   int
	}{
		{"invalid create window", http.MethodPost, "/rules", digestHTTPCreate, appErrors.BadRequest("invalid window duration"), 400},
		{"invalid update window", http.MethodPut, "/rules/owned-rule", `{"window":"invalid"}`, appErrors.BadRequest("invalid window duration"), 400},
		{"unknown or foreign update", http.MethodPut, "/rules/foreign-rule", `{"status":"inactive"}`, appErrors.NotFound("digest_rule", "foreign-rule"), 404},
		{"wrapped missing update", http.MethodPut, "/rules/foreign-rule", `{"status":"inactive"}`, fmt.Errorf("lookup: %w", appErrors.NotFound("digest_rule", "foreign-rule")), 404},
		{"missing get", http.MethodGet, "/rules/missing", "", appErrors.NotFound("digest_rule", "missing"), 404},
		{"missing delete", http.MethodDelete, "/rules/missing", "", appErrors.NotFound("digest_rule", "missing"), 404},
		{"invalid list", http.MethodGet, "/rules", "", appErrors.BadRequest("invalid filter"), 400},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, body := digestHTTPRequest(t, &digestHTTPService{err: c.err}, c.method, c.path, c.body)
			if status != c.status {
				t.Fatalf("status=%d, want %d", status, c.status)
			}
			if _, ok := body["error"].(string); !ok {
				t.Fatal("existing error:string response contract changed")
			}
		})
	}
}

func TestDigestHandlerUnexpectedFailuresDoNotExposeServiceDetails(t *testing.T) {
	for _, c := range []struct{ method, path, body string }{
		{http.MethodPost, "/rules", digestHTTPCreate}, {http.MethodGet, "/rules", ""},
		{http.MethodGet, "/rules/owned-rule", ""}, {http.MethodPut, "/rules/owned-rule", `{"status":"inactive"}`},
		{http.MethodDelete, "/rules/owned-rule", ""},
	} {
		t.Run(c.method+c.path, func(t *testing.T) {
			status, body := digestHTTPRequest(t, &digestHTTPService{err: errors.New("private-database-sentinel")}, c.method, c.path, c.body)
			if status != 500 {
				t.Fatalf("unexpected service failure status=%d", status)
			}
			message, ok := body["error"].(string)
			if !ok || strings.Contains(message, "private-database-sentinel") {
				t.Fatal("unexpected failure must retain a safe error string")
			}
		})
	}
}

func TestDigestHandlerUpdateValidatesBeforeServiceMutation(t *testing.T) {
	for _, body := range []string{`{"name":"x"}`, `{"channel":"unsupported"}`, `{"status":"unsupported"}`} {
		svc := &digestHTTPService{}
		status, _ := digestHTTPRequest(t, svc, http.MethodPut, "/rules/owned-rule", body)
		if status != 400 || svc.updateCalls != 0 {
			t.Fatalf("invalid update reached service: status=%d calls=%d", status, svc.updateCalls)
		}
	}
}

func TestDigestHandlerSuccessContractsRemainAvailable(t *testing.T) {
	for _, c := range []struct {
		method, path, body string
		status             int
	}{
		{http.MethodPost, "/rules", digestHTTPCreate, 201}, {http.MethodGet, "/rules", "", 200},
		{http.MethodGet, "/rules/owned-rule", "", 200}, {http.MethodPut, "/rules/owned-rule", `{"status":"inactive"}`, 200},
		{http.MethodDelete, "/rules/owned-rule", "", 200},
	} {
		t.Run(c.method+c.path, func(t *testing.T) {
			status, body := digestHTTPRequest(t, &digestHTTPService{}, c.method, c.path, c.body)
			if status != c.status || body["success"] != true {
				t.Fatalf("success contract changed: status=%d", status)
			}
		})
	}
}
