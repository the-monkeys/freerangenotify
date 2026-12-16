package handlers

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	gotemplate "text/template"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/providers"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	"github.com/the-monkeys/freerangenotify/internal/seed"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

var validateTemplate = validator.New()

type TemplateHandler struct {
	service      *usecases.TemplateService
	smtpProvider providers.Provider
	logger       *zap.Logger
	linkRepo     resourcelink.Repository
	templateRepo template.Repository
}

func (h *TemplateHandler) SetLinkRepo(repo resourcelink.Repository) { h.linkRepo = repo }
func (h *TemplateHandler) SetTemplateRepo(repo template.Repository) { h.templateRepo = repo }

func NewTemplateHandler(service *usecases.TemplateService, smtpProvider providers.Provider, logger *zap.Logger) *TemplateHandler {
	return &TemplateHandler{
		service:      service,
		smtpProvider: smtpProvider,
		logger:       logger,
	}
}

// CreateTemplate creates a new notification template
// @Summary Create a template
// @Description Create a new notification template for an application
// @Tags Templates
// @Accept json
// @Produce json
// @Param body body dto.CreateTemplateRequest true "Template creation request"
// @Success 201 {object} dto.TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates [post]
func (h *TemplateHandler) CreateTemplate(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)

	var req dto.CreateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	if err := validateTemplate.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	createReq := &template.CreateRequest{
		AppID:         appID, // Enforce AppID from context
		Name:          req.Name,
		Description:   req.Description,
		Channel:       req.Channel,
		WebhookTarget: req.WebhookTarget,
		Subject:       req.Subject,
		Body:          req.Body,
		Variables:     req.Variables,
		Metadata:      req.Metadata,
		Locale:        req.Locale,
		CreatedBy:     req.CreatedBy,
	}

	if envID, ok := c.Locals("environment_id").(string); ok {
		createReq.EnvironmentID = envID
	}

	tmpl, err := h.service.Create(resourceContext(c), createReq)
	if err != nil {
		h.logger.Error("Failed to create template", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create template",
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(toTemplateResponse(tmpl))
}

// GetTemplate retrieves a template by ID
// @Summary Get a template
// @Description Retrieve a template by its ID
// @Tags Templates
// @Produce json
// @Param id path string true "Template ID"
// @Success 200 {object} dto.TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id} [get]
func (h *TemplateHandler) GetTemplate(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	tmpl, err := h.service.GetByID(resourceContext(c), id, appID)
	if err != nil {
		// Fallback: check if this template is linked (imported) to the requesting app
		if resourceEnvironment(c) == "default" && h.linkRepo != nil {
			if linked, _ := h.linkRepo.Exists(c.Context(), appID, resourcelink.TypeTemplate, id); linked {
				tmpl, err = h.service.GetByIDReadOnly(resourceContext(c), id)
			}
		}
		if err != nil {
			h.logger.Error("Failed to get template", zap.String("id", id), zap.Error(err))
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "Template not found",
				"message": err.Error(),
			})
		}
	}

	return c.JSON(toTemplateResponse(tmpl))
}

