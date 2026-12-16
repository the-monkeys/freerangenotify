package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	recoverMiddleware "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/sse"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"github.com/the-monkeys/freerangenotify/pkg/utils"
	"go.uber.org/zap"
)

type sseConnectionApps struct{ usecases.ApplicationService }

type sseCanonicalUsers struct {
	user.Repository
	collision bool
	byID      atomic.Int32
	byAlias   atomic.Int32
}

func (r *sseCanonicalUsers) GetByID(_ context.Context, id string) (*user.User, error) {
	r.byID.Add(1)
	if id != "customer-1" {
		return nil, apperrors.NotFound("subscriber", id)
	}
	return &user.User{UserID: "customer-1", ExternalID: "alice-alias", AppID: "local-app"}, nil
}
func (r *sseCanonicalUsers) GetByExternalID(_ context.Context, _ string, alias string) (*user.User, error) {
	r.byAlias.Add(1)
	if alias == "alice-alias" {
		return &user.User{UserID: "customer-1", ExternalID: alias, AppID: "local-app"}, nil
	}
	if alias == "customer-1" && r.collision {
		return &user.User{UserID: "customer-2", ExternalID: alias, AppID: "local-app"}, nil
	}
	return nil, apperrors.NotFound("subscriber", alias)
}

type sseStreamRecord struct {
	userID   string
	identity sse.ClientIdentity
}
type sseStreamRecorder struct{ calls chan sseStreamRecord }

type sseFlushRecorder struct {
	notification.Service
	flushed chan string
}

func (r *sseFlushRecorder) FlushQueued(_ context.Context, userID string) error {
	r.flushed <- userID
	return nil
}

func (r *sseStreamRecorder) HandleSSE(c *fiber.Ctx, userID string, identities ...sse.ClientIdentity) error {
	var identity sse.ClientIdentity
	if len(identities) > 0 {
		identity = identities[0]
	}
	r.calls <- sseStreamRecord{userID: userID, identity: identity}
	return c.Status(200).JSON(fiber.Map{"connected": true})
}

func (*sseConnectionApps) ValidateAPIKey(_ context.Context, key string) (*application.Application, error) {
	if key != "local-test-key" {
		return nil, errors.New("invalid local key")
	}
	return &application.Application{AppID: "local-app"}, nil
}
func (*sseConnectionApps) GetByID(context.Context, string) (*application.Application, error) {
	return &application.Application{AppID: "local-app"}, nil
}

