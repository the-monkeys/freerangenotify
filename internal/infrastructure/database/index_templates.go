package database

// IndexTemplates contains all Elasticsearch index mappings and settings
type IndexTemplates struct{}

// GetApplicationsTemplate returns the Elasticsearch mapping for applications index
func (it *IndexTemplates) GetApplicationsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
			"analysis": map[string]interface{}{
				"analyzer": map[string]interface{}{
					"standard_lowercase": map[string]interface{}{
						"tokenizer": "standard",
						"filter":    []string{"lowercase"},
					},
				},
			},
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_name": map[string]interface{}{
					"type":     "text",
					"analyzer": "standard_lowercase",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"description": map[string]interface{}{
					"type": "text",
				},
				"api_key": map[string]interface{}{
					"type": "keyword",
				},
				"admin_user_id": map[string]interface{}{
					"type": "keyword",
				},
				"tenant_id": map[string]interface{}{
					"type": "keyword",
				},
				"webhook_url": map[string]interface{}{
					"type": "keyword",
				},
				"webhooks": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"settings": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"rate_limit": map[string]interface{}{
							"type": "integer",
						},
						"retry_attempts": map[string]interface{}{
							"type": "integer",
						},
						"default_template": map[string]interface{}{
							"type": "keyword",
						},
						"enable_webhooks": map[string]interface{}{
							"type": "boolean",
						},
						"enable_analytics": map[string]interface{}{
							"type": "boolean",
						},
						"default_preferences": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"email_enabled": map[string]interface{}{
									"type": "boolean",
								},
								"push_enabled": map[string]interface{}{
									"type": "boolean",
								},
								"sms_enabled": map[string]interface{}{
									"type": "boolean",
								},
							},
						},
						"validation_url": map[string]interface{}{
							"type": "keyword",
						},
						"validation_config": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"method": map[string]interface{}{
									"type": "keyword",
								},
								"token_placement": map[string]interface{}{
									"type": "keyword",
								},
								"token_key": map[string]interface{}{
									"type": "keyword",
								},
								"static_headers": map[string]interface{}{
									"type":    "object",
									"enabled": false,
								},
							},
						},
					},
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetUsersTemplate returns the Elasticsearch mapping for users index
func (it *IndexTemplates) GetUsersTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"external_id": map[string]interface{}{
					"type": "keyword",
				},
				"email": map[string]interface{}{
					"type": "keyword",
				},
				"phone": map[string]interface{}{
					"type": "keyword",
				},
				"timezone": map[string]interface{}{
					"type": "keyword",
				},
				"language": map[string]interface{}{
					"type": "keyword",
				},
				"webhook_url": map[string]interface{}{
					"type": "keyword",
				},
				"preferences": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"email_enabled": map[string]interface{}{
							"type": "boolean",
						},
						"push_enabled": map[string]interface{}{
							"type": "boolean",
						},
						"sms_enabled": map[string]interface{}{
							"type": "boolean",
						},
						"quiet_hours": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"start": map[string]interface{}{
									"type": "keyword",
								},
								"end": map[string]interface{}{
									"type": "keyword",
								},
							},
						},
					},
				},
				"devices": map[string]interface{}{
					"type": "nested",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type": "keyword",
						},
						"platform": map[string]interface{}{
							"type": "keyword",
						},
						"token": map[string]interface{}{
							"type":  "keyword",
							"index": false, // Don't index device tokens for security
						},
						"active": map[string]interface{}{
							"type": "boolean",
						},
						"last_seen": map[string]interface{}{
							"type": "date",
						},
					},
				},
				// Business billing fields (omitempty on User; only set when used).
				"billing_address": map[string]interface{}{
					"properties": map[string]interface{}{
						"line1":   map[string]interface{}{"type": "text"},
						"line2":   map[string]interface{}{"type": "text"},
						"city":    map[string]interface{}{"type": "keyword"},
						"state":   map[string]interface{}{"type": "keyword"},
						"pincode": map[string]interface{}{"type": "keyword"},
						"country": map[string]interface{}{"type": "keyword"},
					},
				},
				"gstin":         map[string]interface{}{"type": "keyword"},
				"balance_paisa": map[string]interface{}{"type": "long"},
				"billing_meta":  map[string]interface{}{"type": "object", "enabled": false},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetNotificationsTemplate returns the Elasticsearch mapping for notifications index
