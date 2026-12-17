package handlers

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/idempotency"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

// NotificationHandler handles HTTP requests for notifications
type NotificationHandler struct {
	service  notification.Service
	logger   *zap.Logger
	idemp    *idempotency.Store
	userRepo user.Repository
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(service notification.Service, logger *zap.Logger) *NotificationHandler {
	return &NotificationHandler{
		service: service,
		logger:  logger,
	}
}

// SetIdempotencyStore injects the idempotency store for Idempotency-Key support.
func (h *NotificationHandler) SetIdempotencyStore(store *idempotency.Store) {
	h.idemp = store
}

// SetUserRepo injects the user repository for external_id → UUID resolution.
func (h *NotificationHandler) SetUserRepo(repo user.Repository) {
	h.userRepo = repo
}

// resolveUserID converts an external_id, email, or internal UUID to the internal user ID.
// Falls back to the original identifier if resolution is unavailable.
func (h *NotificationHandler) resolveUserID(c *fiber.Ctx, appID, identifier string) string {
	if _, err := uuid.Parse(identifier); err == nil {
		return identifier
	}
	if h.userRepo == nil {
		return identifier
	}
	if strings.Contains(identifier, "@") {
		if u, err := h.userRepo.GetByEmail(resourceContext(c), appID, identifier); err == nil {
			return u.UserID
		}
	}
	if u, err := h.userRepo.GetByExternalID(resourceContext(c), appID, identifier); err == nil {
		return u.UserID
	}
	return identifier
}

// Send handles POST /v1/notifications
// @Summary Send a notification
// @Description Send a notification to a user
// @Tags notifications
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Optional ASCII key: 1-256 letters, digits, underscores or hyphens; reuse only for the identical request in this application/environment/endpoint"
// @Param X-Idempotency-Key header string false "Alias; if both headers are supplied their values must match"
// @Param request body dto.SendNotificationRequest true "Send notification request"
// @Success 202 {object} dto.NotificationResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{} "Key conflict or pending outcome; reconcile before retrying"
// @Failure 503 {object} map[string]interface{} "Idempotency storage or receipt unavailable"
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications [post]
func (h *NotificationHandler) Send(c *fiber.Ctx) (returnedErr error) {
	// Get app ID from context (set by API key middleware)
	appID := c.Locals("app_id").(string)

	var req dto.SendNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("Failed to parse notification request body",
			zap.Error(err),
			zap.String("app_id", appID))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	h.logger.Debug("Successfully parsed notification request",
		zap.String("user_id", req.UserID),
		zap.String("template_id", req.TemplateID),
		zap.String("channel", req.Channel),
		zap.String("priority", req.Priority))

	// Convert to domain request
	sendReq := req.ToSendRequest(appID)
	if envID, ok := c.Locals("environment_id").(string); ok {
		sendReq.EnvironmentID = envID
	}

	operation, handled, err := beginNotificationOperation(c, h.idemp, appID, "send", sendReq, h.logger)
	if handled {
		return err
	}
	if operation != nil {
		defer operation.finish(c, &returnedErr)
	}

	// Send notification
	notif, err := h.service.Send(resourceContext(c), sendReq)
	if err != nil {
		// Known business errors — log as Warn, not Error
		if err == notification.ErrRateLimitExceeded || err == notification.ErrDNDEnabled ||
			err == notification.ErrQuietHours || notification.IsValidationError(err) {
			h.logger.Warn("Notification rejected", zap.Error(err))
		} else {
			h.logger.Error("Failed to send notification", zap.Error(err))
		}

		// Check if it's a validation error
		if notification.IsValidationError(err) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Check for rate limit error
		if err == notification.ErrRateLimitExceeded {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Check for DND error
		if err == notification.ErrDNDEnabled {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Check for quiet hours error
		if err == notification.ErrQuietHours {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Check if it's a typed AppError (e.g., NotFound from resolveUserID)
		if appErr, ok := err.(*errors.AppError); ok {
			return c.Status(appErr.GetHTTPStatus()).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    appErr.Code,
					"message": appErr.Message,
				},
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Convert to response
	response := dto.FromNotification(notif)

	return c.Status(fiber.StatusAccepted).JSON(response)
}

// SendBulk handles POST /v1/notifications/bulk
// @Summary Send bulk notifications
// @Description Send notifications to multiple users
// @Tags notifications
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Optional ASCII key: 1-256 letters, digits, underscores or hyphens; reuse only for the identical request in this application/environment/endpoint"
// @Param X-Idempotency-Key header string false "Alias; if both headers are supplied their values must match"
// @Param request body dto.BulkSendNotificationRequest true "Bulk send request"
// @Success 202 {object} dto.BulkSendResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{} "Key conflict or pending outcome; reconcile before retrying"
// @Failure 503 {object} map[string]interface{} "Idempotency storage or receipt unavailable"
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/bulk [post]
func (h *NotificationHandler) SendBulk(c *fiber.Ctx) (returnedErr error) {
	appID := c.Locals("app_id").(string)

	var req dto.BulkSendNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// Convert to domain request
	bulkReq := req.ToBulkSendRequest(appID)
	if envID, ok := c.Locals("environment_id").(string); ok {
		bulkReq.EnvironmentID = envID
	}

	operation, handled, err := beginNotificationOperation(c, h.idemp, appID, "sendbulk", bulkReq, h.logger)
	if handled {
		return err
	}
	if operation != nil {
		defer operation.finish(c, &returnedErr)
	}

	// Send bulk notifications
	notifications, err := h.service.SendBulk(resourceContext(c), bulkReq)
	if err != nil {
		// Known business errors — log as Warn, not Error
		if err == notification.ErrRateLimitExceeded || err == notification.ErrDNDEnabled ||
			err == notification.ErrQuietHours || notification.IsValidationError(err) {
			h.logger.Warn("Bulk notification rejected", zap.Error(err))
		} else {
			h.logger.Error("Failed to send bulk notifications", zap.Error(err))
		}

		if notification.IsValidationError(err) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		if err == notification.ErrRateLimitExceeded {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		if err == notification.ErrDNDEnabled {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		if err == notification.ErrQuietHours {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		if appErr, ok := err.(*errors.AppError); ok {
			return c.Status(appErr.GetHTTPStatus()).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    appErr.Code,
					"message": appErr.Message,
				},
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Convert to response
	var items []*dto.NotificationResponse
	for _, n := range notifications {
		items = append(items, dto.FromNotification(n))
	}

	response := dto.BulkSendResponse{
		Sent:  len(notifications),
		Total: len(req.UserIDs),
		Items: items,
	}

	return c.Status(fiber.StatusAccepted).JSON(response)
}

// SendBatch handles POST /v1/notifications/batch
// @Summary Send batch notifications
// @Description Send multiple distinct notifications
// @Tags notifications
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Optional ASCII key: 1-256 letters, digits, underscores or hyphens; reuse only for the identical request in this application/environment/endpoint"
// @Param X-Idempotency-Key header string false "Alias; if both headers are supplied their values must match"
// @Param request body dto.BatchSendNotificationRequest true "Batch send request"
// @Success 202 {object} dto.BulkSendResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{} "Key conflict or pending outcome; reconcile before retrying"
// @Failure 503 {object} map[string]interface{} "Idempotency storage or receipt unavailable"
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/batch [post]
func (h *NotificationHandler) SendBatch(c *fiber.Ctx) (returnedErr error) {
	appID := c.Locals("app_id").(string)

	var req dto.BatchSendNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// Convert to domain request
	batchReq := req.ToBatchSendRequest(appID)
	if envID, ok := c.Locals("environment_id").(string); ok {
		for i := range batchReq {
			batchReq[i].EnvironmentID = envID
		}
	}

	operation, handled, err := beginNotificationOperation(c, h.idemp, appID, "sendbatch", batchReq, h.logger)
	if handled {
		return err
	}
	if operation != nil {
		defer operation.finish(c, &returnedErr)
	}

	// Send batch notifications
	notifications, err := h.service.SendBatch(resourceContext(c), batchReq)
	if err != nil {
		h.logger.Error("Failed to send batch notifications", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Convert to response
	var items []*dto.NotificationResponse
	sentCount := 0
	for _, n := range notifications {
		items = append(items, dto.FromNotification(n))
		if n.Status != notification.StatusFailed {
			sentCount++
		}
	}

	response := dto.BulkSendResponse{
		Sent:  sentCount,
		Total: len(req.Notifications),
		Items: items,
	}

	return c.Status(fiber.StatusAccepted).JSON(response)
}

// Broadcast handles POST /v1/notifications/broadcast
// @Summary Broadcast notification to all users
// @Description Send a notification to all users of an application
// @Tags notifications
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Optional ASCII key: 1-256 letters, digits, underscores or hyphens; reuse only for the identical request in this application/environment/endpoint"
// @Param X-Idempotency-Key header string false "Alias; if both headers are supplied their values must match"
// @Param request body dto.BroadcastNotificationRequest true "Broadcast notification request"
// @Success 202 {object} dto.BulkSendResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{} "Key conflict or pending outcome; reconcile before retrying"
// @Failure 503 {object} map[string]interface{} "Idempotency storage or receipt unavailable"
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/broadcast [post]
func (h *NotificationHandler) Broadcast(c *fiber.Ctx) (returnedErr error) {
	appID := c.Locals("app_id").(string)
	var req dto.BroadcastNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}
	broadcastReq := req.ToBroadcastRequest(appID)
	if envID, ok := c.Locals("environment_id").(string); ok {
		broadcastReq.EnvironmentID = envID
	}
	if err := broadcastReq.Validate(); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	envID := broadcastReq.EnvironmentID
	if envID == "" {
		envID = "default"
	}
	operation, handled, err := beginNotificationOperation(c, h.idemp, appID, "broadcast", broadcastReq, h.logger)
	if handled {
		return err
	}
	if operation != nil {
		defer operation.finish(c, &returnedErr)
	}
	operationID := uuid.NewString()
	if operation != nil {
		operationID = fmt.Sprintf("%x", sha256.Sum256([]byte(appID+":broadcast:"+envID+":"+operation.key)))
	}

	if broadcastReq.Metadata == nil {
		broadcastReq.Metadata = make(map[string]interface{})
	}
	broadcastReq.Metadata["broadcast_operation_id"] = operationID
	result, err := h.service.Broadcast(resourceContext(c), broadcastReq)
	status := fiber.StatusAccepted
	var response interface{}
	if err != nil && (result == nil || (len(result.Notifications) == 0 && result.Unknown == 0)) {
		status = 500
		if notification.IsValidationError(err) {
			status = 400
		}
		response = fiber.Map{"error": "broadcast was not accepted", "operation_id": operationID}
		h.logger.Error("Broadcast preparation failed", zap.String("app_id", appID), zap.String("operation_id", operationID), zap.Error(err))
	} else {
		if result == nil {
			return c.Status(500).JSON(fiber.Map{"error": "missing broadcast result"})
		}
		sent, total := len(result.Notifications), len(result.Notifications)
		if result.Triggered > 0 {
			sent, total = result.Triggered, max(result.Total, result.Triggered)
		} else if result.Total > 0 {
			sent, total = result.Accepted, result.Total
		}
		partial := result.Partial || err != nil
		out := dto.BulkSendResponse{Sent: sent, Total: total, Rejected: result.Rejected, Skipped: result.Skipped, Unknown: result.Unknown, NotAttempted: result.NotAttempted, Partial: partial, OperationID: operationID, Outcomes: result.Outcomes, OutcomesTruncated: result.OutcomesTruncated}
		if partial {
			retryable := false
			out.Retryable = &retryable
		}
		response = out
		if err != nil {
			h.logger.Warn("Broadcast partially accepted; automatic replay prohibited", zap.String("app_id", appID), zap.String("operation_id", operationID), zap.Error(err))
		}
	}
	body, marshalErr := json.Marshal(response)
	if marshalErr != nil {
		return c.Status(500).JSON(fiber.Map{"error": "broadcast response unavailable; reconcile operation", "operation_id": operationID})
	}
	return c.Status(status).Type("json").Send(body)
}

// List handles GET /v1/notifications
// @Summary List notifications
// @Description Get a list of notifications with filtering
// @Tags notifications
// @Produce json
// @Param user_id query string false "User ID"
// @Param channel query string false "Channel (push, email, sms, webhook, in_app)"
// @Param status query string false "Status"
// @Param priority query string false "Priority"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} dto.NotificationListResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications [get]
func (h *NotificationHandler) List(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)

	// Build filter from query params
	filter := notification.DefaultFilter()
	filter.AppID = appID
	if envID, ok := c.Locals("environment_id").(string); ok {
		filter.EnvironmentID = envID
	}

	if userID := c.Query("user_id"); userID != "" {
		filter.UserID = h.resolveUserID(c, appID, userID)
	}
	if channel := c.Query("channel"); channel != "" {
		filter.Channel = notification.Channel(channel)
	}
	if status := c.Query("status"); status != "" {
		filter.Status = notification.Status(status)
	}
	if priority := c.Query("priority"); priority != "" {
		filter.Priority = notification.Priority(priority)
	}
	if fromDate := c.Query("from_date"); fromDate != "" {
		if t, err := time.Parse(time.RFC3339, fromDate); err == nil {
			filter.FromDate = &t
		} else if t, err := time.Parse("2006-01-02", fromDate); err == nil {
			filter.FromDate = &t
		}
	}
	if toDate := c.Query("to_date"); toDate != "" {
		if t, err := time.Parse(time.RFC3339, toDate); err == nil {
			filter.ToDate = &t
		} else if t, err := time.Parse("2006-01-02", toDate); err == nil {
			// Inclusive end of day
			t = t.Add(24*time.Hour - time.Nanosecond)
			filter.ToDate = &t
		}
	}
	if digestKey := c.Query("digest_key"); digestKey != "" {
		filter.DigestKey = digestKey
	}

	filter.Page = c.QueryInt("page", 1)
	filter.PageSize = c.QueryInt("page_size", 20)

	// List notifications
	notifications, err := h.service.List(resourceContext(c), filter)
	if err != nil {
		h.logger.Error("Failed to list notifications", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Get total count for pagination
	total, err := h.service.Count(resourceContext(c), filter)
	if err != nil {
		h.logger.Error("Failed to count notifications", zap.Error(err))
		total = int64(len(notifications))
	}

	// Convert to response
	var items []*dto.NotificationResponse
	for _, n := range notifications {
		items = append(items, dto.FromNotification(n))
	}

	response := dto.NotificationListResponse{
		Notifications: items,
		Total:         total,
		Page:          filter.Page,
		PageSize:      filter.PageSize,
	}

	return c.JSON(response)
}

// Get handles GET /v1/notifications/:id
// @Summary Get notification by ID
// @Description Get details of a specific notification
// @Tags notifications
// @Produce json
// @Param id path string true "Notification ID"
// @Success 200 {object} dto.NotificationResponse
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/{id} [get]
func (h *NotificationHandler) Get(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	notificationID := c.Params("id")

	notif, err := h.service.Get(resourceContext(c), notificationID, appID)
	if err != nil {
		h.logger.Error("Failed to get notification", zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "notification not found",
		})
	}

	response := dto.FromNotification(notif)
	return c.JSON(response)
}

// UpdateStatus handles PUT /v1/notifications/:id/status
// @Summary Update notification status
// @Description Update the status of a notification (admin/webhook only)
// @Tags notifications
// @Accept json
// @Produce json
// @Param id path string true "Notification ID"
// @Param request body dto.UpdateStatusRequest true "Update status request"
// @Success 200 {object} dto.NotificationResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/{id}/status [put]
func (h *NotificationHandler) UpdateStatus(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	notificationID := c.Params("id")

	var req dto.UpdateStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	status := notification.Status(req.Status)

	err := h.service.UpdateStatus(resourceContext(c), notificationID, status, req.ErrorMessage, appID)
	if err != nil {
		h.logger.Error("Failed to update notification status", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Get updated notification
	notif, err := h.service.Get(resourceContext(c), notificationID, appID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "notification not found",
		})
	}

	response := dto.FromNotification(notif)
	return c.JSON(response)
}

// Cancel handles DELETE /v1/notifications/:id
// @Summary Cancel a notification
// @Description Cancel a scheduled notification
// @Tags notifications
// @Produce json
// @Param id path string true "Notification ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/{id} [delete]
func (h *NotificationHandler) Cancel(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	notificationID := c.Params("id")

	err := h.service.Cancel(resourceContext(c), notificationID, appID)
	if err != nil {
		h.logger.Error("Failed to cancel notification", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "notification cancelled successfully",
	})
}

// CancelBatch handles DELETE /v1/notifications/batch
// @Summary Cancel batch notifications
// @Description Cancel multiple scheduled notifications
// @Tags notifications
// @Accept json
// @Produce json
// @Param request body dto.BatchCancelRequest true "Batch cancel request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/batch [delete]
func (h *NotificationHandler) CancelBatch(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)

	var req dto.BatchCancelRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	err := h.service.CancelBatch(resourceContext(c), req.NotificationIDs, appID)
	if err != nil {
		h.logger.Error("Failed to cancel batch notifications", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "notifications cancelled successfully",
	})
}

// Retry handles POST /v1/notifications/:id/retry
// @Summary Retry a failed notification
// @Description Retry a failed notification
// @Tags notifications
// @Produce json
// @Param id path string true "Notification ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/{id}/retry [post]
func (h *NotificationHandler) Retry(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	notificationID := c.Params("id")

	err := h.service.Retry(resourceContext(c), notificationID, appID)
	if err != nil {
		h.logger.Error("Failed to retry notification", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "notification queued for retry",
	})
}

// GetUnreadCount handles GET /v1/notifications/unread/count
// @Summary Get Unread Count
// @Description Use an application API key on your backend. Feature and provider configuration must be enabled for this operation.
// @Tags Notification
// @Produce json
// @Success 200 {object} map[string]interface{} "Response; see the operation guide for the resource envelope"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/unread/count [get]
func (h *NotificationHandler) GetUnreadCount(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id is required"})
	}
	userID = h.resolveUserID(c, appID, userID)

	count, err := h.service.GetUnreadCount(resourceContext(c), userID, appID)
	if err != nil {
		h.logger.Error("Failed to get unread count", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"count": count})
}

// ListUnread handles GET /v1/notifications/unread
// @Summary List Unread
// @Description Use an application API key on your backend. Feature and provider configuration must be enabled for this operation.
// @Tags Notification
// @Produce json
// @Success 200 {object} map[string]interface{} "Response; see the operation guide for the resource envelope"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/unread [get]
func (h *NotificationHandler) ListUnread(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id is required"})
	}
	userID = h.resolveUserID(c, appID, userID)

	notifications, err := h.service.ListUnread(resourceContext(c), userID, appID)
	if err != nil {
		h.logger.Error("Failed to list unread notifications", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	// Convert to DTO and render content for each notification
	var responses []*dto.NotificationResponse
	for _, n := range notifications {
		resp := dto.FromNotification(n)

		// Render the body template with data if available
		if n.Content.Body != "" && n.Content.Data != nil {
			rendered, err := renderTemplate(n.Content.Body, n.Content.Data)
			if err != nil {
				h.logger.Warn("Failed to render notification content",
					zap.String("notification_id", n.NotificationID),
					zap.Error(err))
				// Use the raw body if rendering fails
				resp.Content.Notification = n.Content.Body
			} else {
				resp.Content.Notification = rendered
			}
		} else {
			resp.Content.Notification = n.Content.Body
		}

		responses = append(responses, resp)
	}

	return c.JSON(fiber.Map{"data": responses})
}

// renderTemplate renders a Go template string with the provided data.
// It normalizes bare {{var}} references to {{.var}} for backward compatibility.
func renderTemplate(templateStr string, data map[string]any) (string, error) {
	templateStr = usecases.NormalizeTemplateBody(templateStr)
	tmpl, err := template.New("notification").Parse(templateStr)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// MarkRead handles POST /v1/notifications/read
// @Summary Mark Read
// @Description Use an application API key on your backend. Feature and provider configuration must be enabled for this operation.
// @Tags Notification
// @Produce json
// @Success 200 {object} map[string]interface{} "Response; see the operation guide for the resource envelope"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/read [post]
func (h *NotificationHandler) MarkRead(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)

	var req struct {
		UserID          string   `json:"user_id"`
		NotificationIDs []string `json:"notification_ids"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.UserID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id is required"})
	}
	req.UserID = h.resolveUserID(c, appID, req.UserID)

	err := h.service.MarkRead(resourceContext(c), req.NotificationIDs, appID, req.UserID)
	if err != nil {
		h.logger.Error("Failed to mark notifications as read", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "notifications marked as read"})
}

// ── Phase 5: Snooze, Unsnooze, BulkArchive, MarkAllRead ────────────

// Snooze handles POST /v1/notifications/:id/snooze
// @Summary Snooze
// @Description Use an application API key on your backend. Feature and provider configuration must be enabled for this operation.
// @Tags Notification
// @Produce json
// @Param id path string true "id"
// @Accept json
// @Param body body dto.SnoozeRequest true "Request"
// @Success 200 {object} map[string]interface{} "Response; see the operation guide for the resource envelope"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/{id}/snooze [post]
func (h *NotificationHandler) Snooze(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	notificationID := c.Params("id")

	var req dto.SnoozeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	var until time.Time
	if req.Until != nil {
		until = *req.Until
	} else if req.Duration != "" {
		d, err := time.ParseDuration(req.Duration)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid duration: " + err.Error()})
		}
		until = time.Now().Add(d)
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "either duration or until is required"})
	}

	if err := h.service.Snooze(resourceContext(c), notificationID, appID, until); err != nil {
		h.logger.Error("Failed to snooze notification", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "notification snoozed", "snoozed_until": until})
}

// Unsnooze handles POST /v1/notifications/:id/unsnooze
// @Summary Unsnooze
// @Description Use an application API key on your backend. Feature and provider configuration must be enabled for this operation.
// @Tags Notification
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} map[string]interface{} "Response; see the operation guide for the resource envelope"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/{id}/unsnooze [post]
func (h *NotificationHandler) Unsnooze(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	notificationID := c.Params("id")

	if err := h.service.Unsnooze(resourceContext(c), notificationID, appID); err != nil {
		h.logger.Error("Failed to unsnooze notification", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "notification unsnoozed"})
}

// BulkArchive handles PATCH /v1/notifications/bulk/archive
// @Summary Bulk Archive
// @Description Use an application API key on your backend. Feature and provider configuration must be enabled for this operation.
// @Tags Notification
// @Produce json
// @Accept json
// @Param body body dto.BulkArchiveRequest true "Request"
// @Success 200 {object} map[string]interface{} "Response; see the operation guide for the resource envelope"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/bulk/archive [patch]
func (h *NotificationHandler) BulkArchive(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)

	var req dto.BulkArchiveRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.UserID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id is required"})
	}
	req.UserID = h.resolveUserID(c, appID, req.UserID)
	if len(req.NotificationIDs) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "notification_ids is required"})
	}

	if err := h.service.Archive(resourceContext(c), req.NotificationIDs, appID, req.UserID); err != nil {
		h.logger.Error("Failed to archive notifications", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "notifications archived", "count": len(req.NotificationIDs)})
}

// MarkAllRead handles POST /v1/notifications/read-all
// @Summary Mark All Read
// @Description Use an application API key on your backend. Feature and provider configuration must be enabled for this operation.
// @Tags Notification
// @Produce json
// @Accept json
// @Param body body dto.MarkAllReadRequest true "Request"
// @Success 200 {object} map[string]interface{} "Response; see the operation guide for the resource envelope"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/notifications/read-all [post]
func (h *NotificationHandler) MarkAllRead(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)

	var req dto.MarkAllReadRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.UserID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id is required"})
	}
	req.UserID = h.resolveUserID(c, appID, req.UserID)

	if err := h.service.MarkAllRead(resourceContext(c), req.UserID, appID, req.Category); err != nil {
		h.logger.Error("Failed to mark all as read", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "all notifications marked as read"})
}
