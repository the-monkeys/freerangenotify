package handlers

import (
	"slices"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// StreamPreflight handles app-scoped subscriber streams before the general
// CORS middleware. An OPTIONS request has no subscriber authentication.
func (h *SSEHandler) StreamPreflight(c *fiber.Ctx) error {
	if c.Method() != fiber.MethodOptions || !strings.EqualFold(strings.TrimSuffix(c.Path(), "/"), "/v1/sse") || c.Query("app_id") == "" || c.Get("Origin") == "" {
		return c.Next()
	}
	c.Vary("Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers")
	if c.Get("Access-Control-Request-Method") != "GET" {
		return fiber.ErrForbidden
	}
	for _, header := range strings.Split(c.Get("Access-Control-Request-Headers"), ",") {
		switch strings.ToLower(strings.TrimSpace(header)) {
		case "", "accept", "cache-control", "last-event-id":
		default:
			return fiber.ErrForbidden
		}
	}
	if err := h.checkStreamOrigin(c, c.Query("app_id"), true); err != nil {
		return err
	}
	c.Set("Access-Control-Allow-Methods", "GET")
	c.Set("Access-Control-Allow-Headers", "Accept, Cache-Control, Last-Event-ID")
	c.Set("Access-Control-Max-Age", "60")
	return c.SendStatus(fiber.StatusNoContent)
}

// Always re-read policy on connection, including for legacy URLs without an
// app_id. A cached preflight must never authorize a new connection by itself.
func (h *SSEHandler) checkStreamOrigin(c *fiber.Ctx, appID string, scoped bool) error {
	origin := c.Get("Origin")
	if origin == "" {
		return nil
	}
	c.Vary("Origin")
	c.Response().Header.Del("Access-Control-Allow-Origin")
	if requested := c.Query("app_id"); requested != "" && requested != appID {
		return fiber.ErrForbidden
	}
	if h.appService == nil {
		return fiber.ErrServiceUnavailable
	}
	app, err := h.appService.GetByID(c.Context(), appID)
	if err != nil || app == nil || app.AppID != appID {
		return fiber.ErrForbidden
	}
	if app.Settings.StreamOrigins == nil {
		c.Set("Access-Control-Allow-Origin", "*")
		return nil
	}
	if !scoped || !slices.Contains(*app.Settings.StreamOrigins, origin) {
		return fiber.ErrForbidden
	}
	c.Set("Access-Control-Allow-Origin", origin)
	return nil
}
