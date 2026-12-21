package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"go.uber.org/zap"
)

type teamContextRecorder struct {
	auth.TeamService
	called bool
	owner  bool
}

func (r *teamContextRecorder) ListMembers(ctx context.Context, appID string) ([]*auth.AppMembership, error) {
	r.called = true
	r.owner = auth.IsTeamOwner(ctx, appID)
	return nil, nil
}

func TestTeamHandlerUsesOnlyVerifiedRole(t *testing.T) {
	for _, role := range []auth.Role{"", auth.RoleViewer, auth.RoleEditor, auth.RoleAdmin, auth.RoleOwner} {
		t.Run("role="+string(role), func(t *testing.T) {
			service := &teamContextRecorder{}
			h := NewTeamHandler(service, nil, zap.NewNop())
			app := fiber.New()
			app.Get("/team/:app_id", func(c *fiber.Ctx) error {
				c.Locals("user_id", "known")
				if role != "" {
					c.Locals("role", role)
				}
				err := h.ListMembers(c)
				if err != nil {
					return c.SendStatus(http.StatusForbidden)
				}
				return nil
			})
			res, err := app.Test(httptest.NewRequest("GET", "/team/cedar", nil))
			require.NoError(t, err)
			defer res.Body.Close()
			allowed := role == auth.RoleOwner || role == auth.RoleAdmin
			require.Equal(t, allowed, service.called)
			require.Equal(t, allowed, res.StatusCode == http.StatusOK)
			require.Equal(t, role == auth.RoleOwner, service.owner)
		})
	}
}