func TestSSEConnectionRejectsUnverifiedSubscriber(t *testing.T) {
	const userID = "00000000-0000-4000-8000-000000000001"
	for _, tc := range []struct {
		name             string
		query            url.Values
		stored           *sseTokenData
		repo             user.Repository
		hmac             bool
		status           int
		persistentToken  bool
		playgroundValue  string
		playgroundTTL    time.Duration
		expirePlayground bool
		closeRedis       bool
		nilRedis         bool
		noDispatcher     bool
	}{
		{name: "tokenless UUID", query: url.Values{"user_id": {userID}}, status: 401},
		{name: "tokenless known app bypasses HMAC", query: url.Values{"user_id": {userID}, "app_id": {"local-app"}}, hmac: true, status: 401},
		{name: "raw key foreign recipient", query: url.Values{"user_id": {userID}, "token": {"local-test-key"}}, repo: &sseScopeUsers{row: &user.User{UserID: userID, AppID: "other-app"}}, status: 404},
		{name: "existing token foreign recipient", stored: &sseTokenData{UserID: userID, AppID: "local-app"}, repo: &sseScopeUsers{row: &user.User{UserID: userID, AppID: "other-app"}}, status: 404},
		{name: "existing token missing recipient", stored: &sseTokenData{UserID: userID, AppID: "local-app"}, repo: &sseScopeUsers{err: apperrors.NotFound("subscriber", userID)}, status: 404},
		{name: "existing token lookup outage", stored: &sseTokenData{UserID: userID, AppID: "local-app"}, repo: &sseScopeUsers{err: errors.New("private store unavailable")}, status: 503},
		{name: "expired dashboard principal", stored: &sseTokenData{UserID: userID, AppID: "dashboard", Principal: "dashboard", ExpiresAt: time.Now().Add(-time.Minute)}, status: 401},
		{name: "missing token app binding", stored: &sseTokenData{UserID: userID}, status: 401},
		{name: "unissued playground prefix", query: url.Values{"user_id": {"sse-12345678"}}, status: 401},
		{name: "invalid raw key", query: url.Values{"user_id": {userID}, "token": {"invalid-local-key"}}, status: 401},
		{name: "raw key app mismatch", query: url.Values{"user_id": {userID}, "token": {"local-test-key"}, "app_id": {"other-app"}}, status: 401},
		{name: "raw key missing HMAC", query: url.Values{"user_id": {userID}, "token": {"local-test-key"}}, repo: &sseScopeUsers{row: &user.User{UserID: userID, AppID: "local-app"}}, hmac: true, status: 401},
		{name: "raw key incorrect HMAC", query: url.Values{"user_id": {userID}, "token": {"local-test-key"}, "subscriber_hash": {"incorrect"}}, repo: &sseScopeUsers{row: &user.User{UserID: userID, AppID: "local-app"}}, hmac: true, status: 401},
		{name: "unknown principal", stored: &sseTokenData{UserID: userID, AppID: "local-app", Principal: "unknown"}, status: 401},
		{name: "missing token recipient binding", stored: &sseTokenData{AppID: "local-app"}, status: 401},
		{name: "nonexpiring token", stored: &sseTokenData{UserID: userID, AppID: "local-app"}, repo: &sseScopeUsers{row: &user.User{UserID: userID, AppID: "local-app"}}, persistentToken: true, status: 401},
		{name: "inactive playground", query: url.Values{"user_id": {"sse-01010101"}}, playgroundValue: "closed", playgroundTTL: time.Minute, status: 401},
		{name: "expired playground", query: url.Values{"user_id": {"sse-02020202"}}, playgroundValue: "active", playgroundTTL: time.Millisecond, expirePlayground: true, status: 401},
		{name: "nonexpiring playground", query: url.Values{"user_id": {"sse-03030303"}}, playgroundValue: "active", status: 401},
		{name: "token store outage", query: url.Values{"sse_token": {"missing-local-token"}}, closeRedis: true, status: 503},
		{name: "playground store outage", query: url.Values{"user_id": {"sse-04040404"}}, closeRedis: true, status: 503},
		{name: "missing token", query: url.Values{"sse_token": {"missing-local-token"}}, status: 401},
		{name: "missing identity", status: 400},
		{name: "token Redis absent", query: url.Values{"sse_token": {"missing-local-token"}}, nilRedis: true, status: 503},
		{name: "playground Redis absent", query: url.Values{"user_id": {"sse-05050505"}}, nilRedis: true, status: 503},
		{name: "verified recipient without stream dispatcher", query: url.Values{"user_id": {userID}, "token": {"local-test-key"}}, repo: &sseScopeUsers{row: &user.User{UserID: userID, AppID: "local-app"}}, noDispatcher: true, status: 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := idempotencyTestClient(t)
			query := tc.query
			if query == nil {
				query = url.Values{}
			}
			if tc.stored != nil {
				value := "local-connect-" + url.QueryEscape(t.Name())
				data, err := json.Marshal(tc.stored)
				require.NoError(t, err)
				ttl := time.Minute
				if tc.persistentToken {
					ttl = 0
				}
				require.NoError(t, client.Set(context.Background(), sseTokenPrefix+value, data, ttl).Err())
				t.Cleanup(func() { require.NoError(t, client.Del(context.Background(), sseTokenPrefix+value).Err()) })
				query.Set("sse_token", value)
			}
			if tc.playgroundValue != "" {
				key := "playground:sse:" + query.Get("user_id")
				require.NoError(t, client.Set(context.Background(), key, tc.playgroundValue, tc.playgroundTTL).Err())
				t.Cleanup(func() { require.NoError(t, client.Del(context.Background(), key).Err()) })
				if tc.expirePlayground {
					require.Eventually(t, func() bool { return client.Exists(context.Background(), key).Val() == 0 }, time.Second, time.Millisecond)
				}
			}
			// A recording dispatcher returns200 if authorization incorrectly
			// reaches the stream boundary, without creating a long-lived stream.
			flush := &sseFlushRecorder{flushed: make(chan string, 1)}
			h := NewSSEHandler(nil, &sseConnectionApps{}, flush, tc.repo, nil, client, zap.NewNop())
			recorder := &sseStreamRecorder{calls: make(chan sseStreamRecord, 1)}
			if !tc.noDispatcher {
				h.broadcaster = recorder
			}
			if tc.closeRedis {
				require.NoError(t, client.Close())
			}
			if tc.nilRedis {
				h.redisClient = nil
			}
			h.SetHMACEnforced(tc.hmac)
			app := fiber.New()
			app.Use(recoverMiddleware.New())
			app.Get("/sse", h.Connect)
			response, err := app.Test(httptest.NewRequest("GET", "/sse?"+query.Encode(), nil), -1)
			require.NoError(t, err)
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			require.NotContains(t, string(body), "private store")
			require.Equal(t, tc.status, response.StatusCode, "unverified identity must be denied before stream registration or subscriber queue flushing")
			select {
			case <-recorder.calls:
				t.Fatal("unverified identity reached stream registration")
			default:
			}
			select {
			case <-flush.flushed:
				t.Fatal("denied connection flushed subscriber notifications")
			case <-time.After(20 * time.Millisecond):
			}
		})
	}
}

