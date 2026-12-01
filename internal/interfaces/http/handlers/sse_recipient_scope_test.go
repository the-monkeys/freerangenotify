package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

type sseScopeUsers struct {
	user.Repository
	row      *user.User
	err      error
	strictID bool
}

type sseTokenWriteSpy struct{ sets atomic.Int32 }

func (h *sseTokenWriteSpy) observe(cmd redis.Cmder) {
	switch cmd.Name() {
	case "set", "setnx", "setex", "psetex":
		h.sets.Add(1)
	}
}
func (h *sseTokenWriteSpy) BeforeProcess(ctx context.Context, cmd redis.Cmder) (context.Context, error) {
	h.observe(cmd)
	return ctx, nil
}
func (h *sseTokenWriteSpy) AfterProcess(context.Context, redis.Cmder) error { return nil }
func (h *sseTokenWriteSpy) BeforeProcessPipeline(ctx context.Context, cmds []redis.Cmder) (context.Context, error) {
	for _, cmd := range cmds {
		h.observe(cmd)
	}
	return ctx, nil
}
func (h *sseTokenWriteSpy) AfterProcessPipeline(context.Context, []redis.Cmder) error { return nil }

func (r *sseScopeUsers) GetByID(_ context.Context, id string) (*user.User, error) {
	if r.strictID && r.err == nil && r.row != nil && r.row.UserID != id {
		return nil, apperrors.NotFound("subscriber", id)
	}
	return r.row, r.err
}
func (r *sseScopeUsers) GetByExternalID(context.Context, string, string) (*user.User, error) {
	return r.row, r.err
}

type sseDistinctLookupUsers struct {
	user.Repository
	canonical, alias       *user.User
	canonicalErr, aliasErr error
	aliasCalls             int
}

func (r *sseDistinctLookupUsers) GetByID(context.Context, string) (*user.User, error) {
	return r.canonical, r.canonicalErr
}
func (r *sseDistinctLookupUsers) GetByExternalID(context.Context, string, string) (*user.User, error) {
	r.aliasCalls++
	return r.alias, r.aliasErr
}

func TestSSECanonicalLookupFailureNeverChangesIdentity(t *testing.T) {
	const missingUUID = "00000000-0000-4000-8000-000000000001"
	ownedAlias := &user.User{UserID: "alias-target", AppID: "local-app"}
	for _, tc := range []struct {
		name, identifier       string
		canonical              *user.User
		canonicalErr, aliasErr error
		status, aliasCalls     int
	}{
		{"foreign canonical", "custom-id", &user.User{UserID: "custom-id", AppID: "other-app"}, nil, nil, 404, 0},
		{"nil canonical", "custom-id", nil, nil, nil, 503, 0},
		{"canonical outage", "custom-id", nil, errors.New("private lookup outage"), nil, 503, 0},
		{"mismatched canonical", "custom-id", &user.User{UserID: "wrong-id", AppID: "local-app"}, nil, nil, 503, 0},
		{"UUID miss with existing alias", missingUUID, nil, apperrors.NotFound("subscriber", missingUUID), nil, 404, 0},
		{"alias outage after canonical miss", "custom-id", nil, apperrors.NotFound("subscriber", "custom-id"), errors.New("private alias outage"), 503, 1},
		{"alias missing after canonical miss", "custom-id", nil, apperrors.NotFound("subscriber", "custom-id"), apperrors.NotFound("subscriber", "custom-id"), 404, 1},
		{"owned alias after canonical miss", "custom-id", nil, apperrors.NotFound("subscriber", "custom-id"), nil, 200, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &sseDistinctLookupUsers{canonical: tc.canonical, canonicalErr: tc.canonicalErr, alias: ownedAlias, aliasErr: tc.aliasErr}
			h := NewSSEHandler(nil, nil, nil, repo, nil, nil, zap.NewNop())
			recipient, err := h.resolveSSESubscriber(context.Background(), "local-app", tc.identifier)
			require.Equal(t, tc.aliasCalls, repo.aliasCalls)
			if tc.status == 200 {
				require.Nil(t, err)
				require.Equal(t, ownedAlias, recipient)
			} else {
				require.NotNil(t, err)
				require.Equal(t, tc.status, err.GetHTTPStatus())
				require.Nil(t, recipient)
				require.NotContains(t, err.Message, "private")
			}
		})
	}
}

