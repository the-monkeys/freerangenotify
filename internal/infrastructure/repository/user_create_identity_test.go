package repository_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/repository"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

type subscriberCreateTransport func(*http.Request) (*http.Response, error)

func (f subscriberCreateTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUserCreateNeverReplacesAnExistingIdentity(t *testing.T) {
	for _, guard := range []string{"none", "legacy", "upgraded"} {
		for _, nextApp := range []string{"original-app", "another-app"} {
			t.Run(guard+"/"+nextApp, func(t *testing.T) {
				var stored json.RawMessage
				var snapshots []string
				writes, releases := 0, 0
				client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: subscriberCreateTransport(func(r *http.Request) (*http.Response, error) {
					require.Equal(t, http.MethodPut, r.Method)
					require.Equal(t, "/users/_doc/stable-user", r.URL.Path)
					writes++
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)
					status := 201
					if stored != nil && r.URL.Query().Get("op_type") == "create" {
						status = 409
					} else {
						stored = append(json.RawMessage(nil), body...)
					}
					snapshots = append(snapshots, r.URL.RawQuery)
					return &http.Response{StatusCode: status, Header: http.Header{"X-Elastic-Product": []string{"Elasticsearch"}, "Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"result":"created"}`)), Request: r}, nil
				})})
				require.NoError(t, err)
				repo := repository.NewUserRepository(client, zap.NewNop()).(*repository.UserRepository)
				if guard != "none" {
					repo.SetBillingWriteGuard(func(context.Context, string) (bool, func(), error) {
						return guard == "upgraded", func() { releases++ }, nil
					})
				}
				require.NoError(t, repo.Create(context.Background(), &user.User{UserID: "stable-user", AppID: "original-app", ExternalID: "original-external", Email: "original@example.test", Preferences: user.Preferences{DailyLimit: 7}}))
				before := string(stored)
				err = repo.Create(context.Background(), &user.User{UserID: "stable-user", AppID: nextApp, ExternalID: "replacement", Email: "replacement@example.test"})
				var conflict *apperrors.AppError
				require.ErrorAs(t, err, &conflict)
				require.Equal(t, string(apperrors.ErrCodeConflict), conflict.Code)
				require.Equal(t, before, string(stored), "duplicate creation must preserve ownership and the entire saved subscriber")
				require.Equal(t, 2, writes)
				for _, query := range snapshots {
					require.Contains(t, query, "op_type=create")
					require.Contains(t, query, "refresh=wait_for")
				}
				if guard != "none" {
					require.Equal(t, 2, releases)
				}
			})
		}
	}
}

func TestUserBulkCreateNeverReplacesAnExistingIdentity(t *testing.T) {
	for _, mode := range []string{"none", "legacy", "upgraded"} {
		t.Run(mode, func(t *testing.T) {
			original := `{"user_id":"stable-user","app_id":"original-app","external_id":"original-external","balance_paisa":7000}`
			stored := original
			client, err := elasticsearch.NewClient(elasticsearch.Config{DisableRetry: true, Transport: subscriberCreateTransport(func(r *http.Request) (*http.Response, error) {
				require.Equal(t, "/_bulk", r.URL.Path)
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				lines := strings.Split(strings.TrimSpace(string(body)), "\n")
				require.Len(t, lines, 2)
				var metadata map[string]json.RawMessage
				require.NoError(t, json.Unmarshal([]byte(lines[0]), &metadata))
				action, status := "index", 201
				if _, ok := metadata["create"]; ok {
					action, status = "create", 409
				} else {
					stored = lines[1]
				}
				payload := `{"items":[{"` + action + `":{"_id":"stable-user","status":` + fmt.Sprint(status) + `}}]}`
				return &http.Response{StatusCode: 200, Header: http.Header{"X-Elastic-Product": []string{"Elasticsearch"}}, Body: io.NopCloser(strings.NewReader(payload)), Request: r}, nil
			})})
			require.NoError(t, err)
			repo := repository.NewUserRepository(client, zap.NewNop()).(*repository.UserRepository)
			if mode != "none" {
				repo.SetBillingWriteGuard(func(context.Context, string) (bool, func(), error) { return mode == "upgraded", func() {}, nil })
			}
			outcomes, err := repo.BulkCreateResults(context.Background(), []*user.User{{UserID: "stable-user", AppID: "another-app", Email: "replacement@example.test"}})
			require.NoError(t, err)
			require.Len(t, outcomes, 1)
			require.Error(t, outcomes[0])
			require.Equal(t, original, stored)
		})
	}
}
