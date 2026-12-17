package services

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/whatsapp"
)

func TestMSG91RetirementMetaNeverSubmitsTwilioFallback(t *testing.T) {
	s, _, meta, retired, cleanup := newServiceWithMockProviders(t)
	defer cleanup()
	tpl, err := s.Create(context.Background(), &whatsapp.RichTemplate{Name: "retirement_test", AppID: "app-1", Language: "en_US", Category: "MARKETING", Kind: whatsapp.KindCTAURL, Body: "Tap", Buttons: []whatsapp.Button{{Type: whatsapp.ButtonURL, Text: "Open", URL: "https://example.test"}}})
	require.NoError(t, err)
	require.Len(t, meta.all(), 1)
	require.Empty(t, retired.all())
	require.Nil(t, tpl.Providers.Twilio)
}

func TestMSG91RetirementTemplateCallbacksCannotRewriteHistory(t *testing.T) {
	s, repo, _, retired, cleanup := newServiceWithMockProviders(t)
	defer cleanup()
	tpl := &whatsapp.RichTemplate{ID: "old-template", AppID: "app-1", Providers: whatsapp.ProviderBindings{Twilio: &whatsapp.TwilioBinding{ContentSid: "HXcontent123", Status: "pending"}}}
	require.NoError(t, repo.Create(context.Background(), tpl))
	before, _ := json.Marshal(tpl)
	err := s.ApplyTwilioStatus(context.Background(), "HXcontent123", "approved", "")
	require.ErrorContains(t, err, "provider_retired")
	after, _ := json.Marshal(tpl)
	require.Equal(t, string(before), string(after))
	require.Empty(t, retired.all())
}

func TestMSG91RetirementRecurrenceKeepsProviderBindingAndUsesCurrentLimits(t *testing.T) {
	s, parent, u := msg91AdmissionFixture()
	_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), parent, u)
	require.NoError(t, err)
	before, _ := json.Marshal(parent)
	child := *parent
	child.NotificationID = "next-occurrence"
	child.Metadata = nil
	s.Connections.System[notification.ChannelSMS].MSG91.Limits.MessagesPerMinute = 1
	d, err := s.PrepareRecurringChannelDelivery(context.Background(), parent, &child, u)
	require.NoError(t, err)
	require.Equal(t, int64(1), d.Snapshot.MSG91.Limits.MessagesPerMinute)
	require.Equal(t, "next-occurrence", d.MSG91.NotificationID)
	s.Connections.System[notification.ChannelSMS].MSG91.Templates[0].TemplateID = "changed-template"
	child.NotificationID = "changed-occurrence"
	child.Metadata = nil
	_, err = s.PrepareRecurringChannelDelivery(context.Background(), parent, &child, u)
	require.Error(t, err, "recurrence cannot redirect to another provider template")
	after, _ := json.Marshal(parent)
	require.Equal(t, string(before), string(after))
}

func legacySMSFixture(field string) *application.SMSAppConfig {
	c := &application.SMSAppConfig{}
	switch field {
	case "account":
		c.AccountSID = "old-account"
	case "token":
		c.AuthToken = "old-secret"
	case "sender":
		c.FromNumber = "+12345678901"
	}
	return c
}

func TestMSG91RetirementHistoricalSMSConnectionRemainsReadable(t *testing.T) {
	s := connectionTestService()
	s.Apps.(*connectionApps).app.Settings.SMS = &application.SMSAppConfig{AccountSID: "historical-account", AuthToken: "historical-secret", FromNumber: "+12345678901"}
	before, _ := json.Marshal(s.Apps.(*connectionApps).app)
	snap, err := s.LegacySnapshot(context.Background(), "a", "default", notification.ChannelSMS)
	require.NoError(t, err)
	require.Equal(t, "twilio", snap.Provider)
	raw, _ := json.Marshal(snap)
	require.NotContains(t, string(raw), "historical-secret")
	after, _ := json.Marshal(s.Apps.(*connectionApps).app)
	require.Equal(t, string(before), string(after))
}

func TestMSG91RetirementExplicitSetupCannotBorrowAnotherProvidersSender(t *testing.T) {
	s := connectionTestService()
	s.System = map[notification.Channel]*channelconnection.Snapshot{notification.ChannelSMS: {Provider: "vonage", AccountID: "old-account", SenderID: "OLD-SENDER", Credentials: map[string]string{"api_secret": "old-secret"}}}
	id := channelconnection.ID("a", "default", notification.ChannelSMS)
	_, err := s.UpdateConnection(context.Background(), id, 0, channelconnection.Patch{AppID: "a", Channel: notification.ChannelSMS, Provider: textPointer("msg91"), CredentialSource: textPointer("byoc"), MSG91: msg91ConnectionFixture().MSG91, Secrets: map[string]string{"authkey": "new-customer-key"}})
	require.ErrorContains(t, err, "sender")
	_, err = s.Repo.Get(context.Background(), id)
	require.ErrorIs(t, err, channelconnection.ErrNotFound)
}

func TestMSG91RetirementRejectsStoredTwilioBeforeCredentialResolution(t *testing.T) {
	for _, ch := range []notification.Channel{notification.ChannelSMS, notification.ChannelWhatsApp} {
		for _, revision := range []int64{0, 7} {
			s, n, u := msg91AdmissionFixture()
			n.Channel = ch
			n.Metadata = map[string]interface{}{channelconnection.DeliveryMetadataKey: &channelconnection.Snapshot{AppID: n.AppID, Channel: ch, Provider: "twilio", Revision: revision, AccountID: "old-account", CredentialSource: "byoc"}}
			before, _ := json.Marshal(n)
			_, err := s.PrepareChannelDelivery(context.Background(), n, u)
			require.ErrorContains(t, err, "provider_retired")
			after, _ := json.Marshal(n)
			require.Equal(t, string(before), string(after))
		}
	}
}

func TestMSG91RetirementCannotReAdmitUnsnapshottedLegacyMessages(t *testing.T) {
	for _, ch := range []notification.Channel{notification.ChannelSMS, notification.ChannelWhatsApp} {
		s, n, u := msg91AdmissionFixture()
		n.Channel = ch
		// A missing admission must reject before looking at today's defaults.
		s.Connections.System[ch] = &channelconnection.Snapshot{Provider: "meta", AccountID: "new-account", SenderID: "new-sender", Credentials: map[string]string{"access_token": "new-secret"}}
		before, _ := json.Marshal(n)
		_, err := s.PrepareChannelDelivery(context.Background(), n, u)
		require.ErrorContains(t, err, "reconciliation_required")
		after, _ := json.Marshal(n)
		require.Equal(t, string(before), string(after))
	}
}

func TestMSG91RetirementLegacySMSCredentialsCannotBorrowNewDefault(t *testing.T) {
	for _, field := range []string{"account", "token", "sender"} {
		s, n, u := msg91AdmissionFixture()
		app := s.Connections.Apps.(*connectionApps).app
		app.Settings.SMS = legacySMSFixture(field)
		before, _ := json.Marshal(app)
		_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
		require.ErrorContains(t, err, "provider_retired", field)
		after, _ := json.Marshal(app)
		require.Equal(t, string(before), string(after))
		require.False(t, strings.Contains(string(after), "fixture-authkey"))
	}
}
