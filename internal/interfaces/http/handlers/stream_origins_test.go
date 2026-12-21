package handlers

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"go.uber.org/zap"
)

type originApps struct {
	sseConnectionApps
	byID map[string]*application.Application
}

func (a *originApps) GetByID(_ context.Context, id string) (*application.Application, error) {
	return a.byID[id], nil
}

func TestStreamOriginsPreflightAndReconnect(t *testing.T) {
	const allowed = "https://store.example.com"
	const other = "https://books.example.com"
	a, b := []string{allowed}, []string{other}
	apps := &originApps{byID: map[string]*application.Application{
		"local-app": {AppID: "local-app", Settings: application.Settings{StreamOrigins: &a}},
		"other":     {AppID: "other", Settings: application.Settings{StreamOrigins: &b}},
		"legacy":    {AppID: "legacy"},
	}}
	h := NewSSEHandler(nil, apps, nil, nil, nil, nil, zap.NewNop())
	app := fiber.New()
	app.Use(h.StreamPreflight)
	app.Use(cors.New())
	app.Get("/v1/sse", func(c *fiber.Ctx) error {
		// Model the authenticated subscriber identity, independent of the query string.
		if err := h.checkStreamOrigin(c, "local-app", true); err != nil {
			return err
		}
		return c.SendStatus(200)
	})
	request := func(method, id, origin, verb, headers string, code int) {
		t.Helper()
		req := httptest.NewRequest(method, "/v1/sse?app_id="+id, nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if verb != "" {
			req.Header.Set("Access-Control-Request-Method", verb)
		}
		if headers != "" {
			req.Header.Set("Access-Control-Request-Headers", headers)
		}
		res, err := app.Test(req)
		require.NoError(t, err)
		defer res.Body.Close()
		require.Equal(t, code, res.StatusCode)
		if code == 403 {
			require.Empty(t, res.Header.Get("Access-Control-Allow-Origin"))
		} else if origin != "" {
			require.Equal(t, origin, res.Header.Get("Access-Control-Allow-Origin"))
			require.Contains(t, res.Header.Get("Vary"), "Origin")
		}
	}
	request("OPTIONS", "local-app", allowed, "GET", "Last-Event-ID", 204)
	request("OPTIONS", "other", allowed, "GET", "", 403)
	request("OPTIONS", "other", other, "GET", "", 204)
	request("OPTIONS", "local-app", allowed, "POST", "", 403)
	request("OPTIONS", "local-app", allowed, "GET", "Authorization", 403)
	request("GET", "local-app", allowed, "", "", 200)
	request("GET", "other", other, "", "", 403)
	request("GET", "", allowed, "", "", 200)
	for _, origin := range []string{other, "null", "http://store.example.com", allowed + ":8443"} {
		request("GET", "local-app", origin, "", "", 403)
	}
	a = []string{}
	request("GET", "local-app", allowed, "", "", 403)
	request("GET", "local-app", "", "", "", 200)
	request("OPTIONS", "missing", allowed, "GET", "", 403)
}

func TestStreamOriginsAppliedBeforeLegacyBrowserStream(t *testing.T) {
	origins := []string{"https://store.example.com"}
	a := &application.Application{AppID: "local-app", Settings: application.Settings{StreamOrigins: &origins}}
	apps := &originApps{byID: map[string]*application.Application{"local-app": a}}
	recorder := &sseStreamRecorder{calls: make(chan sseStreamRecord, 3)}
	h := NewSSEHandler(nil, apps, nil, &sseCanonicalUsers{}, nil, nil, zap.NewNop())
	h.broadcaster = recorder
	app := fiber.New()
	app.Use(cors.New())
	app.Get("/v1/sse", h.Connect)
	connect := func(want int) {
		req := httptest.NewRequest("GET", "/v1/sse?user_id=customer-1&token=local-test-key", nil)
		req.Header.Set("Origin", "https://store.example.com")
		res, err := app.Test(req)
		require.NoError(t, err)
		defer res.Body.Close()
		require.Equal(t, want, res.StatusCode)
	}
	connect(403)
	require.Empty(t, recorder.calls)
	a.Settings.StreamOrigins = nil
	connect(200)
	require.Len(t, recorder.calls, 1)
}

func TestStreamOriginsSubscriberToken(t *testing.T) {
	client := idempotencyTestClient(t)
	origins := []string{"https://store.example.com"}
	apps := &originApps{byID: map[string]*application.Application{"local-app": {AppID: "local-app", Settings: application.Settings{StreamOrigins: &origins}}}}
	stream := &sseStreamRecorder{calls: make(chan sseStreamRecord, 5)}
	h := NewSSEHandler(nil, apps, nil, &sseCanonicalUsers{}, nil, client, zap.NewNop())
	h.broadcaster = stream
	app := fiber.New()
	app.Use(h.StreamPreflight)
	app.Use(cors.New())
	app.Post("/tokens", func(c *fiber.Ctx) error { c.Locals("app_id", "local-app"); return h.CreateToken(c) })
	app.Get("/v1/sse", h.Connect)
	issue := httptest.NewRequest("POST", "/tokens", strings.NewReader(`{"user_id":"customer-1"}`))
	issue.Header.Set("Content-Type", "application/json")
	res, err := app.Test(issue)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, 201, res.StatusCode)
	var token struct {
		Value string `json:"sse_token"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&token))
	require.NotEmpty(t, token.Value)
	defer client.Del(context.Background(), sseTokenPrefix+token.Value)
	check := func(id, origin string, code int) {
		t.Helper()
		r := httptest.NewRequest("GET", "/v1/sse?sse_token="+url.QueryEscape(token.Value)+"&app_id="+id, nil)
		r.Header.Set("Origin", origin)
		result, err := app.Test(r)
		require.NoError(t, err)
		defer result.Body.Close()
		require.Equal(t, code, result.StatusCode)
		if code == 403 {
			require.Empty(t, result.Header.Get("Access-Control-Allow-Origin"))
		} else {
			require.Equal(t, origin, result.Header.Get("Access-Control-Allow-Origin"))
		}
	}
	check("local-app", "https://store.example.com", 200)
	check("other", "https://store.example.com", 403)
	check("", "https://books.example.com", 403)
	origins = []string{}
	check("local-app", "https://store.example.com", 403)
	require.Len(t, stream.calls, 1)
}
