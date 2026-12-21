package handlers

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	"github.com/the-monkeys/freerangenotify/internal/domain/topic"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

// TopicHandler handles HTTP requests for topic operations.
type TopicHandler struct {
	service   topic.Service
	validator *validator.Validator
	logger    *zap.Logger
	linkRepo  resourcelink.Repository
	topicRepo topic.Repository
	userRepo  user.Repository
}

type topicListItem struct {
	*topic.Topic
	Linked bool `json:"linked,omitempty"`
}

func (h *TopicHandler) SetLinkRepo(repo resourcelink.Repository) { h.linkRepo = repo }
func (h *TopicHandler) SetTopicRepo(repo topic.Repository)       { h.topicRepo = repo }
func (h *TopicHandler) SetUserRepo(repo user.Repository)         { h.userRepo = repo }

// NewTopicHandler creates a new topic handler.
func NewTopicHandler(service topic.Service, v *validator.Validator, logger *zap.Logger) *TopicHandler {
	return &TopicHandler{service: service, validator: v, logger: logger}
}

// Create handles POST /v1/topics
// @Summary Create a topic
// @Description Create a new notification topic for pub/sub messaging
// @Tags Topics
// @Accept json
// @Produce json
// @Param body body topic.CreateRequest true "Topic creation request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics [post]
func (h *TopicHandler) Create(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)

	var req topic.CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "validation failed",
			"details": err.Error(),
		})
	}

	req.EnvironmentID = resourceEnvironment(c)

	t, err := h.service.Create(resourceContext(c), appID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    t,
	})
}

// List handles GET /v1/topics
// @Summary List topics
// @Description List all topics for the authenticated application
// @Tags Topics
// @Produce json
// @Param limit query int false "Limit results" default(50)
// @Param offset query int false "Offset for pagination" default(0)
// @Param owned_only query bool false "Exclude linked topics"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics [get]
func (h *TopicHandler) List(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	var envID string
	if id, ok := c.Locals("environment_id").(string); ok {
		envID = id
	}

	// Include linked topics from other apps in a single query.
	var linkedIDs []string
	if h.linkRepo != nil && c.Query("owned_only") != "true" {
		linkedIDs, _ = h.linkRepo.GetAllLinkedResourceIDs(resourceContext(c), appID, resourcelink.TypeTopic)
	}

	topics, total, err := h.service.List(resourceContext(c), appID, envID, linkedIDs, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	items := make([]topicListItem, 0, len(topics))
	for _, t := range topics {
		items = append(items, topicListItem{Topic: t, Linked: t.AppID != appID})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    items,
		"total":   total,
	})
}

// Get handles GET /v1/topics/:id
// @Summary Get a topic
// @Description Retrieve a topic by its ID
// @Tags Topics
// @Produce json
// @Param id path string true "Topic ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics/{id} [get]
func (h *TopicHandler) Get(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")

	t, err := h.service.Get(resourceContext(c), id, appID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    t,
	})
}

// GetByKey handles GET /v1/topics/key/:key
// @Summary Get a topic by key
// @Description Retrieve a topic by its unique key
// @Tags Topics
// @Produce json
// @Param key path string true "Topic key"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics/key/{key} [get]
func (h *TopicHandler) GetByKey(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	key := c.Params("key")

	t, err := h.service.GetByKey(resourceContext(c), appID, key)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    t,
	})
}

// Delete handles DELETE /v1/topics/:id
// @Summary Delete a topic
// @Description Permanently remove a topic
// @Tags Topics
// @Param id path string true "Topic ID"
// @Success 204 "No Content"
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics/{id} [delete]
func (h *TopicHandler) Delete(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")

	// Before deleting, check if other apps have imported this topic.
	// If so, transfer ownership to the first consumer instead of destroying it.
	if resourceEnvironment(c) == "default" && h.linkRepo != nil && h.topicRepo != nil {
		consumers, _ := h.linkRepo.ListBySourceAndResource(resourceContext(c), appID, resourcelink.TypeTopic, id)
		if len(consumers) > 0 {
			t, fetchErr := h.topicRepo.GetByID(resourceContext(c), id)
			if fetchErr == nil && t != nil && t.AppID == appID && channelconnection.MatchesEnvironment(resourceContext(c), t.EnvironmentID) {
				newOwner := consumers[0].TargetAppID
				t.AppID = newOwner
				t.UpdatedAt = time.Now()
				if upErr := h.topicRepo.Update(resourceContext(c), t); upErr != nil {
					h.logger.Error("Failed to transfer topic ownership",
						zap.String("topic_id", id), zap.String("new_owner", newOwner), zap.Error(upErr))
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"error": "failed to transfer resource ownership",
					})
				}
				_ = h.linkRepo.Delete(resourceContext(c), consumers[0].LinkID)
				for _, link := range consumers[1:] {
					link.SourceAppID = newOwner
					_ = h.linkRepo.UpdateLink(resourceContext(c), link)
				}
				h.logger.Info("Transferred topic ownership to consumer app",
					zap.String("topic_id", id), zap.String("from", appID), zap.String("to", newOwner))
				return c.SendStatus(fiber.StatusNoContent)
			}
		}
	}

	err := h.service.Delete(resourceContext(c), id, appID)
	if err != nil {
		// If the topic belongs to another app, check if it's linked and unlink instead.
		if resourceEnvironment(c) == "default" && h.linkRepo != nil {
			exists, _ := h.linkRepo.Exists(resourceContext(c), appID, resourcelink.TypeTopic, id)
			if exists {
				if unlinkErr := h.linkRepo.DeleteByTargetAndResource(resourceContext(c), appID, resourcelink.TypeTopic, id); unlinkErr != nil {
					h.logger.Error("Failed to unlink imported topic",
						zap.String("topic_id", id), zap.String("app_id", appID), zap.Error(unlinkErr))
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"error": unlinkErr.Error(),
					})
				}
				h.logger.Info("Unlinked imported topic from target app",
					zap.String("topic_id", id), zap.String("app_id", appID))
				return c.SendStatus(fiber.StatusNoContent)
			}
			// Topic exists but no link — stale reference from coarse-grained listing.
			return c.JSON(fiber.Map{
				"success": true,
				"message": "Topic is not associated with this application",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// Update handles PUT /v1/topics/:id
// @Summary Update a topic
// @Description Update an existing topic's configuration
// @Tags Topics
// @Accept json
// @Produce json
// @Param id path string true "Topic ID"
// @Param body body topic.UpdateRequest true "Topic update request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics/{id} [put]
func (h *TopicHandler) Update(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")

	var req topic.UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "validation failed",
			"details": err.Error(),
		})
	}

	t, err := h.service.Update(resourceContext(c), id, appID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    t,
	})
}

