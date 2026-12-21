package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"go.uber.org/zap"
)

// Accounting/deadline fixtures already admitted their provider. These tests do
// not perform delivery; legacy messages deliberately omit this helper.
func addWorkerMessagingFixture(n *notification.Notification) {
	if n.Channel != notification.ChannelSMS && n.Channel != notification.ChannelWhatsApp {
		return
	}
	if n.Metadata == nil {
		n.Metadata = map[string]interface{}{}
	}
	if n.Metadata[channelconnection.DeliveryMetadataKey] != nil {
		return
	}
	n.Metadata[channelconnection.DeliveryMetadataKey] = &channelconnection.Snapshot{ConnectionID: "fixture", AppID: n.AppID, Channel: n.Channel, Provider: "vonage", AccountID: "fixture-account", SenderID: "fixture-sender"}
}

func TestMSG91RetirementCannotScheduleLegacyRecurrence(t *testing.T) {
	for _, ch := range []notification.Channel{notification.ChannelSMS, notification.ChannelWhatsApp} {
		repo := newStubNotifRepo()
		p := newProcessorForTest(repo, nil, nil, nil, nil, nil)
		n := &notification.Notification{NotificationID: "legacy", AppID: "app-1", Channel: ch, CreatedAt: time.Now(), Recurrence: &notification.Recurrence{CronExpression: "@hourly"}}
		p.handleRecurrence(context.Background(), n, "")
		require.Empty(t, repo.created)
	}
}

type retirementQueue struct {
	*stubQueue
	acknowledgements int
}

func (q *retirementQueue) Acknowledge(context.Context, queue.NotificationQueueItem) error {
	q.acknowledgements++
	return nil
}

func TestMSG91RetirementRecoveryPreservesLegacyRecords(t *testing.T) {
	for _, ch := range []notification.Channel{notification.ChannelSMS, notification.ChannelWhatsApp} {
		for _, admitted := range []bool{false, true} {
			repo := newStubNotifRepo()
			n := &notification.Notification{NotificationID: "legacy", AppID: "app-1", Channel: ch, Status: notification.StatusQueued, RetryCount: 2, ErrorMessage: "prior failure", Metadata: map[string]interface{}{"historical": "keep"}}
			if admitted {
				n.Metadata[channelconnection.DeliveryMetadataKey] = &channelconnection.Snapshot{Provider: "twilio", AppID: n.AppID, Channel: ch}
			}
			repo.notifications[n.NotificationID] = n
			before, _ := json.Marshal(n)
			q := &stubQueue{}
			p := newProcessorForTest(repo, q, nil, nil, nil, nil)
			observed := &retirementQueue{stubQueue: q}
			p.queue = observed
			ctx := context.Background()
			p.processNotification(ctx, makeQueueItem(n.NotificationID), zap.NewNop())
			after, _ := json.Marshal(n)
			require.Equal(t, string(before), string(after))
			require.Zero(t, observed.acknowledgements, "retain the legacy queue item for reconciliation")
			require.Empty(t, q.enqueued)
		}
	}
}
