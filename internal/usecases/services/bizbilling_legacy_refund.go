package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
)

func legacyRefundIdentity(ctx context.Context, appID, paymentID string, req *bizbilling.RefundPaymentRequest) (string, string) {
	identity, _ := json.Marshal([]string{"legacy-refund-v1", appID, paymentID, bizOperationActor(ctx), bizOperationKey(ctx)})
	return uuid.NewSHA1(uuid.NameSpaceOID, identity).String(), refundRequestHash(paymentID, *req)
}

func legacyRefundReceipt(payment *bizbilling.BizPayment, id, hash string) (*bizbilling.LegacyRefundApplication, error) {
	for i := range payment.LegacyRefunds {
		receipt := &payment.LegacyRefunds[i]
		if receipt.ID == id {
			if receipt.RequestHash != hash {
				return nil, bizbilling.ErrIdempotencyConflict
			}
			return receipt, nil
		}
	}
	return nil, nil
}

func (s *BizLifecycleService) finishLegacyRefund(ctx context.Context, payment *bizbilling.BizPayment, receipt *bizbilling.LegacyRefundApplication) (*bizbilling.BizPayment, error) {
	if s.operations == nil || s.operations.notificationOutbox == nil {
		return nil, bizbilling.ErrReconciliationRequired
	}
	if err := s.operations.notificationOutbox.Enqueue(ctx, payment.FinancialScope(), 0, receipt.Notification, receipt.Payment.UpdatedAt); err != nil {
		// The refund already committed. Preserve its key until delivery work is admitted.
		return nil, bizbilling.ErrReconciliationRequired
	}
	return &receipt.Payment, nil
}

func (s *BizLifecycleService) refundLegacyPayment(ctx context.Context, appID, paymentID string, req *bizbilling.RefundPaymentRequest) (*bizbilling.BizPayment, error) {
	keyed := bizOperationKey(ctx) != ""
	if s.stores == nil || (keyed && s.operations == nil) {
		return nil, bizbilling.ErrReconciliationRequired
	}
	id, hash := legacyRefundIdentity(ctx, appID, paymentID, req)
	now, company := time.Now().UTC(), s.companyName(ctx, appID)
	var amount int64
	payment, err := s.stores.Payments.Update(ctx, paymentID, func(p *bizbilling.BizPayment) error {
		if p.AppID != appID {
			return apperrors.NotFound("payment", paymentID)
		}
		if keyed {
			receipt, err := legacyRefundReceipt(p, id, hash)
			if err != nil || receipt != nil {
				return err
			}
		}
		if p.Status != bizbilling.PaymentStatusSuccess {
			return apperrors.BadRequest("only successful payments can be refunded")
		}
		if p.RefundedPaisa < 0 || p.AmountPaisa < p.RefundedPaisa {
			return bizbilling.ErrReconciliationRequired
		}
		refundable := p.AmountPaisa - p.RefundedPaisa
		amount = req.AmountPaisa
		if amount == 0 {
			amount = refundable
		}
		if amount <= 0 || amount > refundable {
			return apperrors.BadRequest("invalid refund amount")
		}
		p.RefundedPaisa += amount // bounded above by AmountPaisa
		if p.RefundedPaisa == p.AmountPaisa {
			p.Status = bizbilling.PaymentStatusRefunded
		}
		p.UpdatedAt = now
		if keyed {
			snapshot := *p
			snapshot.LegacyRefunds = nil
			intent := bizbilling.NotificationIntent{AppID: appID, UserID: p.UserID, EventID: id, PaymentID: paymentID, TemplateID: "biz_refund_processed", Channel: "email", Payload: map[string]string{"amount": FormatPaisa(amount, p.Currency), "company_name": company}}
			p.LegacyRefunds = append(p.LegacyRefunds, bizbilling.LegacyRefundApplication{ID: id, RequestHash: hash, Payment: snapshot, Notification: intent})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if keyed {
		receipt, err := legacyRefundReceipt(payment, id, hash)
		if err != nil || receipt == nil {
			return nil, bizbilling.ErrReconciliationRequired
		}
		return s.finishLegacyRefund(ctx, payment, receipt)
	}
	// Older clients keep independent actions and their existing notification behavior.
	s.notifier.Send(ctx, appID, payment.UserID, "biz_refund_processed", "", map[string]interface{}{"amount": FormatPaisa(amount, payment.Currency), "company_name": company})
	return payment, nil
}
