package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	recoverMiddleware "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/idempotency"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

type idempotentSendService struct {
	notification.Service
	calls                       atomic.Int64
	entered, duplicate, release chan struct{}
	effect                      func(*notification.Notification) error
	requestContext              context.Context
}

func (s *idempotentSendService) accept() *notification.Notification {
	n := s.calls.Add(1)
	if s.release != nil {
		if n == 1 {
			close(s.entered)
		}
		if n == 2 {
			close(s.duplicate)
		}
		<-s.release
	}
	return &notification.Notification{NotificationID: fmt.Sprintf("accepted-%d", n), Status: notification.StatusQueued}
}
func (s *idempotentSendService) Send(context.Context, notification.SendRequest) (*notification.Notification, error) {
	n := s.accept()
	if s.effect != nil {
		return n, s.effect(n)
	}
	return n, nil
}
func (s *idempotentSendService) SendBulk(context.Context, notification.BulkSendRequest) ([]*notification.Notification, error) {
	n, err := s.Send(context.Background(), notification.SendRequest{})
	return []*notification.Notification{n}, err
}
func (s *idempotentSendService) SendBatch(context.Context, []notification.SendRequest) ([]*notification.Notification, error) {
	n, err := s.Send(context.Background(), notification.SendRequest{})
	return []*notification.Notification{n}, err
}
func (s *idempotentSendService) Broadcast(context.Context, notification.BroadcastRequest) (*notification.BroadcastResult, error) {
	n, err := s.Send(context.Background(), notification.SendRequest{})
	if err != nil {
		return nil, err
	}
	return &notification.BroadcastResult{Total: 1, Accepted: 1, Notifications: []*notification.Notification{n}}, nil
}

type idempotentSendUsers struct {
	user.Repository
	appID string
}

func (r *idempotentSendUsers) GetByID(context.Context, string) (*user.User, error) {
	return &user.User{UserID: "00000000-0000-4000-8000-000000000001", AppID: r.appID, Email: "local@example.test"}, nil
}

type idempotentSendTemplates struct {
	template.Repository
	appID string
}

func (r *idempotentSendTemplates) GetByAppAndName(context.Context, string, string, string) (*template.Template, error) {
	return &template.Template{ID: "00000000-0000-4000-8000-000000000002", AppID: r.appID, Name: "fixture", Channel: "email", Subject: "Subject", Body: "Hello"}, nil
}

func idempotencyTestClient(t *testing.T) *redis.Client {
	t.Helper()
	if os.Getenv("FRN_IDEMPOTENCY_INTEGRATION") != "1" {
		t.Skip("opt-in disposable Redis")
	}
	addr := os.Getenv("FRN_IDEMPOTENCY_REDIS_ADDR")
	require.True(t, strings.HasPrefix(addr, "127.0.0.1:"))
	c := redis.NewClient(&redis.Options{Addr: addr, MaxRetries: -1})
	t.Cleanup(func() { c.Close() })
	require.NoError(t, c.Ping(context.Background()).Err())
	return c
}

func idempotencySendFixture(t *testing.T, client *redis.Client, appID string) (*fiber.App, *idempotentSendService) {
	t.Helper()
	s := &idempotentSendService{}
	h := NewNotificationHandler(s, zap.NewNop())
	q := NewQuickSendHandler(usecases.NewQuickSendService(s, &idempotentSendUsers{appID: appID}, &idempotentSendTemplates{appID: appID}, nil, zap.NewNop()), validator.New(), zap.NewNop())
	if client != nil {
		store := idempotency.NewStore(client, zap.NewNop())
		h.SetIdempotencyStore(store)
		q.SetIdempotencyStore(store)
	}
	f := fiber.New()
	f.Use(recoverMiddleware.New())
	f.Use(func(c *fiber.Ctx) error {
		if s.requestContext != nil {
			c.SetUserContext(s.requestContext)
		}
		c.Locals("app_id", appID)
		c.Locals("environment_id", c.Query("env", "default"))
		return c.Next()
	})
	f.Post("/single", h.Send)
	f.Post("/bulk", h.SendBulk)
	f.Post("/batch", h.SendBatch)
	f.Post("/broadcast", h.Broadcast)
	f.Post("/quick", q.Send)
	return f, s
}

