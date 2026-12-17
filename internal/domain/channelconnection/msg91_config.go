package channelconnection

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
)

type MSG91TemplateBinding struct {
	Purpose       string            `json:"purpose" mapstructure:"purpose"`
	FRNTemplateID string            `json:"frn_template_id,omitempty" mapstructure:"frn_template_id"`
	TemplateID    string            `json:"template_id" mapstructure:"template_id"`
	Body          string            `json:"body" mapstructure:"body"`
	Variables     map[string]string `json:"variables,omitempty" mapstructure:"variables"`
}

type MSG91ConnectionConfig struct {
	Templates []MSG91TemplateBinding `json:"templates" mapstructure:"templates"`
	Limits    DeliveryLimits         `json:"limits" mapstructure:"limits"`
}

func ValidMSG91AuthKey(key string) bool {
	return len(key) > 0 && len(key) <= 1024 && strings.IndexFunc(key, func(r rune) bool { return r <= ' ' || r >= 127 }) < 0
}

// A key fingerprint identifies the physical credential budget without storing
// the credential in a public identity. Rotation cannot silently change a queue.
func MSG91AccountID(authKey string) string {
	if authKey == "" {
		return ""
	}
	return fmt.Sprintf("msg91:%x", sha256.Sum256([]byte(authKey)))
}

type MSG91OTPProof struct {
	Code              string
	ExpiresAt         time.Time
	UseRegisteredBody bool
}

type msg91AdmissionKey struct{}
type msg91OTPKey struct{}

func WithMSG91Admission(ctx context.Context) context.Context {
	return context.WithValue(ctx, msg91AdmissionKey{}, true)
}
func IsMSG91Admission(ctx context.Context) bool {
	ok, _ := ctx.Value(msg91AdmissionKey{}).(bool)
	return ok
}
func WithMSG91OTP(ctx context.Context, code string, expiresAt time.Time) context.Context {
	return context.WithValue(ctx, msg91OTPKey{}, MSG91OTPProof{Code: code, ExpiresAt: expiresAt})
}
func MSG91OTPFromContext(ctx context.Context) *MSG91OTPProof {
	proof, ok := ctx.Value(msg91OTPKey{}).(MSG91OTPProof)
	if !ok {
		return nil
	}
	return &proof
}

// Only the trusted OTP service may delegate an omitted body to its registered
// provider template. An explicit customer body still must match exactly.
func WithMSG91DefaultOTPBody(ctx context.Context) context.Context {
	if proof := MSG91OTPFromContext(ctx); proof != nil {
		proof.UseRegisteredBody = true
		return context.WithValue(ctx, msg91OTPKey{}, *proof)
	}
	return ctx
}

func (c *MSG91ConnectionConfig) Clone() *MSG91ConnectionConfig {
	if c == nil {
		return nil
	}
	raw, _ := json.Marshal(c)
	out := new(MSG91ConnectionConfig)
	_ = json.Unmarshal(raw, out)
	return out
}

var msg91Placeholders = regexp.MustCompile(`##([A-Za-z][A-Za-z0-9_]{0,63})##`)

func (c *MSG91ConnectionConfig) Validate() error {
	if c == nil || len(c.Templates) < 1 || len(c.Templates) > 50 {
		return fmt.Errorf("MSG91 registered template bindings required")
	}
	if err := c.Limits.Validate(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, binding := range c.Templates {
		key := binding.Purpose + "\x00" + binding.FRNTemplateID
		if seen[key] || (binding.Purpose != "sms" && binding.Purpose != "otp") || !regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`).MatchString(binding.TemplateID) || len(binding.FRNTemplateID) > 256 || binding.Body == "" || len(binding.Body) > 10000 || !utf8.ValidString(binding.Body) {
			return fmt.Errorf("MSG91 template binding invalid or ambiguous")
		}
		seen[key] = true
		variables := map[string]bool{}
		for _, match := range msg91Placeholders.FindAllStringSubmatch(binding.Body, -1) {
			variables[match[1]] = true
		}
		if binding.Purpose == "otp" {
			if !variables["OTP"] {
				return fmt.Errorf("MSG91 OTP template must contain its OTP placeholder")
			}
			delete(variables, "OTP")
		}
		if len(variables) != len(binding.Variables) || len(variables) > 50 {
			return fmt.Errorf("MSG91 variable mappings must match the registered template")
		}
		for variable, source := range binding.Variables {
			switch strings.ToLower(variable) {
			case "mobiles", "mobile", "authkey", "template_id", "otp", "otp_length", "otp_expiry":
				return fmt.Errorf("MSG91 transport fields cannot be template variables")
			}
			if !variables[variable] || !regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]{0,127}$`).MatchString(source) {
				return fmt.Errorf("MSG91 template variable mapping invalid")
			}
		}
	}
	return nil
}

