package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
)

func bulkRepeatFixture() (notification.BulkSendRequest, map[string]*user.User) {
	a, b := defaultUser(), defaultUser()
	b.UserID, b.Email = "user-2", "bob@example.test"
	future := time.Now().Add(2 * time.Hour)
	end := future.Add(24 * time.Hour)
	return notification.BulkSendRequest{AppID: "app-1", UserIDs: []string{a.UserID, b.UserID}, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, Title: "Local Repeat fixture", Body: "Local only", ScheduledAt: &future, Recurrence: &notification.Recurrence{CronExpression: "0 * * * *", Count: 2, EndDate: &end}}, map[string]*user.User{a.UserID: a, b.UserID: b}
}

func TestBulkRepeatPersistsIndependentRecipientRules(t *testing.T) {
	request, users := bulkRepeatFixture()
	repo, q := &mockNotifRepoSend{}, &mockQueueSend{}
	service := newSendServiceForTest(users, defaultApps(), repo, q, nil)
	results, err := service.SendBulk(context.Background(), request)
	require.NoError(t, err)
	require.Len(t, results, 2)
	require.Len(t, repo.created, 2)
	require.Len(t, q.scheduled, 2)
	require.Empty(t, q.batch)
	for _, result := range results {
		require.Equal(t, notification.StatusPending, result.Status)
		require.Equal(t, request.Recurrence, result.Recurrence, "Bulk Repeat rules must reach persistence")
		require.Equal(t, request.ScheduledAt, result.ScheduledAt)
	}
	results[0].Recurrence.CurrentCount++
	*results[0].Recurrence.EndDate = results[0].Recurrence.EndDate.Add(time.Hour)
	require.Zero(t, request.Recurrence.CurrentCount)
	require.Zero(t, results[1].Recurrence.CurrentCount)
	require.Equal(t, request.Recurrence.EndDate, results[1].Recurrence.EndDate)
	require.NotEqual(t, *request.Recurrence.EndDate, *results[0].Recurrence.EndDate)
}

func TestBulkRepeatWithoutStartUsesFirstFutureOccurrence(t *testing.T) {
	request, users := bulkRepeatFixture()
	request.ScheduledAt = nil
	request.Recurrence.Count = 1
	repo, q := &mockNotifRepoSend{}, &mockQueueSend{}
	service := newSendServiceForTest(users, defaultApps(), repo, q, nil)
	before := time.Now()
	results, err := service.SendBulk(context.Background(), request)
	require.NoError(t, err)
	require.Len(t, results, 2)
	for _, result := range results {
		require.NotNil(t, result.ScheduledAt)
		require.True(t, result.ScheduledAt.After(before))
		require.Equal(t, notification.StatusPending, result.Status)
	}
	require.Len(t, q.scheduled, 2)
	require.Empty(t, q.batch)
}

func TestBulkRepeatInvalidRulesDoNotPersistOrEnqueue(t *testing.T) {
	for _, kind := range []string{"invalid-cron", "timezone-prefix-only", "negative-count", "start-after-end", "no-future-occurrence", "impossible-calendar-with-start"} {
		t.Run(kind, func(t *testing.T) {
			request, users := bulkRepeatFixture()
			switch kind {
			case "invalid-cron":
				request.Recurrence.CronExpression = "invalid"
			case "timezone-prefix-only":
				request.Recurrence.CronExpression = "CRON_TZ=Asia/Kolkata"
			case "negative-count":
				request.Recurrence.Count = -1
			case "impossible-calendar-with-start":
				request.Recurrence.CronExpression = "0 0 31 2 *"
			case "start-after-end":
				end := request.ScheduledAt.Add(-time.Hour)
				request.Recurrence.EndDate = &end
			case "no-future-occurrence":
				request.ScheduledAt = nil
				end := time.Now().Add(-time.Hour)
				request.Recurrence.EndDate = &end
			}
			repo, q := &mockNotifRepoSend{}, &mockQueueSend{}
			service := newSendServiceForTest(users, defaultApps(), repo, q, nil)
			_, err := service.SendBulk(context.Background(), request)
			require.Error(t, err)
			require.True(t, notification.IsValidationError(err))
			require.Empty(t, repo.created)
			require.Empty(t, q.scheduled)
			require.Empty(t, q.batch)
		})
	}
}
