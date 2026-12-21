package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/otp"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/providers"
)

func TestMSG91SMSOTPRejectsUnsupportedInputBeforeProofOrSend(t *testing.T) {
	for _, input := range []otp.SendInput{
		{AppID: "a", Channel: otp.ChannelSMS, Recipient: "+919876543210", Length: 10},
		{AppID: "a", Channel: otp.ChannelSMS, Recipient: "+919876543210", Length: 6, Alphanumeric: true},
	} {
		s, repo, sender, _, _ := newServiceForTest(t)
		_, err := s.Send(context.Background(), input)
		require.Error(t, err)
		require.Empty(t, repo.store)
		require.Empty(t, repo.rlCounts)
		require.Empty(t, sender.calls)
	}
}

func TestMSG91SMSOTPNumericLengthsUsePrivateProofEmailKeepsItsContract(t *testing.T) {
	for length := 4; length <= 9; length++ {
		t.Run(fmt.Sprint(length), func(t *testing.T) {
			s, _, _, _, _ := newServiceForTest(t)
			s.notificationSvc = otpSenderFunc(func(ctx context.Context, req notification.SendRequest) (*notification.Notification, error) {
				proof := channelconnection.MSG91OTPFromContext(ctx)
				require.NotNil(t, proof)
				require.Len(t, proof.Code, length)
				require.Regexp(t, `^[0-9]+$`, proof.Code)
				require.Equal(t, req.Data["code"], proof.Code)
				require.True(t, proof.ExpiresAt.After(time.Now()))
				id, _ := notification.DispatchIdentityFromContext(ctx)
				return &notification.Notification{NotificationID: id}, nil
			})
			_, err := s.Send(context.Background(), otp.SendInput{AppID: "a", Channel: otp.ChannelSMS, Recipient: "+919876543210", Length: length})
			require.NoError(t, err)
		})
	}
	s, _, sender, _, _ := newServiceForTest(t)
	_, err := s.Send(context.Background(), otp.SendInput{AppID: "a", Channel: otp.ChannelEmail, Recipient: "local@example.test", Length: 10, Alphanumeric: true})
	require.NoError(t, err)
	require.Len(t, sender.calls[0].Data["code"], 10)
}

func TestMSG91UnsupportedLegacySMSProofRemainsVerifiableWithoutResend(t *testing.T) {
	s, repo, sender, _, _ := newServiceForTest(t)
	r := seedResend(t, repo)
	r.Channel, r.Recipient, r.Length = otp.ChannelSMS, "+919876543210", 10
	r.CodeHash = hashCode("1234567890", r.Salt)
	require.NoError(t, repo.Update(context.Background(), r))
	_, err := s.Resend(context.Background(), r.RequestID)
	require.Error(t, err)
	require.Empty(t, sender.calls)
	after, err := repo.Get(context.Background(), r.RequestID)
	require.NoError(t, err)
	require.Equal(t, r.CodeHash, after.CodeHash)
	require.Nil(t, after.Delivery)
	verified, err := s.Verify(context.Background(), otp.VerifyInput{RequestID: r.RequestID, Code: "1234567890"})
	require.NoError(t, err)
	require.True(t, verified.Verified)
}

func TestMSG91CustomerOTPIsSealedAndLocallyVerifiable(t *testing.T) {
	s, repo, _, _, _ := newServiceForTest(t)
	dispatch, _, recipient := msg91AdmissionFixture()
	var captured *channelconnection.PreparedDelivery
	s.notificationSvc = otpSenderFunc(func(ctx context.Context, req notification.SendRequest) (*notification.Notification, error) {
		id, _ := notification.DispatchIdentityFromContext(ctx)
		n := &notification.Notification{NotificationID: id, AppID: req.AppID, EnvironmentID: req.EnvironmentID, UserID: req.UserID, Channel: req.Channel, Content: notification.Content{Title: req.Title, Body: req.Body, Data: req.Data}, Metadata: req.Metadata}
		var err error
		userCopy := *recipient
		userCopy.UserID = req.UserID
		captured, err = dispatch.PrepareChannelDelivery(channelconnection.WithMSG91Admission(ctx), n, &userCopy)
		return n, err
	})
	result, err := s.Send(context.Background(), otp.SendInput{AppID: "a", EnvironmentID: "default", Channel: otp.ChannelSMS, Recipient: recipient.Phone, Length: 9, TemplateBody: "Your code is {{code}}", TemplateData: map[string]interface{}{"nested": map[string]interface{}{"url": "https://example.test/{{code}}"}}})
	require.NoError(t, err)
	require.Equal(t, "otp", captured.MSG91.Purpose)
	code := captured.MSG91.OTP
	raw, err := json.Marshal(captured.Notification)
	require.NoError(t, err)
	require.NotContains(t, string(raw), code)
	require.Empty(t, captured.Notification.Content.Data)
	stored, err := repo.Get(context.Background(), result.RequestID)
	require.NoError(t, err)
	storedJSON, err := json.Marshal(stored)
	require.NoError(t, err)
	require.NotContains(t, string(storedJSON), code)
	verified, err := s.Verify(context.Background(), otp.VerifyInput{RequestID: result.RequestID, Code: code})
	require.NoError(t, err)
	require.True(t, verified.Verified)
	replayed, err := s.Verify(context.Background(), otp.VerifyInput{RequestID: result.RequestID, Code: code})
	require.NoError(t, err)
	require.True(t, replayed.Verified)
	require.Equal(t, verified.VerifiedAt, replayed.VerifiedAt, "customer verification replies remain idempotent")
	require.Equal(t, verified.AttemptsRemaining, replayed.AttemptsRemaining)
}

