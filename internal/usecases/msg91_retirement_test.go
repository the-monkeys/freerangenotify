package usecases

import (
	"context"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"testing"
)

func TestMSG91RetirementRetryCannotChangeLegacyRecords(t *testing.T) {
	for _, ch := range []notification.Channel{notification.ChannelSMS, notification.ChannelWhatsApp} {
		for _, admitted := range []bool{false, true} {
			repo := newFullMockNotifRepo()
			n := &notification.Notification{NotificationID: "legacy", AppID: "app-1", Channel: ch, Status: notification.StatusFailed, RetryCount: 1}
			if admitted {
				n.Metadata = map[string]interface{}{channelconnection.DeliveryMetadataKey: &channelconnection.Snapshot{Provider: "twilio", AppID: n.AppID, Channel: ch}}
			}
			repo.notifications[n.NotificationID] = n
			s := newMethodTestService(repo, nil)
			require.Error(t, s.Retry(context.Background(), n.NotificationID, n.AppID))
			require.Empty(t, repo.incrementedRetryIDs)
			require.Empty(t, repo.statusUpdates)
		}
	}
}