// ListTemplates lists templates based on filter criteria
// @Summary List templates
// @Description List templates with filtering, pagination, and date range support
// @Tags Templates
// @Produce json
// @Param name query string false "Filter by template name"
// @Param channel query string false "Filter by channel"
// @Param status query string false "Filter by status"
// @Param locale query string false "Filter by locale"
// @Param limit query int false "Limit results" default(50)
// @Param offset query int false "Offset for pagination" default(0)
// @Param from_date query string false "From date (RFC3339)"
// @Param to_date query string false "To date (RFC3339)"
// @Success 200 {object} dto.ListTemplatesResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Param search query string false "Literal case-insensitive substring of a template name (max 128 characters)"
// @Router /v1/templates [get]
func (h *TemplateHandler) ListTemplates(c *fiber.Ctx) error {
	var req dto.ListTemplatesRequest
	if err := c.QueryParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid query parameters",
			"message": err.Error(),
		})
	}

	req.Search = strings.TrimSpace(req.Search)
	if err := validateTemplate.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	appID := c.Locals("app_id").(string)
	filter := template.Filter{
		AppID:   appID,
		Name:    req.Name,
		Search:  req.Search,
		Channel: req.Channel,
		Status:  req.Status,
		Locale:  req.Locale,
		Limit:   req.Limit,
		Offset:  req.Offset,
	}

	if envID, ok := c.Locals("environment_id").(string); ok {
		filter.EnvironmentID = envID
	}

	// Include linked templates from other apps
	if resourceEnvironment(c) == "default" && h.linkRepo != nil {
		linkedIDs, _ := h.linkRepo.GetAllLinkedResourceIDs(c.Context(), appID, resourcelink.TypeTemplate)
		if len(linkedIDs) > 0 {
			filter.LinkedIDs = linkedIDs
		}
	}

	if req.FromDate != "" {
		fromDate, err := time.Parse(time.RFC3339, req.FromDate)
		if err == nil {
			filter.FromDate = &fromDate
		}
	}
	if req.ToDate != "" {
		toDate, err := time.Parse(time.RFC3339, req.ToDate)
		if err == nil {
			filter.ToDate = &toDate
		}
	}

	if filter.Limit == 0 {
		filter.Limit = 50
	}

	templates, total, err := h.service.List(resourceContext(c), filter)
	if err != nil {
		h.logger.Error("Failed to list templates", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to list templates",
			"message": err.Error(),
		})
	}

	responses := make([]*dto.TemplateResponse, len(templates))
	for i, tmpl := range templates {
		responses[i] = toTemplateResponse(tmpl)
	}

	return c.JSON(dto.ListTemplatesResponse{
		Templates: responses,
		Total:     int(total),
		Limit:     filter.Limit,
		Offset:    filter.Offset,
	})
}

// UpdateTemplate updates an existing template
// @Summary Update a template
// @Description Update an existing notification template
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param body body dto.UpdateTemplateRequest true "Template update request"
// @Success 200 {object} dto.TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id} [put]
func (h *TemplateHandler) UpdateTemplate(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	var req dto.UpdateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	if err := validateTemplate.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	updateReq := &template.UpdateRequest{
		UpdatedBy: req.UpdatedBy,
	}

	if req.Description != "" {
		updateReq.Description = &req.Description
	}
	if req.WebhookTarget != "" {
		updateReq.WebhookTarget = &req.WebhookTarget
	}
	if req.Subject != "" {
		updateReq.Subject = &req.Subject
	}
	if req.Body != "" {
		updateReq.Body = &req.Body
	}
	if len(req.Variables) > 0 {
		updateReq.Variables = &req.Variables
	}
	if req.Metadata != nil {
		updateReq.Metadata = req.Metadata
	}
	if req.Status != "" {
		updateReq.Status = &req.Status
	}

	tmpl, err := h.service.Update(resourceContext(c), id, appID, updateReq)
	if err != nil && err.Error() == "template not found" {
		// Fallback: check if this template is linked (imported) to the requesting app
		if resourceEnvironment(c) == "default" && h.linkRepo != nil {
			if linked, _ := h.linkRepo.Exists(c.Context(), appID, resourcelink.TypeTemplate, id); linked {
				tmpl, err = h.service.UpdateLinked(resourceContext(c), id, updateReq)
			}
		}
	}
	if err != nil {
		h.logger.Error("Failed to update template", zap.String("id", id), zap.Error(err))
		if err.Error() == "template not found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "Template not found",
				"message": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to update template",
			"message": err.Error(),
		})
	}

	return c.JSON(toTemplateResponse(tmpl))
}

