package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"go.uber.org/zap"
)

type workerTemplateLinks struct {
	resourcelink.Repository
	id  string
	err error
}

func (r workerTemplateLinks) GetLinkedResourceIDs(_ context.Context, target, source string, rt resourcelink.ResourceType) ([]string, error) {
	if target == "app-1" && source == "source-app" && rt == resourcelink.TypeTemplate && r.id != "" {
		return []string{r.id}, r.err
	}
	return nil, r.err
}

func TestWorkerLinkedTemplateRechecksCurrentGrant(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000004"
	for _, tc := range []struct {
		name        string
		grant       bool
		marker      string
		templateApp string
		missing     bool
		prepared    bool
		digest      bool
		outage      bool
		wantSent    bool
	}{
		{name: "linked renders", grant: true, marker: "source-app", templateApp: "source-app", wantSent: true},
		{name: "revoked grant", marker: "source-app", templateApp: "source-app"},
		{name: "revoked grant after content preparation", marker: "source-app", templateApp: "source-app", prepared: true},
		{name: "source replaced", grant: true, marker: "source-app", templateApp: "other-app"},
		{name: "missing linked template cannot use stored body", grant: true, marker: "source-app", missing: true},
		{name: "link store unavailable", grant: true, marker: "source-app", templateApp: "source-app", outage: true},
		{name: "linked content cannot enter a digest", grant: true, marker: "source-app", templateApp: "source-app", digest: true},
		{name: "legacy foreign job cannot adopt a grant", grant: true, templateApp: "source-app"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := newStubNotifRepo()
			n := &notification.Notification{
				NotificationID: "linked-queued", AppID: "app-1", UserID: "user-1",
				Channel: notification.ChannelEmail, Status: notification.StatusQueued, TemplateID: id,
				Content:  notification.Content{Title: "Queued", Body: "Preserve queued history"},
				Metadata: map[string]interface{}{},
			}
			if tc.marker != "" {
				n.Metadata["linked_template_source_app_id"] = tc.marker
			}
			if tc.prepared {
				n.Metadata["channel_content_prepared"] = true
			}
			if tc.digest {
				n.Metadata["digest_key"] = "service-updates"
			}
			repo.notifications[n.NotificationID] = n
			before, err := json.Marshal(n)
			require.NoError(t, err)
			templates := map[string]*templateDomain.Template{}
			if !tc.missing {
				templates[id] = &templateDomain.Template{ID: id, AppID: tc.templateApp, Status: "active", Channel: "email", Subject: "Shared title", Body: "Shared body"}
			}
			p := newProcessorForTest(repo, nil, map[string]*user.User{"user-1": makeUser()}, map[string]*application.Application{"app-1": makeApp()}, templates, nil)
			links := workerTemplateLinks{}
			if tc.grant {
				links.id = id
			}
			if tc.outage {
				links.err = errors.New("link store unavailable")
			}
			p.templateLinks = links
			queue := &retirementQueue{stubQueue: &stubQueue{}}
			p.queue = queue
			p.processNotification(context.Background(), makeQueueItem(n.NotificationID), zap.NewNop())
			if tc.wantSent {
				require.Equal(t, notification.StatusSent, n.Status)
				require.Equal(t, "Shared title", n.Content.Title)
				require.Equal(t, "Shared body", n.Content.Body)
				require.Equal(t, 1, queue.acknowledgements)
				return
			}
			after, err := json.Marshal(n)
			require.NoError(t, err)
			require.JSONEq(t, string(before), string(after))
			require.Zero(t, queue.acknowledgements)
		})
	}
}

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
