package handlers

import "github.com/gofiber/fiber/v2"

// Retired compatibility entry point. No callbacks are registered or processed.
type TwilioInboundWebhookHandler struct{}

func (h *TwilioInboundWebhookHandler) Handle(c *fiber.Ctx) error { return retiredTwilio(c) }