func (it *IndexTemplates) GetNotificationsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   3, // More shards for high-volume index
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"notification_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"template_id": map[string]interface{}{
					"type": "keyword",
				},
				"channel": map[string]interface{}{
					"type": "keyword",
				},
				"priority": map[string]interface{}{
					"type": "keyword",
				},
				"status": map[string]interface{}{
					"type": "keyword",
				},
				"content": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"title": map[string]interface{}{
							"type": "text",
						},
						"body": map[string]interface{}{
							"type": "text",
						},
						"data": map[string]interface{}{
							"type":    "object",
							"enabled": false, // Don't index dynamic data
						},
					},
				},
				"provider_message_id": map[string]interface{}{"type": "keyword"},
				"metadata": map[string]interface{}{
					"type":    "object",
					"enabled": false, // Don't index metadata for flexibility
				},
				"scheduled_at": map[string]interface{}{
					"type": "date",
				},
				"sent_at": map[string]interface{}{
					"type": "date",
				},
				"delivered_at": map[string]interface{}{
					"type": "date",
				},
				"read_at": map[string]interface{}{
					"type": "date",
				},
				"failed_at": map[string]interface{}{
					"type": "date",
				},
				"error_message": map[string]interface{}{
					"type": "text",
				},
				"retry_count": map[string]interface{}{
					"type": "integer",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetTemplatesTemplate returns the Elasticsearch mapping for templates index
func (it *IndexTemplates) GetTemplatesTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"name": map[string]interface{}{
					"type": "keyword",
				},
				"description": map[string]interface{}{
					"type": "text",
				},
				"channel": map[string]interface{}{
					"type": "keyword",
				},
				"webhook_target": map[string]interface{}{
					"type": "keyword",
				},
				"subject": map[string]interface{}{
					"type": "text",
				},
				"body": map[string]interface{}{
					"type": "text",
				},
				"variables": map[string]interface{}{
					"type": "keyword",
				},
				"metadata": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"version": map[string]interface{}{
					"type": "integer",
				},
				"status": map[string]interface{}{
					"type": "keyword",
				},
				"locale": map[string]interface{}{
					"type": "keyword",
				},
				"created_by": map[string]interface{}{
					"type": "keyword",
				},
				"updated_by": map[string]interface{}{
					"type": "keyword",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetAnalyticsTemplate returns the Elasticsearch mapping for analytics index
func (it *IndexTemplates) GetAnalyticsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   5, // High volume, time-series data
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"event_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"notification_id": map[string]interface{}{
					"type": "keyword",
				},
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"event_type": map[string]interface{}{
					"type": "keyword",
				},
				"channel": map[string]interface{}{
					"type": "keyword",
				},
				"timestamp": map[string]interface{}{
					"type": "date",
				},
				"metadata": map[string]interface{}{
					"type":    "object",
					"enabled": false, // Don't index metadata for flexibility
				},
			},
		},
	}
}