// DeleteTemplate permanently removes a template.
// @Summary Delete a template
// @Description Permanently remove a notification template
// @Tags Templates
// @Param id path string true "Template ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id} [delete]
func (h *TemplateHandler) DeleteTemplate(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	// Before deleting, check if other apps have imported this template.
	// If so, transfer ownership to the first consumer instead of destroying it.
	if resourceEnvironment(c) == "default" && h.linkRepo != nil && h.templateRepo != nil {
		consumers, _ := h.linkRepo.ListBySourceAndResource(c.Context(), appID, resourcelink.TypeTemplate, id)
		if len(consumers) > 0 {
			tmpl, fetchErr := h.templateRepo.GetByID(c.Context(), id)
			if fetchErr == nil && tmpl != nil && tmpl.AppID == appID && (tmpl.EnvironmentID == "" || tmpl.EnvironmentID == "default") {
				newOwner := consumers[0].TargetAppID
				tmpl.AppID = newOwner
				tmpl.UpdatedAt = time.Now()
				if upErr := h.templateRepo.Update(c.Context(), tmpl); upErr != nil {
					h.logger.Error("Failed to transfer template ownership",
						zap.String("template_id", id), zap.String("new_owner", newOwner), zap.Error(upErr))
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"error": "failed to transfer resource ownership",
					})
				}
				_ = h.linkRepo.Delete(c.Context(), consumers[0].LinkID)
				for _, link := range consumers[1:] {
					link.SourceAppID = newOwner
					_ = h.linkRepo.UpdateLink(c.Context(), link)
				}
				h.logger.Info("Transferred template ownership to consumer app",
					zap.String("template_id", id), zap.String("from", appID), zap.String("to", newOwner))
				return c.SendStatus(fiber.StatusNoContent)
			}
		}
	}

	err := h.service.Delete(resourceContext(c), id, appID)
	if err != nil {
		// If delete fails because the template belongs to another app,
		// check if it's a linked (imported) resource and unlink instead.
		if resourceEnvironment(c) == "default" && h.linkRepo != nil && strings.Contains(err.Error(), "not found") {
			exists, _ := h.linkRepo.Exists(c.Context(), appID, resourcelink.TypeTemplate, id)
			if exists {
				if unlinkErr := h.linkRepo.DeleteByTargetAndResource(c.Context(), appID, resourcelink.TypeTemplate, id); unlinkErr != nil {
					h.logger.Error("Failed to unlink imported template",
						zap.String("template_id", id), zap.String("app_id", appID), zap.Error(unlinkErr))
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"error":   "Failed to unlink template",
						"message": unlinkErr.Error(),
					})
				}
				h.logger.Info("Unlinked imported template from target app",
					zap.String("template_id", id), zap.String("app_id", appID))
				return c.SendStatus(fiber.StatusNoContent)
			}
			// Template exists but no link — stale reference from coarse-grained listing.
			return c.JSON(fiber.Map{
				"success": true,
				"message": "Template is not associated with this application",
			})
		}
		h.logger.Error("Failed to delete template", zap.String("id", id), zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to delete template",
			"message": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// RenderTemplate renders a template with provided data
// @Summary Render a template
// @Description Render a template with the provided variable data and return the output
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param body body dto.RenderTemplateRequest true "Render request with template data"
// @Success 200 {object} dto.RenderTemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id}/render [post]
func (h *TemplateHandler) RenderTemplate(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	var req dto.RenderTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	if err := validateTemplate.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	rendered, attrVars, err := h.service.Render(resourceContext(c), id, appID, req.Data, req.Editable)
	if err != nil && err.Error() == "template not found" {
		// Fallback: check if this template is linked (imported) to the requesting app
		if resourceEnvironment(c) == "default" && h.linkRepo != nil {
			if linked, _ := h.linkRepo.Exists(c.Context(), appID, resourcelink.TypeTemplate, id); linked {
				rendered, attrVars, err = h.service.RenderReadOnly(resourceContext(c), id, req.Data, req.Editable)
			}
		}
	}
	if err != nil {
		h.logger.Error("Failed to render template", zap.String("id", id), zap.Error(err))
		if err.Error() == "template not found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "Template not found",
				"message": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to render template",
			"message": err.Error(),
		})
	}

	return c.JSON(dto.RenderTemplateResponse{
		RenderedBody:       rendered,
		AttributeVariables: attrVars,
	})
}

