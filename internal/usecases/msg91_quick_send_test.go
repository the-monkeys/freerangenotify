package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	"go.uber.org/zap"
)

type msg91QuickTemplates struct {
	*mockTemplateRepoQS
	creates int
}

func (r *msg91QuickTemplates) Create(_ context.Context, value *templateDomain.Template) error {
	r.creates++
	value.ID = "invented-inline-template"
	return nil
}

type msg91QuickUsers struct {
	*mockUserRepoQS
	creates int
}

func (r *msg91QuickUsers) Create(context.Context, *user.User) error { r.creates++; return nil }

func TestMSG91QuickInlineSMSKeepsDefaultBindingAndNeverPersistsTemplate(t *testing.T) {
	for _, tc := range []struct {
		name, subject string
		rejected      bool
	}{{"accepted", "Notice", false}, {"rejected", "Notice", true}, {"no subject", "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			templates := &msg91QuickTemplates{mockTemplateRepoQS: &mockTemplateRepoQS{}}
			users := &msg91QuickUsers{mockUserRepoQS: &mockUserRepoQS{users: map[string]*user.User{"recipient": {UserID: "recipient", AppID: "a", EnvironmentID: "development", Phone: "+919876543210"}}}}
			var captured notification.SendRequest
			refusal := &notification.AdmissionError{Message: "registered binding unavailable"}
			notifs := &mockNotifService{sendFn: func(_ context.Context, req notification.SendRequest) (*notification.Notification, error) {
				captured = req
				if err := req.Validate(); err != nil {
					return nil, err
				}
				if tc.rejected {
					return nil, refusal
				}
				return &notification.Notification{NotificationID: "accepted-a", Status: notification.StatusPending}, nil
			}}
			s := NewQuickSendService(notifs, users, templates, NewTemplateService(templates, zap.NewNop()), zap.NewNop())
			scheduled := time.Now().Add(time.Hour)
			result, err := s.Send(context.Background(), "a", &dto.QuickSendRequest{To: "recipient", Channel: "sms", EnvironmentID: "development", Subject: tc.subject, Body: "Hello Ada", Data: map[string]interface{}{"customer_name": "Ada"}, ScheduledAt: &scheduled})
			if tc.rejected {
				require.ErrorIs(t, err, refusal)
			} else {
				require.NoError(t, err)
				require.Equal(t, "accepted-a", result.NotificationID)
			}
			require.Zero(t, templates.creates, "a per-send ID cannot match a pre-registered MSG91 binding")
			require.Zero(t, users.creates)
			require.Empty(t, captured.TemplateID)
			require.Equal(t, "Hello Ada", captured.Body)
			title := tc.subject
			if title == "" {
				title = "SMS notification"
			}
			require.Equal(t, title, captured.Title)
			require.Equal(t, "development", captured.EnvironmentID)
			require.Equal(t, &scheduled, captured.ScheduledAt)
			require.Equal(t, "Ada", captured.Data["customer_name"])
		})
	}
}

type msg91QuickDefaultDispatch struct {
	config *channelconnection.MSG91ConnectionConfig
	bound  *channelconnection.MSG91Payload
}

func (d *msg91QuickDefaultDispatch) PrepareChannelDelivery(ctx context.Context, n *notification.Notification, u *user.User) (*channelconnection.PreparedDelivery, error) {
	if !channelconnection.IsMSG91Admission(ctx) {
		return nil, errors.New("missing new-send admission")
	}
	payload, err := d.config.Resolve(n, u, nil)
	d.bound = payload
	return &channelconnection.PreparedDelivery{}, err
}

func TestMSG91QuickInlineSMSRendersBeforeMatchingRegisteredDefault(t *testing.T) {
	d := &msg91QuickDefaultDispatch{config: &channelconnection.MSG91ConnectionConfig{Templates: []channelconnection.MSG91TemplateBinding{{Purpose: "sms", TemplateID: "registered-flow", Body: "Hello ##NAME##", Variables: map[string]string{"NAME": "customer_name"}}}}}
	d.config.Limits = channelconnection.DeliveryLimits{MessagesPerMinute: 2, UnitsPerMinute: 4, DailyUnits: 100, DailySpendMinor: 1000, CostMinorPerUnit: 10, Currency: "INR", MaxSegments: 2, RateReference: "https://example.test/local-rate", RateVerifiedAt: time.Now().UTC().Format(time.RFC3339)}
	require.NoError(t, d.config.Validate())
	s := &NotificationService{channelDelivery: d}
	n := &notification.Notification{NotificationID: "n", AppID: "a", UserID: "recipient", Channel: notification.ChannelSMS, Content: notification.Content{Title: "For {{customer_name}}", Body: "Hello {{.customer_name}}", Data: map[string]interface{}{"customer_name": "Ada"}}}
	require.NoError(t, s.prepareMessaging(context.Background(), n, &user.User{UserID: "recipient", AppID: "a", Phone: "+919876543210"}))
	require.Empty(t, n.TemplateID)
	require.Equal(t, "For Ada", n.Content.Title)
	require.Equal(t, "Hello Ada", n.Content.Body)
	require.NotNil(t, d.bound)
	require.Equal(t, "registered-flow", d.bound.TemplateID)
	require.Equal(t, map[string]string{"NAME": "Ada"}, d.bound.Variables)
}