func TestSSEConnectionPreservesVerifiedIdentities(t *testing.T) {
	const userID = "00000000-0000-4000-8000-000000000001"
	for _, name := range []string{"owned token", "token query override", "legacy UUID", "legacy external", "legacy HMAC", "dashboard token", "active playground"} {
		t.Run(name, func(t *testing.T) {
			client := idempotencyTestClient(t)
			repo := &sseScopeUsers{strictID: true, row: &user.User{UserID: userID, AppID: "local-app", ExternalID: "local-alias"}}
			flush := &sseFlushRecorder{flushed: make(chan string, 1)}
			h := NewSSEHandler(nil, &sseConnectionApps{}, flush, repo, nil, client, zap.NewNop())
			recorder := &sseStreamRecorder{calls: make(chan sseStreamRecord, 1)}
			h.broadcaster = recorder
			query := url.Values{}
			expectedID := userID
			if name == "owned token" || name == "token query override" || name == "dashboard token" {
				data := sseTokenData{UserID: userID, AppID: "local-app"}
				if name == "dashboard token" {
					data.AppID, data.Principal, data.ExpiresAt = "dashboard", "dashboard", time.Now().UTC().Add(time.Minute)
					h.userRepo = nil
				}
				value := "local-positive-" + url.QueryEscape(t.Name())
				raw, err := json.Marshal(data)
				require.NoError(t, err)
				require.NoError(t, client.Set(context.Background(), sseTokenPrefix+value, raw, time.Minute).Err())
				t.Cleanup(func() { require.NoError(t, client.Del(context.Background(), sseTokenPrefix+value).Err()) })
				query.Set("sse_token", value)
				if name == "token query override" {
					query.Set("user_id", "other-user")
					query.Set("app_id", "other-app")
				}
			} else if name == "active playground" {
				expectedID = "sse-abcdef12"
				query.Set("user_id", expectedID)
				require.NoError(t, client.Set(context.Background(), "playground:sse:"+expectedID, "active", time.Minute).Err())
				t.Cleanup(func() { require.NoError(t, client.Del(context.Background(), "playground:sse:"+expectedID).Err()) })
				h.userRepo = nil
			} else {
				query.Set("user_id", userID)
				query.Set("token", "local-test-key")
				if name == "legacy external" {
					query.Set("user_id", "local-alias")
				}
				if name == "legacy HMAC" {
					h.SetHMACEnforced(true)
					query.Set("subscriber_hash", utils.GenerateSubscriberHash(userID, "local-test-key"))
				}
			}
			app := fiber.New()
			app.Get("/sse", h.Connect)
			response, err := app.Test(httptest.NewRequest("GET", "/sse?"+query.Encode(), nil), -1)
			require.NoError(t, err)
			defer response.Body.Close()
			require.Equal(t, 200, response.StatusCode)
			record := <-recorder.calls
			require.Equal(t, expectedID, record.userID)
			require.Equal(t, name == "dashboard token", record.identity.Dashboard)
			require.Equal(t, name == "active playground", record.identity.Playground)
			if name == "dashboard token" || name == "active playground" {
				require.True(t, record.identity.ExpiresAt.After(time.Now()))
				require.True(t, record.identity.ExpiresAt.Before(time.Now().Add(time.Minute+time.Second)))
				select {
				case <-flush.flushed:
					t.Fatal("dashboard/playground must never flush subscriber notifications")
				case <-time.After(20 * time.Millisecond):
				}
			} else {
				require.Equal(t, "local-app", record.identity.AppID)
				if name == "owned token" || name == "token query override" {
					require.True(t, record.identity.ExpiresAt.After(time.Now()))
					require.True(t, record.identity.ExpiresAt.Before(time.Now().Add(time.Minute+time.Second)))
				}
				select {
				case flushedID := <-flush.flushed:
					require.Equal(t, userID, flushedID)
				case <-time.After(time.Second):
					t.Fatal("verified subscriber queue was not flushed")
				}
			}
		})
	}
}

