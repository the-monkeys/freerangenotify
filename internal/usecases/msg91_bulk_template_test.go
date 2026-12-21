package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
)

func TestMSG91BulkAndBroadcastAcceptOwnedTemplateNameAndUUID(t *testing.T) {
	id := "00000000-0000-4000-8000-000000000003"
	for _, mode := range []string{"bulk", "broadcast"} {
		for _, ref := range []string{id, "registered-sms"} {
			t.Run(mode+"/"+ref, func(t *testing.T) {
				u := &user.User{UserID: "recipient", AppID: "app-1", Phone: "+919876543210"}
				s, records, _ := newServiceForTest(map[string]*user.User{u.UserID: u})
				s.userRepo = &scopedTemplateUsers{mockUserRepo: mockUserRepo{users: map[string]*user.User{u.UserID: u}}, rows: []*user.User{u}}
				tmpl := &templateDomain.Template{ID: id, AppID: "app-1", Name: "registered-sms", Channel: "sms", Subject: "Greeting", Body: "Hello {{.customer_name}}", Variables: []string{"customer_name"}}
				s.templateRepo = &scopedTemplateLookup{byID: tmpl, byName: tmpl}
				d := &msg91QuickDefaultDispatch{config: &channelconnection.MSG91ConnectionConfig{
					Templates: []channelconnection.MSG91TemplateBinding{{Purpose: "sms", FRNTemplateID: id, TemplateID: "registered-flow", Body: "Hello ##NAME##", Variables: map[string]string{"NAME": "customer_name"}}},
					Limits:    channelconnection.DeliveryLimits{MessagesPerMinute: 2, UnitsPerMinute: 4, DailyUnits: 100, DailySpendMinor: 1000, CostMinorPerUnit: 10, Currency: "INR", MaxSegments: 2, RateReference: "https://example.test/local-rate", RateVerifiedAt: time.Now().UTC().Format(time.RFC3339)},
				}}
				s.channelDelivery = d
				data := map[string]interface{}{"customer_name": "Ada"}
				if mode == "bulk" {
					result, err := s.SendBulk(context.Background(), notification.BulkSendRequest{AppID: "app-1", UserIDs: []string{u.UserID}, Channel: notification.ChannelSMS, Priority: notification.PriorityNormal, TemplateID: ref, Data: data})
					require.NoError(t, err)
					require.Len(t, result, 1)
				} else {
					result, err := s.Broadcast(context.Background(), notification.BroadcastRequest{AppID: "app-1", Channel: notification.ChannelSMS, Priority: notification.PriorityNormal, TemplateID: ref, Data: data})
					require.NoError(t, err)
					require.Equal(t, 1, result.Accepted)
				}
				require.Len(t, records.created, 1)
				require.Equal(t, id, records.created[0].TemplateID)
				require.Equal(t, "Hello Ada", records.created[0].Content.Body)
				require.NotNil(t, d.bound)
				require.Equal(t, "registered-flow", d.bound.TemplateID)
				require.Equal(t, map[string]string{"NAME": "Ada"}, d.bound.Variables)
			})
		}
	}
}
