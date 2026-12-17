package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
)

func legacySubscriptionIdentity(ctx context.Context, app string, req *bizbilling.CreateSubscriptionRequest) (string, string, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return "", "", apperrors.BadRequest("Subscription metadata must be JSON-compatible")
	}
	identity, _ := json.Marshal([]string{"legacy-subscription-v1", app, bizOperationActor(ctx), bizOperationKey(ctx)})
	hash := sha256.Sum256(data)
	return uuid.NewSHA1(uuid.NameSpaceOID, identity).String(), hex.EncodeToString(hash[:]), nil
}

func originalLegacySubscription(receipt *bizbilling.LegacySubscriptionCreation) (*bizbilling.BizSubscription, error) {
	// Return a detached original response, never a mutable receipt or a later
	// paused/canceled subscription, and never restore old lifecycle fields.
	data, err := json.Marshal(receipt.Subscription)
	if err != nil {
		return nil, err
	}
	var original bizbilling.BizSubscription
	if err = json.Unmarshal(data, &original); err != nil {
		return nil, err
	}
	return &original, nil
}

func (s *BizLifecycleService) findLegacySubscriptionCreation(ctx context.Context, app, id, hash string) (*bizbilling.BizSubscription, bool, error) {
	if s.stores == nil {
		return nil, false, bizbilling.ErrReconciliationRequired
	}
	sub, err := s.stores.Subscriptions.Get(ctx, id)
	if apperrors.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	r := sub.LegacyCreation
	if sub.AppID != app || r == nil || r.RequestHash != hash {
		return nil, true, bizbilling.ErrIdempotencyConflict
	}
	if r.Subscription.ID != id || r.Subscription.AppID != app || r.Subscription.UserID != sub.UserID || r.Subscription.LegacyCreation != nil || r.Scope.AppID != app || r.Scope.UserID != sub.UserID {
		return nil, true, bizbilling.ErrReconciliationRequired
	}
	if r.Completed {
		original, err := originalLegacySubscription(r)
		return original, true, err
	}
	if s.gate != nil {
		state, err := s.gate.State(ctx, app)
		if err != nil {
			return nil, true, err
		}
		if state.LifecycleVersion != 1 {
			return nil, true, bizbilling.ErrReconciliationRequired
		}
	}
	result, err := s.finishLegacySubscription(ctx, sub)
	return result, true, err
}

