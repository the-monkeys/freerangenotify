package usecases

import (
	"context"
	stderrors "errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	queueinfra "github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	pkgerrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

type recipientOwnershipQueue struct {
	mockQueue
	calls int
}

func (q *recipientOwnershipQueue) Enqueue(context.Context, queueinfra.NotificationQueueItem) error {
	q.calls++
	return nil
}
func (q *recipientOwnershipQueue) EnqueuePriority(context.Context, queueinfra.NotificationQueueItem) error {
	q.calls++
	return nil
}
func (q *recipientOwnershipQueue) EnqueueScheduled(context.Context, queueinfra.NotificationQueueItem, time.Time) error {
	q.calls++
	return nil
}
func (q *recipientOwnershipQueue) EnqueueBatch(_ context.Context, items []queueinfra.NotificationQueueItem) error {
	q.calls += len(items)
	return nil
}

type recipientOwnershipLookup struct {
	user.Repository
	read    func() (*user.User, error)
	creates int
}

func (r *recipientOwnershipLookup) GetByID(context.Context, string) (*user.User, error) {
	return r.read()
}
func (r *recipientOwnershipLookup) GetByEmail(context.Context, string, string) (*user.User, error) {
	return r.read()
}
func (r *recipientOwnershipLookup) GetByExternalID(context.Context, string, string) (*user.User, error) {
	return r.read()
}
func (r *recipientOwnershipLookup) Create(context.Context, *user.User) error { r.creates++; return nil }

func TestNotificationRecipientOwnershipRefusesForeignUUIDBeforePersistence(t *testing.T) {
	for _, channel := range []notification.Channel{notification.ChannelEmail, notification.ChannelInApp} {
		t.Run(string(channel), func(t *testing.T) {
			id := "00000000-0000-4000-8000-000000000001"
			foreign := &user.User{UserID: id, AppID: "another-app", Email: "private@example.test"}
			s, repo, _ := newServiceForTest(map[string]*user.User{id: foreign})
			queue := &recipientOwnershipQueue{}
			s.queue = queue
			result, err := s.Send(context.Background(), notification.SendRequest{AppID: "app-1", UserID: id, Channel: channel, Priority: notification.PriorityNormal, Title: "Notice", Body: "Hello"})
			if err == nil {
				t.Logf("foreign acceptance: notification=%t persisted=%d", result != nil, len(repo.created))
			}
			require.Error(t, err)
			require.NotContains(t, err.Error(), foreign.Email)
			require.Empty(t, repo.created)
			require.Zero(t, queue.calls)
		})
	}
}

func TestNotificationRecipientOwnershipRetainsOwnedUUID(t *testing.T) {
	id := "00000000-0000-4000-8000-000000000001"
	s, repo, _ := newServiceForTest(map[string]*user.User{id: {UserID: id, AppID: "app-1", Email: "owned@example.test"}})
	queue := &recipientOwnershipQueue{}
	s.queue = queue
	result, err := s.Send(context.Background(), notification.SendRequest{AppID: "app-1", UserID: id, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, Title: "Notice", Body: "Hello"})
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, repo.created, 1)
	require.Equal(t, 1, queue.calls)
}

func TestNotificationRecipientOwnershipQuickLookupFailureNeverCreatesOrSends(t *testing.T) {
	for _, to := range []string{"00000000-0000-4000-8000-000000000001", "fresh@example.test"} {
		t.Run(to, func(t *testing.T) {
			r := &recipientOwnershipLookup{read: func() (*user.User, error) { return nil, fmt.Errorf("database unavailable private@example.test") }}
			var sends int
			notifs := &mockNotifService{sendFn: func(context.Context, notification.SendRequest) (*notification.Notification, error) {
				sends++
				return &notification.Notification{}, nil
			}}
			templates := &mockTemplateRepoQS{templates: map[string]*templateDomain.Template{"owned-template": {ID: "t", AppID: "app-1", Channel: "email"}}}
			s := NewQuickSendService(notifs, r, templates, nil, zap.NewNop())
			_, err := s.Send(context.Background(), "app-1", &dto.QuickSendRequest{To: to, Template: "owned-template"})
			require.Error(t, err)
			var classified *pkgerrors.AppError
			require.True(t, stderrors.As(err, &classified))
			require.GreaterOrEqual(t, classified.GetHTTPStatus(), 500)
			require.True(t, classified.Retryable)
			require.NotContains(t, err.Error(), "private@example.test")
			require.Zero(t, r.creates)
			require.Zero(t, sends)
		})
	}
}

func TestNotificationRecipientOwnershipRechecksTheLoadedProfile(t *testing.T) {
	for _, missing := range []bool{false, true} {
		t.Run(fmt.Sprint(missing), func(t *testing.T) {
			id := "00000000-0000-4000-8000-000000000001"
			s, repo, _ := newServiceForTest(nil)
			queue := &recipientOwnershipQueue{}
			s.queue = queue
			reads := 0
			s.userRepo = &recipientOwnershipLookup{read: func() (*user.User, error) {
				reads++
				if reads == 1 {
					return &user.User{UserID: id, AppID: "app-1", Email: "owned@example.test"}, nil
				}
				if missing {
					return nil, nil
				}
				return &user.User{UserID: id, AppID: "foreign-app", Email: "private@example.test"}, nil
			}}
			_, err := s.Send(context.Background(), notification.SendRequest{AppID: "app-1", UserID: id, Channel: notification.ChannelEmail, Priority: notification.PriorityNormal, Title: "Notice", Body: "Hello"})
			require.Error(t, err)
			require.NotContains(t, err.Error(), "private@example.test")
			require.Equal(t, 2, reads)
			require.Empty(t, repo.created)
			require.Zero(t, queue.calls)
		})
	}
}

func TestNotificationRecipientOwnershipLookupFailureRemainsRetryable(t *testing.T) {
	for _, cause := range []error{fmt.Errorf("database unavailable private@example.test"), context.Canceled} {
		s, _, _ := newServiceForTest(nil)
		s.userRepo = &recipientOwnershipLookup{read: func() (*user.User, error) { return nil, cause }}
		_, err := s.resolveUserID(context.Background(), "app-1", "00000000-0000-4000-8000-000000000001")
		require.Error(t, err)
		var classified *pkgerrors.AppError
		require.True(t, stderrors.As(err, &classified))
		require.GreaterOrEqual(t, classified.GetHTTPStatus(), 500)
		require.True(t, classified.Retryable)
		require.NotContains(t, err.Error(), "private@example.test")
	}
}

func TestNotificationRecipientOwnershipUnknownUUIDDoesNotResolve(t *testing.T) {
	id := "00000000-0000-4000-8000-000000000001"
	for _, users := range []map[string]*user.User{{}, {id: nil}} {
		s, _, _ := newServiceForTest(users)
		resolved, err := s.resolveUserID(context.Background(), "app-1", id)
		require.Error(t, err)
		require.Empty(t, resolved)
	}
}
