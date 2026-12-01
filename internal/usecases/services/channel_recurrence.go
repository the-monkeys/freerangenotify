package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
)

// Each occurrence gets current policy and its own quote/envelope, but a change
// of default credentials or provider template cannot redirect an old schedule.
func (s *ChannelDispatchService) PrepareRecurringChannelDelivery(ctx context.Context, parent, child *notification.Notification, u *user.User) (*channelconnection.PreparedDelivery, error) {
	if err := channelconnection.CheckStoredAdmission(parent); err != nil {
		return nil, err
	}
	if parent == nil || child == nil || child.NotificationID == parent.NotificationID || child.AppID != parent.AppID || child.EnvironmentID != parent.EnvironmentID || child.Channel != parent.Channel || child.UserID != parent.UserID || child.TemplateID != parent.TemplateID || parent.Metadata["otp_request_id"] != nil {
		return nil, channelconnection.ErrAdmissionReconciliation
	}
	if child.Metadata[channelconnection.DeliveryMetadataKey] != nil || child.Metadata[msg91DeliveryKey] != nil {
		return nil, channelconnection.ErrAdmissionReconciliation
	}
	childRaw, err := json.Marshal(child)
	if err != nil {
		return nil, err
	}
	var candidate notification.Notification
	if err = json.Unmarshal(childRaw, &candidate); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(parent)
	if err != nil {
		return nil, err
	}
	var saved notification.Notification
	if err = json.Unmarshal(raw, &saved); err != nil {
		return nil, err
	}
	prior, err := s.PrepareChannelDelivery(ctx, &saved, u)
	if err != nil {
		return nil, err
	}
	next, err := s.PrepareChannelDelivery(channelconnection.WithMSG91Admission(ctx), &candidate, u)
	if err != nil {
		return nil, err
	}
	a, b := prior.Snapshot, next.Snapshot
	if a.Provider != b.Provider || a.AccountID != b.AccountID || a.SenderID != b.SenderID || a.CredentialSource != b.CredentialSource {
		return nil, fmt.Errorf("recurring provider changed; reconciliation required")
	}
	var oldPayload, newPayload []byte
	if a.Provider == "msg91" {
		if prior.MSG91 == nil || next.MSG91 == nil || prior.MSG91.Purpose != "sms" {
			return nil, channelconnection.ErrAdmissionReconciliation
		}
		oldCopy, newCopy := *prior.MSG91, *next.MSG91
		oldCopy.NotificationID = ""
		newCopy.NotificationID = ""
		oldPayload, err = json.Marshal(oldCopy)
		if err == nil {
			newPayload, err = json.Marshal(newCopy)
		}
	} else {
		oldPayload, err = json.Marshal(saved.Content)
		if err == nil {
			newPayload, err = json.Marshal(candidate.Content)
		}
	}
	if err != nil || string(oldPayload) != string(newPayload) {
		return nil, fmt.Errorf("recurring payload binding changed; reconciliation required")
	}
	*child = candidate
	next.Notification = child
	return next, nil
}