func (s *BizLifecycleService) createLegacySubscription(ctx context.Context, id, hash string, original *bizbilling.BizSubscription, plan *bizbilling.Plan) (*bizbilling.BizSubscription, error) {
	if s.operations == nil || s.stores == nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	original.ID = id
	currency := plan.Currency
	if currency == "" {
		currency = s.defaultCurrency
	}
	r := &bizbilling.LegacySubscriptionCreation{RequestHash: hash, Subscription: *original, Scope: bizbilling.Scope{AppID: original.AppID, UserID: original.UserID, Currency: currency}}
	company := s.companyName(ctx, original.AppID)
	activationChannel, err := s.legacySubscriptionNotificationChannel(ctx, original.AppID, "biz_subscription_activated")
	if err != nil {
		return nil, err
	}
	r.Notifications = []bizbilling.NotificationIntent{{AppID: original.AppID, UserID: original.UserID, EventID: id, TemplateID: "biz_subscription_activated", Channel: activationChannel, Payload: map[string]string{"plan_name": plan.Name, "next_billing_date": original.CurrentPeriodEnd.Format("02 Jan 2006"), "company_name": company}}}
	if original.Status == bizbilling.SubscriptionStatusActive {
		invoiceChannel, err := s.legacySubscriptionNotificationChannel(ctx, original.AppID, "biz_invoice_issued")
		if err != nil {
			return nil, err
		}
		invoice, err := s.prepareLegacyInvoice(ctx, original.AppID, original.UserID, id, bizbilling.InvoiceTypeRecurring, s.subscriptionInvoiceItems(ctx, original, plan, true), currency, "")
		if err != nil {
			return nil, err
		}
		invoice.ID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(id+":first-invoice")).String()
		invoice.LegacySubscriptionCreationID = id
		profile, err := s.users.GetByID(ctx, original.UserID)
		if err != nil {
			return nil, err
		}
		now := original.CreatedAt
		invoice.CreatedAt, invoice.UpdatedAt, invoice.IssuedAt = now, now, &now
		invoice.Status = bizbilling.InvoiceStatusOpen
		invoice.IssuedSnapshot, err = invoiceIssueSnapshot(ctx, s.configSvc, profile, invoice, now)
		if err != nil {
			return nil, err
		}
		r.Invoice = invoice
		r.GatewayRequired = s.gateway != nil && invoice.AmountDuePaisa > 0
		if s.portalSvc != nil && s.portalSvc.portalBaseURL != "" {
			// Prepare a credential without persisting it. The winning receipt
			// fixes its hash/link before the idempotent portal projection.
			raw := make([]byte, 32)
			if _, err = rand.Read(raw); err != nil {
				return nil, err
			}
			token := "pt2_" + base64.RawURLEncoding.EncodeToString(raw)
			r.PortalToken = &bizbilling.PortalToken{ID: portalTokenDigest(token), Version: 2, AppID: original.AppID, UserID: original.UserID, CreatedAt: now, ExpiresAt: now.Add(DefaultPortalTokenTTL)}
			invoice.PaymentLink = fmt.Sprintf("%s/%s/invoices/%s", s.portalSvc.portalBaseURL, token, invoice.ID)
		}
		if invoice.TotalPaisa > 0 {
			r.Revenue = &bizbilling.RevenueSchedule{ID: uuid.NewSHA1(uuid.NameSpaceOID, []byte(id+":first-revenue")).String(), AppID: original.AppID, InvoiceID: invoice.ID, SubscriptionID: id, TotalPaisa: invoice.TotalPaisa, Entries: bizbilling.BuildRevenueSchedule(invoice.TotalPaisa, original.CurrentPeriodStart, original.CurrentPeriodEnd), CreatedAt: now, UpdatedAt: now}
			bizbilling.RecognizeThrough(r.Revenue, now)
		}
		r.Notifications = append(r.Notifications, bizbilling.NotificationIntent{AppID: original.AppID, UserID: original.UserID, EventID: id, InvoiceID: invoice.ID, TemplateID: "biz_invoice_issued", Channel: invoiceChannel, Payload: map[string]string{"amount": FormatPaisa(invoice.AmountDuePaisa, invoice.Currency), "company_name": company}})
	}
	pending := *original
	pending.Status, pending.LegacyCreation = bizbilling.SubscriptionStatusCreating, r
	if _, err := s.stores.Subscriptions.CreateIfAbsent(ctx, id, &pending); err != nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	result, _, err := s.findLegacySubscriptionCreation(ctx, original.AppID, id, hash)
	return result, err
}