func idempotencySendBody(mode string) string {
	switch mode {
	case "batch":
		return `{"notifications":[` + idempotencySendBody("single") + `]}`
	case "quick":
		return `{"to":"00000000-0000-4000-8000-000000000001","template":"fixture","channel":"email","data":{"name":"Ada"}}`
	case "bulk":
		return `{"user_ids":["00000000-0000-4000-8000-000000000001"],"channel":"email","priority":"normal","title":"Subject","body":"Hello"}`
	case "broadcast":
		return `{"channel":"email","priority":"normal","template_id":"fixture","title":"Subject","body":"Hello"}`
	default:
		return `{"user_id":"00000000-0000-4000-8000-000000000001","channel":"email","priority":"normal","title":"Subject","body":"Hello"}`
	}
}

type idempotencyHTTPResult struct {
	status int
	body   string
	err    error
}

func idempotencySendHTTP(f *fiber.App, mode, env, key, body string) idempotencyHTTPResult {
	return idempotencySendHTTPHeader(f, mode, env, "Idempotency-Key", key, body)
}
func idempotencySendHTTPHeader(f *fiber.App, mode, env, header, key, body string) idempotencyHTTPResult {
	req := httptest.NewRequest("POST", "/"+mode+"?env="+env, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set(header, key)
	}
	res, err := f.Test(req, 5000)
	if err != nil {
		return idempotencyHTTPResult{err: err}
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	return idempotencyHTTPResult{status: res.StatusCode, body: string(raw), err: err}
}
func idempotencyReceiptCleanup(t *testing.T, c *redis.Client, app, key string) {
	t.Helper()
	t.Cleanup(func() { c.Del(context.Background(), "frn:idemp:"+app+":"+key) })
}

func TestNotificationIdempotencyClaimsBeforeConcurrentSideEffects(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		t.Run(mode, func(t *testing.T) {
			c := idempotencyTestClient(t)
			appID, key := uuid.NewString(), uuid.NewString()
			idempotencyReceiptCleanup(t, c, appID, key)
			f, s := idempotencySendFixture(t, c, appID)
			s.entered = make(chan struct{})
			s.duplicate = make(chan struct{})
			s.release = make(chan struct{})
			var once sync.Once
			release := func() { once.Do(func() { close(s.release) }) }
			t.Cleanup(release)
			first, second := make(chan idempotencyHTTPResult, 1), make(chan idempotencyHTTPResult, 1)
			go func() { first <- idempotencySendHTTP(f, mode, "default", key, idempotencySendBody(mode)) }()
			select {
			case <-s.entered:
			case <-time.After(5 * time.Second):
				t.Fatal("first send did not enter")
			}
			go func() { second <- idempotencySendHTTP(f, mode, "default", key, idempotencySendBody(mode)) }()
			var retry idempotencyHTTPResult
			returned := false
			select {
			case retry = <-second:
				returned = true
			case <-s.duplicate:
			case <-time.After(5 * time.Second):
				t.Fatal("retry neither refused nor dispatched")
			}
			release()
			initial := <-first
			require.NoError(t, initial.err)
			require.Equal(t, 202, initial.status)
			if !returned {
				retry = <-second
			}
			require.NoError(t, retry.err)
			require.Equal(t, int64(1), s.calls.Load(), "same-key concurrent requests must not both enter send")
			require.Equal(t, 409, retry.status)
		})
	}
}

func TestNotificationIdempotencyReplayBindsPayloadEnvironmentAndEndpoint(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		t.Run(mode, func(t *testing.T) {
			c := idempotencyTestClient(t)
			appID, key := uuid.NewString(), uuid.NewString()
			idempotencyReceiptCleanup(t, c, appID, key)
			f, s := idempotencySendFixture(t, c, appID)
			body := idempotencySendBody(mode)
			first := idempotencySendHTTP(f, mode, "default", key, body)
			require.NoError(t, first.err)
			require.Equal(t, 202, first.status)
			replay := idempotencySendHTTP(f, mode, "default", key, body)
			require.NoError(t, replay.err)
			require.Equal(t, 202, replay.status)
			require.JSONEq(t, first.body, replay.body)
			require.Equal(t, int64(1), s.calls.Load())
			changed := strings.ReplaceAll(strings.ReplaceAll(body, "Hello", "Changed"), "Ada", "Grace")
			for _, attempt := range []struct{ mode, env, body string }{{mode, "default", changed}, {mode, "development", body}, {"bulk", "default", idempotencySendBody("bulk")}} {
				if mode == "bulk" && attempt.mode == "bulk" && attempt.env == "default" && attempt.body == body {
					attempt.mode = "single"
					attempt.body = idempotencySendBody("single")
				}
				out := idempotencySendHTTP(f, attempt.mode, attempt.env, key, attempt.body)
				require.NoError(t, out.err)
				require.Equal(t, 409, out.status)
				require.Equal(t, int64(1), s.calls.Load())
			}
			otherApp := uuid.NewString()
			idempotencyReceiptCleanup(t, c, otherApp, key)
			other, otherService := idempotencySendFixture(t, c, otherApp)
			out := idempotencySendHTTP(other, mode, "default", key, body)
			require.NoError(t, out.err)
			require.Equal(t, 202, out.status)
			require.Equal(t, int64(1), otherService.calls.Load())
		})
	}
}

