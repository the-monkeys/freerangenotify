package handlers

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
)

// Use only the authenticated environment. A legacy application key selects default.
func resourceEnvironment(c *fiber.Ctx) string {
	env, _ := c.Locals("environment_id").(string)
	if env == "" {
		return "default"
	}
	return env
}
func resourceContext(c *fiber.Ctx) context.Context {
	return channelconnection.WithEnvironment(c.Context(), resourceEnvironment(c))
}
