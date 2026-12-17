package channelconnection

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
)

var ErrProviderRetired = errors.New("provider_retired: Twilio SMS and WhatsApp integrations have been retired; reconciliation required")
var ErrAdmissionReconciliation = errors.New("reconciliation_required: stored messaging admission unavailable; legacy delivery cannot be rerouted")

func IsRetiredProvider(provider string) bool {
	return strings.EqualFold(strings.TrimSpace(provider), "twilio") || strings.EqualFold(strings.TrimSpace(provider), "whatsapp")
}

// CheckStoredAdmission is read-only and deliberately independent of today's
// credentials/defaults. Recovery must never turn a legacy message into a new send.
func CheckStoredAdmission(n *notification.Notification) error {
	if n == nil || n.Channel != notification.ChannelSMS && n.Channel != notification.ChannelWhatsApp {
		return nil
	}
	raw, ok := n.Metadata[DeliveryMetadataKey]
	if !ok || raw == nil {
		return ErrAdmissionReconciliation
	}
	b, err := json.Marshal(raw)
	var snap Snapshot
	if err != nil || json.Unmarshal(b, &snap) != nil {
		return ErrAdmissionReconciliation
	}
	if IsRetiredProvider(snap.Provider) {
		return ErrProviderRetired
	}
	if snap.AppID != n.AppID || snap.Channel != n.Channel || snap.Provider == "" || snap.ConnectionID == "" || snap.AccountID == "" || snap.SenderID == "" {
		return ErrAdmissionReconciliation
	}
	return nil
}