func TestSSEConnectionNeverReinterpretsCanonicalTokenRecipient(t *testing.T) {
	for _, collision := range []bool{false, true} {
		t.Run(map[bool]string{false: "non-UUID canonical ID", true: "canonical ID collides with another external alias"}[collision], func(t *testing.T) {
			client := idempotencyTestClient(t)
			repo := &sseCanonicalUsers{collision: collision}
			h := NewSSEHandler(nil, &sseConnectionApps{}, nil, repo, nil, client, zap.NewNop())
			recorder := &sseStreamRecorder{calls: make(chan sseStreamRecord, 1)}
			h.broadcaster = recorder
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", "local-app"); return c.Next() })
			app.Post("/tokens", h.CreateToken)
			app.Get("/sse", h.Connect)
			request := httptest.NewRequest("POST", "/tokens", strings.NewReader(`{"user_id":"alice-alias"}`))
			request.Header.Set("Content-Type", "application/json")
			issued, err := app.Test(request, -1)
			require.NoError(t, err)
			defer issued.Body.Close()
			require.Equal(t, 201, issued.StatusCode)
			var token struct {
				Value string `json:"sse_token"`
				User  string `json:"user_id"`
			}
			require.NoError(t, json.NewDecoder(issued.Body).Decode(&token))
			t.Cleanup(func() { require.NoError(t, client.Del(context.Background(), sseTokenPrefix+token.Value).Err()) })
			require.Equal(t, "customer-1", token.User)
			connected, err := app.Test(httptest.NewRequest("GET", "/sse?sse_token="+url.QueryEscape(token.Value), nil), -1)
			require.NoError(t, err)
			defer connected.Body.Close()
			require.Equal(t, 200, connected.StatusCode, "a valid token must keep its existing non-UUID canonical recipient")
			record := <-recorder.calls
			require.Equal(t, "customer-1", record.userID, "token ownership must never be reinterpreted as somebody else's external alias")
			require.Equal(t, int32(2), repo.byID.Load(), "issuance checks canonical IDs before resolving an alias; connection uses only the stored ID")
			require.Equal(t, int32(1), repo.byAlias.Load(), "only initial token issuance may resolve the requested alias")
		})
	}
}

