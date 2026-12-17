package handlers

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"go.uber.org/zap"
)

type presenceScopeSpy struct {
	usecases.PresenceService
	calls []string
}

func (s *presenceScopeSpy) CheckIn(ctx context.Context, id, app, url string) error {
	s.calls = append(s.calls, app+"/"+channelconnection.EnvironmentID(ctx)+"/"+id)
	return nil
}
func TestPresenceEnvironmentCheckIn(t *testing.T) {
	spy := &presenceScopeSpy{}
	repo := &sseScopeUsers{row: &user.User{AppID: "cedar", UserID: "one", EnvironmentID: "development"}}
	h := NewPresenceHandler(spy, repo, zap.NewNop())
	app := fiber.New()
	app.Post("/", func(c *fiber.Ctx) error {
		c.Locals("app_id", c.Get("Fixture-App"))
		c.Locals("environment_id", c.Get("Fixture-Scope"))
		return h.CheckIn(c)
	})
	for _, tc := range []struct {
		app, env string
		code     int
	}{{"cedar", "", 404}, {"other", "development", 404}, {"cedar", "development", 200}} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"user_id":"one"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Fixture-App", tc.app)
		req.Header.Set("Fixture-Scope", tc.env)
		res, err := app.Test(req)
		require.NoError(t, err)
		res.Body.Close()
		require.Equal(t, tc.code, res.StatusCode)
	}
	require.Equal(t, []string{"cedar/development/one"}, spy.calls)
}
