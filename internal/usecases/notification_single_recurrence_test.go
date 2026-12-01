package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
)

func TestSingleRepeatInvalidRulesNeverFallBackToDelivery(t *testing.T) {
	for _, name := range []string{"bad-cron-with-start", "bad-cron-without-start", "timezone-prefix-with-start", "timezone-prefix-without-start", "negative-count", "start-after-end", "no-future-first", "impossible-calendar-with-start"} {
		t.Run(name, func(t *testing.T) {
			future := time.Now().Add(2 * time.Hour)
			request := notification.SendRequest{AppID: "app-1", UserID: "user-1", Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, Title: "Local Repeat validation", Body: "Do not deliver invalid recurrence", ScheduledAt: &future, Recurrence: &notification.Recurrence{CronExpression: "@hourly", Count: 2}}
			switch name {
			case "bad-cron-with-start":
				request.Recurrence.CronExpression = "invalid"
			case "bad-cron-without-start":
				request.Recurrence.CronExpression, request.ScheduledAt = "invalid", nil
			case "timezone-prefix-with-start":
				request.Recurrence.CronExpression = "TZ=UTC"
			case "timezone-prefix-without-start":
				request.Recurrence.CronExpression, request.ScheduledAt = "CRON_TZ=Asia/Kolkata", nil
			case "negative-count":
				request.Recurrence.Count = -1
			case "impossible-calendar-with-start":
				request.Recurrence.CronExpression = "0 0 31 2 *"
			case "start-after-end":
				end := future.Add(-time.Hour)
				request.Recurrence.EndDate = &end
			case "no-future-first":
				request.ScheduledAt = nil
				end := time.Now().Add(-time.Hour)
				request.Recurrence.EndDate = &end
			}
			repo, q := &mockNotifRepoSend{}, &mockQueueSend{}
			service := newSendServiceForTest(defaultUsers(), defaultApps(), repo, q, nil)
			_, err := service.Send(context.Background(), request)
			require.Error(t, err, "an invalid rule must reject instead of persisting a one-time or unbounded send")
			require.True(t, notification.IsValidationError(err))
			require.Empty(t, repo.created)
			require.Empty(t, q.batch)
			require.Empty(t, q.scheduled)
		})
	}
}

func TestSingleRepeatExplicitFirstBeforeEndStillSchedules(t *testing.T) {
	repo, q := &mockNotifRepoSend{}, &mockQueueSend{}
	service := newSendServiceForTest(defaultUsers(), defaultApps(), repo, q, nil)
	first := time.Now().Add(2 * time.Hour)
	end := first.Add(time.Hour)
	result, err := service.Send(context.Background(), notification.SendRequest{AppID: "app-1", UserID: "user-1", Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, Title: "Local Repeat fixture", Body: "Explicit first precedes end", ScheduledAt: &first, Recurrence: &notification.Recurrence{CronExpression: "@every 24h", Count: 2, EndDate: &end}})
	require.NoError(t, err)
	require.Equal(t, &first, result.ScheduledAt)
	require.Len(t, repo.created, 1)
	require.Len(t, q.scheduled, 1)
	require.Empty(t, q.batch)
}

func TestSingleRepeatCountOneStillSchedulesItsFirstOccurrence(t *testing.T) {
	repo, q := &mockNotifRepoSend{}, &mockQueueSend{}
	service := newSendServiceForTest(defaultUsers(), defaultApps(), repo, q, nil)
	before := time.Now()
	rule := &notification.Recurrence{CronExpression: "@hourly", Count: 1}
	result, err := service.Send(context.Background(), notification.SendRequest{AppID: "app-1", UserID: "user-1", Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, Title: "Local Repeat fixture", Body: "One scheduled occurrence", Recurrence: rule})
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.ScheduledAt)
	require.True(t, result.ScheduledAt.After(before))
	require.Equal(t, notification.StatusPending, result.Status)
	require.Len(t, repo.created, 1)
	require.Len(t, q.scheduled, 1)
	require.Empty(t, q.batch)
	require.Zero(t, rule.CurrentCount)
}
