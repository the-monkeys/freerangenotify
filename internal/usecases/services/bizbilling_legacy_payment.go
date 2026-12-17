package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

func legacyPaymentIdentity(ctx context.Context, appID, invoiceID string, req *bizbilling.RecordPaymentRequest) (string, string) {
	identity, _ := json.Marshal([]string{"legacy-payment-v1", appID, invoiceID, bizOperationActor(ctx), bizOperationKey(ctx)})
	data, _ := json.Marshal(req)
	hash := sha256.Sum256(data)
	return uuid.NewSHA1(uuid.NameSpaceOID, identity).String(), hex.EncodeToString(hash[:])
}

func legacyPaymentReceipt(invoice *bizbilling.BizInvoice, id, hash string) (*bizbilling.LegacyPaymentApplication, error) {
	for i := range invoice.LegacyPayments {
		receipt := &invoice.LegacyPayments[i]
		if receipt.Payment.ID != id {
			continue
		}
		if receipt.RequestHash != hash {
			return nil, bizbilling.ErrIdempotencyConflict
		}
		return receipt, nil
	}
	return nil, nil
}

func (s *BizLifecycleService) recordLegacyPayment(ctx context.Context, appID, invoiceID string, req *bizbilling.RecordPaymentRequest) (*bizbilling.BizPayment, error) {
	if s.operations == nil || s.stores == nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	if req.AmountPaisa < 0 || req.TDSPaisa < 0 {
		return nil, bizbilling.ErrInvalidMoney
	}
	id, requestHash := legacyPaymentIdentity(ctx, appID, invoiceID, req)
	now, company := time.Now().UTC(), s.companyName(ctx, appID)
	invoice, err := s.updateOwnedInvoice(ctx, appID, invoiceID, func(inv *bizbilling.BizInvoice) error {
		for _, receipt := range inv.LegacyPayments {
			if receipt.Payment.ID == id {
				if receipt.RequestHash != requestHash {
					return bizbilling.ErrIdempotencyConflict
				}
				return nil
			}
		}
		if !bizbilling.PayableStatuses[inv.Status] {
			return apperrors.BadRequest("invoice is not payable in its current status")
		}
		amount := req.AmountPaisa
		if amount == 0 {
			amount = inv.AmountDuePaisa
		}
		if amount <= 0 {
			return apperrors.BadRequest("payment amount must be greater than 0")
		}
		settled, err := bizbilling.CheckedAdd(amount, req.TDSPaisa)
		if err != nil {
			return err
		}
		paid, err := bizbilling.CheckedAdd(inv.AmountPaidPaisa, amount)
		if err != nil {
			return err
		}
		if inv.AmountDuePaisa < 0 {
			return bizbilling.ErrReconciliationRequired
		}
		tds, err := bizbilling.CheckedAdd(inv.TDSPaisa, req.TDSPaisa)
		if err != nil {
			return err
		}
		payment := bizbilling.BizPayment{ID: id, AppID: appID, UserID: inv.UserID, InvoiceIDs: []string{invoiceID}, AmountPaisa: amount, Currency: inv.Currency, Method: req.Method, GatewayPaymentID: req.GatewayTxnID, Reference: req.Reference, Status: bizbilling.PaymentStatusSuccess, TDSPaisa: req.TDSPaisa, Notes: req.Notes, CreatedAt: now, UpdatedAt: now}
		if req.Method == "gateway" || req.GatewayTxnID != "" {
			payment.Gateway = "razorpay"
		}
		receipt := bizbilling.LegacyPaymentApplication{RequestHash: requestHash, Payment: payment}
		inv.AmountPaidPaisa = paid
		inv.TDSPaisa = tds
		if settled >= inv.AmountDuePaisa {
			receipt.ExcessPaisa = settled - inv.AmountDuePaisa
			excess, err := bizbilling.CheckedAdd(inv.ExcessPaidPaisa, receipt.ExcessPaisa)
			if err != nil {
				return err
			}
			inv.ExcessPaidPaisa = excess
			inv.AmountDuePaisa, inv.Status, inv.PaidAt = 0, bizbilling.InvoiceStatusPaid, &now
		} else {
			inv.AmountDuePaisa -= settled
			inv.Status = bizbilling.InvoiceStatusPartiallyPaid
		}
		receipt.Notification = bizbilling.NotificationIntent{AppID: appID, UserID: inv.UserID, EventID: id, InvoiceID: invoiceID, TemplateID: "biz_payment_received", Channel: "email", Payload: map[string]string{"invoice_number": inv.InvoiceNumber, "amount": FormatPaisa(amount, inv.Currency), "company_name": company}}
		inv.LegacyPayments = append(inv.LegacyPayments, receipt)
		inv.UpdatedAt = now
		return nil
	})
	if err != nil {
		return nil, err
	}
	receipt, err := legacyPaymentReceipt(invoice, id, requestHash)
	if err != nil {
		return nil, err
	}
	if receipt == nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	return s.finishLegacyPayment(ctx, invoice, receipt)
}

