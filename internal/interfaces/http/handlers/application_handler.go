package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"github.com/the-monkeys/freerangenotify/internal/domain/tenant"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"github.com/the-monkeys/freerangenotify/pkg/errors"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

// ApplicationHandler handles application-related HTTP requests
type ApplicationHandler struct {
	ownerPhoneStatus  func(context.Context, string) (bool, error)
	codeSampleBaseURL string
	service           usecases.ApplicationService
	membershipRepo    auth.MembershipRepository
	tenantService     tenant.Service
	appRepo           application.Repository
	validator         *validator.Validator
	logger            *zap.Logger
	rateLimitEnabled  bool
}

// Only authorized application responses expose this boolean, never a phone or
// the caller's personal status. A failed lookup remains unknown (omitted).
func (h *ApplicationHandler) SetOwnerPhoneStatusResolver(resolve func(context.Context, string) (bool, error)) {
	h.ownerPhoneStatus = resolve
}

func (h *ApplicationHandler) applicationResponse(ctx context.Context, app *application.Application) dto.ApplicationResponse {
	response := dto.ToApplicationResponse(app)
	if h.ownerPhoneStatus != nil {
		verified, err := h.ownerPhoneStatus(ctx, app.AdminUserID)
		if err == nil {
			response.OwnerPhoneVerified = &verified
		} else if h.logger != nil {
			h.logger.Warn("Application owner phone status unavailable")
		}
	}
	return response
}

// NewApplicationHandler creates a new ApplicationHandler
func NewApplicationHandler(service usecases.ApplicationService, membershipRepo auth.MembershipRepository, tenantService tenant.Service, appRepo application.Repository, v *validator.Validator, logger *zap.Logger) *ApplicationHandler {
	return &ApplicationHandler{
		service:        service,
		membershipRepo: membershipRepo,
		tenantService:  tenantService,
		appRepo:        appRepo,
		validator:      v,
		logger:         logger,
	}
}

// SetRateLimitEnabled records the deployment's rollout state for quota middleware and UI.
func (h *ApplicationHandler) SetRateLimitEnabled(enabled bool) { h.rateLimitEnabled = enabled }

// AuthorizeQuotaRequest runs before the JWT app quota so outsiders cannot consume it.
func (h *ApplicationHandler) AuthorizeQuotaRequest(c *fiber.Ctx) error {
	if !h.rateLimitEnabled {
		return c.Next()
	}
	userID, _ := c.Locals("user_id").(string)
	if userID == "" {
		return errors.Unauthorized("User not authenticated")
	}
	app, role, err := h.authorizeAppAccess(c, c.Params("id"), userID)
	if err != nil {
		return err
	}
	if role == auth.RoleViewer && c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead && c.Method() != fiber.MethodOptions {
		return errors.Forbidden("Viewer access is read-only")
	}
	if err := h.authorizeAppQuotaOperation(c, app, role, userID); err != nil {
		return err
	}
	c.Locals("app", app)
	c.Locals("app_id", app.AppID)
	return c.Next()
}

// authorizeAppAccess checks whether the authenticated user has access to the
// specified application and returns the app along with the user's resolved role.
// The app owner always gets RoleOwner. Team members get their membership role.
// When RBAC is disabled (membershipRepo is nil), only the owner has access.
func (h *ApplicationHandler) authorizeAppAccess(c *fiber.Ctx, appID, userID string) (*application.Application, auth.Role, error) {
	app, err := h.service.GetByID(c.Context(), appID)
	if err != nil {
		return nil, "", err
	}

	role, accessErr := channelAccess(c.Context(), app, userID, h.membershipRepo, h.tenantService, false)
	if accessErr != nil {
		return nil, "", accessErr
	}
	c.Locals("role", role)
	return app, role, nil
}