func TestSSECallerIdentifiersPreserveCustomCanonicalIDs(t *testing.T) {
	for _, mode := range []string{"token issuance", "legacy raw key", "legacy raw key HMAC"} {
		for _, collision := range []bool{false, true} {
			t.Run(mode+map[bool]string{false: "/no alias", true: "/colliding alias"}[collision], func(t *testing.T) {
				client := idempotencyTestClient(t)
				repo := &sseCanonicalUsers{collision: collision}
				h := NewSSEHandler(nil, &sseConnectionApps{}, nil, repo, nil, client, zap.NewNop())
				recorder := &sseStreamRecorder{calls: make(chan sseStreamRecord, 1)}
				h.broadcaster = recorder
				app := fiber.New()
				app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", "local-app"); return c.Next() })
				app.Post("/tokens", h.CreateToken)
				app.Get("/sse", h.Connect)
				if mode == "token issuance" {
					request := httptest.NewRequest("POST", "/tokens", strings.NewReader(`{"user_id":"customer-1"}`))
					request.Header.Set("Content-Type", "application/json")
					response, err := app.Test(request, -1)
					require.NoError(t, err)
					defer response.Body.Close()
					var body struct {
						Token string `json:"sse_token"`
						User  string `json:"user_id"`
					}
					require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
					if body.Token != "" {
						t.Cleanup(func() { require.NoError(t, client.Del(context.Background(), sseTokenPrefix+body.Token).Err()) })
					}
					require.Equal(t, 201, response.StatusCode)
					require.Equal(t, "customer-1", body.User)
				} else {
					query := url.Values{"user_id": {"customer-1"}, "token": {"local-test-key"}}
					if mode == "legacy raw key HMAC" {
						h.SetHMACEnforced(true)
						query.Set("subscriber_hash", utils.GenerateSubscriberHash("customer-1", "local-test-key"))
					}
					response, err := app.Test(httptest.NewRequest("GET", "/sse?"+query.Encode(), nil), -1)
					require.NoError(t, err)
					defer response.Body.Close()
					require.Equal(t, 200, response.StatusCode)
					require.Equal(t, "customer-1", (<-recorder.calls).userID)
				}
				require.Zero(t, repo.byAlias.Load(), "an existing canonical identifier must not resolve another recipient's alias")
			})
		}
	}
}

func TestSSEEnvironmentIdentity(t *testing.T) {
	repo := &sseScopeUsers{strictID: true, row: &user.User{AppID: "local-app", UserID: "cedar", ExternalID: "alias", EnvironmentID: "development"}}
	h := &SSEHandler{userRepo: repo}
	for _, id := range []string{"cedar", "alias"} {
		_, err := h.resolveSSESubscriber(context.Background(), "local-app", id)
		require.NotNil(t, err)
		require.Equal(t, 404, err.GetHTTPStatus())
		_, err = h.resolveSSESubscriber(channelconnection.WithEnvironment(context.Background(), "development"), "local-app", id)
		require.Nil(t, err)
	}
	_, err := h.resolveSSESubscriberByID(context.Background(), "local-app", "cedar")
	require.NotNil(t, err)
	repo.row.EnvironmentID = ""
	_, err = h.resolveSSESubscriberByID(context.Background(), "local-app", "cedar")
	require.Nil(t, err)
}

func TestSSEEnvironmentTokenRoundTrip(t *testing.T) {
	client := idempotencyTestClient(t)
	repo := &sseScopeUsers{strictID: true, row: &user.User{AppID: "local-app", UserID: "cedar", ExternalID: "alias", EnvironmentID: "development"}}
	h := NewSSEHandler(nil, &sseConnectionApps{}, nil, repo, nil, client, zap.NewNop())
	record := &sseStreamRecorder{calls: make(chan sseStreamRecord, 2)}
	h.broadcaster = record
	app := fiber.New()
	app.Post("/tokens", func(c *fiber.Ctx) error {
		c.Locals("app_id", "local-app")
		c.Locals("environment_id", "development")
		return h.CreateToken(c)
	})
	app.Get("/sse", h.Connect)
	req := httptest.NewRequest("POST", "/tokens", strings.NewReader(`{"user_id":"alias"}`))
	req.Header.Set("Content-Type", "application/json")
	issued, err := app.Test(req)
	require.NoError(t, err)
	defer issued.Body.Close()
	require.Equal(t, 201, issued.StatusCode)
	var token struct {
		Value string `json:"sse_token"`
	}
	require.NoError(t, json.NewDecoder(issued.Body).Decode(&token))
	require.NotEmpty(t, token.Value)
	key := sseTokenPrefix + token.Value
	defer client.Del(context.Background(), key)
	raw, err := client.Get(context.Background(), key).Result()
	require.NoError(t, err)
	var binding map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &binding))
	require.Equal(t, "development", binding["environment_id"])
	connect := func(want int) {
		res, err := app.Test(httptest.NewRequest("GET", "/sse?sse_token="+url.QueryEscape(token.Value)+"&environment_id=staging", nil))
		require.NoError(t, err)
		res.Body.Close()
		require.Equal(t, want, res.StatusCode)
	}
	connect(200)
	require.Len(t, record.calls, 1)
	repo.row.EnvironmentID = "staging"
	connect(404)
	require.Len(t, record.calls, 1)
}
