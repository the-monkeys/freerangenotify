package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/billing"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
)

func msg91ConnectionFixture() *channelconnection.Snapshot {
	return &channelconnection.Snapshot{ConnectionID: channelconnection.ID("a", "default", notification.ChannelSMS), AppID: "a", EnvironmentID: "default", Channel: notification.ChannelSMS, Provider: "msg91", AccountID: channelconnection.MSG91AccountID("fixture-authkey"), SenderID: "FRNAPP", CredentialSource: "system", Credentials: map[string]string{"authkey": "fixture-authkey"}, MSG91: &channelconnection.MSG91ConnectionConfig{
		Templates: []channelconnection.MSG91TemplateBinding{
			{Purpose: "sms", FRNTemplateID: "template-a", TemplateID: "flow-template-a", Body: "Hello ##NAME##", Variables: map[string]string{"NAME": "name"}},
			{Purpose: "otp", TemplateID: "otp-template-a", Body: "Your code is ##OTP##"},
		}, Limits: domesticFixture().Exotel.Limits,
	}}
}

func msg91AdmissionFixture() (*ChannelDispatchService, *notification.Notification, *user.User) {
	c := connectionTestService()
	c.System = map[notification.Channel]*channelconnection.Snapshot{notification.ChannelSMS: msg91ConnectionFixture()}
	s := &ChannelDispatchService{Connections: c, VerifySystemOwner: func(context.Context, string) error { return nil }}
	n := &notification.Notification{AppID: "a", EnvironmentID: "default", NotificationID: "message-a", Channel: notification.ChannelSMS, TemplateID: "template-a", Content: notification.Content{Body: "Hello Ada", Data: map[string]interface{}{"name": "Ada"}}}
	return s, n, &user.User{UserID: "recipient-a", AppID: "a", Phone: "+919876543210"}
}

func TestMSG91RegisteredBindingResolvesExactProviderValues(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	cfg := s.Connections.System[notification.ChannelSMS].MSG91
	p, err := cfg.Resolve(n, u, nil)
	require.NoError(t, err)
	require.Equal(t, "flow-template-a", p.TemplateID)
	require.Equal(t, map[string]string{"NAME": "Ada"}, p.Variables)
	require.Equal(t, "Hello Ada", p.Body)
	n.Content.Data["name"] = "Another"
	require.Equal(t, "Ada", p.Variables["NAME"], "resolved values must not share the mutable request map")
	_, err = cfg.Resolve(n, u, nil)
	require.Error(t, err, "mismatching rendered text must not be priced as another provider template")
	n.TemplateID = "unbound-template"
	_, err = cfg.Resolve(n, u, nil)
	require.Error(t, err)
}

func TestMSG91ConnectionRejectsReservedProviderVariables(t *testing.T) {
	for _, variable := range []string{"mobile", "MOBILES", "authkey", "template_id", "otp", "otp_length", "otp_expiry"} {
		cfg := msg91ConnectionFixture().MSG91
		cfg.Templates[0].Body = "Hello ##" + variable + "##"
		cfg.Templates[0].Variables = map[string]string{variable: "name"}
		require.Error(t, cfg.Validate(), variable)
	}
}

func TestMSG91TransportPurposeComesFromPrivateOTPProof(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	cfg := s.Connections.System[notification.ChannelSMS].MSG91
	n.TemplateID = ""
	n.Content.Body = "Your code is 987654321"
	n.Content.Data = map[string]interface{}{"code": "987654321", "msg91_purpose": "otp"}
	n.Metadata = map[string]interface{}{"otp_request_id": "forged"}
	_, err := cfg.Resolve(n, u, nil)
	require.Error(t, err, "public fields cannot select the private OTP transport")
	p, err := cfg.Resolve(n, u, &channelconnection.MSG91OTPProof{Code: "987654321", ExpiresAt: time.Now().Add(5 * time.Minute)})
	require.NoError(t, err)
	require.Equal(t, "otp", p.Purpose)
	require.Equal(t, "otp-template-a", p.TemplateID)
	require.Equal(t, "987654321", p.OTP)
	_, err = cfg.Resolve(n, u, &channelconnection.MSG91OTPProof{Code: "987654321", ExpiresAt: time.Now().Add(-time.Second)})
	require.Error(t, err)
}