// CreateTemplateVersion creates a new version of a template
// @Summary Create a template version
// @Description Create a new version of an existing template by app ID and name
// @Tags Templates
// @Accept json
// @Produce json
// @Param app_id path string true "Application ID"
// @Param name path string true "Template name"
// @Param body body dto.CreateVersionRequest true "Version creation request"
// @Success 201 {object} dto.TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{app_id}/{name}/versions [post]
func (h *TemplateHandler) CreateTemplateVersion(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string) // Ignore params app_id, force context one
	name := c.Params("name")

	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template name is required",
			"message": "Please provide valid template name",
		})
	}

	var req dto.CreateVersionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	if err := validateTemplate.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	// Get the original template to get its ID
	locale := req.Locale
	if locale == "" {
		locale = "en"
	}

	original, err := h.service.GetByName(resourceContext(c), appID, name, locale)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Template not found",
			"message": err.Error(),
		})
	}

	tmpl, err := h.service.CreateVersion(resourceContext(c), original.ID, appID, req.CreatedBy)
	if err != nil {
		h.logger.Error("Failed to create template version",
			zap.String("app_id", appID),
			zap.String("name", name),
			zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create template version",
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(toTemplateResponse(tmpl))
}

// GetTemplateVersions retrieves all versions of a template
// @Summary List template versions
// @Description Retrieve all versions of a template by app ID and name
// @Tags Templates
// @Produce json
// @Param app_id path string true "Application ID"
// @Param name path string true "Template name"
// @Param locale query string false "Filter by locale"
// @Success 200 {array} dto.TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{app_id}/{name}/versions [get]
func (h *TemplateHandler) GetTemplateVersions(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	name := c.Params("name")

	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template name is required",
			"message": "Please provide valid template name",
		})
	}

	// Get locale from query params — if omitted, return versions for all locales
	locale := c.Query("locale")

	versions, err := h.service.GetVersions(resourceContext(c), appID, name, locale)
	if err != nil {
		h.logger.Error("Failed to get template versions",
			zap.String("app_id", appID),
			zap.String("name", name),
			zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get template versions",
			"message": err.Error(),
		})
	}

	responses := make([]*dto.TemplateResponse, len(versions))
	for i, v := range versions {
		responses[i] = toTemplateResponse(v)
	}

	return c.JSON(responses)
}

// GetTemplateVersion returns a single template at the specified version number.
// GET /v1/templates/:app_id/:name/versions/:version?locale=en-US
// @Summary Get a specific template version
// @Description Retrieve a single template at the specified version number
// @Tags Templates
// @Produce json
// @Param app_id path string true "Application ID"
// @Param name path string true "Template name"
// @Param version path int true "Version number"
// @Param locale query string false "Locale filter"
// @Success 200 {object} dto.TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{app_id}/{name}/versions/{version} [get]
func (h *TemplateHandler) GetTemplateVersion(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	name := c.Params("name")
	versionStr := c.Params("version")

	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template name is required",
			"message": "Please provide valid template name",
		})
	}

	version, err := strconv.Atoi(versionStr)
	if err != nil || version < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid version number",
			"message": "Version must be a positive integer",
		})
	}

	locale := c.Query("locale")

	tmpl, err := h.service.GetByVersion(resourceContext(c), appID, name, locale, version)
	if err != nil {
		h.logger.Error("Failed to get template version",
			zap.String("app_id", appID),
			zap.String("name", name),
			zap.Int("version", version),
			zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Template version not found",
			"message": err.Error(),
		})
	}

	return c.JSON(toTemplateResponse(tmpl))
}

// GetLibrary returns the pre-built template library.
// Supports optional ?category= filter (transactional, newsletter, notification).
// @Summary Get template library
// @Description Retrieve pre-built template library with optional category filter
// @Tags Templates
// @Produce json
// @Param category query string false "Filter by category (transactional, newsletter, notification)"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/library [get]
func (h *TemplateHandler) GetLibrary(c *fiber.Ctx) error {
	category := c.Query("category", "")

	templates := seed.LibraryTemplates
	if category != "" {
		var filtered []template.Template
		for _, t := range templates {
			if cat, ok := t.Metadata["category"].(string); ok && cat == category {
				filtered = append(filtered, t)
			}
		}
		templates = filtered
	}

	return c.JSON(fiber.Map{
		"templates": templates,
		"total":     len(templates),
	})
}

// RenderLibraryTemplate renders a library template with provided data or built-in sample data.
// @Summary Render a library template
// @Description Render a pre-built library template without cloning it first
// @Tags Templates
// @Accept json
// @Produce json
// @Param name path string true "Library template name"
// @Param body body dto.RenderTemplateRequest true "Render request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/library/{name}/render [post]
func (h *TemplateHandler) RenderLibraryTemplate(c *fiber.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Library template name is required",
			"message": "Please provide a valid library template name",
		})
	}

	var req dto.RenderTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	var source *template.Template
	for i := range seed.LibraryTemplates {
		if seed.LibraryTemplates[i].Name == name {
			source = &seed.LibraryTemplates[i]
			break
		}
	}
	if source == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Library template not found",
			"message": "No library template with name: " + name,
		})
	}

	data := req.Data
	if data == nil {
		if sd, ok := source.Metadata["sample_data"].(map[string]interface{}); ok {
			data = sd
		}
	}
	if data == nil {
		data = map[string]interface{}{}
	}

	rendered, err := renderPreviewTemplate(source.Body, data)
	if err != nil {
		h.logger.Error("Failed to render library template",
			zap.String("name", name),
			zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to render library template",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"rendered_body": rendered,
	})
}