// AddSubscribers handles POST /v1/topics/:id/subscribers
// @Summary Add subscribers to a topic
// @Description Subscribe one or more users to a topic
// @Tags Topics
// @Accept json
// @Produce json
// @Param id path string true "Topic ID"
// @Param body body topic.AddSubscribersRequest true "Subscriber user IDs"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics/{id}/subscribers [post]
func (h *TopicHandler) AddSubscribers(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	topicID := c.Params("id")

	var req topic.AddSubscribersRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "validation failed",
			"details": err.Error(),
		})
	}

	// Resolve all subscriber IDs before changing membership or triggering a workflow.
	if h.userRepo == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "Subscriber lookup is unavailable."})
	}
	valid, err := topicMembersInScope(resourceContext(c), h.userRepo, appID, req.UserIDs)
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "Unable to verify subscribers."})
	}
	if !valid {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Subscriber not found in this environment."})
	}
	added := req.UserIDs
	if writer, ok := h.service.(topic.MembershipWriter); ok {
		added, err = writer.AddNewSubscribers(resourceContext(c), topicID, appID, req.UserIDs)
	} else {
		err = h.service.AddSubscribers(resourceContext(c), topicID, appID, req.UserIDs)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"added":   len(added),
	})
}

// RemoveSubscribers handles DELETE /v1/topics/:id/subscribers
// @Summary Remove subscribers from a topic
// @Description Unsubscribe one or more users from a topic
// @Tags Topics
// @Accept json
// @Produce json
// @Param id path string true "Topic ID"
// @Param body body topic.AddSubscribersRequest true "Subscriber user IDs to remove"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics/{id}/subscribers [delete]
func (h *TopicHandler) RemoveSubscribers(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	topicID := c.Params("id")

	var req topic.AddSubscribersRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.service.RemoveSubscribers(resourceContext(c), topicID, appID, req.UserIDs); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"removed": len(req.UserIDs),
	})
}

// GetSubscribers handles GET /v1/topics/:id/subscribers
// @Summary Get topic subscribers
// @Description Retrieve all subscribers of a topic with pagination
// @Tags Topics
// @Produce json
// @Param id path string true "Topic ID"
// @Param limit query int false "Limit results" default(50)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/topics/{id}/subscribers [get]
func (h *TopicHandler) GetSubscribers(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	topicID := c.Params("id")
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	subs, total, err := h.service.GetSubscribers(resourceContext(c), topicID, appID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Enrich with user details (email/full_name) when repo is available; keep backward compatible.
	var enriched []fiber.Map
	if h.userRepo != nil {
		for _, sub := range subs {
			item := fiber.Map{
				"id":         sub.ID,
				"topic_id":   sub.TopicID,
				"app_id":     sub.AppID,
				"user_id":    sub.UserID,
				"created_at": sub.CreatedAt,
			}
			if u, err := h.userRepo.GetByID(resourceContext(c), sub.UserID); err == nil && u != nil && u.AppID == appID && channelconnection.MatchesEnvironment(resourceContext(c), u.EnvironmentID) {
				item["email"] = u.Email
				if u.FullName != "" {
					item["full_name"] = u.FullName
				}
			}
			enriched = append(enriched, item)
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": func() interface{} {
			if h.userRepo != nil {
				return enriched
			} else {
				return subs
			}
		}(),
		"total": total,
	})
}

func topicMembersInScope(ctx context.Context, repo user.Repository, appID string, ids []string) (bool, error) {
	var rows map[string]*user.User
	var err error
	reader, batch := repo.(interface {
		GetByIDs(context.Context, []string) (map[string]*user.User, error)
	})
	if batch {
		rows, err = reader.GetByIDs(ctx, ids)
		if err != nil {
			return false, err
		}
	}
	for _, id := range ids {
		u := rows[id]
		if !batch {
			u, err = repo.GetByID(ctx, id)
			if err != nil {
				return false, err
			}
		}
		if u == nil || u.UserID != id || u.AppID != appID || !channelconnection.MatchesEnvironment(ctx, u.EnvironmentID) {
			return false, nil
		}
	}
	return true, nil
}
