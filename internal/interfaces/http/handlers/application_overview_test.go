package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

type overviewService struct {
	usecases.ApplicationService
	app    application.Application
	writes int
}

func (s *overviewService) GetByID(context.Context, string) (*application.Application, error) {
	copy := s.app
	return &copy, nil
}
func (s *overviewService) Update(_ context.Context, app *application.Application) error {
	s.app = *app
	s.writes++
	return nil
}

type overviewMembers struct{ auth.MembershipRepository }

func (overviewMembers) GetByAppAndUser(_ context.Context, appID, userID string) (*auth.AppMembership, error) {
	roles := map[string]auth.Role{"admin": auth.RoleAdmin, "editor": auth.RoleEditor, "viewer": auth.RoleViewer}
	if role, ok := roles[userID]; ok {
		return &auth.AppMembership{AppID: appID, UserID: userID, Role: role}, nil
	}
	return nil, nil
}

func overviewHTTP() (*fiber.App, *overviewService) {
	s := &overviewService{app: application.Application{AppID: "overview-app", AppName: "Original app", Description: "Existing description", AdminUserID: "owner", TenantID: "existing-tenant", APIKey: "fixture-secret", WebhookURL: "https://example.com/hook"}}
	h := NewApplicationHandler(s, overviewMembers{}, nil, nil, validator.New(), zap.NewNop())
	a := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error {
		if appErr, ok := apperrors.AsAppError(err); ok {
			return c.Status(appErr.GetHTTPStatus()).JSON(fiber.Map{"error": appErr.Code})
		}
		return c.SendStatus(500)
	}})
	a.Use(func(c *fiber.Ctx) error { c.Locals("user_id", strings.Clone(c.Get("X-Test-Actor"))); return c.Next() })
	a.Put("/apps/:id", h.Update)
	return a, s
}

func TestApplicationOverviewDescriptionUpdate(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"clear", `{"description":""}`, ""},
		{"replace", `{"description":"Replacement"}`, "Replacement"},
		{"omitted legacy field", `{"app_name":"Renamed app"}`, "Existing description"},
		{"null legacy field", `{"description":null}`, "Existing description"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, s := overviewHTTP()
			req := httptest.NewRequest(http.MethodPut, "/apps/overview-app", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Test-Actor", "owner")
			res, err := a.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, 200, res.StatusCode)
			var out struct {
				Data struct {
					Description string `json:"description"`
				} `json:"data"`
			}
			require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
			require.Equal(t, tc.want, out.Data.Description)
			require.Equal(t, tc.want, s.app.Description)
			require.Equal(t, "existing-tenant", s.app.TenantID)
			require.Equal(t, "fixture-secret", s.app.APIKey)
			require.Equal(t, "https://example.com/hook", s.app.WebhookURL)
		})
	}
}

func TestApplicationOverviewUpdatePermissionsAndValidation(t *testing.T) {
	for _, tc := range []struct {
		actor, body string
		status      int
	}{
		{"owner", `{"description":"Changed"}`, 200}, {"admin", `{"description":"Changed"}`, 200},
		{"editor", `{"description":"Changed"}`, 403}, {"viewer", `{"description":"Changed"}`, 403},
		{"outsider", `{"description":"Changed"}`, 403}, {"", `{"description":"Changed"}`, 401},
		{"owner", `{"app_name":"x"}`, 400},
		{"owner", `{"description":"` + strings.Repeat("x", 501) + `"}`, 400},
	} {
		t.Run(tc.actor+tc.body[:12], func(t *testing.T) {
			a, s := overviewHTTP()
			before := s.app
			req := httptest.NewRequest(http.MethodPut, "/apps/overview-app", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Test-Actor", tc.actor)
			res, err := a.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, tc.status, res.StatusCode)
			if tc.status != 200 {
				require.Zero(t, s.writes)
				require.Equal(t, before, s.app)
			}
		})
	}
}
