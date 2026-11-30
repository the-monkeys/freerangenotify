package bizbilling

// LegacySubscriptionCreation preserves one accepted legacy request and its
// original response. Only newly keyed creations have this additive receipt;
// historical subscriptions keep their existing representation and IDs.
type LegacySubscriptionCreation struct {
	RequestHash       string               `json:"request_hash"`
	Subscription      BizSubscription      `json:"subscription"`
	Scope             Scope                `json:"scope"`
	Invoice           *BizInvoice          `json:"invoice,omitempty"`
	Revenue           *RevenueSchedule     `json:"revenue,omitempty"`
	PortalToken       *PortalToken         `json:"portal_token,omitempty"`
	Notifications     []NotificationIntent `json:"notifications"`
	GatewayRequired   bool                 `json:"gateway_required"`
	GatewayDispatched bool                 `json:"gateway_dispatched"`
	GatewayDone       bool                 `json:"gateway_done"`
	Completed         bool                 `json:"completed"`
}

func (s *BizSubscription) CreationPending() bool {
	return s.LegacyCreation != nil && !s.LegacyCreation.Completed
}