func TestNotificationIdempotencyUnavailableStoreRefusesBeforeSend(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		for _, missing := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/missing=%v", mode, missing), func(t *testing.T) {
				client := idempotencyTestClient(t)
				if missing {
					client = nil
				} else {
					require.NoError(t, client.Close())
				}
				f, s := idempotencySendFixture(t, client, uuid.NewString())
				out := idempotencySendHTTP(f, mode, "default", uuid.NewString(), idempotencySendBody(mode))
				require.NoError(t, out.err)
				require.Equal(t, 503, out.status)
				require.Zero(t, s.calls.Load())
			})
		}
	}
}

func TestNotificationIdempotencyReceiptLossRetainsPendingOperation(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		t.Run(mode, func(t *testing.T) {
			c := idempotencyTestClient(t)
			c.AddHook(&broadcastReceiptFault{lose: true})
			appID, key := uuid.NewString(), uuid.NewString()
			idempotencyReceiptCleanup(t, c, appID, key)
			f, s := idempotencySendFixture(t, c, appID)
			first := idempotencySendHTTP(f, mode, "default", key, idempotencySendBody(mode))
			require.NoError(t, first.err)
			require.Equal(t, 202, first.status)
			retry := idempotencySendHTTP(f, mode, "default", key, idempotencySendBody(mode))
			require.NoError(t, retry.err)
			require.Equal(t, 409, retry.status)
			require.Equal(t, int64(1), s.calls.Load())
			require.Equal(t, time.Duration(-1), c.PTTL(context.Background(), "frn:idemp:"+appID+":"+key).Val())
		})
	}
}

func TestNotificationIdempotencyLegacyReceiptIsPreservedAndRequiresReconciliation(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		t.Run(mode, func(t *testing.T) {
			c := idempotencyTestClient(t)
			appID, key := uuid.NewString(), uuid.NewString()
			idempotencyReceiptCleanup(t, c, appID, key)
			store := idempotency.NewStore(c, zap.NewNop())
			require.NoError(t, store.Set(context.Background(), appID, key, 202, []byte(`{"historical":"preserve"}`)))
			before, err := c.Get(context.Background(), "frn:idemp:"+appID+":"+key).Bytes()
			require.NoError(t, err)
			f, s := idempotencySendFixture(t, c, appID)
			out := idempotencySendHTTP(f, mode, "default", key, idempotencySendBody(mode))
			require.NoError(t, out.err)
			require.Equal(t, 409, out.status, "an old receipt cannot prove payload, environment or endpoint identity")
			require.Zero(t, s.calls.Load())
			after, err := c.Get(context.Background(), "frn:idemp:"+appID+":"+key).Bytes()
			require.NoError(t, err)
			require.Equal(t, before, after)
		})
	}
}

func TestNotificationIdempotencyRequestsWithoutKeyKeepOrdinarySendBehavior(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		t.Run(mode, func(t *testing.T) {
			if os.Getenv("FRN_IDEMPOTENCY_INTEGRATION") != "1" {
				t.Skip("opt-in idempotency campaign")
			}
			f, s := idempotencySendFixture(t, nil, uuid.NewString())
			for i := 0; i < 2; i++ {
				out := idempotencySendHTTP(f, mode, "default", "", idempotencySendBody(mode))
				require.NoError(t, out.err)
				require.Equal(t, 202, out.status)
			}
			require.Equal(t, int64(2), s.calls.Load())
		})
	}
}

