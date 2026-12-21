package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type msg91Transport func(*http.Request) (*http.Response, error)

func (f msg91Transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func msg91FixtureClient(t *testing.T, handler http.HandlerFunc) *http.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	require.NoError(t, err)
	return &http.Client{Transport: msg91Transport(func(r *http.Request) (*http.Response, error) {
		copy := r.Clone(r.Context())
		endpoint := *r.URL
		endpoint.Scheme, endpoint.Host = target.Scheme, target.Host
		copy.URL, copy.Host = &endpoint, r.URL.Host
		return http.DefaultTransport.RoundTrip(copy)
	})}
}

func msg91Payload() channelconnection.MSG91Payload {
	return channelconnection.MSG91Payload{Purpose: "sms", NotificationID: "notification-a", TemplateID: "flow-template-a", Phone: "+919876543210", Body: "Hello Ada", Variables: map[string]string{"NAME": "Ada"}}
}

func msg91Send(t *testing.T, cfg MSG91Config) *Result {
	t.Helper()
	p, err := NewMSG91Provider(cfg, zap.NewNop())
	require.NoError(t, err)
	result, err := p.Send(context.Background(), &notification.Notification{NotificationID: cfg.Payload.NotificationID, Channel: notification.ChannelSMS}, &user.User{Phone: cfg.Payload.Phone})
	require.NoError(t, err)
	require.NotNil(t, result)
	return result
}

func TestMSG91FlowContract(t *testing.T) {
	var calls atomic.Int32
	client := msg91FixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		require.Equal(t, "control.msg91.com", r.Host)
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/api/v5/flow", r.URL.Path)
		require.Empty(t, r.URL.RawQuery)
		require.Equal(t, "fixture-key-a", r.Header.Get("authkey"))
		require.Equal(t, "application/json", r.Header.Get("Content-Type"))
		var body map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, map[string]interface{}{"template_id": "flow-template-a", "recipients": []interface{}{map[string]interface{}{"mobiles": "919876543210", "NAME": "Ada"}}}, body)
		io.WriteString(w, `{"type":"success","message":"flow-request-a"}`)
	})
	result := msg91Send(t, MSG91Config{Config: Config{HTTPClient: client}, AuthKey: "fixture-key-a", Payload: msg91Payload(), CredentialSource: "byoc"})
	require.True(t, result.Success)
	require.Equal(t, "flow-request-a", result.ProviderMessageID)
	require.Equal(t, "byoc", result.Metadata["credential_source"])
	require.Equal(t, "sms", result.Metadata["billing_channel"])
	require.EqualValues(t, 1, calls.Load())
}

func TestMSG91OTPContract(t *testing.T) {
	payload := msg91Payload()
	payload.Purpose, payload.TemplateID, payload.OTP, payload.OTPExpiryMinutes = "otp", "otp-template-a", "123456", 5
	payload.Body, payload.Variables = "Your code is 123456", map[string]string{"Param1": "Acme"}
	client := msg91FixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/v5/otp", r.URL.Path)
		require.Equal(t, "fixture-key-a", r.Header.Get("authkey"))
		require.Equal(t, url.Values{"template_id": {"otp-template-a"}, "mobile": {"919876543210"}, "otp": {"123456"}, "otp_expiry": {"5"}, "otp_length": {"6"}}, r.URL.Query())
		var body map[string]string
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, map[string]string{"Param1": "Acme"}, body)
		io.WriteString(w, `{"type":"success","request_id":"otp-request-a"}`)
	})
	result := msg91Send(t, MSG91Config{Config: Config{HTTPClient: client}, AuthKey: "fixture-key-a", Payload: payload, CredentialSource: "system"})
	require.True(t, result.Success)
	require.Equal(t, "otp-request-a", result.ProviderMessageID)
}

func TestMSG91RejectsInvalidConfigurationBeforeHTTP(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*MSG91Config)
	}{
		{"missing key", func(c *MSG91Config) { c.AuthKey = "" }},
		{"missing template", func(c *MSG91Config) { c.Payload.TemplateID = "" }},
		{"invalid destination", func(c *MSG91Config) { c.Payload.Phone = "9876543210" }},
		{"recipient override", func(c *MSG91Config) { c.Payload.Variables["mobiles"] = "919999999999" }},
		{"unknown purpose", func(c *MSG91Config) { c.Payload.Purpose = "whatsapp" }},
		{"SMS code leak", func(c *MSG91Config) { c.Payload.OTP = "123456" }},
		{"unsupported OTP", func(c *MSG91Config) {
			c.Payload.Purpose, c.Payload.OTP = "otp", "ABC123"
			c.Payload.OTPExpiryMinutes = 5
		}},
		{"unsupported OTP length", func(c *MSG91Config) {
			c.Payload.Purpose, c.Payload.OTP = "otp", "1234567890"
			c.Payload.OTPExpiryMinutes = 5
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := MSG91Config{AuthKey: "fixture-secret", Payload: msg91Payload(), CredentialSource: "system"}
			tc.change(&cfg)
			_, err := NewMSG91Provider(cfg, zap.NewNop())
			require.Error(t, err)
			require.NotContains(t, err.Error(), "fixture-secret")
		})
	}
}

