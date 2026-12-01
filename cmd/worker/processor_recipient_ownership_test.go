package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/domain/whatsapp"
	"go.uber.org/zap"
)

func TestWorkerRecipientOwnershipQuarantinesForeignOrNilProfile(t *testing.T) {
	for _, missing := range []bool{false, true} {
		t.Run(map[bool]string{false: "foreign", true: "nil"}[missing], func(t *testing.T) {
			id := "00000000-0000-4000-8000-000000000005"
			profile := &user.User{UserID: id, AppID: "foreign-app", Email: "foreign@example.test", Preferences: user.Preferences{EmailEnabled: ptrBool(true)}}
			if missing {
				profile = nil
			}
			repo := newStubNotifRepo()
			n := &notification.Notification{NotificationID: "queued-cross-app-recipient", AppID: "app-1", UserID: id, Channel: notification.ChannelEmail, Status: notification.StatusQueued, Content: notification.Content{Title: "Owned subject", Body: "Owned application content"}}
			repo.notifications[n.NotificationID] = n
			before, err := json.Marshal(n)
			require.NoError(t, err)
			p := newProcessorForTest(repo, nil, map[string]*user.User{id: profile}, map[string]*application.Application{"app-1": makeApp()}, nil, nil)
			q := &retirementQueue{stubQueue: &stubQueue{}}
			p.queue = q
			require.NotPanics(t, func() { p.processNotification(context.Background(), makeQueueItem(n.NotificationID), zap.NewNop()) })
			after, err := json.Marshal(n)
			require.NoError(t, err)
			require.JSONEq(t, string(before), string(after), "an unowned recipient must not receive content or rewrite queued history")
			require.Zero(t, q.acknowledgements)
		})
	}
}

func TestWorkerRecipientOwnershipKeepsOwnedDelivery(t *testing.T) {
	repo := newStubNotifRepo()
	n := &notification.Notification{NotificationID: "queued-owned-recipient", AppID: "app-1", UserID: "user-1", Channel: notification.ChannelEmail, Status: notification.StatusQueued, Content: notification.Content{Title: "Owned subject", Body: "Owned application content"}}
	repo.notifications[n.NotificationID] = n
	p := newProcessorForTest(repo, nil, map[string]*user.User{"user-1": makeUser()}, map[string]*application.Application{"app-1": makeApp()}, nil, nil)
	q := &retirementQueue{stubQueue: &stubQueue{}}
	p.queue = q
	p.processNotification(context.Background(), makeQueueItem(n.NotificationID), zap.NewNop())
	require.Equal(t, notification.StatusSent, n.Status)
	require.Equal(t, 1, q.acknowledgements)
}

type ownershipProjectionInbox struct {
	whatsapp.Repository
	writes int
}

func (r *ownershipProjectionInbox) StoreMessage(context.Context, *whatsapp.InboundMessage) error {
	r.writes++
	return nil
}
func (r *ownershipProjectionInbox) StoreOutboundMessage(context.Context, *whatsapp.InboundMessage) error {
	r.writes++
	return nil
}

func TestWorkerOwnershipQuarantineDoesNotProjectConversation(t *testing.T) {
	for _, cause := range []string{"foreign recipient", "nil recipient", "foreign template"} {
		t.Run(cause, func(t *testing.T) {
			repo := newStubNotifRepo()
			n := &notification.Notification{NotificationID: "quarantined-projection", AppID: "app-1", UserID: "user-1", Channel: notification.ChannelWhatsApp, Status: notification.StatusQueued, Content: notification.Content{Title: "Preserve", Body: "Stored application content"}, Metadata: map[string]interface{}{channelconnection.DeliveryMetadataKey: channelconnection.Snapshot{ConnectionID: "fixture", AppID: "app-1", Channel: notification.ChannelWhatsApp, Provider: "meta", AccountID: "fixture-account", SenderID: "fixture-sender"}, "channel_destination": "+919876543210"}}
			u := makeUser()
			if cause == "foreign recipient" {
				u.AppID = "foreign-app"
			}
			if cause == "nil recipient" {
				u = nil
			}
			templates := map[string]*templateDomain.Template{}
			if cause == "foreign template" {
				id := "00000000-0000-4000-8000-000000000006"
				n.TemplateID = id
				templates[id] = &templateDomain.Template{ID: id, AppID: "foreign-app", Body: "Foreign template content"}
			}
			repo.notifications[n.NotificationID] = n
			before, err := json.Marshal(n)
			require.NoError(t, err)
			p := newProcessorForTest(repo, nil, map[string]*user.User{"user-1": u}, map[string]*application.Application{"app-1": makeApp()}, templates, nil)
			inbox := &ownershipProjectionInbox{}
			p.channelInbox = inbox
			q := &retirementQueue{stubQueue: &stubQueue{}}
			p.queue = q
			p.processNotification(context.Background(), makeQueueItem(n.NotificationID), zap.NewNop())
			require.Zero(t, inbox.writes, "quarantined ownership must not create conversation projections from a deferred repair")
			after, err := json.Marshal(n)
			require.NoError(t, err)
			require.JSONEq(t, string(before), string(after))
			require.Zero(t, q.acknowledgements)
		})
	}
}