func (s *BizLifecycleService) finishLegacySubscription(ctx context.Context, sub *bizbilling.BizSubscription) (*bizbilling.BizSubscription, error) {
	if s.operations == nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	r := sub.LegacyCreation
	if r.GatewayRequired && !r.GatewayDone {
		if s.gateway == nil || r.Invoice == nil {
			return nil, bizbilling.ErrReconciliationRequired
		}
		// A legacy provider offers no keyed lookup. Never reclaim a dispatch,
		// even after a timeout/process restart: it may already have succeeded.
		current, version, err := s.stores.Subscriptions.GetVersioned(ctx, sub.ID)
		if err != nil {
			return nil, err
		}
		r = current.LegacyCreation
		if r == nil || r.RequestHash != sub.LegacyCreation.RequestHash {
			return nil, bizbilling.ErrReconciliationRequired
		}
		if r.GatewayDone {
			sub = current
		} else {
			if r.GatewayDispatched {
				return nil, bizbilling.ErrReconciliationRequired
			}
			r.GatewayDispatched = true
			if err = s.stores.Subscriptions.ReplaceVersioned(ctx, sub.ID, current, version); err != nil {
				return nil, bizbilling.ErrReconciliationRequired
			}
			order, err := s.gateway.CreateOrder(ctx, sub.AppID, "bizinv", r.Invoice.AmountDuePaisa)
			if err != nil || order.OrderID == "" {
				return nil, bizbilling.ErrReconciliationRequired
			}
			sub, err = s.stores.Subscriptions.Update(ctx, sub.ID, func(saved *bizbilling.BizSubscription) error {
				if saved.LegacyCreation == nil || saved.LegacyCreation.RequestHash != r.RequestHash {
					return bizbilling.ErrReconciliationRequired
				}
				saved.LegacyCreation.Invoice.GatewayOrderID = order.OrderID
				saved.LegacyCreation.GatewayDone = true
				return nil
			})
			if err != nil {
				return nil, bizbilling.ErrReconciliationRequired
			}
		}
		r = sub.LegacyCreation
	}
	if r.PortalToken != nil {
		created, err := s.stores.PortalTokens.CreateIfAbsent(ctx, r.PortalToken.ID, r.PortalToken)
		if err != nil {
			return nil, bizbilling.ErrReconciliationRequired
		}
		if !created {
			token, err := s.stores.PortalTokens.Get(ctx, r.PortalToken.ID)
			if err != nil || token.AppID != sub.AppID || token.UserID != sub.UserID || !token.ExpiresAt.Equal(r.PortalToken.ExpiresAt) {
				return nil, bizbilling.ErrReconciliationRequired
			}
			// In particular, do not overwrite a token revoked since creation.
		}
	}
	if r.Invoice != nil {
		created, err := s.stores.Invoices.CreateIfAbsent(ctx, r.Invoice.ID, r.Invoice)
		if err != nil {
			return nil, bizbilling.ErrReconciliationRequired
		}
		if !created {
			invoice, err := s.stores.Invoices.Get(ctx, r.Invoice.ID)
			if err != nil || invoice.AppID != sub.AppID || invoice.UserID != sub.UserID || invoice.SubscriptionID != sub.ID || invoice.TotalPaisa != r.Invoice.TotalPaisa || invoice.GatewayOrderID != r.Invoice.GatewayOrderID {
				return nil, bizbilling.ErrReconciliationRequired
			}
		}
	}
	if r.Revenue != nil {
		if _, err := s.stores.RevenueSchedules.CreateIfAbsent(ctx, r.Revenue.ID, r.Revenue); err != nil {
			return nil, bizbilling.ErrReconciliationRequired
		}
	}
	for _, intent := range r.Notifications {
		if err := s.operations.notificationOutbox.Enqueue(ctx, r.Scope, 0, intent, r.Subscription.CreatedAt); err != nil {
			return nil, bizbilling.ErrReconciliationRequired
		}
	}
	_, err := s.stores.Subscriptions.Update(ctx, sub.ID, func(saved *bizbilling.BizSubscription) error {
		if saved.LegacyCreation == nil || saved.LegacyCreation.RequestHash != r.RequestHash {
			return bizbilling.ErrReconciliationRequired
		}
		if saved.LegacyCreation.Completed {
			return nil
		}
		if saved.Status != bizbilling.SubscriptionStatusCreating {
			return bizbilling.ErrReconciliationRequired
		}
		saved.Status = r.Subscription.Status
		saved.LegacyCreation.Completed = true
		return nil
	})
	if err != nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	return originalLegacySubscription(r)
}

func (s *BizLifecycleService) legacySubscriptionNotificationChannel(ctx context.Context, app, name string) (string, error) {
	if s.notifier != nil && s.notifier.templateRepo != nil {
		tmpl, err := s.notifier.templateRepo.GetByAppAndName(ctx, app, name, "en")
		if err == nil && tmpl != nil {
			if tmpl.AppID != app || tmpl.Channel == "" {
				return "", bizbilling.ErrReconciliationRequired
			}
			return tmpl.Channel, nil
		}
		if err != nil && !apperrors.IsNotFound(err) {
			return "", err
		}
	}
	return bizTemplateSeeds[name].Channel, nil
}

// Historical invoices have no marker and incur no additional read. A new
// first invoice is not operational until its owning creation is complete.
func (s *BizLifecycleService) requireLegacyInvoiceCreation(ctx context.Context, invoice *bizbilling.BizInvoice) error {
	if invoice.LegacySubscriptionCreationID == "" {
		return nil
	}
	if s.stores == nil || invoice.LegacySubscriptionCreationID != invoice.SubscriptionID {
		return bizbilling.ErrReconciliationRequired
	}
	sub, err := s.stores.Subscriptions.Get(ctx, invoice.SubscriptionID)
	if err != nil || sub.AppID != invoice.AppID || sub.UserID != invoice.UserID || sub.LegacyCreation == nil || !sub.LegacyCreation.Completed || sub.LegacyCreation.Invoice == nil || sub.LegacyCreation.Invoice.ID != invoice.ID {
		return bizbilling.ErrReconciliationRequired
	}
	return nil
}
