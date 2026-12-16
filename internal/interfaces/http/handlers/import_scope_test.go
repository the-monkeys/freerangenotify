package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

type importLinks struct {
	resourcelink.Repository
	targets map[string]string
	fail    bool
}

func (r *importLinks) Delete(_ context.Context, id string) error {
	delete(r.targets, id)
	return nil
}
func (r *importLinks) DeleteForTarget(_ context.Context, target, id string) (bool, error) {
	if r.fail {
		return false, errors.New("fixture unavailable")
	}
	if r.targets[id] != target {
		return false, nil
	}
	delete(r.targets, id)
	return true, nil
}
func importFixture(repo resourcelink.Repository) (*fiber.App, *ImportHandler) {
	svc := &overviewService{app: application.Application{AdminUserID: "owner"}}
	h := NewImportHandler(repo, svc, overviewMembers{}, nil, nil, zap.NewNop())
	a := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error {
		if appErr, ok := apperrors.AsAppError(err); ok {
			return c.Status(appErr.GetHTTPStatus()).JSON(fiber.Map{"error": appErr.Code})
		}
		return c.SendStatus(500)
	}})
	a.Use(func(c *fiber.Ctx) error { c.Locals("user_id", strings.Clone(c.Get("X-Test-Actor"))); return c.Next() })

	a.Delete("/apps/:id/links/:link_id", h.Unlink)
	a.Post("/apps/:id/import", h.Import)
	return a, h
}
func TestImportUnlinkScope(t *testing.T) {
	for _, tc := range []struct {
		actor, id string
		want      int
		fail      bool
	}{
		{"owner", "mine", 200, false}, {"admin", "mine", 200, false}, {"viewer", "mine", 403, false},
		{"owner", "other", 404, false}, {"owner", "missing", 404, false}, {"owner", "mine", 500, true},
	} {
		t.Run(tc.actor+"/"+tc.id, func(t *testing.T) {
			repo := &importLinks{targets: map[string]string{"mine": "willow", "other": "cedar"}, fail: tc.fail}
			app, _ := importFixture(repo)
			req := httptest.NewRequest(http.MethodDelete, "/apps/willow/links/"+tc.id, nil)
			req.Header.Set("X-Test-Actor", tc.actor)
			res, err := app.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, tc.want, res.StatusCode)
			require.Equal(t, "cedar", repo.targets["other"])
			require.Equal(t, tc.want == 200, repo.targets["mine"] == "")
		})
	}
}
