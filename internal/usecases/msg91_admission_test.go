package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
)

type msg91EntryDispatch struct {
	marked           bool
	suppliedEnvelope interface{}
}

func (d *msg91EntryDispatch) PrepareChannelDelivery(ctx context.Context, n *notification.Notification, _ *user.User) (*channelconnection.PreparedDelivery, error) {
	d.marked = channelconnection.IsMSG91Admission(ctx)
	d.suppliedEnvelope = n.Metadata["msg91_delivery"]
	return &channelconnection.PreparedDelivery{}, nil
}
func TestMSG91NotificationAdmissionDropsClientEnvelopeAndMarksNewSend(t *testing.T) {
	d := &msg91EntryDispatch{}
	s := &NotificationService{channelDelivery: d}
	n := &notification.Notification{AppID: "a", Channel: notification.ChannelSMS, Content: notification.Content{Body: "Hello"}, Metadata: map[string]interface{}{"msg91_delivery": map[string]interface{}{"ciphertext": "client-supplied"}, "note": "keep"}}
	require.NoError(t, s.prepareMessaging(context.Background(), n, &user.User{Phone: "+919876543210"}))
	require.True(t, d.marked, "new customer sends must enter explicit admission, unlike worker recovery")
	require.Nil(t, d.suppliedEnvelope, "client-controlled metadata cannot impersonate a server admission")
	require.Equal(t, "keep", n.Metadata["note"])
}