func TestMSG91ReceiptOutcomesAndNoRetry(t *testing.T) {
	for _, tc := range []struct {
		name           string
		status         int
		body, category string
		rejected       bool
	}{
		{"auth", 401, `{"message":"fixture-secret"}`, ErrorTypeAuth, true},
		{"forbidden", 403, `{}`, ErrorTypeAuth, true},
		{"rate limit", 429, `{}`, ErrorTypeRateLimit, true},
		{"provider rejection", 200, `{"type":"error","message":"fixture-secret 123456"}`, ErrorTypeProviderAPI, true},
		{"server outcome unknown", 500, `{}`, ErrorTypeUnknown, false},
		{"request timeout is not a rejection", 408, `{}`, ErrorTypeUnknown, false},
		{"conflict may refer to an earlier acceptance", 409, `{}`, ErrorTypeUnknown, false},
		{"intermediary cancellation outcome", 499, `{}`, ErrorTypeUnknown, false},
		{"invalid JSON", 200, `not-json 123456`, ErrorTypeUnknown, false},
		{"missing receipt", 200, `{"type":"success"}`, ErrorTypeUnknown, false},
		{"oversized receipt", 200, `{"type":"success","message":"` + strings.Repeat("a", 1025) + `"}`, ErrorTypeUnknown, false},
		{"credential echoed as receipt", 200, `{"type":"success","message":"fixture-secret"}`, ErrorTypeUnknown, false},
		{"credential embedded in receipt", 200, `{"type":"success","message":"receipt_fixture-secret_suffix"}`, ErrorTypeUnknown, false},
		{"URL is not a receipt", 200, `{"type":"success","message":"https://other.invalid/?otp=123456"}`, ErrorTypeUnknown, false},
		{"empty", 200, ``, ErrorTypeUnknown, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			client := msg91FixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			})
			result := msg91Send(t, MSG91Config{Config: Config{HTTPClient: client}, AuthKey: "fixture-secret", Payload: msg91Payload(), CredentialSource: "system"})
			require.False(t, result.Success)
			require.Equal(t, tc.category, result.ErrorType)
			require.Equal(t, tc.rejected, result.Metadata["acceptance_rejected"] == true)
			require.NotContains(t, result.Error.Error(), "fixture-secret")
			require.NotContains(t, result.Error.Error(), "123456")
			require.EqualValues(t, 1, calls.Load())
		})
	}
}

func TestMSG91RedirectAndOTPTransportErrorArePrivate(t *testing.T) {
	for _, redirect := range []bool{false, true} {
		var calls atomic.Int32
		client := &http.Client{Transport: msg91Transport(func(r *http.Request) (*http.Response, error) {
			calls.Add(1)
			if redirect {
				return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://other.invalid/?otp=123456"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
			}
			return nil, &url.Error{Op: "Post", URL: r.URL.String(), Err: context.DeadlineExceeded}
		})}
		payload := msg91Payload()
		payload.Purpose, payload.OTP, payload.OTPExpiryMinutes, payload.Body = "otp", "123456", 5, "Your code is 123456"
		core, logs := observer.New(zap.DebugLevel)
		p, err := NewMSG91Provider(MSG91Config{Config: Config{HTTPClient: client}, AuthKey: "fixture-secret", Payload: payload, CredentialSource: "system"}, zap.New(core))
		require.NoError(t, err)
		result, err := p.Send(context.Background(), &notification.Notification{NotificationID: payload.NotificationID, Channel: notification.ChannelSMS}, &user.User{Phone: payload.Phone})
		require.NoError(t, err)
		require.False(t, result.Success)
		require.Equal(t, ErrorTypeUnknown, result.ErrorType)
		require.NotContains(t, result.Error.Error(), "123456")
		require.NotContains(t, result.Error.Error(), "fixture-secret")
		for _, e := range logs.All() {
			raw, _ := json.Marshal(e.ContextMap())
			require.NotContains(t, string(raw), "123456")
			require.NotContains(t, string(raw), "fixture-secret")
		}
		require.EqualValues(t, 1, calls.Load())
	}
}