func (s *BizLifecycleService) finishLegacyPayment(ctx context.Context, invoice *bizbilling.BizInvoice, receipt *bizbilling.LegacyPaymentApplication) (result *bizbilling.BizPayment, failure error) {
	// The invoice already committed this money. Any remaining write failure is
	// recoverable with the same key, never a rejection that permits a new action.
	defer func() {
		if failure != nil {
			s.logger.Warn("bizbilling: legacy payment projection pending", zap.String("payment_id", receipt.Payment.ID), zap.Error(failure))
			failure = bizbilling.ErrReconciliationRequired
		}
	}()
	if s.operations == nil || s.stores == nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	id, appID, now := receipt.Payment.ID, invoice.AppID, time.Now().UTC()
	// Projection is create-only. Replaying a payment must not undo a later refund.
	created, err := s.stores.Payments.CreateIfAbsent(ctx, id, &receipt.Payment)
	if err != nil {
		return nil, err
	}
	if !created {
		stored, err := s.stores.Payments.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if stored.AppID != appID || stored.UserID != receipt.Payment.UserID || stored.AmountPaisa != receipt.Payment.AmountPaisa || stored.Currency != receipt.Payment.Currency || !slices.Equal(stored.InvoiceIDs, receipt.Payment.InvoiceIDs) {
			return nil, bizbilling.ErrReconciliationRequired
		}
	}
	if receipt.ExcessPaisa > 0 {
		_, err = s.operations.profiles.Update(ctx, invoice.UserID, func(profile *user.User) error {
			if profile.AppID != appID {
				return apperrors.NotFound("user", invoice.UserID)
			}
			if slices.Contains(profile.LegacyCreditIDs, id) {
				return nil
			}
			balance, err := bizbilling.CheckedAdd(profile.BalancePaisa, receipt.ExcessPaisa)
			if err != nil {
				return err
			}
			profile.BalancePaisa = balance
			profile.LegacyCreditIDs = append(profile.LegacyCreditIDs, id)
			profile.UpdatedAt = now
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if invoice.Status == bizbilling.InvoiceStatusPaid && invoice.SubscriptionID != "" && invoice.PaidAt != nil && invoice.PaidAt.Equal(receipt.Payment.CreatedAt) {
		_, err = s.updateOwnedSubscription(ctx, appID, invoice.SubscriptionID, func(sub *bizbilling.BizSubscription) error {
			if slices.Contains(sub.LegacyRecoveryIDs, id) {
				return nil
			}
			if sub.Status == bizbilling.SubscriptionStatusPastDue && !sub.CurrentPeriodStart.After(receipt.Payment.CreatedAt) {
				sub.Status, sub.UpdatedAt = bizbilling.SubscriptionStatusActive, now
			}
			sub.LegacyRecoveryIDs = append(sub.LegacyRecoveryIDs, id)
			return nil
		})
		if err != nil {
			s.logger.Warn("bizbilling: subscription recovery deferred", zap.String("invoice_id", invoice.ID), zap.Error(err))
		}
	}
	if err = s.operations.notificationOutbox.Enqueue(ctx, invoice.FinancialScope(), 0, receipt.Notification, receipt.Payment.CreatedAt); err != nil {
		return nil, err
	}
	return &receipt.Payment, nil
}

// A completed legacy action stays replayable after cutover. Missing effects
// require reconciliation; never send that old action through the new journal.
func (s *BizLifecycleService) completedLegacyPayment(ctx context.Context, invoice *bizbilling.BizInvoice, receipt *bizbilling.LegacyPaymentApplication) (*bizbilling.BizPayment, error) {
	if s.operations == nil || s.stores == nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	payment, err := s.stores.Payments.Get(ctx, receipt.Payment.ID)
	if err != nil || payment.AppID != invoice.AppID || payment.UserID != invoice.UserID || payment.AmountPaisa != receipt.Payment.AmountPaisa {
		return nil, bizbilling.ErrReconciliationRequired
	}
	if receipt.ExcessPaisa > 0 {
		profile, err := s.operations.profiles.Get(ctx, invoice.UserID)
		if err != nil || profile.AppID != invoice.AppID || !slices.Contains(profile.LegacyCreditIDs, payment.ID) {
			return nil, bizbilling.ErrReconciliationRequired
		}
	}
	row, err := s.operations.notificationOutbox.Records.Get(ctx, bizbilling.NotificationIntentID(receipt.Notification))
	if err != nil || row.Scope != invoice.FinancialScope() || row.Intent.EventID != payment.ID {
		return nil, bizbilling.ErrReconciliationRequired
	}
	return &receipt.Payment, nil
}