func TestMSG91OTPPrivateDeadlineCannotBeExtendedByPublicMetadata(t *testing.T) {
	client := phase4Redis(t)
	d, n, u := msg91AdmissionFixture()
	snap := d.Connections.System[notification.ChannelSMS]
	key := "fixture-" + uuid.NewString()
	snap.Credentials["authkey"], snap.AccountID = key, channelconnection.MSG91AccountID(key)
	n.TemplateID, n.Content.Body = "", "Your code is 987654321"
	n.Content.Data = map[string]interface{}{"code": "987654321"}
	n.Metadata = map[string]interface{}{"otp_expires_at": time.Now().Add(time.Hour).Format(time.RFC3339Nano)}
	var requests atomic.Int32
	d.Client = &http.Client{Transport: msg91TestTransport(func(*http.Request) (*http.Response, error) {
		requests.Add(1)
		return &http.Response{StatusCode: 200, Body: http.NoBody, Header: make(http.Header)}, nil
	})}
	d.Budget = &ChannelDeliveryBudget{Redis: client}
	deadline := time.Now().Add(time.Second)
	ctx := channelconnection.WithMSG91OTP(channelconnection.WithMSG91Admission(context.Background()), "987654321", deadline)
	prepared, err := d.PrepareChannelDelivery(ctx, n, u)
	require.NoError(t, err)
	encoded, err := json.Marshal(prepared.MSG91)
	require.NoError(t, err)
	var fields map[string]interface{}
	require.NoError(t, json.Unmarshal(encoded, &fields))
	require.Equal(t, deadline.UTC().Format(time.RFC3339Nano), fields["otp_expires_at"])
	time.Sleep(time.Until(deadline) + 20*time.Millisecond)
	_, err = d.DispatchPrepared(context.Background(), prepared)
	var rejected *providers.DeliveryError
	require.ErrorAs(t, err, &rejected)
	require.True(t, providers.IsDefinitiveDeliveryFailure(err))
	require.Zero(t, requests.Load())
}

func msg91PhoneFixture(t *testing.T) (*PhoneOTPDispatcher, *atomic.Int32) {
	d, _ := phoneFixture(t)
	d.Snapshot.Provider = "msg91"
	d.Snapshot.AccountID = channelconnection.MSG91AccountID("fixture-phone-key")
	d.Snapshot.SenderID = "FRNAPP"
	d.Snapshot.Credentials = map[string]string{"authkey": "fixture-phone-key"}
	d.Snapshot.MSG91 = msg91ConnectionFixture().MSG91
	d.Snapshot.MSG91.Templates = []channelconnection.MSG91TemplateBinding{{Purpose: "otp", TemplateID: "phone-otp-a", Body: "Your FreeRange Notify verification code is: ##OTP##. It expires in 10 minutes."}}
	d.Dispatch.Budget = &ChannelDeliveryBudget{}
	d.Dispatch.VerifySystemOwner = func(context.Context, string) error { return fmt.Errorf("bootstrap must bypass customer owner gate") }
	calls := new(atomic.Int32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		require.Equal(t, "/api/v5/otp", r.URL.Path)
		require.Equal(t, "fixture-phone-key", r.Header.Get("authkey"))
		require.Equal(t, "123456", r.URL.Query().Get("otp"))
		require.Equal(t, "919876543210", r.URL.Query().Get("mobile"))
		fmt.Fprint(w, `{"type":"success","request_id":"phone-receipt-a"}`)
	}))
	t.Cleanup(server.Close)
	d.Dispatch.Client = &http.Client{Transport: dispatchTransport{target: server.URL}}
	return d, calls
}