// Create handles POST /v1/apps
// @Summary Create a new application
// @Description Create a new application and generate an API key
// @Tags Applications
// @Accept json
// @Produce json
// @Param body body dto.CreateApplicationRequest true "Application creation request"
// @Param Idempotency-Key header string false "Optional creation retry key (1-256 characters). Reuse with the same body to return the same application; changed intent returns 409."
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /v1/apps [post]
// @Security BearerAuth
func (h *ApplicationHandler) Create(c *fiber.Ctx) error {
	// Get admin user ID from JWT context
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return errors.Unauthorized("User not authenticated")
	}

	var req dto.CreateApplicationRequest
	if err := c.BodyParser(&req); err != nil {
		return errors.BadRequest("Invalid request body")
	}

	if err := h.validator.Validate(req); err != nil {
		return errors.Validation("Validation failed", validator.FormatValidationErrors(err))
	}

	if req.TenantID != "" && h.tenantService != nil {
		hasAccess, _, err := h.tenantService.HasAccess(c.Context(), req.TenantID, userID)
		if err != nil {
			return err
		}
		if !hasAccess {
			return errors.Forbidden("You do not have access to this tenant")
		}
	}

	app := &application.Application{
		AppName:     req.AppName,
		AdminUserID: userID,
		TenantID:    req.TenantID,
		Description: req.Description,
		WebhookURL:  req.WebhookURL,
		Webhooks:    req.Webhooks,
	}

	if req.Settings != nil {
		merged, mergeErr := dto.PreserveSettingsSecrets(app.Settings, *req.Settings, nil)
		if mergeErr != nil {
			return errors.BadRequest("Invalid settings")
		}
		app.Settings = merged
	}

	var createErr error
	if key := c.Get("Idempotency-Key"); key != "" {
		creator, supported := h.service.(usecases.IdempotentApplicationCreator)
		if !supported {
			return errors.New(errors.ErrCodeServiceUnavailable, "Idempotent application creation is unavailable")
		}
		canonical, err := json.Marshal(req)
		if err != nil {
			return errors.BadRequest("Invalid application creation request")
		}
		hash := sha256.Sum256(canonical)
		createErr = creator.CreateIdempotent(c.Context(), app, key, hex.EncodeToString(hash[:]))
	} else {
		createErr = h.service.Create(c.Context(), app)
	}
	if createErr != nil {
		return createErr
	}
	createdResponse := h.applicationResponse(c.Context(), app)
	createdResponse.APIKey = app.APIKey // owner-only one-time creation response

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    createdResponse,
		"message": "Application created successfully. Save the API key securely - it won't be shown again in full.",
	})
}

// GetByID handles GET /v1/apps/:id — any team member can view
// @Summary Get an application by ID
// @Description Retrieve application details by ID (any team member can view)
// @Tags Applications
// @Produce json
// @Param id path string true "Application ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /v1/apps/{id} [get]
// @Security BearerAuth
func (h *ApplicationHandler) GetByID(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return errors.Unauthorized("User not authenticated")
	}

	appID := c.Params("id")
	if appID == "" {
		return errors.BadRequest("app_id is required")
	}

	app, role, err := h.authorizeAppAccess(c, appID, userID)
	if err != nil {
		return err
	}

	response := h.applicationResponse(c.Context(), app)
	response.Role = string(role)
	response.RateLimitEnforced = &h.rateLimitEnabled

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// Update handles PUT /v1/apps/:id — requires admin or owner role
// @Summary Update an application
// @Description Update application details (requires admin or owner role)
// @Tags Applications
// @Accept json
// @Produce json
// @Param id path string true "Application ID"
// @Param body body dto.UpdateApplicationRequest true "Application update request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /v1/apps/{id} [put]
// @Security BearerAuth
func (h *ApplicationHandler) Update(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return errors.Unauthorized("User not authenticated")
	}

	appID := c.Params("id")
	if appID == "" {
		return errors.BadRequest("app_id is required")
	}

	var req dto.UpdateApplicationRequest
	if err := c.BodyParser(&req); err != nil {
		return errors.BadRequest("Invalid request body")
	}

	if err := h.validator.Validate(req); err != nil {
		return errors.Validation("Validation failed", validator.FormatValidationErrors(err))
	}

	app, role, err := h.authorizeAppAccess(c, appID, userID)
	if err != nil {
		return err
	}
	if role != auth.RoleOwner && role != auth.RoleAdmin {
		return errors.Forbidden("admin or owner role required to update the application")
	}

	// Changing org association is an owner-only operation.
	if req.TenantID != nil && *req.TenantID != app.TenantID {
		if role != auth.RoleOwner {
			return errors.Forbidden("only the application owner can change the organization")
		}
		// If moving to a tenant, user must also be owner/admin of the target tenant.
		if *req.TenantID != "" && h.tenantService != nil {
			hasAccess, tenantRole, tErr := h.tenantService.HasAccess(c.Context(), *req.TenantID, userID)
			if tErr != nil {
				return tErr
			}
			if !hasAccess || (tenantRole != "owner" && tenantRole != "admin") {
				return errors.Forbidden("only tenant owners/admins can move an app to this organization")
			}
		}
	}

	if req.AppName != "" {
		app.AppName = req.AppName
	}
	if req.Description != nil {
		app.Description = *req.Description
	}
	if req.TenantID != nil {
		app.TenantID = *req.TenantID
	}
	if req.WebhookURL != "" && req.WebhookURL != dto.SafeEndpoint(app.WebhookURL) {
		app.WebhookURL = req.WebhookURL
	}
	if req.Webhooks != nil {
		for name, value := range req.Webhooks {
			if old, exists := app.Webhooks[name]; exists && value == dto.SafeEndpoint(old) {
				req.Webhooks[name] = old
			}
		}
		app.Webhooks = req.Webhooks
	}
	if req.Settings != nil {
		merged, mergeErr := dto.PreserveSettingsSecrets(app.Settings, *req.Settings, nil)
		if mergeErr != nil {
			return errors.BadRequest("Invalid settings")
		}
		app.Settings = merged
	}

	if err := h.service.Update(c.Context(), app); err != nil {
		return err
	}

	response := h.applicationResponse(c.Context(), app)

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// Delete handles DELETE /v1/apps/:id — owner only
// @Summary Delete an application
// @Description Permanently delete an application (owner only)
// @Tags Applications
// @Produce json
// @Param id path string true "Application ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /v1/apps/{id} [delete]
// @Security BearerAuth
func (h *ApplicationHandler) Delete(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return errors.Unauthorized("User not authenticated")
	}

	appID := c.Params("id")
	if appID == "" {
		return errors.BadRequest("app_id is required")
	}

	_, role, err := h.authorizeAppAccess(c, appID, userID)
	if err != nil {
		return err
	}
	if role != auth.RoleOwner {
		return errors.Forbidden("only the application owner can delete the application")
	}

	if err := h.service.Delete(c.Context(), appID); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Application deleted successfully",
	})
}