// CloneFromLibrary clones a library template into the user's app.
// @Summary Clone a library template
// @Description Clone a pre-built library template into the authenticated application
// @Tags Templates
// @Produce json
// @Param name path string true "Library template name"
// @Success 201 {object} dto.TemplateResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/library/{name}/clone [post]
func (h *TemplateHandler) CloneFromLibrary(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	name := c.Params("name")

	var source *template.Template
	for i := range seed.LibraryTemplates {
		if seed.LibraryTemplates[i].Name == name {
			source = &seed.LibraryTemplates[i]
			break
		}
	}
	if source == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Library template not found",
			"message": "No library template with name: " + name,
		})
	}

	createReq := &template.CreateRequest{
		AppID:         appID,
		EnvironmentID: resourceEnvironment(c),
		Name:          source.Name,
		Description:   source.Description,
		Channel:       source.Channel,
		Subject:       source.Subject,
		Body:          source.Body,
		Variables:     source.Variables,
		Metadata:      source.Metadata,
		Locale:        source.Locale,
		CreatedBy:     "library:clone",
	}

	tmpl, err := h.service.Create(resourceContext(c), createReq)
	if err != nil {
		h.logger.Error("Failed to clone library template",
			zap.String("name", name),
			zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to clone template",
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(toTemplateResponse(tmpl))
}

func renderPreviewTemplate(body string, data map[string]interface{}) (string, error) {
	tmpl, err := gotemplate.New("library_preview").Parse(body)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// RollbackTemplate creates a new version whose content is copied from a target version
// @Summary Rollback a template
// @Description Create a new version by rolling back to a previous version's content
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param body body dto.RollbackRequest true "Rollback request with target version"
// @Success 201 {object} dto.TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id}/rollback [post]
func (h *TemplateHandler) RollbackTemplate(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	var req dto.RollbackRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	version := req.Version
	if version < 1 {
		version = req.TargetVersion
	}

	if version < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid version",
			"message": "version (or target_version) must be >= 1",
		})
	}

	tmpl, err := h.service.Rollback(resourceContext(c), id, appID, version, req.UpdatedBy)
	if err != nil {
		h.logger.Error("Failed to rollback template",
			zap.String("id", id),
			zap.Int("version", version),
			zap.Error(err))

		if strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "Not found",
				"message": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to rollback template",
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(toTemplateResponse(tmpl))
}

// DiffTemplate compares two versions of a template and returns field-level changes
// @Summary Diff two template versions
// @Description Compare two versions of a template and return field-level changes
// @Tags Templates
// @Produce json
// @Param id path string true "Template ID"
// @Param from query int true "Source version number"
// @Param to query int true "Target version number"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id}/diff [get]
func (h *TemplateHandler) DiffTemplate(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	fromStr := c.Query("from", "")
	toStr := c.Query("to", "")
	if fromStr == "" || toStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Missing query parameters",
			"message": "Both 'from' and 'to' version numbers are required",
		})
	}

	fromVersion, err := strconv.Atoi(fromStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid 'from' version",
			"message": "Version must be an integer",
		})
	}
	toVersion, err := strconv.Atoi(toStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid 'to' version",
			"message": "Version must be an integer",
		})
	}

	// Fetch the template to get name/locale for the diff
	tmpl, err := h.service.GetByID(resourceContext(c), id, appID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Template not found",
			"message": err.Error(),
		})
	}

	diff, err := h.service.Diff(resourceContext(c), appID, tmpl.Name, tmpl.Locale, fromVersion, toVersion)
	if err != nil {
		h.logger.Error("Failed to diff template",
			zap.String("id", id),
			zap.Int("from", fromVersion),
			zap.Int("to", toVersion),
			zap.Error(err))

		if strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "Version not found",
				"message": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to diff template",
			"message": err.Error(),
		})
	}

	return c.JSON(diff)
}