func TestSSETokenRecipientScope(t *testing.T) {
	const ownedID = "00000000-0000-4000-8000-000000000001"
	for _, tc := range []struct {
		name    string
		request string
		repo    user.Repository
		status  int
	}{
		{"owned UUID", ownedID, &sseScopeUsers{row: &user.User{UserID: ownedID, AppID: "local-app"}}, 201},
		{"owned external ID", "local-alias", &sseScopeUsers{strictID: true, row: &user.User{UserID: ownedID, ExternalID: "local-alias", AppID: "local-app"}}, 201},
		{"foreign UUID", ownedID, &sseScopeUsers{row: &user.User{UserID: ownedID, AppID: "other-app"}}, 404},
		{"foreign external lookup result", "local-alias", &sseScopeUsers{strictID: true, row: &user.User{UserID: ownedID, ExternalID: "local-alias", AppID: "other-app"}}, 404},
		{"missing UUID", ownedID, &sseScopeUsers{err: apperrors.NotFound("users", ownedID)}, 404},
		{"storage failure", ownedID, &sseScopeUsers{err: errors.New("private storage unavailable")}, 503},
		{"nil repository", ownedID, nil, 503},
		{"nil row", ownedID, &sseScopeUsers{}, 503},
		{"empty canonical ID", ownedID, &sseScopeUsers{row: &user.User{AppID: "local-app"}}, 503},
		{"external missing", "missing-alias", &sseScopeUsers{err: apperrors.NotFound("users", "missing-alias")}, 404},
		{"external lookup outage", "local-alias", &sseScopeUsers{err: errors.New("private storage unavailable")}, 503},
		{"wrapped missing", ownedID, &sseScopeUsers{err: fmt.Errorf("wrapped: %w", apperrors.NotFound("users", ownedID))}, 404},
		{"cancelled lookup", ownedID, &sseScopeUsers{err: context.Canceled}, 503},
		{"infrastructure not found text", ownedID, &sseScopeUsers{err: errors.New("private storage index not found")}, 503},
		{"mismatched UUID lookup result", ownedID, &sseScopeUsers{row: &user.User{UserID: "00000000-0000-4000-8000-000000000002", AppID: "local-app"}}, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := idempotencyTestClient(t)
			writes := &sseTokenWriteSpy{}
			client.AddHook(writes)
			h := NewSSEHandler(nil, nil, nil, tc.repo, nil, client, zap.NewNop())
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error { c.Locals("app_id", "local-app"); return c.Next() })
			app.Post("/tokens", h.CreateToken)
			request := httptest.NewRequest("POST", "/tokens", strings.NewReader(`{"user_id":"`+tc.request+`"}`))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request, -1)
			require.NoError(t, err)
			defer response.Body.Close()
			var body struct {
				Token string `json:"sse_token"`
				User  string `json:"user_id"`
				Error string `json:"error"`
			}
			require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
			if body.Token != "" {
				t.Cleanup(func() { require.NoError(t, client.Del(context.Background(), sseTokenPrefix+body.Token).Err()) })
			}
			require.Equal(t, tc.status, response.StatusCode, "only a verified subscriber of the caller's app may receive an SSE capability")
			require.NotContains(t, body.Error, "private storage")
			if tc.status == 201 {
				require.Equal(t, int32(1), writes.sets.Load())
				require.NotEmpty(t, body.Token)
				require.Equal(t, ownedID, body.User)
				stored, err := client.Get(context.Background(), sseTokenPrefix+body.Token).Result()
				require.NoError(t, err)
				var data sseTokenData
				require.NoError(t, json.Unmarshal([]byte(stored), &data))
				require.Equal(t, ownedID, data.UserID)
				require.Equal(t, "local-app", data.AppID)
			} else {
				require.Zero(t, writes.sets.Load(), "denied SSE capabilities must not execute a Redis SET")
				require.Empty(t, body.Token)
			}
		})
	}
}