// List handles GET /v1/apps
// @Summary List applications
// @Description List all applications owned by or shared with the authenticated user
// @Tags Applications
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param app_name query string false "Filter by application name"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /v1/apps [get]
// @Security BearerAuth
func (h *ApplicationHandler) List(c *fiber.Ctx) error {
	// Get admin user ID from JWT context
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return errors.Unauthorized("User not authenticated")
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	// Fetch apps the user owns
	filter := application.ApplicationFilter{
		AppName:     c.Query("app_name"),
		AdminUserID: userID,
		Limit:       pageSize,
		Offset:      offset,
	}

	apps, total, err := h.service.List(c.Context(), filter)
	if err != nil {
		return err
	}

	// Build a set of app IDs we've already included (to avoid duplicates)
	ownedIDs := make(map[string]struct{}, len(apps))
	for _, a := range apps {
		ownedIDs[a.AppID] = struct{}{}
	}

	// Include apps from tenants the user belongs to
	if h.tenantService != nil && h.appRepo != nil {
		tenants, tErr := h.tenantService.ListByUser(c.Context(), userID)
		if tErr == nil && len(tenants) > 0 {
			tenantIDs := make([]string, 0, len(tenants))
			for _, t := range tenants {
				tenantIDs = append(tenantIDs, t.ID)
			}
			tenantApps, _ := h.appRepo.List(c.Context(), application.ApplicationFilter{
				TenantIDs: tenantIDs,
				Limit:     100,
			})
			for _, a := range tenantApps {
				if _, exists := ownedIDs[a.AppID]; exists {
					continue
				}
				ownedIDs[a.AppID] = struct{}{}
				apps = append(apps, a)
				total++
			}
		}
	}

	// Also include apps where the user is a team member
	if h.membershipRepo != nil && h.appRepo != nil {
		memberships, mErr := h.membershipRepo.ListByUser(c.Context(), userID)
		if mErr == nil && len(memberships) > 0 {

			for _, m := range memberships {
				if _, exists := ownedIDs[m.AppID]; exists {
					continue
				}
				memberApp, aErr := h.appRepo.GetByID(c.Context(), m.AppID)
				if aErr != nil {
					continue
				}
				ownedIDs[m.AppID] = struct{}{}
				apps = append(apps, memberApp)
				total++
			}
		}
	}

	appResponses := make([]dto.ApplicationResponse, len(apps))
	for i, app := range apps {
		response := dto.ToApplicationResponse(app)
		// Mask API keys in list view
		appResponses[i] = response
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": dto.ListApplicationsResponse{
			Applications: appResponses,
			TotalCount:   total,
			Page:         page,
			PageSize:     pageSize,
		},
	})
}