// GetAuthUsersTemplate returns the Elasticsearch mapping for admin users index
func (it *IndexTemplates) GetAuthUsersTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"email": map[string]interface{}{
					"type": "text",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"password_hash": map[string]interface{}{
					"type":  "keyword",
					"index": false, // Don't index password hash
				},
				"full_name": map[string]interface{}{
					"type": "text",
				},
				"is_active": map[string]interface{}{
					"type": "boolean",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
				"last_login_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetPasswordResetTokensTemplate returns the Elasticsearch mapping for password reset tokens
func (it *IndexTemplates) GetPasswordResetTokensTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"token_id": map[string]interface{}{
					"type": "keyword",
				},
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"token": map[string]interface{}{
					"type": "text",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"expires_at": map[string]interface{}{
					"type": "date",
				},
				"used": map[string]interface{}{
					"type": "boolean",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetRefreshTokensTemplate returns the Elasticsearch mapping for refresh tokens
func (it *IndexTemplates) GetRefreshTokensTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"token_id": map[string]interface{}{
					"type": "keyword",
				},
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"token": map[string]interface{}{
					"type": "text",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"expires_at": map[string]interface{}{
					"type": "date",
				},
				"revoked": map[string]interface{}{
					"type": "boolean",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// --- Phase 1: Workflow & Digest Index Templates ---

// GetWorkflowsTemplate returns the Elasticsearch mapping for workflows index.
func (it *IndexTemplates) GetWorkflowsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"name": map[string]interface{}{
					"type": "text",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"trigger_id": map[string]interface{}{
					"type": "keyword",
				},
				"description": map[string]interface{}{
					"type": "text",
				},
				"steps": map[string]interface{}{
					"type": "nested",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type": "keyword",
						},
						"name": map[string]interface{}{
							"type": "text",
						},
						"type": map[string]interface{}{
							"type": "keyword",
						},
						"order": map[string]interface{}{
							"type": "integer",
						},
						"config": map[string]interface{}{
							"type":    "object",
							"enabled": false,
						},
						"on_success": map[string]interface{}{
							"type": "keyword",
						},
						"on_failure": map[string]interface{}{
							"type": "keyword",
						},
						"skip_if": map[string]interface{}{
							"type":    "object",
							"enabled": false,
						},
					},
				},
				"status": map[string]interface{}{
					"type": "keyword",
				},
				"version": map[string]interface{}{
					"type": "integer",
				},
				"created_by": map[string]interface{}{
					"type": "keyword",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetWorkflowExecutionsTemplate returns the ES mapping for workflow_executions index.
func (it *IndexTemplates) GetWorkflowExecutionsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type": "keyword",
				},
				"workflow_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"transaction_id": map[string]interface{}{
					"type": "keyword",
				},
				"current_step_id": map[string]interface{}{
					"type": "keyword",
				},
				"status": map[string]interface{}{
					"type": "keyword",
				},
				"payload": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"step_results": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"started_at": map[string]interface{}{
					"type": "date",
				},
				"completed_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetWorkflowSchedulesTemplate returns the Elasticsearch mapping for workflow_schedules index (Phase 6)
func (it *IndexTemplates) GetWorkflowSchedulesTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":             map[string]interface{}{"type": "keyword"},
				"app_id":         map[string]interface{}{"type": "keyword"},
				"environment_id": map[string]interface{}{"type": "keyword"},
				"name": map[string]interface{}{
					"type":   "text",
					"fields": map[string]interface{}{"keyword": map[string]interface{}{"type": "keyword"}},
				},
				"workflow_trigger_id": map[string]interface{}{"type": "keyword"},
				"cron":                map[string]interface{}{"type": "keyword"},
				"target_type":         map[string]interface{}{"type": "keyword"},
				"topic_id":            map[string]interface{}{"type": "keyword"},
				"payload":             map[string]interface{}{"type": "object", "enabled": false},
				"status":              map[string]interface{}{"type": "keyword"},
				"last_run_at":         map[string]interface{}{"type": "date"},
				"resumed_at":          map[string]interface{}{"type": "date"},
				"created_at":          map[string]interface{}{"type": "date"},
				"updated_at":          map[string]interface{}{"type": "date"},
			},
		},
	}
}

// GetDigestRulesTemplate returns the Elasticsearch mapping for digest_rules index.
func (it *IndexTemplates) GetDigestRulesTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"name": map[string]interface{}{
					"type": "text",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"digest_key": map[string]interface{}{
					"type": "keyword",
				},
				"window": map[string]interface{}{
					"type": "keyword",
				},
				"channel": map[string]interface{}{
					"type": "keyword",
				},
				"template_id": map[string]interface{}{
					"type": "keyword",
				},
				"max_batch": map[string]interface{}{
					"type": "integer",
				},
				"status": map[string]interface{}{
					"type": "keyword",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// ── Phase 2 Index Templates ──

// GetTopicsTemplate returns the Elasticsearch mapping for topics index.
func (it *IndexTemplates) GetTopicsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"topic_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"name": map[string]interface{}{
					"type": "text",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"key": map[string]interface{}{
					"type": "keyword",
				},
				"description": map[string]interface{}{
					"type": "text",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetTopicSubscriptionsTemplate returns the Elasticsearch mapping for topic_subscriptions index.
func (it *IndexTemplates) GetTopicSubscriptionsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"subscription_id": map[string]interface{}{
					"type": "keyword",
				},
				"topic_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetAuditLogsTemplate returns the Elasticsearch mapping for audit_logs index.
func (it *IndexTemplates) GetAuditLogsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 1,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"audit_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"actor_id": map[string]interface{}{
					"type": "keyword",
				},
				"actor_type": map[string]interface{}{
					"type": "keyword",
				},
				"action": map[string]interface{}{
					"type": "keyword",
				},
				"resource": map[string]interface{}{
					"type": "keyword",
				},
				"resource_id": map[string]interface{}{
					"type": "keyword",
				},
				"changes": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"ip_address": map[string]interface{}{
					"type": "ip",
				},
				"user_agent": map[string]interface{}{
					"type": "text",
				},
				"timestamp": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetEnvironmentsTemplate returns the Elasticsearch mapping for the environments index.
func (it *IndexTemplates) GetEnvironmentsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"name": map[string]interface{}{
					"type": "keyword",
				},
				"slug": map[string]interface{}{
					"type": "keyword",
				},
				"api_key": map[string]interface{}{
					"type": "keyword",
				},
				"is_default": map[string]interface{}{
					"type": "boolean",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetResourceLinksTemplate returns the Elasticsearch mapping for app_resource_links index.
func (it *IndexTemplates) GetResourceLinksTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"link_id": map[string]interface{}{
					"type": "keyword",
				},
				"target_app_id": map[string]interface{}{
					"type": "keyword",
				},
				"source_app_id": map[string]interface{}{
					"type": "keyword",
				},
				"resource_type": map[string]interface{}{
					"type": "keyword",
				},
				"resource_id": map[string]interface{}{
					"type": "keyword",
				},
				"linked_by": map[string]interface{}{
					"type": "keyword",
				},
				"linked_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetAppMembershipsTemplate returns the Elasticsearch mapping for app_memberships index.
func (it *IndexTemplates) GetAppMembershipsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"membership_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"user_email": map[string]interface{}{
					"type": "keyword",
				},
				"role": map[string]interface{}{
					"type": "keyword",
				},
				"invited_by": map[string]interface{}{
					"type": "keyword",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetTenantsTemplate returns the Elasticsearch mapping for the tenants index (C1).
func (it *IndexTemplates) GetTenantsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":         map[string]interface{}{"type": "keyword"},
				"name":       map[string]interface{}{"type": "keyword"},
				"slug":       map[string]interface{}{"type": "keyword"},
				"created_by": map[string]interface{}{"type": "keyword"},
				"created_at": map[string]interface{}{"type": "date"},
				"updated_at": map[string]interface{}{"type": "date"},
			},
		},
	}
}