func TestMSG91SealedDeliveryBindsIdentitiesAndRedactsOTP(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	snap := s.Connections.System[notification.ChannelSMS]
	n.TemplateID = ""
	n.Content.Body = "Your code is 987654321"
	n.Content.Data = map[string]interface{}{"code": "987654321", "url": "https://example.test/987654321"}
	p, err := snap.MSG91.Resolve(n, u, &channelconnection.MSG91OTPProof{Code: "987654321", ExpiresAt: time.Now().Add(5 * time.Minute)})
	require.NoError(t, err)
	require.NoError(t, s.SealMSG91Delivery(n, snap, p))
	raw, err := json.Marshal(n)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "987654321")
	require.NotContains(t, string(raw), "fixture-authkey")
	require.Empty(t, n.Content.Data)
	opened, err := s.OpenMSG91Delivery(n, snap)
	require.NoError(t, err)
	require.Equal(t, "987654321", opened.OTP)
	for _, tc := range []struct {
		name   string
		change func(*notification.Notification, *channelconnection.Snapshot)
	}{
		{"app", func(n *notification.Notification, _ *channelconnection.Snapshot) { n.AppID = "other" }},
		{"delivery environment", func(n *notification.Notification, _ *channelconnection.Snapshot) { n.EnvironmentID = "other" }},
		{"notification", func(n *notification.Notification, _ *channelconnection.Snapshot) { n.NotificationID = "other" }},
		{"connection", func(_ *notification.Notification, c *channelconnection.Snapshot) { c.ConnectionID = "other" }},
		{"revision", func(_ *notification.Notification, c *channelconnection.Snapshot) { c.Revision++ }},
		{"provider", func(_ *notification.Notification, c *channelconnection.Snapshot) { c.Provider = "other" }},
		{"account", func(_ *notification.Notification, c *channelconnection.Snapshot) { c.AccountID = "other" }},
		{"sender", func(_ *notification.Notification, c *channelconnection.Snapshot) { c.SenderID = "OTHER" }},
		{"credential source", func(_ *notification.Notification, c *channelconnection.Snapshot) { c.CredentialSource = "byoc" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var copy notification.Notification
			require.NoError(t, json.Unmarshal(raw, &copy))
			snapCopy := *snap
			tc.change(&copy, &snapCopy)
			out, err := s.OpenMSG91Delivery(&copy, &snapCopy)
			require.Error(t, err)
			require.Nil(t, out)
			require.NotContains(t, err.Error(), "987654321")
		})
	}
}

func TestMSG91SealingRejectsUnencodablePublicAdmission(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	snap := s.Connections.System[notification.ChannelSMS]
	p, err := snap.MSG91.Resolve(n, u, nil)
	require.NoError(t, err)
	n.Content.Data["unsupported"] = make(chan int)
	require.Error(t, s.SealMSG91Delivery(n, snap, p), "an encoding failure cannot collapse authenticated identity fields to an empty hash")
}

func TestMSG91RejectsLegacySendWithoutNewAdmission(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	_, err := s.PrepareChannelDelivery(context.Background(), n, u)
	require.Error(t, err, "a new default must not reinterpret a legacy queued send")
	_, err = s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
	require.NoError(t, err)
	_, err = s.PrepareChannelDelivery(context.Background(), n, u)
	require.NoError(t, err, "an admitted sealed send keeps its recovery path")
}

func TestMSG91AdmissionFreezesMappingAndQuote(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	s.Quotes = &ChannelQuoteService{}
	d, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
	require.NoError(t, err)
	q, err := s.Quotes.QuoteChannelDelivery(context.Background(), d)
	require.NoError(t, err)
	require.EqualValues(t, 1, q.Units)
	wire, err := json.Marshal(n)
	require.NoError(t, err)
	s.Connections.System[notification.ChannelSMS].MSG91.Templates[0].TemplateID = "new-default-template"
	var reloaded notification.Notification
	require.NoError(t, json.Unmarshal(wire, &reloaded))
	again, err := s.PrepareChannelDelivery(context.Background(), &reloaded, u)
	require.NoError(t, err)
	require.Equal(t, "flow-template-a", again.MSG91.TemplateID)
	require.Equal(t, q.PayloadHash, ChannelPayloadHash(again))
	before := ChannelPayloadHash(again)
	other := again.MSG91.Clone()
	other.TemplateID = "another-template"
	require.NoError(t, s.SealMSG91Delivery(&reloaded, again.Snapshot, &other))
	require.NotEqual(t, before, ChannelPayloadHash(again), "changing the provider request must affect the quote even if public SMS body is unchanged")
	_, err = s.Quotes.QuoteChannelDelivery(context.Background(), again)
	require.Error(t, err, "a previous quote cannot price a different sealed template request")
}

