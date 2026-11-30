package database

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/elastic/go-elasticsearch/v8/esapi"
	"go.uber.org/zap"
)

// IndexManager handles Elasticsearch index operations
type IndexManager struct {
	client            *ElasticsearchClient
	templates         *IndexTemplates
	logger            *zap.Logger
	bizBillingEnabled bool
}

// NewIndexManager creates a new index manager
func NewIndexManager(client *ElasticsearchClient, logger *zap.Logger, bizBillingEnabled bool) *IndexManager {
	return &IndexManager{
		client:            client,
		templates:         &IndexTemplates{},
		logger:            logger,
		bizBillingEnabled: bizBillingEnabled,
	}
}

// IndexOperation represents an index operation result
type IndexOperation struct {
	IndexName string
	Action    string
	Success   bool
	Message   string
}

// CreateIndices creates all required indices for the notification service
func (im *IndexManager) CreateIndices(ctx context.Context) ([]IndexOperation, error) {
	var operations []IndexOperation

	// Define all indices to create
	indices := map[string]func() map[string]interface{}{
		"channel_connections":   im.templates.GetChannelConnectionsTemplate,
		"applications":          im.templates.GetApplicationsTemplate,
		"users":                 im.templates.GetUsersTemplate,
		"notifications":         im.templates.GetNotificationsTemplate,
		"templates":             im.templates.GetTemplatesTemplate,
		"analytics":             im.templates.GetAnalyticsTemplate,
		"auth_users":            im.templates.GetAuthUsersTemplate,
		"password_reset_tokens": im.templates.GetPasswordResetTokensTemplate,
		"refresh_tokens":        im.templates.GetRefreshTokensTemplate,

		// Phase 1 additions (additive only — existing indices untouched)
		"workflows":           im.templates.GetWorkflowsTemplate,
		"workflow_executions": im.templates.GetWorkflowExecutionsTemplate,
		"workflow_schedules":  im.templates.GetWorkflowSchedulesTemplate,
		"digest_rules":        im.templates.GetDigestRulesTemplate,

		// Phase 2 additions
		"topics":              im.templates.GetTopicsTemplate,
		"topic_subscriptions": im.templates.GetTopicSubscriptionsTemplate,
		"audit_logs":          im.templates.GetAuditLogsTemplate,
		"app_memberships":     im.templates.GetAppMembershipsTemplate,

		// Phase 6 additions
		"environments": im.templates.GetEnvironmentsTemplate,

		// Cross-app resource linking
		"app_resource_links": im.templates.GetResourceLinksTemplate,

		// Phase C1: Tenant/organization support
		"tenants":        im.templates.GetTenantsTemplate,
		"tenant_members": im.templates.GetTenantMembersTemplate,

		// Platform dashboard notifications (in-app + SSE for org invites, etc.)
		"dashboard_notifications": im.templates.GetDashboardNotificationsTemplate,
		"subscriptions":           im.templates.GetSubscriptionsTemplate,
		"credit_ledger":           im.templates.GetCreditLedgerTemplate,
		"billing_rate_cards":      im.templates.GetBillingRateCardsTemplate,
		"billing_runtime":         im.templates.GetBillingRuntimeTemplate,

		// WhatsApp Meta Tech Provider — inbound messages
		"whatsapp_messages": im.templates.GetWhatsAppMessagesTemplate,
		// Rich (carousel / coupon / cta / list) authoring store
		"whatsapp_rich_templates": im.templates.GetWhatsAppRichTemplatesTemplate,
	}

	if im.bizBillingEnabled {
		indices["frn_biz_gateway_connections"] = im.templates.GetBizGatewayConnectionsTemplate
		indices["frn_biz_gateway_effects"] = im.templates.GetBizGatewayEffectsTemplate
		indices["frn_biz_gateway_events"] = im.templates.GetBizGatewayEventsTemplate
		indices["frn_biz_migration_reviews"] = im.templates.GetBizMigrationReviewsTemplate
		indices["frn_biz_legacy_resolutions"] = im.templates.GetBizLegacyResolutionsTemplate
		indices["frn_biz_lifecycle_states"] = im.templates.GetBizLifecycleStatesTemplate
		indices["frn_biz_operations"] = im.templates.GetBizOperationsTemplate
		indices["frn_biz_journal"] = im.templates.GetBizJournalTemplate
		indices["frn_biz_streams"] = im.templates.GetBizStreamsTemplate
		indices["frn_biz_periods"] = im.templates.GetBizBillingPeriodsTemplate
		indices["frn_biz_notification_outbox"] = im.templates.GetBizNotificationOutboxTemplate
		indices["frn_biz_customer_balances"] = im.templates.GetBizCustomerBalancesTemplate
		indices["frn_biz_credit_lots"] = im.templates.GetBizCreditLotsTemplate
		indices["frn_biz_refund_reservations"] = im.templates.GetBizRefundReservationsTemplate
		indices["frn_biz_credit_applications"] = im.templates.GetBizCreditApplicationsTemplate
		indices["frn_biz_coupon_redemptions"] = im.templates.GetBizCouponRedemptionsTemplate
		indices["frn_biz_coupon_customer_usage"] = im.templates.GetBizCouponCustomerUsageTemplate
		indices["frn_biz_products"] = im.templates.GetBizProductsTemplate
		indices["frn_biz_plans"] = im.templates.GetBizPlansTemplate
		indices["frn_biz_plan_addons"] = im.templates.GetBizPlanAddonsTemplate
		indices["frn_biz_configs"] = im.templates.GetBizConfigsTemplate
		// Phase 2 additions
		indices["frn_biz_subscriptions"] = im.templates.GetBizSubscriptionsTemplate
		indices["frn_biz_invoices"] = im.templates.GetBizInvoicesTemplate
		indices["frn_biz_payments"] = im.templates.GetBizPaymentsTemplate
		// Extended entities: estimates, coupons, credit notes, retainers,
		// contracts, usage metering, expenses, revenue recognition,
		// third-party connectors, customer portal tokens.
		indices["frn_biz_estimates"] = im.templates.GetBizEstimatesTemplate
		indices["frn_biz_coupons"] = im.templates.GetBizCouponsTemplate
		indices["frn_biz_credit_notes"] = im.templates.GetBizCreditNotesTemplate
		indices["frn_biz_retainers"] = im.templates.GetBizRetainersTemplate
		indices["frn_biz_contracts"] = im.templates.GetBizContractsTemplate
		indices["frn_biz_usage_meters"] = im.templates.GetBizUsageMetersTemplate
		indices["frn_biz_usage_events"] = im.templates.GetBizUsageEventsTemplate
		indices["frn_biz_expenses"] = im.templates.GetBizExpensesTemplate
		indices["frn_biz_revenue_schedules"] = im.templates.GetBizRevenueSchedulesTemplate
		indices["frn_biz_connectors"] = im.templates.GetBizConnectorsTemplate
		indices["frn_biz_portal_tokens"] = im.templates.GetBizPortalTokensTemplate
	}

	for indexName, templateFunc := range indices {
		operation := IndexOperation{
			IndexName: indexName,
			Action:    "create",
		}

		template := templateFunc()
		success, message := im.createIndex(ctx, indexName, template)
		operation.Success = success
		operation.Message = message

		operations = append(operations, operation)

		if success {
			im.logger.Info("Index created successfully",
				zap.String("index", indexName))
		} else {
			im.logger.Error("Failed to create index",
				zap.String("index", indexName),
				zap.String("error", message))
		}
	}

	return operations, nil
}