// SendTest renders a template with sample data and sends a test email
// @Summary Send a test email
// @Description Render a template with sample data and send a test email to a specified address
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param body body dto.SendTestRequest true "Test send request with email and optional sample data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Failure 503 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id}/test [post]
func (h *TemplateHandler) SendTest(c *fiber.Ctx) error {
	if h.smtpProvider == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error":   "SMTP not configured",
			"message": "SMTP provider must be enabled to send test emails",
		})
	}

	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	var req dto.SendTestRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	if req.ToEmail == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "to_email is required",
			"message": "Please provide an email address to send the test to",
		})
	}

	tmpl, err := h.service.GetByID(resourceContext(c), id, appID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Template not found",
			"message": err.Error(),
		})
	}

	// Use provided sample data, or fall back to template's built-in sample data
	sampleData := req.SampleData
	if sampleData == nil {
		if sd, ok := tmpl.Metadata["sample_data"].(map[string]interface{}); ok {
			sampleData = sd
		}
	}
	if sampleData == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "No sample data",
			"message": "Provide sample_data in request body or use a template with built-in sample data",
		})
	}

	rendered, _, err := h.service.Render(resourceContext(c), id, appID, sampleData, false)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to render template",
			"message": err.Error(),
		})
	}

	// Render subject line
	subject := fmt.Sprintf("[TEST] %s", h.service.RenderSubject(tmpl.Subject, sampleData))

	// Build a minimal notification + user for the SMTP provider
	testNotif := &notification.Notification{
		NotificationID: "test-" + id,
		AppID:          appID,
		Channel:        notification.ChannelEmail,
		Content: notification.Content{
			Title: subject,
			Body:  rendered,
		},
	}
	testUser := &user.User{
		Email: req.ToEmail,
	}

	if _, err := h.smtpProvider.Send(c.Context(), testNotif, testUser); err != nil {
		h.logger.Error("Failed to send test email",
			zap.String("template_id", id),
			zap.String("to", req.ToEmail),
			zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to send test email",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status":  "sent",
		"to":      req.ToEmail,
		"subject": subject,
	})
}

// ── Phase 6: Content Controls ──

// GetControls returns a template's control definitions and current values.
// @Summary Get template controls
// @Description Retrieve a template's content control definitions and current values
// @Tags Templates
// @Produce json
// @Param id path string true "Template ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id}/controls [get]
func (h *TemplateHandler) GetControls(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	tmpl, err := h.service.GetByID(resourceContext(c), id, appID)
	if err != nil {
		h.logger.Error("Failed to get template for controls", zap.String("id", id), zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Template not found",
			"message": err.Error(),
		})
	}

	controls := tmpl.Controls
	if controls == nil {
		controls = []template.TemplateControl{}
	}
	controlValues := tmpl.ControlValues
	if controlValues == nil {
		controlValues = template.ControlValues{}
	}

	return c.JSON(fiber.Map{
		"controls":       controls,
		"control_values": controlValues,
		"values":         controlValues,
	})
}

// UpdateControls validates and saves control values for a template.
// @Summary Update template controls
// @Description Validate and save content control values for a template
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param body body map[string]interface{} true "Control values"
// @Success 200 {object} dto.TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/{id}/controls [put]
func (h *TemplateHandler) UpdateControls(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Template ID is required",
			"message": "Please provide a valid template ID",
		})
	}

	var raw map[string]interface{}
	if err := c.BodyParser(&raw); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	values := template.ControlValues{}
	if wrapped, ok := raw["control_values"].(map[string]interface{}); ok {
		for k, v := range wrapped {
			values[k] = v
		}
	} else {
		for k, v := range raw {
			values[k] = v
		}
	}

	tmpl, err := h.service.GetByID(resourceContext(c), id, appID)
	if err != nil {
		h.logger.Error("Failed to get template for control update", zap.String("id", id), zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Template not found",
			"message": err.Error(),
		})
	}

	// Validate values against control schema
	if err := validateControlValues(tmpl.Controls, values); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	updateReq := &template.UpdateRequest{
		ControlValues: values,
	}
	updated, err := h.service.Update(resourceContext(c), id, appID, updateReq)
	if err != nil {
		h.logger.Error("Failed to update template controls", zap.String("id", id), zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to update controls",
			"message": err.Error(),
		})
	}

	return c.JSON(toTemplateResponse(updated))
}