func TestNotificationIdempotencyInvalidKeysRejectAndAliasReplays(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		for _, header := range []string{"Idempotency-Key", "X-Idempotency-Key"} {
			for _, key := range []string{"!!!", "bad/key", "bad.key", "has space", strings.Repeat("a", 257)} {
				t.Run(mode+"/"+header+"/"+key[:min(len(key), 12)], func(t *testing.T) {
					client := idempotencyTestClient(t)
					f, s := idempotencySendFixture(t, client, uuid.NewString())
					out := idempotencySendHTTPHeader(f, mode, "default", header, key, idempotencySendBody(mode))
					require.NoError(t, out.err)
					require.Equal(t, 400, out.status)
					require.Zero(t, s.calls.Load(), "unsupported keys must not normalize into an unprotected send or another receipt")
				})
			}
		}
		t.Run(mode+"/alias", func(t *testing.T) {
			c := idempotencyTestClient(t)
			appID, key := uuid.NewString(), uuid.NewString()
			idempotencyReceiptCleanup(t, c, appID, key)
			f, s := idempotencySendFixture(t, c, appID)
			first := idempotencySendHTTP(f, mode, "default", key, idempotencySendBody(mode))
			require.NoError(t, first.err)
			require.Equal(t, 202, first.status)
			alias := idempotencySendHTTPHeader(f, mode, "default", "X-Idempotency-Key", key, idempotencySendBody(mode))
			require.NoError(t, alias.err)
			require.Equal(t, 202, alias.status)
			require.JSONEq(t, first.body, alias.body)
			require.Equal(t, int64(1), s.calls.Load())
		})
	}
}

func TestNotificationIdempotencyOldHashedBroadcastReceiptsRequireReconciliation(t *testing.T) {
	for _, pending := range []bool{false, true} {
		t.Run(fmt.Sprintf("pending=%v", pending), func(t *testing.T) {
			c := idempotencyTestClient(t)
			appID, key := uuid.NewString(), uuid.NewString()
			idempotencyReceiptCleanup(t, c, appID, key)
			var request dto.BroadcastNotificationRequest
			require.NoError(t, json.Unmarshal([]byte(idempotencySendBody("broadcast")), &request))
			domain := request.ToBroadcastRequest(appID)
			domain.EnvironmentID = "default"
			original, err := json.Marshal(domain)
			require.NoError(t, err)
			receipt := idempotency.CachedResponse{Status: 202, Body: json.RawMessage(`{"historical":"old broadcast"}`), RequestHash: fmt.Sprintf("%x", sha256.Sum256(original)), Pending: pending}
			ttl := time.Hour
			if pending {
				receipt.Status = 409
				ttl = 0
			}
			encoded, err := json.Marshal(receipt)
			require.NoError(t, err)
			require.NoError(t, c.Set(context.Background(), "frn:idemp:"+appID+":"+key, encoded, ttl).Err())
			f, s := idempotencySendFixture(t, c, appID)
			out := idempotencySendHTTP(f, "broadcast", "default", key, idempotencySendBody("broadcast"))
			require.NoError(t, out.err)
			require.Equal(t, 409, out.status)
			require.Zero(t, s.calls.Load())
			after, err := c.Get(context.Background(), "frn:idemp:"+appID+":"+key).Bytes()
			require.NoError(t, err)
			require.Equal(t, encoded, after)
			if pending {
				require.Equal(t, time.Duration(-1), c.PTTL(context.Background(), "frn:idemp:"+appID+":"+key).Val())
			} else {
				require.Positive(t, c.PTTL(context.Background(), "frn:idemp:"+appID+":"+key).Val())
			}
		})
	}
}

func TestNotificationIdempotencyInterruptedSendKeepsClaim(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		for _, cause := range []string{"panic", "server_error"} {
			t.Run(mode+"/"+cause, func(t *testing.T) {
				c := idempotencyTestClient(t)
				appID, key := uuid.NewString(), uuid.NewString()
				idempotencyReceiptCleanup(t, c, appID, key)
				f, s := idempotencySendFixture(t, c, appID)
				s.effect = func(*notification.Notification) error {
					if cause == "panic" {
						panic("local interruption after side effect")
					}
					return fmt.Errorf("local response lost after side effect")
				}
				first := idempotencySendHTTP(f, mode, "default", key, idempotencySendBody(mode))
				require.NoError(t, first.err)
				require.Equal(t, 500, first.status)
				retry := idempotencySendHTTP(f, mode, "default", key, idempotencySendBody(mode))
				require.NoError(t, retry.err)
				require.Equal(t, 409, retry.status)
				require.Equal(t, int64(1), s.calls.Load())
				receipt, err := idempotency.NewStore(c, zap.NewNop()).Get(context.Background(), appID, key)
				require.NoError(t, err)
				require.NotNil(t, receipt)
				require.True(t, receipt.Pending)
				require.Equal(t, time.Duration(-1), c.PTTL(context.Background(), "frn:idemp:"+appID+":"+key).Val())
			})
		}
	}
}