// GetTenantMembersTemplate returns the Elasticsearch mapping for the tenant_members index (C1).
func (it *IndexTemplates) GetTenantMembersTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":         map[string]interface{}{"type": "keyword"},
				"tenant_id":  map[string]interface{}{"type": "keyword"},
				"user_id":    map[string]interface{}{"type": "keyword"},
				"user_email": map[string]interface{}{"type": "keyword"},
				"role":       map[string]interface{}{"type": "keyword"},
				"invited_by": map[string]interface{}{"type": "keyword"},
				"created_at": map[string]interface{}{"type": "date"},
				"updated_at": map[string]interface{}{"type": "date"},
			},
		},
	}
}

// GetDashboardNotificationsTemplate returns the Elasticsearch mapping for platform dashboard notifications.
func (it *IndexTemplates) GetDashboardNotificationsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":         map[string]interface{}{"type": "keyword"},
				"user_id":    map[string]interface{}{"type": "keyword"},
				"title":      map[string]interface{}{"type": "text"},
				"body":       map[string]interface{}{"type": "text"},
				"category":   map[string]interface{}{"type": "keyword"},
				"data":       map[string]interface{}{"type": "object", "enabled": false},
				"read_at":    map[string]interface{}{"type": "date"},
				"created_at": map[string]interface{}{"type": "date"},
			},
		},
	}
}

// GetSubscriptionsTemplate returns the Elasticsearch mapping for hosted subscriptions.
func (it *IndexTemplates) GetSubscriptionsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type": "keyword",
				},
				"tenant_id": map[string]interface{}{
					"type": "keyword",
				},
				"app_id": map[string]interface{}{
					"type": "keyword",
				},
				"plan": map[string]interface{}{
					"type": "keyword",
				},
				"status": map[string]interface{}{
					"type": "keyword",
				},
				"current_period_start": map[string]interface{}{
					"type": "date",
				},
				"current_period_end": map[string]interface{}{
					"type": "date",
				},
				"credits_total": map[string]interface{}{
					"type": "long",
				},
				"credits_remaining": map[string]interface{}{
					"type": "long",
				},
				"credits_reserved": map[string]interface{}{
					"type": "long",
				},
				"credit_reservation_mode": map[string]interface{}{"type": "keyword"},
				"credit_reservation_journal": map[string]interface{}{
					"type": "object", "enabled": false,
				},
				"credit_allocation_journal": map[string]interface{}{
					"type": "object", "enabled": false,
				},
				"credit_legacy_settlement_journal": map[string]interface{}{"type": "object", "enabled": false},
				"credits_expire_at": map[string]interface{}{
					"type": "date",
				},
				"metadata": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

