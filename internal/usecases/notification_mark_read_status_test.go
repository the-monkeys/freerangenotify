package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
)

func TestNotificationMarkReadPreservesUndeliveredAndTerminalStates(t *testing.T) {
	for _, status := range []notification.Status{
		notification.StatusPending, notification.StatusQueued, notification.StatusProcessing,
		notification.StatusSnoozed, notification.StatusFailed, notification.StatusCancelled,
		notification.StatusArchived, notification.StatusDigested, notification.StatusRead,
	} {
		t.Run(string(status), func(t *testing.T) {
			repo := newFullMockNotifRepo()
			seedNotification(repo, "n1", "app-1", "user-1", status)
			svc := newMethodTestService(repo, nil)
			require.NoError(t, svc.MarkRead(context.Background(), []string{"n1"}, "app-1", "user-1"))
			require.Empty(t, repo.bulkStatusIDs, "marking read must not suppress queued delivery, revive terminal records or rewrite already-read history")
			require.Equal(t, status, repo.notifications["n1"].Status)
		})
	}
}

func TestNotificationMarkReadMixedStatesUpdatesOnlyOwnedSentAndDelivered(t *testing.T) {
	repo := newFullMockNotifRepo()
	seedNotification(repo, "sent", "app-1", "user-1", notification.StatusSent)
	seedNotification(repo, "queued", "app-1", "user-1", notification.StatusQueued)
	seedNotification(repo, "delivered", "app-1", "user-1", notification.StatusDelivered)
	seedNotification(repo, "cancelled", "app-1", "user-1", notification.StatusCancelled)
	svc := newMethodTestService(repo, nil)
	require.NoError(t, svc.MarkRead(context.Background(), []string{"sent", "queued", "delivered", "cancelled"}, "app-1", "user-1"))
	require.Equal(t, []string{"sent", "delivered"}, repo.bulkStatusIDs)
	require.Equal(t, notification.StatusRead, repo.bulkStatusTarget)
}

func TestNotificationMarkReadStillChecksOwnershipOfIneligibleStates(t *testing.T) {
	for _, foreignApp := range []bool{false, true} {
		repo := newFullMockNotifRepo()
		seedNotification(repo, "sent", "app-1", "user-1", notification.StatusSent)
		appID, userID := "app-1", "other-user"
		if foreignApp {
			appID, userID = "other-app", "user-1"
		}
		seedNotification(repo, "foreign-queued", appID, userID, notification.StatusQueued)
		svc := newMethodTestService(repo, nil)
		require.Error(t, svc.MarkRead(context.Background(), []string{"sent", "foreign-queued"}, "app-1", "user-1"))
		require.Empty(t, repo.bulkStatusIDs, "an ineligible foreign row must still refuse the whole operation")
	}
}
