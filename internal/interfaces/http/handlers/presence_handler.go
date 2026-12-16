package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"go.uber.org/zap"
)

type PresenceHandler struct {
	service usecases.PresenceService
	users   user.Repository
	logger  *zap.Logger
}

func NewPresenceHandler(service usecases.PresenceService, users user.Repository, logger *zap.Logger) *PresenceHandler {
	return &PresenceHandler{
		service: service, users: users,
		logger: logger,
	}
}

type CheckInRequest struct {
	UserID     string `json:"user_id" validate:"required"`
	DynamicURL string `json:"dynamic_url"`
}

// CheckIn handles POST /v1/presence/check-in
// @Summary User presence check-in
// @Description Record a user's presence and trigger any pending notifications for that user
// @Tags Presence
// @Accept json
// @Produce json
// @Param body body CheckInRequest true "Check-in request with user ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/presence/check-in [post]
func (h *PresenceHandler) CheckIn(c *fiber.Ctx) error {
	var req CheckInRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	appID, _ := c.Locals("app_id").(string)
	if appID == "" {
		return c.SendStatus(fiber.StatusUnauthorized)
	}
	if req.UserID == "" {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	if h.users == nil {
		return c.SendStatus(fiber.StatusServiceUnavailable)
	}
	ctx := resourceContext(c)
	row, err := h.users.GetByID(ctx, req.UserID)
	recipient, scopeErr := validateSSESubscriberLookup(ctx, appID, req.UserID, row, err)
	if scopeErr != nil {
		return c.Status(scopeErr.GetHTTPStatus()).JSON(fiber.Map{"error": scopeErr.Message})
	}
	if recipient.UserID != req.UserID {
		return c.SendStatus(fiber.StatusNotFound)
	}
	if err := h.service.CheckIn(ctx, recipient.UserID, appID, req.DynamicURL); err != nil {
		h.logger.Error("Presence check-in failed", zap.Error(err))
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "User checked-in successfully, pending notifications triggered",
	})
}
