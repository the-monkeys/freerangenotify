package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
)

func TestBulkRepeatJSONSurvivesDTOConversion(t *testing.T) {
	var request BulkSendNotificationRequest
	err := json.Unmarshal([]byte(`{"user_ids":["a","b"],"channel":"email","priority":"normal","title":"Local","body":"Fixture","scheduled_at":"2030-01-15T06:30:00Z","recurrence":{"cron_expression":"0 9 * * 1","count":2,"end_date":"2030-02-15T06:30:00Z"}}`), &request)
	require.NoError(t, err)
	domain := request.ToBulkSendRequest("owned-app")
	require.NotNil(t, domain.Recurrence, "Bulk Repeat must survive the JSON/DTO boundary")
	require.Equal(t, "0 9 * * 1", domain.Recurrence.CronExpression)
	require.Equal(t, 2, domain.Recurrence.Count)
	require.Zero(t, domain.Recurrence.CurrentCount)
	require.Equal(t, time.Date(2030, time.February, 15, 6, 30, 0, 0, time.UTC), *domain.Recurrence.EndDate)
	require.Equal(t, "owned-app", domain.AppID)
	require.Equal(t, []string{"a", "b"}, domain.UserIDs)
}

func TestBulkRepeatAbsentOrNullPreservesOneTimeRequests(t *testing.T) {
	for _, body := range []string{
		`{"user_ids":["a"],"channel":"email","priority":"normal","title":"Local","body":"Fixture"}`,
		`{"user_ids":["a"],"channel":"email","priority":"normal","title":"Local","body":"Fixture","recurrence":null}`,
	} {
		var request BulkSendNotificationRequest
		require.NoError(t, json.Unmarshal([]byte(body), &request))
		require.Nil(t, request.ToBulkSendRequest("owned-app").Recurrence)
	}
}

func TestBulkRepeatResponseRetainsPersistedRule(t *testing.T) {
	end := time.Date(2030, time.February, 15, 6, 30, 0, 0, time.UTC)
	rule := &notification.Recurrence{CronExpression: "0 9 * * 1", Count: 2, CurrentCount: 1, EndDate: &end}
	body, err := json.Marshal(FromNotification(&notification.Notification{Recurrence: rule}))
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body, &fields))
	require.Contains(t, fields, "recurrence", "history reload must retain the saved Repeat rule")
	var stored notification.Recurrence
	require.NoError(t, json.Unmarshal(fields["recurrence"], &stored))
	require.Equal(t, *rule, stored)
	plain, err := json.Marshal(FromNotification(&notification.Notification{}))
	require.NoError(t, err)
	require.NotContains(t, string(plain), `"recurrence"`, "one-time responses retain their old omitted-field shape")
}
