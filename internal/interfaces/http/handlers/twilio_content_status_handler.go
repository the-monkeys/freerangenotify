package handlers

import "github.com/gofiber/fiber/v2"

// Retired compatibility entry point. No callbacks are registered or processed.
type TwilioContentStatusHandler struct{}

func (h *TwilioContentStatusHandler) Handle(c *fiber.Ctx) error { return retiredTwilio(c) }
