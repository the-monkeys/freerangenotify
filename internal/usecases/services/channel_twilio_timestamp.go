package services

import (
	"context"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"time"
)

// Retired callbacks cannot authorize an inbound customer-service window.
func (s *ChannelDispatchService) ResolveTwilioInboundTimestamp(context.Context, *InboundSenderBinding, string, string) (time.Time, error) {
	return time.Time{}, channelconnection.ErrProviderRetired
}
