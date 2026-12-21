package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"go.uber.org/zap"
)

type MSG91Config struct {
	Config
	AuthKey          string
	Payload          channelconnection.MSG91Payload
	CredentialSource string
}

type MSG91Provider struct {
	authKey          string
	payload          channelconnection.MSG91Payload
	credentialSource string
	client           *http.Client
}

// The transport deliberately has no factory registration/default fallback.
// It accepts only a resolved request; admission wiring must bind and decrypt it.
func NewMSG91Provider(cfg MSG91Config, _ *zap.Logger) (Provider, error) {
	if !channelconnection.ValidMSG91AuthKey(cfg.AuthKey) {
		return nil, fmt.Errorf("MSG91 authkey required")
	}
	if cfg.CredentialSource != "system" && cfg.CredentialSource != "byoc" {
		return nil, fmt.Errorf("MSG91 credential source required")
	}
	if err := cfg.Payload.Validate(); err != nil {
		return nil, err
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	client := http.Client{Timeout: timeout}
	if cfg.HTTPClient != nil {
		client = *cfg.HTTPClient
		if client.Timeout <= 0 || client.Timeout > timeout {
			client.Timeout = timeout
		}
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &MSG91Provider{authKey: cfg.AuthKey, payload: cfg.Payload.Clone(), credentialSource: cfg.CredentialSource, client: &client}, nil
}

func msg91Rejected(message, category string) *Result {
	result := NewErrorResult(fmt.Errorf("%s", message), category)
	result.Metadata["acceptance_rejected"] = true
	return result
}

func msg91Unknown() *Result {
	// A url.Error may contain the query OTP. Never wrap or publish it. Without
	// a valid receipt/rejection the caller must reconcile rather than re-send.
	return NewErrorResult(fmt.Errorf("MSG91 acceptance unconfirmed"), ErrorTypeUnknown)
}

func (p *MSG91Provider) Send(ctx context.Context, n *notification.Notification, u *user.User) (*Result, error) {
	if n == nil || u == nil || n.Channel != notification.ChannelSMS || n.NotificationID != p.payload.NotificationID || u.Phone != p.payload.Phone {
		return msg91Rejected("MSG91 admitted notification or destination changed", ErrorTypeInvalid), nil
	}
	start := time.Now()
	payload := p.payload
	if payload.Purpose == "otp" && !payload.OTPExpiresAt.IsZero() {
		if !payload.OTPExpiresAt.After(time.Now()) {
			return msg91Rejected("MSG91 OTP expired", ErrorTypeInvalid), nil
		}
		payload.OTPExpiryMinutes = int(math.Ceil(time.Until(payload.OTPExpiresAt).Minutes()))
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, payload.OTPExpiresAt)
		defer cancel()
	}
	endpoint := "https://control.msg91.com/api/v5/flow"
	var body interface{}
	if payload.Purpose == "otp" {
		query := url.Values{"template_id": {payload.TemplateID}, "mobile": {strings.TrimPrefix(payload.Phone, "+")}, "otp": {payload.OTP}, "otp_expiry": {strconv.Itoa(payload.OTPExpiryMinutes)}, "otp_length": {strconv.Itoa(len(payload.OTP))}}
		if strings.IndexFunc(payload.Body, func(r rune) bool { return r > 127 }) >= 0 {
			query.Set("unicode", "1")
		}
		endpoint = "https://control.msg91.com/api/v5/otp?" + query.Encode()
		body = payload.Variables
	} else {
		recipient := make(map[string]string, len(payload.Variables)+1)
		for key, value := range payload.Variables {
			recipient[key] = value
		}
		recipient["mobiles"] = strings.TrimPrefix(payload.Phone, "+")
		body = struct {
			TemplateID string              `json:"template_id"`
			Recipients []map[string]string `json:"recipients"`
		}{payload.TemplateID, []map[string]string{recipient}}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return msg91Rejected("MSG91 request invalid", ErrorTypeInvalid), nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return msg91Rejected("MSG91 request invalid", ErrorTypeInvalid), nil
	}
	req.Header.Set("authkey", p.authKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	response, err := p.client.Do(req)
	if err != nil {
		return msg91Unknown(), nil
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case 400, 401, 403, 404, 405, 410, 413, 415, 422, 429:
		category := ErrorTypeProviderAPI
		if response.StatusCode == 401 || response.StatusCode == 403 {
			category = ErrorTypeAuth
		} else if response.StatusCode == 429 {
			category = ErrorTypeRateLimit
		}
		return msg91Rejected("MSG91 request rejected", category), nil
	}
	if response.StatusCode != http.StatusOK {
		return msg91Unknown(), nil
	}
	const maxResponse = 2 << 20
	raw, err = io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
	if err != nil || len(raw) > maxResponse {
		return msg91Unknown(), nil
	}
	var receipt struct {
		Type      string `json:"type"`
		Message   string `json:"message"`
		RequestID string `json:"request_id"`
	}
	if json.Unmarshal(raw, &receipt) != nil {
		return msg91Unknown(), nil
	}
	if receipt.Type == "error" {
		return msg91Rejected("MSG91 request rejected", ErrorTypeProviderAPI), nil
	}
	id := receipt.Message
	if payload.Purpose == "otp" {
		id = receipt.RequestID
	}
	if receipt.Type != "success" || !regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`).MatchString(id) || strings.Contains(id, p.authKey) || payload.Purpose == "otp" && strings.Contains(id, payload.OTP) {
		return msg91Unknown(), nil
	}
	result := NewResult(id, time.Since(start))
	result.Metadata["credential_source"] = p.credentialSource
	result.Metadata["billing_channel"] = "sms"
	return result, nil
}

func (*MSG91Provider) GetName() string                           { return "msg91" }
func (*MSG91Provider) GetSupportedChannel() notification.Channel { return notification.ChannelSMS }

// Configuration is validated at construction; this performs no remote probe.
func (*MSG91Provider) IsHealthy(context.Context) bool { return true }
func (*MSG91Provider) Close() error                   { return nil }