func TestMSG91AdmissionRecoversOriginalCustomerCredentialRevision(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	ctx := context.Background()
	id := channelconnection.ID("a", "default", notification.ChannelSMS)
	patch := channelconnection.Patch{AppID: "a", Channel: notification.ChannelSMS, Provider: textPointer("msg91"), CredentialSource: textPointer("byoc"), SenderID: textPointer("FRNAPP"), Secrets: map[string]string{"authkey": "customer-original"}, MSG91: msg91ConnectionFixture().MSG91}
	c, err := s.Connections.UpdateConnection(ctx, id, 0, patch)
	require.NoError(t, err)
	repo := s.Connections.Repo.(*connectionMemory)
	repo.rows[id][c.Revision].Readiness = "ready"
	d, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(ctx), n, u)
	require.NoError(t, err)
	require.Equal(t, "byoc", d.Snapshot.CredentialSource)
	patch.Secrets["authkey"] = "customer-rotated"
	patch.MSG91.Templates[0].TemplateID = "rotated-template"
	_, err = s.Connections.UpdateConnection(ctx, id, c.Revision, patch)
	require.NoError(t, err)
	wire, err := json.Marshal(n)
	require.NoError(t, err)
	var recovered notification.Notification
	require.NoError(t, json.Unmarshal(wire, &recovered))
	d, err = s.PrepareChannelDelivery(ctx, &recovered, u)
	require.NoError(t, err)
	require.Equal(t, "customer-original", d.Snapshot.Credentials["authkey"])
	require.Equal(t, "flow-template-a", d.MSG91.TemplateID)
	require.Equal(t, "customer-rotated", patch.Secrets["authkey"])
}

func TestMSG91OTPQuoteUsesPrivateCanonicalText(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	snap := s.Connections.System[notification.ChannelSMS]
	snap.MSG91.Templates[1].Body = strings.Repeat("界", 71) + "##OTP##"
	n.TemplateID = ""
	n.Content.Body = strings.Repeat("界", 71) + "987654321"
	n.Content.Data = map[string]interface{}{"code": "987654321"}
	ctx := channelconnection.WithMSG91OTP(channelconnection.WithMSG91Admission(context.Background()), "987654321", time.Now().Add(5*time.Minute))
	d, err := s.PrepareChannelDelivery(ctx, n, u)
	require.NoError(t, err)
	q, err := (&ChannelQuoteService{}).QuoteChannelDelivery(context.Background(), d)
	require.NoError(t, err)
	require.EqualValues(t, 2, q.Units)
	require.Equal(t, "UCS-2", q.Encoding)
	raw, _ := json.Marshal(q)
	require.NotContains(t, string(raw), "987654321")
	legacy, err := (&ChannelQuoteService{}).QuoteExistingReservation(d, &billing.CreditReservation{CreditsReserved: 80, RateCardVersion: "original-flat"})
	require.NoError(t, err)
	require.EqualValues(t, 2, legacy.Units)
	require.EqualValues(t, 80, legacy.Credits)
}

func TestMSG91AccountIdentityDoesNotBorrowOrExposeCredentials(t *testing.T) {
	a := channelconnection.MSG91AccountID("customer-a-key")
	b := channelconnection.MSG91AccountID("customer-b-key")
	require.NotEqual(t, a, b)
	require.NotContains(t, a, "customer-a-key")
	require.Equal(t, a, channelconnection.MSG91AccountID("customer-a-key"))
	s, n, u := msg91AdmissionFixture()
	s.Connections.System[notification.ChannelSMS].Credentials = nil
	_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
	require.Error(t, err)
}

func TestMSG91BudgetRequiresPolicyAndStore(t *testing.T) {
	snap := msg91ConnectionFixture()
	budget := &ChannelDeliveryBudget{}
	require.Error(t, budget.AcquireDeliveryBudget(context.Background(), snap, 1), "MSG91 must not bypass the existing Exotel-only budget branch")
	snap.MSG91 = nil
	require.Error(t, budget.AcquireDeliveryBudget(context.Background(), snap, 1))
}