func TestMSG91PhoneBootstrapUsesOTPWithoutPriorVerification(t *testing.T) {
	d, calls := msg91PhoneFixture(t)
	ctx := WithPhoneOTPClientIP(context.Background(), "127.0.0.1")
	require.NoError(t, d.DispatchPhoneVerificationOTP(ctx, "fixture-user", "+919876543210", "123456"))
	require.NoError(t, d.DispatchPhoneVerificationOTP(ctx, "fixture-user", "+919876543210", "123456"))
	require.EqualValues(t, 1, calls.Load())
	proof, err := d.Pending.GetPhoneOTP(ctx, "fixture-user")
	require.NoError(t, err)
	require.Equal(t, "123456", proof.OTPCode)
}

func TestMSG91MissingBootstrapConfigurationPreservesPreviousProof(t *testing.T) {
	for _, missing := range []string{"template", "credential"} {
		t.Run(missing, func(t *testing.T) {
			d, calls := msg91PhoneFixture(t)
			ctx := WithPhoneOTPClientIP(context.Background(), "127.0.0.1")
			require.NoError(t, d.Pending.StorePhoneOTP(ctx, "existing-user", &auth.PendingRegistration{Email: "+919876543210", OTPCode: "654321", CreatedAt: time.Now()}))
			if missing == "template" {
				d.Snapshot.MSG91 = nil
			} else {
				d.Snapshot.Credentials = nil
			}
			require.Error(t, d.DispatchPhoneVerificationOTP(ctx, "existing-user", "+919876543210", "123456"))
			require.Zero(t, calls.Load())
			proof, err := d.Pending.GetPhoneOTP(ctx, "existing-user")
			require.NoError(t, err)
			require.Equal(t, "654321", proof.OTPCode)
		})
	}
}

func TestMSG91OwnerRequirementCannotBeBypassedUsingAnotherSMSProvider(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	c := s.Connections
	id := channelconnection.ID("a", "default", notification.ChannelSMS)
	row, err := c.UpdateConnection(context.Background(), id, 0, channelconnection.Patch{AppID: "a", Channel: notification.ChannelSMS, Provider: textPointer("vonage"), CredentialSource: textPointer("byoc"), AccountID: textPointer("customer-api-key"), SenderID: textPointer("FRNAPP"), Secrets: map[string]string{"api_secret": "customer-secret"}})
	require.NoError(t, err)
	c.Repo.(*connectionMemory).rows[id][row.Revision].Readiness = "ready"
	s.VerifySystemOwner = func(context.Context, string) error { return fmt.Errorf("unverified owner") }
	_, err = s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
	require.Error(t, err, "choosing a different customer SMS credential must not evade the owner verification requirement")
}

func TestMSG91OwnerGateReturnsSafeAdmissionError(t *testing.T) {
	s, n, u := msg91AdmissionFixture()
	s.VerifySystemOwner = func(context.Context, string) error { return fmt.Errorf("private owner account lookup detail") }
	_, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(context.Background()), n, u)
	var admission *notification.AdmissionError
	require.ErrorAs(t, err, &admission)
	require.Contains(t, admission.Message, "phone_verification_required")
	require.NotContains(t, admission.Error(), "private owner account")
}

func TestMSG91DefaultOTPUsesRegisteredBodyAndComputedTTL(t *testing.T) {
	s, _, _, _, _ := newServiceForTest(t)
	d, _, recipient := msg91AdmissionFixture()
	d.Connections.System[notification.ChannelSMS].MSG91.Templates[1].Body = "Your Monkeys code is ##OTP## for ##TTL## minutes."
	d.Connections.System[notification.ChannelSMS].MSG91.Templates[1].Variables = map[string]string{"TTL": "ttl"}
	var delivered *channelconnection.PreparedDelivery
	s.notificationSvc = otpSenderFunc(func(ctx context.Context, req notification.SendRequest) (*notification.Notification, error) {
		require.EqualValues(t, 5, req.Data["ttl"], "a caller cannot change the bound expiry text through template data")
		id, _ := notification.DispatchIdentityFromContext(ctx)
		n := &notification.Notification{NotificationID: id, AppID: req.AppID, EnvironmentID: req.EnvironmentID, UserID: req.UserID, Channel: req.Channel, Content: notification.Content{Body: req.Body, Data: req.Data}, Metadata: req.Metadata}
		var err error
		delivered, err = d.PrepareChannelDelivery(channelconnection.WithMSG91Admission(ctx), n, recipient)
		return n, err
	})
	_, err := s.Send(context.Background(), otp.SendInput{AppID: "a", EnvironmentID: "default", Channel: otp.ChannelSMS, Recipient: recipient.Phone, TTLSeconds: 300, TemplateData: map[string]interface{}{"ttl": 999}})
	require.NoError(t, err)
	require.Equal(t, "Your Monkeys code is "+delivered.MSG91.OTP+" for 5 minutes.", delivered.MSG91.Body)
}

