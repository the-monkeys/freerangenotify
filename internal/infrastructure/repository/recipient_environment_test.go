package repository

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"testing"
)

func TestRecipientEnvironmentQuery(t *testing.T) {
	const dev = "7825e715-9c18-4985-a9dc-d53cdbab4160"
	for _, id := range []string{"", "default", dev} {
		for _, query := range []map[string]any{
			(&UserRepository{}).buildUserQuery(user.UserFilter{AppID: "cedar", EnvironmentID: id}),
			(&NotificationRepository{}).buildNotificationQuery(&notification.NotificationFilter{AppID: "cedar", EnvironmentID: id}),
		} {
			b, err := json.Marshal(query)
			require.NoError(t, err)
			require.Contains(t, string(b), `"app_id":"cedar"`)
			if id == dev {
				require.Contains(t, string(b), `"environment_id.keyword":"`+id+`"`)
				require.Contains(t, string(b), `"environment_id":"`+id+`"`)
				require.NotContains(t, string(b), `"default"`)
			} else {
				require.Contains(t, string(b), `"environment_id":"default"`)
				require.Contains(t, string(b), `"must_not":[{"exists":{"field":"environment_id"}}]`)
			}
		}
	}
}