// validateControlValues checks that the provided values match the control schema.
func validateControlValues(controls []template.TemplateControl, values template.ControlValues) error {
	for _, ctrl := range controls {
		val, exists := values[ctrl.Key]
		if ctrl.Required && !exists {
			return fmt.Errorf("control '%s' is required", ctrl.Key)
		}
		if exists {
			switch ctrl.Type {
			case "url":
				if s, ok := val.(string); ok && s != "" {
					if _, err := url.Parse(s); err != nil {
						return fmt.Errorf("control '%s' must be a valid URL", ctrl.Key)
					}
				}
			case "color":
				if s, ok := val.(string); ok && s != "" {
					if matched, _ := regexp.MatchString(`^#[0-9A-Fa-f]{6}$`, s); !matched {
						return fmt.Errorf("control '%s' must be a hex color (#RRGGBB)", ctrl.Key)
					}
				}
			case "select":
				if s, ok := val.(string); ok && len(ctrl.Options) > 0 {
					found := false
					for _, opt := range ctrl.Options {
						if opt == s {
							found = true
							break
						}
					}
					if !found {
						return fmt.Errorf("control '%s' must be one of: %v", ctrl.Key, ctrl.Options)
					}
				}
			}
		}
	}
	return nil
}

// SeedTemplates handles POST /v1/templates/seed
// Accepts a JSON array of templates and creates them idempotently (skip if name already exists).
// @Summary Seed Templates
// @Description Use an application API key on your backend. Feature and provider configuration must be enabled for this operation.
// @Tags Template
// @Produce json
// @Accept json
// @Param body body dto.SeedTemplatesRequest true "Request"
// @Success 201 {object} map[string]interface{} "Response; see the operation guide for the resource envelope"
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /v1/templates/seed [post]
func (h *TemplateHandler) SeedTemplates(c *fiber.Ctx) error {
	appID := c.Locals("app_id").(string)

	var req dto.SeedTemplatesRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	if len(req.Templates) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "No templates provided",
			"message": "templates array must contain at least one entry",
		})
	}

	var created []*dto.TemplateResponse
	var skipped []string
	var errors []dto.SeedTemplateError

	for _, st := range req.Templates {
		createReq := &template.CreateRequest{
			AppID:         appID,
			EnvironmentID: resourceEnvironment(c),
			Name:          st.Name,
			Description:   st.Description,
			Channel:       st.Channel,
			Subject:       st.Subject,
			Body:          st.Body,
			Variables:     st.Variables,
			Metadata:      st.Metadata,
			Locale:        st.Locale,
			CreatedBy:     "seed",
		}

		tmpl, err := h.service.Create(resourceContext(c), createReq)
		if err != nil {
			// If template already exists, skip it
			if strings.Contains(err.Error(), "already exists") {
				skipped = append(skipped, st.Name)
				continue
			}
			errors = append(errors, dto.SeedTemplateError{
				Name:    st.Name,
				Message: err.Error(),
			})
			continue
		}
		created = append(created, toTemplateResponse(tmpl))
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"created": len(created),
		"skipped": len(skipped),
		"errors":  len(errors),
		"details": fiber.Map{
			"created_templates": created,
			"skipped_names":     skipped,
			"error_details":     errors,
		},
	})
}

// Helper function to convert template to response
func toTemplateResponse(tmpl *template.Template) *dto.TemplateResponse {
	return &dto.TemplateResponse{
		ID:            tmpl.ID,
		AppID:         tmpl.AppID,
		Name:          tmpl.Name,
		Description:   tmpl.Description,
		Channel:       tmpl.Channel,
		WebhookTarget: tmpl.WebhookTarget,
		Subject:       tmpl.Subject,
		Body:          tmpl.Body,
		Variables:     tmpl.Variables,
		Metadata:      tmpl.Metadata,
		Controls:      tmpl.Controls,
		ControlValues: tmpl.ControlValues,
		Version:       tmpl.Version,
		Status:        tmpl.Status,
		Locale:        tmpl.Locale,
		CreatedBy:     tmpl.CreatedBy,
		UpdatedBy:     tmpl.UpdatedBy,
		CreatedAt:     tmpl.CreatedAt,
		UpdatedAt:     tmpl.UpdatedAt,
	}
}
