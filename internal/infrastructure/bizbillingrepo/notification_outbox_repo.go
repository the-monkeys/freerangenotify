package bizbillingrepo

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/bizbilling"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/repository"
	"go.uber.org/zap"
)

const NotificationOutboxIndex = "frn_biz_notification_outbox"

type NotificationOutboxRepo struct {
	Records *Store[bizbilling.NotificationDelivery]
}

func NewNotificationOutboxRepo(es *elasticsearch.Client, logger *zap.Logger) *NotificationOutboxRepo {
	return &NotificationOutboxRepo{Records: NewStore[bizbilling.NotificationDelivery](es, NotificationOutboxIndex, logger, repository.RefreshFalse)}
}

// Historical facts are unchanged. Only the new required checkpoint generates
// delivery work; upgrading must not resend a backlog of old invoices.
func (r *NotificationOutboxRepo) Materialize(ctx context.Context, event bizbilling.JournalEvent) error {
	if event.SchemaVersion < 5 {
		return nil
	}
	for _, intent := range event.Notifications {
		if intent.EventID != event.ID {
			return bizbilling.ErrReconciliationRequired
		}
		if err := r.Enqueue(ctx, event.Scope, event.Sequence, intent, event.CreatedAt); err != nil {
			return err
		}
	}
	return nil
}

// Enqueue admits one immutable intent. Sequence zero is reserved for a legacy
// financial action with an atomic application receipt on its invoice/payment;
// dispatch verifies that receipt instead of requiring an upgraded stream.
func (r *NotificationOutboxRepo) Enqueue(ctx context.Context, scope bizbilling.Scope, sequence int64, intent bizbilling.NotificationIntent, createdAt time.Time) error {
	if intent.AppID != scope.AppID || intent.UserID != scope.UserID || intent.EventID == "" || intent.TemplateID == "" || intent.Channel == "" {
		return bizbilling.ErrReconciliationRequired
	}
	for key := range intent.Payload {
		if strings.Contains(strings.ToLower(key), "token") || strings.Contains(strings.ToLower(key), "secret") || key == "payment_link" || key == "portal_link" {
			return bizbilling.ErrReconciliationRequired
		}
	}
	id := bizbilling.NotificationIntentID(intent)
	row := &bizbilling.NotificationDelivery{ID: id, AppID: intent.AppID, Scope: scope, Sequence: sequence, Intent: intent, NotificationID: uuid.NewSHA1(uuid.NameSpaceOID, []byte("biz-notification:"+id)).String(), Status: "pending", NextAttemptAt: createdAt, CreatedAt: createdAt, UpdatedAt: createdAt}
	created, err := r.Records.CreateIfAbsent(ctx, id, row)
	if err != nil {
		return err
	}
	if !created {
		saved, err := r.Records.Get(ctx, id)
		if err != nil {
			return err
		}
		a, _ := json.Marshal(saved.Intent)
		b, _ := json.Marshal(intent)
		if saved.Scope != row.Scope || saved.Sequence != row.Sequence || string(a) != string(b) || saved.NotificationID != row.NotificationID {
			return bizbilling.ErrReconciliationRequired
		}
	}
	return nil
}
