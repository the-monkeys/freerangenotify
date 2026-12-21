package dto

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
)

func TestMSG91OTPHistoryResponseRedactsCodeWithoutRewritingStoredContent(t *testing.T) {
	n := &notification.Notification{Channel: notification.ChannelSMS, Content: notification.Content{Title: "Code 987654321", Body: "Your code is 987654321", Data: map[string]interface{}{"code": "987654321", "nested": map[string]interface{}{"url": "https://example.test/987654321"}}}, Metadata: map[string]interface{}{"otp_request_id": "otp-a", "otp_operation_id": "op-a"}}
	out := FromNotification(n)
	raw, err := json.Marshal(out)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "987654321")
	require.Equal(t, "Your code is 987654321", n.Content.Body)
	require.Equal(t, "987654321", n.Content.Data["code"])
}