func TestNotificationIdempotencyReturnedResponseErrorKeepsClaim(t *testing.T) {
	c := idempotencyTestClient(t)
	appID, key := uuid.NewString(), uuid.NewString()
	idempotencyReceiptCleanup(t, c, appID, key)
	f, s := idempotencySendFixture(t, c, appID)
	s.effect = func(n *notification.Notification) error {
		n.Content.Data = map[string]interface{}{"unsupported": func() {}}
		return nil
	}
	first := idempotencySendHTTP(f, "single", "default", key, idempotencySendBody("single"))
	require.NoError(t, first.err)
	require.Equal(t, 500, first.status)
	retry := idempotencySendHTTP(f, "single", "default", key, idempotencySendBody("single"))
	require.NoError(t, retry.err)
	require.Equal(t, 409, retry.status)
	require.Equal(t, int64(1), s.calls.Load())
	receipt, err := idempotency.NewStore(c, zap.NewNop()).Get(context.Background(), appID, key)
	require.NoError(t, err)
	require.NotNil(t, receipt)
	require.True(t, receipt.Pending)
	require.Equal(t, time.Duration(-1), c.PTTL(context.Background(), "frn:idemp:"+appID+":"+key).Val())
}

func TestNotificationIdempotencyCompletionSurvivesCanceledRequest(t *testing.T) {
	c := idempotencyTestClient(t)
	appID, key := uuid.NewString(), uuid.NewString()
	idempotencyReceiptCleanup(t, c, appID, key)
	f, s := idempotencySendFixture(t, c, appID)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.requestContext = ctx
	s.effect = func(*notification.Notification) error { cancel(); return nil }
	first := idempotencySendHTTP(f, "single", "default", key, idempotencySendBody("single"))
	require.NoError(t, first.err)
	require.Equal(t, 202, first.status)
	require.ErrorIs(t, ctx.Err(), context.Canceled)
	s.requestContext = context.Background()
	s.effect = nil
	replay := idempotencySendHTTP(f, "single", "default", key, idempotencySendBody("single"))
	require.NoError(t, replay.err)
	require.Equal(t, 202, replay.status)
	require.JSONEq(t, first.body, replay.body)
	require.Equal(t, int64(1), s.calls.Load())
	receipt, err := idempotency.NewStore(c, zap.NewNop()).Get(context.Background(), appID, key)
	require.NoError(t, err)
	require.NotNil(t, receipt)
	require.False(t, receipt.Pending)
	require.NotEmpty(t, receipt.RequestHash)
}

func TestNotificationIdempotencyHeaderBoundaries(t *testing.T) {
	for _, mode := range []string{"single", "quick", "bulk", "batch", "broadcast"} {
		key := uuid.NewString()
		for _, tc := range []struct {
			name    string
			headers map[string]string
			status  int
		}{
			{"empty", map[string]string{"Idempotency-Key": ""}, 400},
			{"conflicting aliases", map[string]string{"Idempotency-Key": key, "X-Idempotency-Key": uuid.NewString()}, 400},
			{"matching aliases", map[string]string{"Idempotency-Key": key, "X-Idempotency-Key": key}, 202},
			{"maximum length", map[string]string{"Idempotency-Key": strings.Repeat("k", 256)}, 202},
		} {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				client := idempotencyTestClient(t)
				appID := uuid.NewString()
				for _, v := range tc.headers {
					if v != "" {
						idempotencyReceiptCleanup(t, client, appID, v)
					}
				}
				f, s := idempotencySendFixture(t, client, appID)
				req := httptest.NewRequest("POST", "/"+mode, strings.NewReader(idempotencySendBody(mode)))
				req.Header.Set("Content-Type", "application/json")
				for k, v := range tc.headers {
					req.Header.Set(k, v)
				}
				res, err := f.Test(req)
				require.NoError(t, err)
				defer res.Body.Close()
				require.Equal(t, tc.status, res.StatusCode)
				if tc.status == 202 {
					require.Equal(t, int64(1), s.calls.Load())
				} else {
					require.Zero(t, s.calls.Load())
				}
			})
		}
	}
}
