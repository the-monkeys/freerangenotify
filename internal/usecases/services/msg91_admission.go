package services

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/secrets"
)

const msg91DeliveryKey = "msg91_delivery"

// Both the visible admission and the private provider request are authenticated.
// A public request cannot manufacture this envelope or choose the OTP transport.
func msg91Binding(n *notification.Notification, snap *channelconnection.Snapshot) (secrets.SecretBinding, error) {
	safe := *snap
	safe.Credentials = nil
	bound, err := json.Marshal(struct {
		Snapshot                                       channelconnection.Snapshot
		App, Environment, Notification, User, Template string
		Content                                        notification.Content
	}{safe, n.AppID, n.EnvironmentID, n.NotificationID, n.UserID, n.TemplateID, n.Content})
	if err != nil {
		return secrets.SecretBinding{}, fmt.Errorf("MSG91 admission encoding invalid")
	}
	return secrets.SecretBinding{ConnectionID: snap.ConnectionID, AppID: snap.AppID, EnvironmentID: snap.EnvironmentID, Provider: snap.Provider, Field: fmt.Sprintf("msg91_delivery:%x", sha256.Sum256(bound))}, nil
}

func (s *ChannelDispatchService) SealMSG91Delivery(n *notification.Notification, snap *channelconnection.Snapshot, p *channelconnection.MSG91Payload) error {
	if s == nil || s.Connections == nil || s.Connections.Codec == nil || n == nil || snap == nil || p == nil || p.Validate() != nil || snap.Provider != "msg91" || snap.AppID != n.AppID || snap.Channel != n.Channel || p.NotificationID != n.NotificationID {
		return fmt.Errorf("MSG91 delivery cannot be sealed")
	}
	copy := *n
	if p.Purpose == "otp" {
		copy.Content.Body = "[Verification code hidden]"
		copy.Content.Title = ""
		copy.Content.Data = nil
	}
	plain, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("MSG91 delivery cannot be sealed")
	}
	binding, err := msg91Binding(&copy, snap)
	if err != nil {
		return err
	}
	sealed, err := s.Connections.Codec.Seal(plain, binding)
	if err != nil {
		return fmt.Errorf("MSG91 delivery encryption unavailable")
	}
	n.Content = copy.Content
	if n.Metadata == nil {
		n.Metadata = map[string]interface{}{}
	}
	n.Metadata[msg91DeliveryKey] = sealed
	return nil
}

func (s *ChannelDispatchService) OpenMSG91Delivery(n *notification.Notification, snap *channelconnection.Snapshot) (*channelconnection.MSG91Payload, error) {
	fail := func() (*channelconnection.MSG91Payload, error) {
		return nil, fmt.Errorf("MSG91 admitted delivery unavailable; reconciliation required")
	}
	if s == nil || s.Connections == nil || s.Connections.Codec == nil || n == nil || snap == nil || snap.Provider != "msg91" || snap.AppID != n.AppID || snap.Channel != n.Channel {
		return fail()
	}
	raw, err := json.Marshal(n.Metadata[msg91DeliveryKey])
	if err != nil || len(raw) > 128000 {
		return fail()
	}
	var sealed channelconnection.EncryptedSecret
	if json.Unmarshal(raw, &sealed) != nil {
		return fail()
	}
	binding, err := msg91Binding(n, snap)
	if err != nil {
		return fail()
	}
	plain, err := s.Connections.Codec.Open(sealed, binding)
	if err != nil {
		return fail()
	}
	var p channelconnection.MSG91Payload
	if json.Unmarshal(plain, &p) != nil || p.Validate() != nil || p.NotificationID != n.NotificationID {
		return fail()
	}
	return &p, nil
}