// GetCreditLedgerTemplate returns the Elasticsearch mapping for credit_ledger index.
func (it *IndexTemplates) GetCreditLedgerTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":                map[string]interface{}{"type": "keyword"},
				"tenant_id":         map[string]interface{}{"type": "keyword"},
				"app_id":            map[string]interface{}{"type": "keyword"},
				"reservation_id":    map[string]interface{}{"type": "keyword"},
				"notification_id":   map[string]interface{}{"type": "keyword"},
				"channel":           map[string]interface{}{"type": "keyword"},
				"entry_type":        map[string]interface{}{"type": "keyword"},
				"credits_delta":     map[string]interface{}{"type": "long"},
				"balance_after":     map[string]interface{}{"type": "long"},
				"rate_card_version": map[string]interface{}{"type": "keyword"},
				"metadata": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"created_at": map[string]interface{}{"type": "date"},
			},
		},
	}
}

// GetBillingRateCardsTemplate returns the Elasticsearch mapping for billing_rate_cards index.
func (it *IndexTemplates) GetBillingRateCardsTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"version":          map[string]interface{}{"type": "keyword"},
				"active":           map[string]interface{}{"type": "boolean"},
				"credit_value_inr": map[string]interface{}{"type": "double"},
				"channel_credit_cost": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"overage_per_message": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"plans": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"created_at": map[string]interface{}{"type": "date"},
				"updated_at": map[string]interface{}{"type": "date"},
			},
		},
	}
}

// GetBillingRuntimeTemplate returns the Elasticsearch mapping for billing_runtime index.
func (it *IndexTemplates) GetBillingRuntimeTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":             map[string]interface{}{"type": "keyword"},
				"active_version": map[string]interface{}{"type": "keyword"},
				"updated_at":     map[string]interface{}{"type": "date"},
			},
		},
	}
}

// GetWhatsAppMessagesTemplate returns the Elasticsearch mapping for the whatsapp_messages index.
func (it *IndexTemplates) GetWhatsAppMessagesTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":                 map[string]interface{}{"type": "keyword"},
				"app_id":             map[string]interface{}{"type": "keyword"},
				"waba_id":            map[string]interface{}{"type": "keyword"},
				"phone_number_id":    map[string]interface{}{"type": "keyword"},
				"contact_wa_id":      map[string]interface{}{"type": "keyword"},
				"contact_name":       map[string]interface{}{"type": "text"},
				"user_id":            map[string]interface{}{"type": "keyword"},
				"direction":          map[string]interface{}{"type": "keyword"},
				"message_type":       map[string]interface{}{"type": "keyword"},
				"meta_message_id":    map[string]interface{}{"type": "keyword"},
				"timestamp":          map[string]interface{}{"type": "date"},
				"text_body":          map[string]interface{}{"type": "text"},
				"media_url":          map[string]interface{}{"type": "keyword"},
				"media_mime_type":    map[string]interface{}{"type": "keyword"},
				"latitude":           map[string]interface{}{"type": "float"},
				"longitude":          map[string]interface{}{"type": "float"},
				"context_message_id": map[string]interface{}{"type": "keyword"},
				"is_forwarded":       map[string]interface{}{"type": "boolean"},
				// Interactive replies / template button taps surfaced as typed
				// fields by the inbound webhook handler (instead of buried in
				// raw_payload). Enables faceting + workflow triggers on
				// reply_id, button_payload, etc.
				"interactive_type":  map[string]interface{}{"type": "keyword"},
				"reply_id":          map[string]interface{}{"type": "keyword"},
				"reply_title":       map[string]interface{}{"type": "text"},
				"reply_description": map[string]interface{}{"type": "text"},
				"button_payload":    map[string]interface{}{"type": "keyword"},
				"reaction_emoji":    map[string]interface{}{"type": "keyword"},
				"raw_payload": map[string]interface{}{
					"type":    "object",
					"enabled": false,
				},
				"created_at": map[string]interface{}{"type": "date"},
			},
		},
	}
}

