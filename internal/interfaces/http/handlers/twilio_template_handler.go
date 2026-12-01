package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
)

// TwilioTemplateHandler keeps old API URLs explicit without remote traffic.
type TwilioTemplateHandler struct{}

func retiredTwilio(c *fiber.Ctx) error {
	return c.Status(fiber.StatusGone).JSON(fiber.Map{"success": false, "error": channelconnection.ErrProviderRetired.Error()})
}

func (h *TwilioTemplateHandler) CreateTemplate(c *fiber.Ctx) error { return retiredTwilio(c) }

func (h *TwilioTemplateHandler) ListTemplates(c *fiber.Ctx) error { return retiredTwilio(c) }

func (h *TwilioTemplateHandler) GetTemplate(c *fiber.Ctx) error { return retiredTwilio(c) }

func (h *TwilioTemplateHandler) UpdateTemplate(c *fiber.Ctx) error { return retiredTwilio(c) }

func (h *TwilioTemplateHandler) DeleteTemplate(c *fiber.Ctx) error { return retiredTwilio(c) }

func (h *TwilioTemplateHandler) SubmitApproval(c *fiber.Ctx) error { return retiredTwilio(c) }

func (h *TwilioTemplateHandler) GetApprovalStatus(c *fiber.Ctx) error { return retiredTwilio(c) }

func (h *TwilioTemplateHandler) SyncTemplate(c *fiber.Ctx) error { return retiredTwilio(c) }

func (h *TwilioTemplateHandler) PreviewTemplate(c *fiber.Ctx) error { return retiredTwilio(c) }