func TestMSG91AdmissionRejectsPermanentSegmentViolation(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	cfg := s.Connections.System[notification.ChannelSMS].MSG91
	cfg.Limits.MaxSegments = 1
	cfg.Templates[0].Body = strings.Repeat("界", 150)
	cfg.Templates[0].Variables = nil
	n.Content.Body = cfg.Templates[0].Body
	n.Content.Data = nil
	_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
	require.Error(t, err, "a permanent segment cap cannot become an hourly queue deferral")
	require.Nil(t, n.Metadata[msg91DeliveryKey])
}

func TestMSG91AdmissionRejectsMessageThatCanNeverFitItsPolicy(t *testing.T) {
	for _, restrict := range []func(*channelconnection.DeliveryLimits){
		func(l *channelconnection.DeliveryLimits) { l.UnitsPerMinute = 1 },
		func(l *channelconnection.DeliveryLimits) { l.DailyUnits = 1 },
		func(l *channelconnection.DeliveryLimits) { l.DailySpendMinor = 10 },
	} {
		s, n, u := msg91AdmissionFixture()
		cfg := s.Connections.System[notification.ChannelSMS].MSG91
		cfg.Templates[0].Body = strings.Repeat("界", 71)
		cfg.Templates[0].Variables = nil
		restrict(&cfg.Limits)
		n.Content.Body, n.Content.Data = cfg.Templates[0].Body, nil
		_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
		require.Error(t, err, "an individual message larger than a whole policy ceiling cannot be queued as temporary capacity pressure")
		require.Nil(t, n.Metadata[msg91DeliveryKey])
	}
}

func TestMSG91AdmissionRejectsMalformedHeaderCredential(t *testing.T) {
	for _, key := range []string{" ", "key\nbad", "key\tbad"} {
		s, n, u := msg91AdmissionFixture()
		snap := s.Connections.System[notification.ChannelSMS]
		snap.Credentials["authkey"] = key
		snap.AccountID = channelconnection.MSG91AccountID(key)
		_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
		require.Error(t, err)
		require.Nil(t, n.Metadata[msg91DeliveryKey])
	}
}

type msg91TestTransport func(*http.Request) (*http.Response, error)

func (f msg91TestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMSG91ValidationReportsConfiguredWithoutClaimingRemoteVerification(t *testing.T) {
	var requests atomic.Int32
	validator := &ConnectionValidator{Client: &http.Client{Transport: msg91TestTransport(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		return nil, fmt.Errorf("unexpected external validation request")
	})}}
	state, facts, err := validator.Validate(context.Background(), msg91ConnectionFixture())
	require.NoError(t, err)
	require.Equal(t, "ready", state)
	require.Equal(t, "unknown", facts["account_access"])
	require.Equal(t, "not_verified", facts["delivery"])
	require.EqualValues(t, 0, requests.Load())
}

func TestMSG91ConnectionUpdateRequiresOwnedConfiguration(t *testing.T) {
	ctx := context.Background()
	for _, source := range []string{"byoc", "system"} {
		t.Run(source, func(t *testing.T) {
			s, _, _ := msg91AdmissionFixture()
			c := s.Connections
			patch := channelconnection.Patch{AppID: "a", EnvironmentID: "default", Channel: notification.ChannelSMS, Provider: textPointer("msg91"), CredentialSource: textPointer(source), SenderID: textPointer("FRNAPP")}
			if source == "byoc" {
				patch.Secrets = map[string]string{"authkey": "customer-key"}
				patch.MSG91 = msg91ConnectionFixture().MSG91
			} else {
				bad := patch
				bad.MSG91 = msg91ConnectionFixture().MSG91
				_, err := c.UpdateConnection(ctx, channelconnection.ID("a", "default", notification.ChannelSMS), 0, bad)
				require.Error(t, err, "customer may not override platform templates or spend policy")
				patch.SenderID = nil
			}
			id := channelconnection.ID("a", "default", notification.ChannelSMS)
			saved, err := c.UpdateConnection(ctx, id, 0, patch)
			require.NoError(t, err)
			wantKey := "customer-key"
			if source == "system" {
				wantKey = "fixture-authkey"
			}
			require.Equal(t, channelconnection.MSG91AccountID(wantKey), saved.AccountID)
			snap, err := c.ResolveRevision(ctx, id, saved.Revision)
			require.NoError(t, err)
			require.Equal(t, wantKey, snap.Credentials["authkey"])
			require.Equal(t, "flow-template-a", snap.MSG91.Templates[0].TemplateID)
			raw, _ := json.Marshal(saved)
			require.NotContains(t, string(raw), wantKey)
			if source == "byoc" {
				patch.Secrets = nil
				patch.ClearSecrets = []string{"authkey"}
				_, err = c.UpdateConnection(ctx, id, saved.Revision, patch)
				require.Error(t, err, "missing BYOC credential cannot borrow the platform key")
			}
		})
	}
}