func TestMSG91RejectedBootstrapRestoresPriorProofWithoutExtendingExpiry(t *testing.T) {
	d, _ := msg91PhoneFixture(t)
	ctx := WithPhoneOTPClientIP(context.Background(), "127.0.0.1")
	previous := &auth.PendingRegistration{Email: "+919876543210", OTPCode: "654321", CreatedAt: time.Now().UTC().Add(-2 * time.Minute), Attempts: 2}
	require.NoError(t, d.Pending.StorePhoneOTP(ctx, "rejected-user", previous))
	key := "frn:otp:phone:rejected-user"
	require.NoError(t, d.Redis.PExpire(ctx, key, 2*time.Minute).Err())
	before, err := d.Redis.PTTL(ctx, key).Result()
	require.NoError(t, err)
	d.Dispatch.Client = &http.Client{Transport: msg91TestTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 401, Header: make(http.Header), Body: http.NoBody}, nil
	})}
	require.Error(t, d.DispatchPhoneVerificationOTP(ctx, "rejected-user", previous.Email, "123456"))
	after, err := d.Pending.GetPhoneOTP(ctx, "rejected-user")
	require.NoError(t, err)
	require.Equal(t, previous, after)
	remaining, err := d.Redis.PTTL(ctx, key).Result()
	require.NoError(t, err)
	require.Positive(t, remaining)
	require.LessOrEqual(t, remaining, before)
}

func TestMSG91UnknownBootstrapKeepsNewProofAndDoesNotResend(t *testing.T) {
	d, _ := msg91PhoneFixture(t)
	ctx := WithPhoneOTPClientIP(context.Background(), "127.0.0.1")
	require.NoError(t, d.Pending.StorePhoneOTP(ctx, "unknown-user", &auth.PendingRegistration{Email: "+919876543210", OTPCode: "654321", CreatedAt: time.Now()}))
	var calls atomic.Int32
	d.Dispatch.Client = &http.Client{Transport: msg91TestTransport(func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return &http.Response{StatusCode: 500, Header: make(http.Header), Body: http.NoBody}, nil
	})}
	err := d.DispatchPhoneVerificationOTP(ctx, "unknown-user", "+919876543210", "123456")
	require.Error(t, err)
	require.NotContains(t, err.Error(), "123456")
	proof, err := d.Pending.GetPhoneOTP(ctx, "unknown-user")
	require.NoError(t, err)
	require.Equal(t, "123456", proof.OTPCode)
	require.Error(t, d.DispatchPhoneVerificationOTP(ctx, "unknown-user", "+919876543210", "123456"))
	require.EqualValues(t, 1, calls.Load())
}

func TestMSG91RejectedBootstrapCannotEraseNewerSameCodeProof(t *testing.T) {
	d, _ := msg91PhoneFixture(t)
	ctx := WithPhoneOTPClientIP(context.Background(), "127.0.0.1")
	var newer *auth.PendingRegistration
	d.Dispatch.Client = &http.Client{Transport: msg91TestTransport(func(*http.Request) (*http.Response, error) {
		newer = &auth.PendingRegistration{Email: "+919876543210", OTPCode: "123456", CreatedAt: time.Now().UTC().Add(time.Millisecond), Attempts: 1}
		require.NoError(t, d.Pending.StorePhoneOTP(ctx, "newer-user", newer))
		return &http.Response{StatusCode: 401, Header: make(http.Header), Body: http.NoBody}, nil
	})}
	require.Error(t, d.DispatchPhoneVerificationOTP(ctx, "newer-user", "+919876543210", "123456"))
	proof, err := d.Pending.GetPhoneOTP(ctx, "newer-user")
	require.NoError(t, err)
	require.Equal(t, newer, proof)
}