func TestMSG91QuickRetiredInputRefusesBeforeRecipientCreation(t *testing.T) {
	for _, channel := range []string{"", "sms", "whatsapp"} {
		t.Run(channel, func(t *testing.T) {
			users := &msg91QuickUsers{mockUserRepoQS: &mockUserRepoQS{}}
			templates := &msg91QuickTemplates{mockTemplateRepoQS: &mockTemplateRepoQS{}}
			var sends int
			notifs := &mockNotifService{sendFn: func(context.Context, notification.SendRequest) (*notification.Notification, error) {
				sends++
				return &notification.Notification{}, nil
			}}
			s := NewQuickSendService(notifs, users, templates, NewTemplateService(templates, zap.NewNop()), zap.NewNop())
			_, err := s.Send(context.Background(), "a", &dto.QuickSendRequest{To: "new@example.test", Channel: channel, Data: map[string]interface{}{"content_sid": "historical-content", "content_variables": "{}"}})
			require.ErrorIs(t, err, channelconnection.ErrProviderRetired)
			require.True(t, notification.IsValidationError(err), "retirement is a safe client error")
			require.Zero(t, sends)
			require.Zero(t, users.creates)
			require.Zero(t, templates.creates)
		})
	}
}

func TestMSG91QuickMissingPhoneIsAClientErrorWithoutWrites(t *testing.T) {
	u := &user.User{UserID: "recipient", AppID: "app-1", Email: "owned@example.test"}
	notifs, records, _ := newServiceForTest(map[string]*user.User{u.UserID: u})
	queue := &recipientOwnershipQueue{}
	notifs.queue = queue
	templates := &msg91QuickTemplates{mockTemplateRepoQS: &mockTemplateRepoQS{}}
	s := NewQuickSendService(notifs, &mockUserRepoQS{users: map[string]*user.User{u.UserID: u}}, templates, NewTemplateService(templates, zap.NewNop()), zap.NewNop())
	var result *dto.QuickSendResponse
	var err error
	require.NotPanics(t, func() {
		result, err = s.Send(context.Background(), "app-1", &dto.QuickSendRequest{To: u.UserID, Channel: "sms", Body: "Hello"})
	})
	require.Error(t, err)
	require.True(t, notification.IsValidationError(err))
	require.Nil(t, result)
	require.Empty(t, records.created)
	require.Zero(t, queue.calls)
	require.Zero(t, templates.creates)
}

func TestMSG91QuickUnknownEmailCannotCreateAPhonelessSubscriber(t *testing.T) {
	users := &msg91QuickUsers{mockUserRepoQS: &mockUserRepoQS{}}
	templates := &msg91QuickTemplates{mockTemplateRepoQS: &mockTemplateRepoQS{}}
	var sends int
	notifs := &mockNotifService{sendFn: func(context.Context, notification.SendRequest) (*notification.Notification, error) {
		sends++
		return &notification.Notification{}, nil
	}}
	s := NewQuickSendService(notifs, users, templates, NewTemplateService(templates, zap.NewNop()), zap.NewNop())
	_, err := s.Send(context.Background(), "a", &dto.QuickSendRequest{To: "new@example.test", Channel: "sms", Body: "Hello"})
	require.Error(t, err)
	require.True(t, notification.IsValidationError(err))
	require.Zero(t, users.creates)
	require.Zero(t, templates.creates)
	require.Zero(t, sends)
}

func TestMSG91QuickNamedSMSKeepsItsRegisteredFRNIdentity(t *testing.T) {
	templates := &msg91QuickTemplates{mockTemplateRepoQS: &mockTemplateRepoQS{templates: map[string]*templateDomain.Template{"registered": {ID: "registered-frn", AppID: "a", Channel: "sms"}}}}
	users := &mockUserRepoQS{users: map[string]*user.User{"recipient": {UserID: "recipient", AppID: "a", Phone: "+919876543210"}}}
	var captured notification.SendRequest
	notifs := &mockNotifService{sendFn: func(_ context.Context, req notification.SendRequest) (*notification.Notification, error) {
		captured = req
		return &notification.Notification{}, nil
	}}
	s := NewQuickSendService(notifs, users, templates, NewTemplateService(templates, zap.NewNop()), zap.NewNop())
	_, err := s.Send(context.Background(), "a", &dto.QuickSendRequest{To: "recipient", Template: "registered", Channel: "sms", Subject: "Ignored override", Body: "Ignored inline body"})
	require.NoError(t, err)
	require.Equal(t, "registered-frn", captured.TemplateID)
	require.Empty(t, captured.Title)
	require.Empty(t, captured.Body)
	require.Zero(t, templates.creates)
}

func TestMSG91QuickDevelopmentCannotUseDefaultSubscriber(t *testing.T) {
	users := &msg91QuickUsers{mockUserRepoQS: &mockUserRepoQS{users: map[string]*user.User{"recipient": {UserID: "recipient", AppID: "a", Phone: "+919876543210"}}}}
	templates := &msg91QuickTemplates{mockTemplateRepoQS: &mockTemplateRepoQS{}}
	notifs := &mockNotifService{sendFn: func(context.Context, notification.SendRequest) (*notification.Notification, error) {
		t.Fatal("cross-environment delivery reached admission")
		return nil, nil
	}}
	svc := NewQuickSendService(notifs, users, templates, NewTemplateService(templates, zap.NewNop()), zap.NewNop())
	_, err := svc.Send(context.Background(), "a", &dto.QuickSendRequest{To: "recipient", Channel: "sms", EnvironmentID: "development", Body: "Hello Ada"})
	require.ErrorContains(t, err, "user not found")
	require.Zero(t, users.creates)
	require.Zero(t, templates.creates)
}
