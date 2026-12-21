package middleware

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/environment"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
)

type browserApps struct {
	usecases.ApplicationService
	apps map[string]*application.Application
}

func (b browserApps) GetByID(_ context.Context, id string) (*application.Application, error) {
	return b.apps[id], nil
}
func (b browserApps) ValidateAPIKey(_ context.Context, key string) (*application.Application, error) {
	if app := b.apps[key]; app != nil {
		return app, nil
	}
	return nil, fiber.ErrUnauthorized
}

type browserEnvs struct{ environment.Service }

func (browserEnvs) GetByAPIKey(context.Context, string) (*environment.Environment, error) {
	return &environment.Environment{AppID: "a", ID: "development"}, nil
}
func TestBrowserAPIOrigins(t *testing.T) {
	const one = "https://one.example.com"
	const two = "https://two.example.com"
	a, b := []string{one}, []string{two}
	apps := browserApps{apps: map[string]*application.Application{
		"a":      {AppID: "a", AdminUserID: "owner", Settings: application.Settings{APIOrigins: &a, StreamOrigins: &b}},
		"b":      {AppID: "b", Settings: application.Settings{APIOrigins: &b}},
		"legacy": {AppID: "legacy"},
	}}
	srv := fiber.New()
	srv.Use(APIOriginPreflight(apps))
	srv.Use(cors.New())
	auth := APIKeyAuth(apps, zap.NewNop(), WithEnvironmentService(browserEnvs{}), WithAuthService(&channelDashboardAuth{}))
	calls := 0
	handle := func(c *fiber.Ctx) error { calls++; return c.SendStatus(200) }
	srv.Post("/v1/notifications", auth, handle)
	srv.Get("/v1/files", auth, handle)
	check := func(method, path, site, key, verb, headers string, want int, allow string) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		if site != "" {
			r.Header.Set("Origin", site)
		}
		if key == "dashboard:a" {
			r.Header.Set("X-API-Key", key)
			r.Header.Set("Authorization", "Bearer owner")
		} else if key != "" {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		if verb != "" {
			r.Header.Set("Access-Control-Request-Method", verb)
		}
		if headers != "" {
			r.Header.Set("Access-Control-Request-Headers", headers)
		}
		old := calls
		res, err := srv.Test(r)
		require.NoError(t, err)
		defer res.Body.Close()
		require.Equal(t, want, res.StatusCode)
		require.Equal(t, allow, res.Header.Get("Access-Control-Allow-Origin"))
		if allow == one || allow == two || want == 403 {
			require.Contains(t, res.Header.Get("Vary"), "Origin")
		}
		if want == 200 {
			old++
		}
		require.Equal(t, old, calls)
	}
	const base = "/v1/notifications"
	const path = base + "?app_id=a"
	check("OPTIONS", path, one, "", "POST", "authorization, Content-Type, Idempotency-Key", 204, one)
	check("OPTIONS", path, two, "", "POST", "authorization", 403, "")
	check("OPTIONS", path, one, "", "TRACE", "", 403, "")
	check("OPTIONS", path, one, "", "GET", "X-Other", 403, "")
	check("OPTIONS", base+"?app_id=b", two, "", "POST", "X-API-Key", 204, two)
	check("OPTIONS", base+"?app_id=missing", one, "", "POST", "", 403, "")
	check("OPTIONS", base+"?app_id=legacy", one, "", "POST", "", 204, "*")
	check("OPTIONS", "/v1/public/stats?app_id=a", two, "", "GET", "", 204, "*")
	check("OPTIONS", "/v1/files/download/id?app_id=a", two, "", "GET", "", 204, "*")
	check("POST", path, one, "a", "", "", 200, one)
	check("POST", path, two, "b", "", "", 403, "")
	check("POST", path, two, "a", "", "", 403, "")
	check("POST", base, two, "a", "", "", 403, "")
	check("GET", "/v1/files", one, "env-key", "", "", 200, one)
	check("GET", "/v1/files", two, "env-key", "", "", 403, "")
	check("POST", path, "", "a", "", "", 200, "")
	check("POST", base, two, "legacy", "", "", 200, "*")
	check("POST", base, two, "dashboard:a", "", "", 200, "*")
	a = []string{}
	check("POST", path, one, "a", "", "", 403, "")
	check("OPTIONS", path, one, "", "POST", "authorization", 403, "")
	check("POST", base, "", "a", "", "", 200, "")
}