// GetWhatsAppRichTemplatesTemplate returns the Elasticsearch mapping for the
// whatsapp_rich_templates index. This is the authored, provider-agnostic
// rich-template store; per-provider IDs and approval status live nested
// under `providers.{meta,twilio}`.
//
// Carousel cards, list sections, and buttons are stored as nested objects so
// they can be queried independently (e.g. "list templates whose first card
// has body text containing X") and to avoid the array-as-flat-document
// pitfalls Elasticsearch's default object mapping has.
func (it *IndexTemplates) GetWhatsAppRichTemplatesTemplate() map[string]interface{} {
	return map[string]interface{}{
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":             map[string]interface{}{"type": "keyword"},
				"tenant_id":      map[string]interface{}{"type": "keyword"},
				"app_id":         map[string]interface{}{"type": "keyword"},
				"name":           map[string]interface{}{"type": "keyword"},
				"kind":           map[string]interface{}{"type": "keyword"},
				"language":       map[string]interface{}{"type": "keyword"},
				"category":       map[string]interface{}{"type": "keyword"},
				"body":           map[string]interface{}{"type": "text"},
				"footer":         map[string]interface{}{"type": "text"},
				"coupon_code":    map[string]interface{}{"type": "keyword"},
				"approval_state": map[string]interface{}{"type": "keyword"},
				"created_at":     map[string]interface{}{"type": "date"},
				"updated_at":     map[string]interface{}{"type": "date"},
				"header": map[string]interface{}{
					"properties": map[string]interface{}{
						"text":         map[string]interface{}{"type": "text"},
						"image_url":    map[string]interface{}{"type": "keyword"},
						"video_url":    map[string]interface{}{"type": "keyword"},
						"document_url": map[string]interface{}{"type": "keyword"},
					},
				},
				"cards": map[string]interface{}{
					"type": "nested",
					"properties": map[string]interface{}{
						"header_image_url": map[string]interface{}{"type": "keyword"},
						"header_video_url": map[string]interface{}{"type": "keyword"},
						"body":             map[string]interface{}{"type": "text"},
						"variables":        map[string]interface{}{"type": "keyword"},
						"buttons": map[string]interface{}{
							"type": "nested",
							"properties": map[string]interface{}{
								"type":         map[string]interface{}{"type": "keyword"},
								"text":         map[string]interface{}{"type": "text"},
								"url":          map[string]interface{}{"type": "keyword"},
								"payload":      map[string]interface{}{"type": "keyword"},
								"phone_number": map[string]interface{}{"type": "keyword"},
								"coupon_code":  map[string]interface{}{"type": "keyword"},
								"example":      map[string]interface{}{"type": "text"},
								"track_clicks": map[string]interface{}{"type": "boolean"},
							},
						},
					},
				},
				"buttons": map[string]interface{}{
					"type": "nested",
					"properties": map[string]interface{}{
						"type":         map[string]interface{}{"type": "keyword"},
						"text":         map[string]interface{}{"type": "text"},
						"url":          map[string]interface{}{"type": "keyword"},
						"payload":      map[string]interface{}{"type": "keyword"},
						"phone_number": map[string]interface{}{"type": "keyword"},
						"coupon_code":  map[string]interface{}{"type": "keyword"},
						"example":      map[string]interface{}{"type": "text"},
						"track_clicks": map[string]interface{}{"type": "boolean"},
					},
				},
				"list_button_text": map[string]interface{}{"type": "keyword"},
				"list_sections": map[string]interface{}{
					"type": "nested",
					"properties": map[string]interface{}{
						"title": map[string]interface{}{"type": "text"},
						"rows": map[string]interface{}{
							"type": "nested",
							"properties": map[string]interface{}{
								"id":          map[string]interface{}{"type": "keyword"},
								"title":       map[string]interface{}{"type": "text"},
								"description": map[string]interface{}{"type": "text"},
							},
						},
					},
				},
				"providers": map[string]interface{}{
					"properties": map[string]interface{}{
						"meta": map[string]interface{}{
							"properties": map[string]interface{}{
								"template_name": map[string]interface{}{"type": "keyword"},
								"template_id":   map[string]interface{}{"type": "keyword"},
								"status":        map[string]interface{}{"type": "keyword"},
								"reason":        map[string]interface{}{"type": "text"},
								"submitted_at":  map[string]interface{}{"type": "date"},
								"updated_at":    map[string]interface{}{"type": "date"},
							},
						},
						"twilio": map[string]interface{}{
							"properties": map[string]interface{}{
								"content_sid":  map[string]interface{}{"type": "keyword"},
								"approval_sid": map[string]interface{}{"type": "keyword"},
								"status":       map[string]interface{}{"type": "keyword"},
								"reason":       map[string]interface{}{"type": "text"},
								"submitted_at": map[string]interface{}{"type": "date"},
								"updated_at":   map[string]interface{}{"type": "date"},
							},
						},
					},
				},
			},
		},
	}
}
