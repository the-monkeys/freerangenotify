package dto

import "github.com/the-monkeys/freerangenotify/internal/domain/application"

// CreateApplicationRequest represents a request to create a new application
type CreateApplicationRequest struct {
	AppName     string                `json:"app_name" validate:"required,min=3,max=100"`
	Description string                `json:"description" validate:"omitempty,max=500"`
	TenantID    string                `json:"tenant_id,omitempty"`
	WebhookURL  string                `json:"webhook_url" validate:"omitempty,url"`
	Webhooks    map[string]string     `json:"webhooks,omitempty"`
	Settings    *application.Settings `json:"settings,omitempty"`
}

// UpdateApplicationRequest represents a request to update an application
type UpdateApplicationRequest struct {
	AppName     string                `json:"app_name" validate:"omitempty,min=3,max=100"`
	Description *string               `json:"description" validate:"omitempty,max=500"`
	TenantID    *string               `json:"tenant_id,omitempty"`
	WebhookURL  string                `json:"webhook_url" validate:"omitempty,url"`
	Webhooks    map[string]string     `json:"webhooks,omitempty"`
	Settings    *application.Settings `json:"settings,omitempty"`
}

// UpdateSettingsRequest represents a request to update application settings
type UpdateSettingsRequest struct {
	ClearSecrets           []string                          `json:"clear_secrets,omitempty"`
	SettingsRevision       string                            `json:"settings_revision,omitempty"`
	RateLimit              *int                              `json:"rate_limit" validate:"omitempty,min=1"`
	RetryAttempts          *int                              `json:"retry_attempts" validate:"omitempty,min=0,max=10"`
	DefaultTemplate        *string                           `json:"default_template" validate:"omitempty"`
	EmailConfig            *application.EmailConfig          `json:"email_config"`
	DailyEmailLimit        *int                              `json:"daily_email_limit" validate:"omitempty,min=0"`
	EnableWebhooks         *bool                             `json:"enable_webhooks"`
	EnableAnalytics        *bool                             `json:"enable_analytics"`
	ValidationURL          *string                           `json:"validation_url"`
	ValidationConfig       *application.ValidationConfig     `json:"validation_config"`
	DefaultPreferences     *DefaultPreferencesDTO            `json:"default_preferences"`
	WhatsAppConfig         *application.WhatsAppAppConfig    `json:"whatsapp_config,omitempty"`
	SMSConfig              *application.SMSAppConfig         `json:"sms_config,omitempty"`
	OnUserCreatedTriggerID *string                           `json:"on_user_created_trigger_id,omitempty"` // Phase 5: workflow to trigger on user create
	InboundWebhookConfig   *application.InboundWebhookConfig `json:"inbound_webhook_config,omitempty"`     // Phase 7: inbound webhook (secret, event mapping)
}

type DefaultPreferencesDTO struct {
	EmailEnabled    *bool `json:"email_enabled"`
	PushEnabled     *bool `json:"push_enabled"`
	SMSEnabled      *bool `json:"sms_enabled"`
	WhatsAppEnabled *bool `json:"whatsapp_enabled,omitempty"`
}

// ApplicationResponse represents an application response
type ApplicationResponse struct {
	OwnerPhoneVerified *bool                   `json:"owner_phone_verified,omitempty"`
	Role               string                  `json:"role,omitempty"` // Resolved for the authenticated caller; does not grant permissions.
	AppID              string                  `json:"app_id"`
	RateLimitEnforced  *bool                   `json:"rate_limit_enforced,omitempty"`
	AppName            string                  `json:"app_name"`
	Description        string                  `json:"description"`
	APIKey             string                  `json:"api_key"`
	AdminUserID        string                  `json:"admin_user_id"`
	TenantID           string                  `json:"tenant_id"`
	WebhookURL         string                  `json:"webhook_url,omitempty"`
	Webhooks           map[string]string       `json:"webhooks,omitempty"`
	Settings           SafeApplicationSettings `json:"settings"`
	APIKeyGeneratedAt  string                  `json:"api_key_generated_at"`
	CreatedAt          string                  `json:"created_at"`
	UpdatedAt          string                  `json:"updated_at"`
}

// ListApplicationsResponse represents a paginated list of applications
type ListApplicationsResponse struct {
	Applications []ApplicationResponse `json:"applications"`
	TotalCount   int64                 `json:"total_count"`
	Page         int                   `json:"page"`
	PageSize     int                   `json:"page_size"`
}

// RegenerateAPIKeyResponse represents the response after regenerating an API key
type RegenerateAPIKeyResponse struct {
	APIKey  string `json:"api_key"`
	Message string `json:"message"`
}

// ToApplicationResponse converts an application entity to a response DTO
func ToApplicationResponse(app *application.Application) ApplicationResponse {
	webhooks := make(map[string]string, len(app.Webhooks))
	for name, endpoint := range app.Webhooks {
		webhooks[name] = SafeEndpoint(endpoint)
	}
	return ApplicationResponse{
		AppID:             app.AppID,
		AppName:           app.AppName,
		Description:       app.Description,
		APIKey:            "dashboard:" + app.AppID,
		AdminUserID:       app.AdminUserID,
		TenantID:          app.TenantID,
		WebhookURL:        SafeEndpoint(app.WebhookURL),
		Webhooks:          webhooks,
		Settings:          ToSafeApplicationSettings(app.Settings),
		APIKeyGeneratedAt: app.APIKeyGeneratedAt.Format("2006-01-02T15:04:05Z07:00"),
		CreatedAt:         app.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:         app.UpdatedAt.Format("2006-01-02T15:04:05.999999999Z07:00"),
	}
}
