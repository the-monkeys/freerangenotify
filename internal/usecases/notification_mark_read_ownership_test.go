package usecases

import (
	"context"
	stderrors "errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
)

type readOwnershipLookup struct {
	*fullMockNotifRepo
	lookupErr error
	nilResult bool
	writes    [][]string
}

func (r *readOwnershipLookup) GetByID(ctx context.Context, id string) (*notification.Notification, error) {
	if id == "unverified" {
		if r.nilResult {
			return nil, nil
		}
		return nil, r.lookupErr
	}
	return r.fullMockNotifRepo.GetByID(ctx, id)
}
func (r *readOwnershipLookup) BulkUpdateStatus(_ context.Context, ids []string, _ notification.Status) error {
	r.writes = append(r.writes, append([]string(nil), ids...))
	return nil
}

func TestNotificationMarkReadAbortsUnverifiedLookupBeforeAnyWrite(t *testing.T) {
	for _, nilResult := range []bool{false, true} {
		for _, first := range []bool{false, true} {
			t.Run(fmt.Sprintf("nil=%v/first=%v", nilResult, first), func(t *testing.T) {
				r := &readOwnershipLookup{fullMockNotifRepo: newFullMockNotifRepo(), lookupErr: stderrors.New("private storage endpoint unavailable"), nilResult: nilResult}
				seedNotification(r.fullMockNotifRepo, "owned", "app-1", "user-1", notification.StatusSent)
				s := newMethodTestService(r.fullMockNotifRepo, nil)
				s.notificationRepo = r
				ids := []string{"owned", "unverified"}
				if first {
					ids = []string{"unverified", "owned"}
				}
				var err error
				require.NotPanics(t, func() { err = s.MarkRead(context.Background(), ids, "app-1", "user-1") })
				require.Error(t, err)
				require.True(t, apperrors.IsRetryableError(err))
				require.NotContains(t, err.Error(), "private storage")
				require.Empty(t, r.writes, "a failed ownership lookup must not send the original unverified ID to a bulk write")
			})
		}
	}
}

func TestNotificationMarkReadMissingRowsNeverEnterBulkWrite(t *testing.T) {
	for _, missing := range []error{apperrors.NotFound("notifications", "unverified"), fmt.Errorf("wrapped: %w", notification.ErrNotificationNotFound)} {
		r := &readOwnershipLookup{fullMockNotifRepo: newFullMockNotifRepo(), lookupErr: missing}
		seedNotification(r.fullMockNotifRepo, "owned", "app-1", "user-1", notification.StatusSent)
		s := newMethodTestService(r.fullMockNotifRepo, nil)
		s.notificationRepo = r
		require.NoError(t, s.MarkRead(context.Background(), []string{"unverified", "owned"}, "app-1", "user-1"))
		require.Equal(t, [][]string{{"owned"}}, r.writes)
		r.writes = nil
		require.NoError(t, s.MarkRead(context.Background(), []string{"unverified"}, "app-1", "user-1"))
		require.Empty(t, r.writes)
	}
}

func TestNotificationMarkReadMixedForeignRowsRefuseWholeWrite(t *testing.T) {
	for _, foreignApp := range []bool{false, true} {
		r := &readOwnershipLookup{fullMockNotifRepo: newFullMockNotifRepo()}
		seedNotification(r.fullMockNotifRepo, "owned", "app-1", "user-1", notification.StatusSent)
		app, userID := "app-1", "other-user"
		if foreignApp {
			app, userID = "other-app", "user-1"
		}
		seedNotification(r.fullMockNotifRepo, "foreign", app, userID, notification.StatusSent)
		s := newMethodTestService(r.fullMockNotifRepo, nil)
		s.notificationRepo = r
		require.Error(t, s.MarkRead(context.Background(), []string{"owned", "foreign"}, "app-1", "user-1"))
		require.Empty(t, r.writes)
	}
}

func TestNotificationMarkReadInfrastructureNotFoundIsNotAMissingRow(t *testing.T) {
	r := &readOwnershipLookup{fullMockNotifRepo: newFullMockNotifRepo(), lookupErr: stderrors.New("private storage index not found")}
	seedNotification(r.fullMockNotifRepo, "owned", "app-1", "user-1", notification.StatusSent)
	s := newMethodTestService(r.fullMockNotifRepo, nil)
	s.notificationRepo = r
	err := s.MarkRead(context.Background(), []string{"owned", "unverified"}, "app-1", "user-1")
	require.Error(t, err)
	require.True(t, apperrors.IsRetryableError(err))
	require.NotContains(t, err.Error(), "private storage")
	require.Empty(t, r.writes)
}