// createIndex creates a single index with the given template
func (im *IndexManager) createIndex(ctx context.Context, indexName string, template map[string]interface{}) (bool, string) {
	// Check if index already exists
	exists, err := im.IndexExists(ctx, indexName)
	if err != nil {
		return false, fmt.Sprintf("failed to check index existence: %v", err)
	}

	if exists {
		if indexName == "frn_biz_subscriptions" {
			// Opaque recovery snapshots must not dynamically index arbitrary
			// customer metadata. This adds a mapping, never rewrites records.
			body := `{"properties":{"legacy_creation":{"type":"object","enabled":false}}}`
			res, err := im.client.GetClient().Indices.PutMapping([]string{indexName}, strings.NewReader(body), im.client.GetClient().Indices.PutMapping.WithContext(ctx))
			if err != nil {
				return false, "subscription receipt mapping update unavailable"
			}
			defer res.Body.Close()
			if res.IsError() {
				return false, "subscription receipt mapping update rejected"
			}
			return true, "subscription receipt mapping added"
		}
		// These new metadata indices evolve additively. Never recreate an index
		// or change historical customer documents to add lookup fields.
		switch indexName {
		case "frn_biz_gateway_connections", "frn_biz_gateway_effects", "frn_biz_gateway_events":
			mappings, ok := template["mappings"].(map[string]interface{})
			if !ok || mappings["properties"] == nil {
				return false, "gateway metadata mapping missing"
			}
			body, err := json.Marshal(map[string]interface{}{"properties": mappings["properties"]})
			if err != nil {
				return false, "gateway metadata mapping encoding failed"
			}
			res, err := im.client.GetClient().Indices.PutMapping([]string{indexName}, strings.NewReader(string(body)), im.client.GetClient().Indices.PutMapping.WithContext(ctx))
			if err != nil {
				return false, "gateway metadata mapping update unavailable"
			}
			defer res.Body.Close()
			if res.IsError() {
				return false, "gateway metadata mapping update rejected"
			}
			return true, "gateway metadata mapping updated additively"
		}
		return true, "index already exists"
	}

	// Convert template to JSON
	body := strings.NewReader(im.templateToJSON(template))

	// Create index request
	req := esapi.IndicesCreateRequest{
		Index: indexName,
		Body:  body,
	}

	// Execute request
	res, err := req.Do(ctx, im.client.GetClient())
	if err != nil {
		return false, fmt.Sprintf("failed to execute create request: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return false, fmt.Sprintf("elasticsearch error: %s", res.String())
	}

	return true, "index created successfully"
}

// IndexExists checks if an index exists
func (im *IndexManager) IndexExists(ctx context.Context, indexName string) (bool, error) {
	req := esapi.IndicesExistsRequest{
		Index: []string{indexName},
	}

	res, err := req.Do(ctx, im.client.GetClient())
	if err != nil {
		return false, err
	}
	defer res.Body.Close()

	return res.StatusCode == 200, nil
}

// DeleteIndex deletes an index (use with caution)
func (im *IndexManager) DeleteIndex(ctx context.Context, indexName string) error {
	req := esapi.IndicesDeleteRequest{
		Index: []string{indexName},
	}

	res, err := req.Do(ctx, im.client.GetClient())
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to delete index: %s", res.String())
	}

	im.logger.Info("Index deleted", zap.String("index", indexName))
	return nil
}

