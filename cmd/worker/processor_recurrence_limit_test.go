package main

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
)

func TestRecurrenceMaximumOccurrencesIncludesInitialDelivery(t *testing.T) {
	for _, limit := range []int{1, 2, 5} {
		t.Run(string(rune('0'+limit)), func(t *testing.T) {
			repo := newStubNotifRepo()
			q := &stubQueue{}
			processor := newProcessorForTest(repo, q, nil, nil, nil, nil)
			at := time.Date(2030, time.January, 15, 12, 0, 0, 0, time.UTC)
			original := &notification.Notification{NotificationID: "first", AppID: "app-1", UserID: "user-1", Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, Status: notification.StatusSent, Content: notification.Content{Title: "Local recurrence fixture", Body: "Local only"}, ScheduledAt: &at, Recurrence: &notification.Recurrence{CronExpression: "@hourly", Count: limit}}
			current := original
			occurrences := 1
			for attempts := 0; attempts < limit+2; attempts++ {
				before := len(repo.created)
				processor.handleRecurrence(context.Background(), current, "")
				if len(repo.created) == before {
					break
				}
				require.Len(t, repo.created, before+1)
				current = repo.created[len(repo.created)-1]
				occurrences++
			}
			require.Equal(t, limit, occurrences, "maximum occurrences includes the already-delivered initial notification")
			require.Len(t, q.scheduled, limit-1)
			require.Zero(t, original.Recurrence.CurrentCount, "scheduling a child must not alter the parent's counter")
		})
	}
}

func TestRecurrenceUnlimitedAndEndDateRemainSupported(t *testing.T) {
	for _, bounded := range []bool{false, true} {
		t.Run(map[bool]string{false: "unlimited", true: "end-date"}[bounded], func(t *testing.T) {
			repo := newStubNotifRepo()
			q := &stubQueue{}
			processor := newProcessorForTest(repo, q, nil, nil, nil, nil)
			at := time.Date(2030, time.January, 15, 12, 0, 0, 0, time.UTC)
			rule := &notification.Recurrence{CronExpression: "@hourly"}
			if bounded {
				end := at.Add(90 * time.Minute)
				rule.EndDate = &end
			}
			current := &notification.Notification{AppID: "app-1", UserID: "user-1", Channel: notification.ChannelEmail, Content: notification.Content{Title: "Local recurrence fixture", Body: "Local only"}, ScheduledAt: &at, Recurrence: rule}
			for attempt := 0; attempt < 3; attempt++ {
				before := len(repo.created)
				processor.handleRecurrence(context.Background(), current, "")
				if len(repo.created) == before {
					break
				}
				current = repo.created[len(repo.created)-1]
			}
			if bounded {
				require.Len(t, repo.created, 1)
			} else {
				require.Len(t, repo.created, 3)
			}
		})
	}
}
