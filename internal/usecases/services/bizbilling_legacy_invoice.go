package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
)

func legacyInvoiceIdentity(ctx context.Context, appID string, req *bizbilling.CreateInvoiceRequest) (string, string, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return "", "", apperrors.BadRequest("Invoice metadata must be JSON-compatible")
	}
	identity, _ := json.Marshal([]string{"legacy-invoice-v1", appID, bizOperationActor(ctx), bizOperationKey(ctx)})
	hash := sha256.Sum256(data)
	return uuid.NewSHA1(uuid.NameSpaceOID, identity).String(), hex.EncodeToString(hash[:]), nil
}

func (s *BizLifecycleService) findLegacyInvoiceCreation(ctx context.Context, appID, id, hash string) (*bizbilling.BizInvoice, bool, error) {
	if s.stores == nil {
		return nil, false, bizbilling.ErrReconciliationRequired
	}
	invoice, err := s.stores.Invoices.Get(ctx, id)
	if apperrors.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if invoice.AppID != appID || invoice.LegacyCreation == nil || invoice.LegacyCreation.RequestHash != hash {
		return nil, true, bizbilling.ErrIdempotencyConflict
	}
	original := &invoice.LegacyCreation.Invoice
	if original.ID != id || original.AppID != appID || original.LegacyCreation != nil {
		return nil, true, bizbilling.ErrReconciliationRequired
	}
	return original, true, nil
}

func (s *BizLifecycleService) createLegacyInvoice(ctx context.Context, appID, id, hash string, req *bizbilling.CreateInvoiceRequest) (*bizbilling.BizInvoice, error) {
	// The legacy calculator normalizes line items in place. Keep the original
	// request stable so a caller can retry the same request object unchanged.
	items := append([]bizbilling.InvoiceLineItem(nil), req.LineItems...)
	invoice, err := s.prepareLegacyInvoice(ctx, appID, req.UserID, "", bizbilling.InvoiceTypeOneTime, items, req.Currency, req.PaymentTerms)
	if err != nil {
		return nil, err
	}
	invoice.ID, invoice.Notes, invoice.Metadata = id, req.Notes, req.Metadata
	original := *invoice
	original.LegacyCreation = nil
	invoice.LegacyCreation = &bizbilling.LegacyInvoiceCreation{RequestHash: hash, Invoice: original}
	created, err := s.stores.Invoices.CreateIfAbsent(ctx, id, invoice)
	if err != nil {
		return nil, err
	}
	if created {
		return &original, nil
	}
	// Another request won the create. Never overwrite its invoice or number.
	replay, found, err := s.findLegacyInvoiceCreation(ctx, appID, id, hash)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, bizbilling.ErrReconciliationRequired
	}
	return replay, nil
}
