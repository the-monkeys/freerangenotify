package middleware

import (
	"slices"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
)

// Preflights have no key. A public app_id lets the browser check the target
// before sending a request. Only APIKeyAuth establishes the actual identity.
func APIOriginPreflight(apps usecases.ApplicationService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Method() != fiber.MethodOptions || c.Get("Origin") == "" || c.Query("app_id") == "" || !applicationAPIPath(c.Path()) {
			return c.Next()
		}
		c.Vary("Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers")
		id := c.Query("app_id")
		app, err := apps.GetByID(c.Context(), id)
		if err != nil || app == nil || app.AppID != id {
			return fiber.ErrForbidden
		}
		if app.Settings.APIOrigins == nil {
			return c.Next()
		}
		switch c.Get("Access-Control-Request-Method") {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
		default:
			return fiber.ErrForbidden
		}
		for _, h := range strings.Split(c.Get("Access-Control-Request-Headers"), ",") {
			switch strings.ToLower(strings.TrimSpace(h)) {
			case "", "origin", "content-type", "accept", "authorization", "x-api-key", "idempotency-key", "x-idempotency-key":
			default:
				return fiber.ErrForbidden
			}
		}
		if err := checkAPIOrigin(c, app); err != nil {
			return err
		}
		c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-API-Key, Idempotency-Key, X-Idempotency-Key")
		c.Set("Access-Control-Max-Age", "60")
		return c.SendStatus(fiber.StatusNoContent)
	}
}

// Keep public callbacks, signed downloads, dashboard sessions and subscriber
// streams independent of application and environment key integrations.
func applicationAPIPath(path string) bool {
	path = strings.TrimSuffix(strings.ToLower(path), "/")
	rest, ok := strings.CutPrefix(path, "/v1/")
	if !ok {
		return false
	}
	switch rest {
	case "quick-send", "media/upload", "license/status", "sse/tokens":
		return true
	}
	group, tail, _ := strings.Cut(rest, "/")
	switch group {
	case "files":
		return !strings.HasPrefix(tail, "download/")
	case "webhooks":
		family, _, _ := strings.Cut(tail, "/")
		return family != "meta" && family != "exotel" && family != "biz" && family != "billing"
	case "users", "presence", "otp", "notifications", "templates", "workflows", "digest-rules", "topics", "biz", "whatsapp", "twilio":
		return true
	}
	return false
}

// Check every authenticated request, even when app_id is omitted or the
// browser cached a preflight before the owner removed a website.
func checkAPIOrigin(c *fiber.Ctx, app *application.Application) error {
	origin := c.Get("Origin")
	if origin == "" || app.Settings.APIOrigins == nil {
		return nil
	}
	c.Vary("Origin")
	c.Response().Header.Del("Access-Control-Allow-Origin")
	if id := c.Query("app_id"); id != "" && id != app.AppID {
		return fiber.ErrForbidden
	}
	if !slices.Contains(*app.Settings.APIOrigins, origin) {
		return fiber.ErrForbidden
	}
	c.Set("Access-Control-Allow-Origin", origin)
	return nil
}
