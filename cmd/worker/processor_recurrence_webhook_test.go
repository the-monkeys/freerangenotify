package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/providers"
	"go.uber.org/zap"
)

func TestRecurringWebhookDestinationIntent(t *testing.T) {
	for _, kind := range []string{"raw-anonymous", "raw-addressed", "named-data", "named-template", "named-custom"} {
		t.Run(kind, func(t *testing.T) {
			var selected, replacement, wrong atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/selected":
					selected.Add(1)
				case "/replacement":
					replacement.Add(1)
				default:
					wrong.Add(1)
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			repo, q := newStubNotifRepo(), &stubQueue{}
			at := time.Now().Add(-time.Minute)
			parent := &notification.Notification{NotificationID: "first", AppID: "app-1", Channel: notification.ChannelWebhook, Priority: notification.PriorityNormal, Status: notification.StatusQueued, Content: notification.Content{Title: "Local repeated webhook", Body: "Synthetic only", Data: map[string]interface{}{}}, ScheduledAt: &at, Recurrence: &notification.Recurrence{CronExpression: "@hourly", Count: 2}, Metadata: map[string]interface{}{"webhook_url": server.URL + "/selected", "provider_message_id": "old-provider-id", "channel_delivery": map[string]interface{}{"quote_id": "old-quote"}, "unknown_history": "do not copy"}}
			app := makeApp()
			users := map[string]*user.User{}
			templates := map[string]*templateDomain.Template{}
			named := kind != "raw-anonymous" && kind != "raw-addressed"
			if named {
				delete(parent.Metadata, "webhook_url")
				app.Webhooks = map[string]string{"chosen": server.URL + "/selected"}
				if kind == "named-template" {
					parent.TemplateID = "00000000-0000-4000-8000-000000000004"
					templates[parent.TemplateID] = &templateDomain.Template{ID: parent.TemplateID, AppID: app.AppID, Name: "owned-local", Channel: "webhook", WebhookTarget: "chosen", Subject: "Local repeated webhook", Body: "Synthetic only"}
				} else {
					parent.Content.Data["webhook_target"] = "chosen"
				}
				if kind == "named-custom" {
					app.Webhooks = nil
					app.Settings.CustomProviders = []application.CustomProviderConfig{{Name: "chosen", Channel: "webhook", Kind: "slack", Active: true, WebhookURL: server.URL + "/selected"}}
				}
			}
			if kind == "raw-addressed" {
				u := makeUser()
				u.WebhookURL = server.URL + "/wrong"
				users[u.UserID], parent.UserID = u, u.UserID
			}
			repo.notifications[parent.NotificationID] = parent
			proc := newProcessorForTest(repo, q, users, map[string]*application.Application{app.AppID: app}, templates, nil)
			manager := providers.NewManager(nil, nil, zap.NewNop())
			provider, err := providers.NewWebhookProvider(providers.WebhookConfig{Config: providers.Config{Timeout: 2 * time.Second}}, zap.NewNop())
			require.NoError(t, err)
			require.NoError(t, manager.RegisterProvider(provider))
			proc.providerManager = manager
			proc.processNotification(context.Background(), makeQueueItem(parent.NotificationID), zap.NewNop())
			require.Equal(t, notification.StatusSent, repo.statusUpdates[parent.NotificationID])
			require.EqualValues(t, 1, selected.Load())
			require.Len(t, repo.created, 1)
			require.Len(t, q.scheduled, 1)
			child := repo.created[0]
			if named {
				require.Empty(t, child.Metadata, "a named target must resolve again instead of retaining its old URL or provider identity")
				if kind == "named-custom" {
					app.Settings.CustomProviders[0].WebhookURL = server.URL + "/replacement"
				} else {
					app.Webhooks["chosen"] = server.URL + "/replacement"
				}
			} else {
				require.Equal(t, map[string]interface{}{"webhook_url": server.URL + "/selected"}, child.Metadata, "raw URL intent must survive without old receipts, admissions or unknown metadata")
			}
			parentBefore, err := json.Marshal(parent)
			require.NoError(t, err)
			proc.processNotification(context.Background(), makeQueueItem(child.NotificationID), zap.NewNop())
			require.Equal(t, notification.StatusSent, repo.statusUpdates[child.NotificationID])
			parentAfter, err := json.Marshal(parent)
			require.NoError(t, err)
			require.JSONEq(t, string(parentBefore), string(parentAfter), "child delivery must not mutate its parent's metadata")
			require.Zero(t, wrong.Load(), "the subscriber fallback must never replace an explicit route")
			if named {
				require.EqualValues(t, 1, selected.Load())
				require.EqualValues(t, 1, replacement.Load())
			} else {
				require.EqualValues(t, 2, selected.Load())
				require.Zero(t, replacement.Load())
			}
			require.Len(t, repo.created, 1, "maximum two occurrences must still terminate")
		})
	}
}