func TestMSG91BoundIdentityAndPayloadCopy(t *testing.T) {
	var calls atomic.Int32
	client := msg91FixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body struct {
			Recipients []map[string]string `json:"recipients"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, "Ada", body.Recipients[0]["NAME"])
		io.WriteString(w, `{"type":"success","message":"request-a"}`)
	})
	cfg := MSG91Config{Config: Config{HTTPClient: client}, AuthKey: "key-a", Payload: msg91Payload(), CredentialSource: "system"}
	p, err := NewMSG91Provider(cfg, zap.NewNop())
	require.NoError(t, err)
	cfg.Payload.Variables["NAME"] = "Changed after preparation"
	result, err := p.Send(context.Background(), &notification.Notification{NotificationID: "other-notification", Channel: notification.ChannelSMS}, &user.User{Phone: cfg.Payload.Phone})
	require.NoError(t, err)
	require.False(t, result.Success)
	require.EqualValues(t, 0, calls.Load())
	result, err = p.Send(context.Background(), &notification.Notification{NotificationID: cfg.Payload.NotificationID, Channel: notification.ChannelSMS}, &user.User{Phone: "+919999999999"})
	require.NoError(t, err)
	require.False(t, result.Success)
	require.EqualValues(t, 0, calls.Load())
	result, err = p.Send(context.Background(), &notification.Notification{NotificationID: cfg.Payload.NotificationID, Channel: notification.ChannelSMS}, &user.User{Phone: cfg.Payload.Phone})
	require.NoError(t, err)
	require.True(t, result.Success)
	require.EqualValues(t, 1, calls.Load())
}

func TestMSG91ConcurrentCredentialIsolation(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]string{}
	client := msg91FixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			TemplateID string `json:"template_id"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		mu.Lock()
		seen[body.TemplateID] = r.Header.Get("authkey")
		mu.Unlock()
		io.WriteString(w, `{"type":"success","message":"accepted"}`)
	})
	var wg sync.WaitGroup
	for _, id := range []string{"a", "b"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			payload := msg91Payload()
			payload.TemplateID = "flow-" + id
			msg91Send(t, MSG91Config{Config: Config{HTTPClient: client, Timeout: time.Second}, AuthKey: "key-" + id, Payload: payload, CredentialSource: "byoc"})
		}(id)
	}
	wg.Wait()
	require.Equal(t, map[string]string{"flow-a": "key-a", "flow-b": "key-b"}, seen)
}

func TestMSG91UnicodeOTPRequestsUnicodeTemplateDelivery(t *testing.T) {
	payload := msg91Payload()
	payload.Purpose, payload.TemplateID, payload.OTP, payload.OTPExpiryMinutes = "otp", "otp-template-a", "123456", 5
	payload.Body, payload.Variables = "आपका कोड 123456", map[string]string{}
	client := msg91FixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "1", r.URL.Query().Get("unicode"))
		io.WriteString(w, `{"type":"success","request_id":"otp-request-a"}`)
	})
	result := msg91Send(t, MSG91Config{Config: Config{HTTPClient: client}, AuthKey: "key-a", Payload: payload, CredentialSource: "system"})
	require.True(t, result.Success)
}

func TestMSG91OTPDoesNotReturnEchoedCodeAsReceipt(t *testing.T) {
	payload := msg91Payload()
	payload.Purpose, payload.OTP, payload.OTPExpiryMinutes, payload.Body = "otp", "123456", 5, "Your code is 123456"
	for _, receiptID := range []string{"123456", "otp_123456", "123456_suffix"} {
		t.Run(receiptID, func(t *testing.T) {
			client := msg91FixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `{"type":"success","request_id":"`+receiptID+`"}`)
			})
			result := msg91Send(t, MSG91Config{Config: Config{HTTPClient: client}, AuthKey: "key-a", Payload: payload, CredentialSource: "system"})
			require.False(t, result.Success)
			require.Equal(t, ErrorTypeUnknown, result.ErrorType)
			require.Empty(t, result.ProviderMessageID)
			require.NotContains(t, result.Error.Error(), "123456")
		})
	}
}

func TestMSG91DeadlineDoesNotRetryAnUnknownDelivery(t *testing.T) {
	var calls atomic.Int32
	client := msg91FixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	})
	result := msg91Send(t, MSG91Config{Config: Config{HTTPClient: client, Timeout: 50 * time.Millisecond, MaxRetries: 3}, AuthKey: "key-a", Payload: msg91Payload(), CredentialSource: "system"})
	require.False(t, result.Success)
	require.Equal(t, ErrorTypeUnknown, result.ErrorType)
	require.EqualValues(t, 1, calls.Load())
}
