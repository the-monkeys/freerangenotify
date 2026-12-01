package channelconnection

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// MSG91Payload is the private, resolved provider request. Persist it only inside
// an authenticated encrypted envelope, never in a public connection or DTO.
type MSG91Payload struct {
	Purpose          string            `json:"purpose"`
	NotificationID   string            `json:"notification_id"`
	TemplateID       string            `json:"template_id"`
	Phone            string            `json:"phone"`
	Body             string            `json:"body"`
	Variables        map[string]string `json:"variables"`
	OTP              string            `json:"otp,omitempty"`
	OTPExpiryMinutes int               `json:"otp_expiry_minutes,omitempty"`
	OTPExpiresAt     time.Time         `json:"otp_expires_at,omitempty"`
}

func (p MSG91Payload) Validate() error {
	if p.Purpose != "sms" && p.Purpose != "otp" {
		return fmt.Errorf("MSG91 SMS or OTP purpose required")
	}
	if p.NotificationID == "" || len(p.NotificationID) > 256 || !regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`).MatchString(p.TemplateID) || !regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`).MatchString(p.Phone) {
		return fmt.Errorf("MSG91 notification identity, template and E.164 phone required")
	}
	if p.Body == "" || len(p.Body) > 10000 || !utf8.ValidString(p.Body) || len(p.Variables) > 50 {
		return fmt.Errorf("MSG91 canonical message required")
	}
	for key, value := range p.Variables {
		if !regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`).MatchString(key) || len(value) > 10000 || !utf8.ValidString(value) {
			return fmt.Errorf("MSG91 template variables invalid")
		}
		switch strings.ToLower(key) {
		case "mobiles", "mobile", "authkey", "template_id", "otp", "otp_length", "otp_expiry":
			return fmt.Errorf("MSG91 transport fields cannot be template variables")
		}
	}
	if p.Purpose == "otp" {
		if !regexp.MustCompile(`^[0-9]{4,9}$`).MatchString(p.OTP) || p.OTPExpiryMinutes < 1 || p.OTPExpiryMinutes > 10080 || !strings.Contains(p.Body, p.OTP) {
			return fmt.Errorf("MSG91 numeric OTP, expiry and canonical message required")
		}
	} else if p.OTP != "" || p.OTPExpiryMinutes != 0 || !p.OTPExpiresAt.IsZero() {
		return fmt.Errorf("MSG91 OTP fields require OTP purpose")
	}
	return nil
}

func (p MSG91Payload) Clone() MSG91Payload {
	copy := p
	copy.Variables = make(map[string]string, len(p.Variables))
	for key, value := range p.Variables {
		copy.Variables[key] = value
	}
	return copy
}
