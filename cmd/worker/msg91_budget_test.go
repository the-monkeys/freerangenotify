package main

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/billing"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/license"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/secrets"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	"go.uber.org/zap"
)

type msg91NoStoredConnection struct{ channelconnection.Repository }

func (msg91NoStoredConnection) Get(context.Context, string) (*channelconnection.Connection, error) {
	return nil, channelconnection.ErrNotFound
}

func TestMSG91BudgetWaitHappensBeforeWalletReservation(t *testing.T) {
	repo := newStubNotifRepo()
	q := &stubQueue{}
	u := makeUser()
	u.Phone = "+919876543210"
	n := &notification.Notification{NotificationID: "msg91-preflight", AppID: "app-1", EnvironmentID: "default", UserID: u.UserID, Channel: notification.ChannelSMS, Status: notification.StatusQueued, Content: notification.Content{Body: "Hello Ada"}}
	repo.notifications[n.NotificationID] = n
	p := newProcessorForTest(repo, q, map[string]*user.User{u.UserID: u}, map[string]*application.Application{"app-1": makeApp()}, nil, nil)
	codec, err := secrets.NewConnectionCodec("fixture:" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))
	require.NoError(t, err)
	cfg := &channelconnection.MSG91ConnectionConfig{Templates: []channelconnection.MSG91TemplateBinding{{Purpose: "sms", TemplateID: "flow-a", Body: "Hello Ada"}}, Limits: channelconnection.DeliveryLimits{MessagesPerMinute: 2, UnitsPerMinute: 3, DailyUnits: 100, DailySpendMinor: 1000, CostMinorPerUnit: 10, Currency: "INR", MaxSegments: 2, RateReference: "https://example.test/rate", RateVerifiedAt: "2026-01-01T00:00:00Z"}}
	system := &channelconnection.Snapshot{Provider: "msg91", AccountID: channelconnection.MSG91AccountID("fixture-key"), SenderID: "FRNAPP", MSG91: cfg, Credentials: map[string]string{"authkey": "fixture-key"}}
	p.channelDispatch = &services.ChannelDispatchService{Connections: &services.ChannelConnectionService{Repo: msg91NoStoredConnection{}, Apps: p.appRepo, Codec: codec, System: map[notification.Channel]*channelconnection.Snapshot{notification.ChannelSMS: system}}, Budget: &services.ChannelDeliveryBudget{}, VerifySystemOwner: func(context.Context, string) error { return nil }}
	_, err = p.channelDispatch.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
	require.NoError(t, err)
	balance := &reviewBalance{deliveryTestBalanceRepo: deliveryTestBalanceRepo{balance: &billing.CreditBalance{ID: "sub", TenantID: "app-1", CreditsTotal: 100, CreditsRemaining: 100}}}
	p.creditService = services.NewCreditService(balance, &deliveryTestLedger{}, &deliveryTestSubscriptionRepo{sub: &license.Subscription{Plan: "standard", Metadata: map[string]interface{}{"billing_model": "credits"}}}, nil, nil, nil, nil, zap.NewNop(), true)
	p.processNotification(context.Background(), makeQueueItem(n.NotificationID), zap.NewNop())
	require.Zero(t, balance.reserves, "budget store outage cannot create a wallet hold")
	require.Equal(t, notification.StatusQueued, n.Status)
	require.NotEqual(t, "unknown", n.Metadata["delivery_attempt_state"])
	require.Len(t, q.scheduled, 1)
}

func TestMSG91UnsentBudgetDeferralReleasesHoldAndCanResume(t *testing.T) {
	repo := newStubNotifRepo()
	q := &stubQueue{}
	n := &notification.Notification{NotificationID: "budget-wait", AppID: "app-1", Channel: notification.ChannelSMS, Status: notification.StatusProcessing, RetryCount: 2}
	repo.notifications[n.NotificationID] = n
	p := newProcessorForTest(repo, q, nil, nil, nil, nil)
	balance := &reviewBalance{deliveryTestBalanceRepo: deliveryTestBalanceRepo{balance: &billing.CreditBalance{ID: "sub", TenantID: "app-1", CreditsTotal: 100, CreditsRemaining: 100}}}
	p.creditService = services.NewCreditService(balance, &deliveryTestLedger{}, &deliveryTestSubscriptionRepo{sub: &license.Subscription{Plan: "standard", Metadata: map[string]interface{}{"billing_model": "credits"}}}, nil, nil, nil, nil, zap.NewNop(), true)
	reservation, err := p.creditService.ReserveForNotification(context.Background(), "app-1", "app-1", n.NotificationID, "sms")
	require.NoError(t, err)
	n.Metadata = map[string]interface{}{"reservation_id": reservation.ID, "delivery_attempt_state": "dispatching"}
	p.deferUnsentChannelBudget(context.Background(), n, makeQueueItem(n.NotificationID), reservation, &services.DeliveryBudgetDeferredError{Reason: "sender budget store unavailable", RetryAfter: time.Minute})
	require.Equal(t, 1, balance.releases)
	require.Zero(t, balance.commits)
	require.Equal(t, notification.StatusQueued, n.Status)
	require.Equal(t, 2, n.RetryCount)
	require.Equal(t, "failed", n.Metadata["delivery_attempt_state"], "a proven unsent attempt must not retain an uncertain dispatch claim")
	require.Equal(t, reservation.ID, n.Metadata["reservation_id"], "retain the financial evidence")
	require.Len(t, q.scheduled, 1)
}