// MigrateIndices handles index migrations (for future use)
func (im *IndexManager) MigrateIndices(ctx context.Context) error {
	// This is a placeholder for future migration logic
	// When we need to update index mappings, we can:
	// 1. Create new index with updated mapping
	// 2. Reindex data from old to new
	// 3. Switch alias
	// 4. Delete old index

	im.logger.Info("Migration placeholder - no migrations to run")
	return nil
}

// GetIndexInfo returns information about an index
func (im *IndexManager) GetIndexInfo(ctx context.Context, indexName string) (map[string]interface{}, error) {
	req := esapi.IndicesGetRequest{
		Index: []string{indexName},
	}

	res, err := req.Do(ctx, im.client.GetClient())
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("failed to get index info: %s", res.String())
	}

	// Parse response (simplified for now)
	return map[string]interface{}{
		"status": "exists",
		"name":   indexName,
	}, nil
}

func (im *IndexManager) templateToJSON(template map[string]interface{}) string {
	data, err := json.Marshal(template)
	if err != nil {
		im.logger.Error("Failed to marshal template to JSON", zap.Error(err))
		return "{}"
	}
	return string(data)
}

// ListIndices returns all indices in the cluster
func (im *IndexManager) ListIndices(ctx context.Context) ([]string, error) {
	req := esapi.CatIndicesRequest{
		Format: "json",
	}

	res, err := req.Do(ctx, im.client.GetClient())
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("failed to list indices: %s", res.String())
	}

	// Parse response and extract index names
	// This is simplified - in production you'd parse the JSON response
	return []string{}, nil
}
