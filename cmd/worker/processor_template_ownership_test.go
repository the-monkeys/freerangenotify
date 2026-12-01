package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"go.uber.org/zap"
)

func TestWorkerTemplateOwnershipQuarantinesForeignQueuedTemplate(t *testing.T) {
	id := "00000000-0000-4000-8000-000000000004"
	repo := newStubNotifRepo()
	n := &notification.Notification{NotificationID: "queued-cross-app", AppID: "app-1", UserID: "user-1", Channel: notification.ChannelEmail, Status: notification.StatusQueued, TemplateID: id, Content: notification.Content{Title: "Original", Body: "Preserve queued history"}}
	repo.notifications[n.NotificationID] = n
	before, err := json.Marshal(n)
	require.NoError(t, err)
	p := newProcessorForTest(repo, nil, map[string]*user.User{"user-1": makeUser()}, map[string]*application.Application{"app-1": makeApp()}, map[string]*templateDomain.Template{id: {ID: id, AppID: "foreign-app", Subject: "Private subject", Body: "Private content"}}, nil)
	q := &retirementQueue{stubQueue: &stubQueue{}}
	p.queue = q
	p.processNotification(context.Background(), makeQueueItem(n.NotificationID), zap.NewNop())
	after, err := json.Marshal(n)
	require.NoError(t, err)
	require.JSONEq(t, string(before), string(after), "foreign template content must not render, send, or rewrite queued history")
	require.Zero(t, q.acknowledgements, "retain the item for reconciliation")
}

func TestWorkerTemplateOwnershipKeepsHistoricalMissingTemplateInlineFallback(t *testing.T) {
	repo := newStubNotifRepo()
	n := &notification.Notification{NotificationID: "queued-missing-template", AppID: "app-1", UserID: "user-1", Channel: notification.ChannelEmail, Status: notification.StatusQueued, TemplateID: "00000000-0000-4000-8000-000000000004", Content: notification.Content{Title: "Original", Body: "Preserve queued inline content"}}
	repo.notifications[n.NotificationID] = n
	p := newProcessorForTest(repo, nil, map[string]*user.User{"user-1": makeUser()}, map[string]*application.Application{"app-1": makeApp()}, nil, nil)
	q := &retirementQueue{stubQueue: &stubQueue{}}
	p.queue = q
	p.processNotification(context.Background(), makeQueueItem(n.NotificationID), zap.NewNop())
	require.Equal(t, notification.StatusSent, n.Status, "the historical inline fallback remains available")
	require.Equal(t, "Original", n.Content.Title)
	require.Equal(t, "Preserve queued inline content", n.Content.Body)
	require.Equal(t, 1, q.acknowledgements)
}