func msg91Variable(data map[string]interface{}, path string) (string, error) {
	value, exists := data[path]
	if !exists {
		var current interface{} = data
		for _, part := range strings.Split(path, ".") {
			row, ok := current.(map[string]interface{})
			if !ok {
				return "", fmt.Errorf("MSG91 template variable missing")
			}
			current, exists = row[part]
			if !exists {
				return "", fmt.Errorf("MSG91 template variable missing")
			}
		}
		value = current
	}
	var result string
	switch v := value.(type) {
	case string:
		result = v
	case bool, int, int32, int64, uint, uint32, uint64, json.Number:
		result = fmt.Sprint(v)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", fmt.Errorf("MSG91 template variable invalid")
		}
		result = fmt.Sprint(v)
	default:
		return "", fmt.Errorf("MSG91 template variable must be a primitive value")
	}
	if strings.TrimSpace(result) == "" {
		return "", fmt.Errorf("MSG91 template variable missing")
	}
	return result, nil
}

func (c *MSG91ConnectionConfig) Resolve(n *notification.Notification, u *user.User, proof *MSG91OTPProof) (*MSG91Payload, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if n == nil || u == nil || n.Channel != notification.ChannelSMS {
		return nil, fmt.Errorf("MSG91 SMS notification and recipient required")
	}
	if len(n.Content.Attachments) != 0 || len(n.Content.Actions) != 0 || len(n.Content.Fields) != 0 || len(n.Content.Mentions) != 0 || n.Content.Poll != nil || n.Content.Style != nil || n.Content.MediaURL != "" {
		return nil, fmt.Errorf("MSG91 SMS supports registered text templates only")
	}
	purpose := "sms"
	if proof != nil {
		purpose = "otp"
		if !proof.ExpiresAt.After(time.Now()) {
			return nil, fmt.Errorf("MSG91 OTP proof expired")
		}
	}
	var selected *MSG91TemplateBinding
	for i := range c.Templates {
		binding := &c.Templates[i]
		if binding.Purpose == purpose && binding.FRNTemplateID == n.TemplateID {
			selected = binding
			break
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("MSG91 registered template binding unavailable")
	}
	payload := &MSG91Payload{Purpose: purpose, NotificationID: n.NotificationID, TemplateID: selected.TemplateID, Phone: notification.NormalizePhone(u.Phone), Variables: map[string]string{}}
	values := map[string]string{}
	for variable, source := range selected.Variables {
		value, err := msg91Variable(n.Content.Data, source)
		if err != nil {
			return nil, err
		}
		payload.Variables[variable], values[variable] = value, value
	}
	if proof != nil {
		payload.OTP = proof.Code
		payload.OTPExpiresAt = proof.ExpiresAt.UTC()
		payload.OTPExpiryMinutes = int(math.Ceil(time.Until(proof.ExpiresAt).Minutes()))
		values["OTP"] = proof.Code
	}
	payload.Body = msg91Placeholders.ReplaceAllStringFunc(selected.Body, func(match string) string {
		return values[match[2:len(match)-2]]
	})
	if payload.Body != n.Content.Body && (proof == nil || !proof.UseRegisteredBody) {
		return nil, fmt.Errorf("SMS text differs from the registered MSG91 template")
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	return payload, nil
}