func TestMSG91AdmissionRejectsChangedContentAndOwnerFailure(t *testing.T) {
	for _, change := range []func(*notification.Notification, *user.User){
		func(n *notification.Notification, _ *user.User) { n.Content.Body = "different" },
		func(n *notification.Notification, _ *user.User) { n.Content.Data["name"] = "different" },
		func(n *notification.Notification, _ *user.User) { n.TemplateID = "other" },
		func(_ *notification.Notification, u *user.User) { u.Phone = "+919876543211" },
	} {
		s, n, u := msg91AdmissionFixture()
		_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
		require.NoError(t, err)
		change(n, u)
		_, err = s.PrepareChannelDelivery(context.Background(), n, u)
		require.Error(t, err)
	}
	for _, source := range []string{"system", "byoc"} {
		s, n, u := msg91AdmissionFixture()
		if source == "byoc" {
			c, err := s.Connections.UpdateConnection(context.Background(), channelconnection.ID("a", "default", notification.ChannelSMS), 0, channelconnection.Patch{AppID: "a", Channel: notification.ChannelSMS, Provider: textPointer("msg91"), CredentialSource: textPointer("byoc"), SenderID: textPointer("FRNAPP"), Secrets: map[string]string{"authkey": "customer-key"}, MSG91: msg91ConnectionFixture().MSG91})
			require.NoError(t, err)
			repo := s.Connections.Repo.(*connectionMemory)
			repo.rows[c.ID][c.Revision].Readiness = "ready"
		}
		ownerErr := fmt.Errorf("owner unverified")
		s.VerifySystemOwner = func(context.Context, string) error { return ownerErr }
		_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
		require.ErrorIs(t, err, ownerErr)
		require.NotContains(t, err.Error(), "owner unverified")
		s.VerifySystemOwner = nil
		_, err = s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
		require.Error(t, err)
	}
}

func TestMSG91DispatchUsesAuthenticatedPayloadRatherThanMutablePreparedCopy(t *testing.T) {
	client := phase4Redis(t)
	s, n, u := msg91AdmissionFixture()
	snap := s.Connections.System[notification.ChannelSMS]
	auth := "fixture-" + uuid.NewString()
	snap.Credentials["authkey"], snap.AccountID = auth, channelconnection.MSG91AccountID(auth)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		require.Equal(t, "/api/v5/flow", r.URL.Path)
		require.Equal(t, auth, r.Header.Get("authkey"))
		var body struct {
			Template   string              `json:"template_id"`
			Recipients []map[string]string `json:"recipients"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, "flow-template-a", body.Template)
		require.Equal(t, []map[string]string{{"mobiles": "919876543210", "NAME": "Ada"}}, body.Recipients)
		fmt.Fprint(w, `{"type":"success","message":"receipt-a"}`)
	}))
	defer server.Close()
	s.Client = &http.Client{Transport: dispatchTransport{target: server.URL}}
	s.Budget = &ChannelDeliveryBudget{Redis: client}
	d, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
	require.NoError(t, err)
	d.MSG91.TemplateID = "mutable-copy-must-not-be-used"
	result, err := s.DispatchPrepared(context.Background(), d)
	require.NoError(t, err)
	require.Equal(t, "receipt-a", result.ProviderMessageID)
	require.EqualValues(t, 1, requests.Load())
	n.Content.Body = "changed after admission"
	_, err = s.DispatchPrepared(context.Background(), d)
	require.Error(t, err)
	require.EqualValues(t, 1, requests.Load())
}