// RegenerateAPIKey handles POST /v1/apps/:id/regenerate-key — owner only
// @Summary Regenerate API key
// @Description Regenerate the API key for an application (owner only). The old key is immediately invalidated.
// @Tags Applications
// @Produce json
// @Param id path string true "Application ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /v1/apps/{id}/regenerate-key [post]
// @Security BearerAuth
func (h *ApplicationHandler) RegenerateAPIKey(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return errors.Unauthorized("User not authenticated")
	}

	appID := c.Params("id")
	if appID == "" {
		return errors.BadRequest("app_id is required")
	}

	_, role, err := h.authorizeAppAccess(c, appID, userID)
	if err != nil {
		return err
	}
	if role != auth.RoleOwner {
		return errors.Forbidden("only the application owner can regenerate the API key")
	}

	newAPIKey, err := h.service.RegenerateAPIKey(c.Context(), appID)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": dto.RegenerateAPIKeyResponse{
			APIKey:  newAPIKey,
			Message: "API key regenerated successfully. Save it securely - it won't be shown again.",
		},
	})
}

// UpdateSettings handles PUT /v1/apps/:id/settings — requires admin or owner role
// @Summary Update application settings
// @Description Update settings such as rate limits, retry attempts, and provider config (admin or owner)
// @Tags Applications
// @Accept json
// @Produce json
// @Param id path string true "Application ID"
// @Param body body dto.UpdateSettingsRequest true "Settings update request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /v1/apps/{id}/settings [put]
// @Security BearerAuth
func (h *ApplicationHandler) UpdateSettings(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return errors.Unauthorized("User not authenticated")
	}

	appID := c.Params("id")
	if appID == "" {
		return errors.BadRequest("app_id is required")
	}

	_, role, err := h.authorizeAppAccess(c, appID, userID)
	if err != nil {
		return err
	}
	if role != auth.RoleOwner && role != auth.RoleAdmin {
		return errors.Forbidden("admin or owner role required to update settings")
	}

	var req dto.UpdateSettingsRequest
	if err := c.BodyParser(&req); err != nil {
		return errors.BadRequest("Invalid request body")
	}

	if err := h.validator.Validate(req); err != nil {
		return errors.Validation("Validation failed", validator.FormatValidationErrors(err))
	}

	// Get existing settings first to support partial updates
	currentSettings, err := h.service.GetSettings(c.Context(), appID)
	if err != nil {
		return err
	}

	if req.SettingsRevision != "" {
		currentApp, loadErr := h.service.GetByID(c.Context(), appID)
		if loadErr != nil {
			return loadErr
		}
		if currentApp.UpdatedAt.Format(time.RFC3339Nano) != req.SettingsRevision {
			return errors.Conflict("Settings changed; reload before saving")
		}
	}
	settings, err := dto.MergeSettingsPatch(*currentSettings, c.Body(), req.ClearSecrets)
	if err == application.ErrStreamOrigin {
		return errors.BadRequest(err.Error())
	}
	if err != nil {
		return errors.BadRequest("Invalid secret clear operation")
	}
	var writeErr error
	if writer, ok := h.appRepo.(interface {
		UpdateSettingsIfRevision(context.Context, string, application.Settings, string) error
	}); ok && req.SettingsRevision != "" {
		writeErr = writer.UpdateSettingsIfRevision(c.Context(), appID, settings, req.SettingsRevision)
	} else {
		writeErr = h.service.UpdateSettings(c.Context(), appID, settings)
	}
	if writeErr != nil {
		return writeErr
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Settings updated successfully",
	})
}

// GetSettings handles GET /v1/apps/:id/settings — any team member can view
// @Summary Get application settings
// @Description Retrieve settings for an application (any team member can view)
// @Tags Applications
// @Produce json
// @Param id path string true "Application ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /v1/apps/{id}/settings [get]
// @Security BearerAuth
func (h *ApplicationHandler) GetSettings(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return errors.Unauthorized("User not authenticated")
	}

	appID := c.Params("id")
	if appID == "" {
		return errors.BadRequest("app_id is required")
	}

	if _, _, err := h.authorizeAppAccess(c, appID, userID); err != nil {
		return err
	}

	settings, err := h.service.GetSettings(c.Context(), appID)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    dto.ToSafeApplicationSettings(*settings),
	})
}
