package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
)

type scopedTemplateLookup struct {
	templateDomain.Repository
	byID, byName *templateDomain.Template
}

func (r *scopedTemplateLookup) GetByID(context.Context, string) (*templateDomain.Template, error) {
	return r.byID, nil
}
func (r *scopedTemplateLookup) GetByAppAndName(context.Context, string, string, string) (*templateDomain.Template, error) {
	if r.byName == nil {
		return nil, notification.ErrTemplateNotFound
	}
	return r.byName, nil
}

type scopedTemplateUsers struct {
	mockUserRepo
	rows []*user.User
}

func (r *scopedTemplateUsers) List(context.Context, user.UserFilter) ([]*user.User, error) {
	return r.rows, nil
}

func TestNotificationTemplateOwnershipRefusesForeignContentAcrossSendModes(t *testing.T) {
	for _, mode := range []string{"single", "bulk", "broadcast"} {
		t.Run(mode, func(t *testing.T) {
			u := &user.User{UserID: "recipient", AppID: "app-1", Email: "owned@example.test"}
			s, records, _ := newServiceForTest(map[string]*user.User{u.UserID: u})
			queue := &recipientOwnershipQueue{}
			s.queue = queue
			s.userRepo = &scopedTemplateUsers{mockUserRepo: mockUserRepo{users: map[string]*user.User{u.UserID: u}}, rows: []*user.User{u}}
			id := "00000000-0000-4000-8000-000000000002"
			s.templateRepo = &scopedTemplateLookup{byID: &templateDomain.Template{ID: id, AppID: "foreign-app", Subject: "Private subject", Body: "private-template-content", Channel: "email"}}
			switch mode {
			case "single":
				result, err := s.Send(context.Background(), notification.SendRequest{AppID: "app-1", UserID: u.UserID, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, TemplateID: id})
				require.ErrorIs(t, err, notification.ErrTemplateNotFound)
				require.Nil(t, result)
			case "bulk":
				result, err := s.SendBulk(context.Background(), notification.BulkSendRequest{AppID: "app-1", UserIDs: []string{u.UserID}, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, TemplateID: id})
				require.ErrorIs(t, err, notification.ErrTemplateNotFound)
				require.Empty(t, result)
			case "broadcast":
				result, err := s.Broadcast(context.Background(), notification.BroadcastRequest{AppID: "app-1", Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, TemplateID: id})
				require.ErrorIs(t, err, notification.ErrTemplateNotFound)
				if result != nil {
					require.Zero(t, result.Accepted)
					require.Empty(t, result.Notifications)
				}
			}
			require.Empty(t, records.created)
			require.Zero(t, queue.calls)
		})
	}
}

func TestNotificationTemplateOwnershipResolverKeepsOwnedRowsAndRejectsForeignOrNil(t *testing.T) {
	id := "00000000-0000-4000-8000-000000000002"
	for _, ref := range []string{id, "shared-name"} {
		for _, owner := range []string{"app-1", "foreign-app", ""} {
			t.Run(ref+"/"+owner, func(t *testing.T) {
				var row *templateDomain.Template
				if owner != "" {
					row = &templateDomain.Template{ID: id, AppID: owner, Name: "shared-name"}
				}
				s := &NotificationService{templateRepo: &scopedTemplateLookup{byID: row, byName: row}}
				result, err := s.resolveTemplate(context.Background(), "app-1", ref)
				if owner == "app-1" {
					require.NoError(t, err)
					require.Equal(t, row, result)
				} else {
					require.ErrorIs(t, err, notification.ErrTemplateNotFound)
					require.Nil(t, result)
				}
			})
		}
	}
}

func TestNotificationTemplateOwnershipAllowsOwnedContentAcrossSendModes(t *testing.T) {
	for _, mode := range []string{"single", "bulk", "broadcast"} {
		t.Run(mode, func(t *testing.T) {
			u := &user.User{UserID: "recipient", AppID: "app-1", Email: "owned@example.test"}
			s, records, _ := newServiceForTest(map[string]*user.User{u.UserID: u})
			q := &recipientOwnershipQueue{}
			s.queue = q
			s.userRepo = &scopedTemplateUsers{mockUserRepo: mockUserRepo{users: map[string]*user.User{u.UserID: u}}, rows: []*user.User{u}}
			id := "00000000-0000-4000-8000-000000000002"
			s.templateRepo = &scopedTemplateLookup{byID: &templateDomain.Template{ID: id, AppID: u.AppID, Subject: "Owned subject", Body: "Owned content", Channel: "email"}}
			switch mode {
			case "single":
				result, err := s.Send(context.Background(), notification.SendRequest{AppID: u.AppID, UserID: u.UserID, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, TemplateID: id})
				require.NoError(t, err)
				require.NotNil(t, result)
			case "bulk":
				result, err := s.SendBulk(context.Background(), notification.BulkSendRequest{AppID: u.AppID, UserIDs: []string{u.UserID}, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, TemplateID: id})
				require.NoError(t, err)
				require.Len(t, result, 1)
			case "broadcast":
				result, err := s.Broadcast(context.Background(), notification.BroadcastRequest{AppID: u.AppID, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, TemplateID: id})
				require.NoError(t, err)
				require.Equal(t, 1, result.Accepted)
			}
			require.Len(t, records.created, 1)
			require.Equal(t, 1, q.calls)
		})
	}
}

func TestNotificationTemplateOwnershipBulkRequiresSelectedTemplateButKeepsInlineSends(t *testing.T) {
	u := &user.User{UserID: "recipient", AppID: "app-1", Email: "owned@example.test"}
	s, records, _ := newServiceForTest(map[string]*user.User{u.UserID: u})
	q := &recipientOwnershipQueue{}
	s.queue = q
	s.templateRepo = &scopedTemplateLookup{}
	req := notification.BulkSendRequest{AppID: u.AppID, UserIDs: []string{u.UserID}, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, TemplateID: "00000000-0000-4000-8000-000000000002", Title: "Inline title", Body: "Inline body"}
	result, err := s.SendBulk(context.Background(), req)
	require.ErrorIs(t, err, notification.ErrTemplateNotFound)
	require.Empty(t, result)
	require.Empty(t, records.created)
	require.Zero(t, q.calls)
	req.TemplateID = ""
	result, err = s.SendBulk(context.Background(), req)
	require.NoError(t, err)
	require.Len(t, result, 1)
	require.Equal(t, "Inline body", result[0].Content.Body)
	require.Len(t, records.created, 1)
	require.Equal(t, 1, q.calls)
}
