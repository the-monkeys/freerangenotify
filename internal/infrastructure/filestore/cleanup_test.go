package filestore_test

import (
	"context"
	"errors"
	"testing"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	domainfile "github.com/the-monkeys/freerangenotify/internal/domain/file"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/filestore"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
)

type cleanupSet struct {
	redis.Cmdable
	entry string
}

func (s *cleanupSet) SAdd(_ context.Context, key string, values ...interface{}) *redis.IntCmd {
	if key != "frn:file_cleanup" {
		panic("unexpected queue")
	}
	s.entry = values[0].(string)
	return redis.NewIntResult(1, nil)
}
func (s *cleanupSet) SRandMemberN(_ context.Context, key string, count int64) *redis.StringSliceCmd {
	if key != "frn:file_cleanup" || count != 10 {
		panic("unexpected batch")
	}
	if s.entry == "" {
		return redis.NewStringSliceResult(nil, nil)
	}
	return redis.NewStringSliceResult([]string{s.entry}, nil)
}
func (s *cleanupSet) SRem(_ context.Context, key string, values ...interface{}) *redis.IntCmd {
	if key != "frn:file_cleanup" || values[0] != s.entry {
		panic("unexpected acknowledgement")
	}
	s.entry = ""
	return redis.NewIntResult(1, nil)
}

type cleanupRepo struct {
	domainfile.Repository
	item *domainfile.FileObject
}

func (r *cleanupRepo) GetByID(context.Context, string, string) (*domainfile.FileObject, error) {
	return r.item, nil
}
func (r *cleanupRepo) Delete(context.Context, string, string) error { r.item = nil; return nil }

type cleanupStore struct {
	domainfile.FileStore
	err   error
	calls []string
}

func (s *cleanupStore) Delete(_ context.Context, app, id string) error {
	s.calls = append(s.calls, app+"|"+id)
	return s.err
}

func TestFileCleanupRetriesConfirmedDeletionOnly(t *testing.T) {
	for _, result := range []error{nil, domainfile.ErrFileNotFound} {
		ctx := context.Background()
		storage := &cleanupStore{err: errors.New("temporary storage failure")}
		repo := &cleanupRepo{item: &domainfile.FileObject{AppID: "rowan", FileID: "file_cards"}}
		set := &cleanupSet{}
		queue := filestore.NewCleanupQueue(set, zap.NewNop())
		api := services.NewFileService(storage, repo, services.FileServiceConfig{}, nil)
		api.SetCleanupEnqueuer(queue)
		require.ErrorIs(t, api.Delete(ctx, "other", "file_cards"), domainfile.ErrFileNotFound)
		require.Empty(t, storage.calls)
		require.Empty(t, set.entry)
		require.NoError(t, api.Delete(ctx, "rowan", "file_cards"))
		require.Nil(t, repo.item)
		require.Equal(t, "rowan|file_cards", set.entry)
		queue.Drain(ctx, storage)
		require.Equal(t, "rowan|file_cards", set.entry)
		storage.err = result
		queue.Drain(ctx, storage)
		require.Empty(t, set.entry)
		queue.Drain(ctx, storage)
		require.Equal(t, []string{"rowan|file_cards", "rowan|file_cards", "rowan|file_cards"}, storage.calls)
	}
}

func TestFileCleanupLeavesWorkOnCancellationAndRejectsMalformedEntries(t *testing.T) {
	storage := &cleanupStore{}
	set := &cleanupSet{entry: "rowan|file_cards"}
	queue := filestore.NewCleanupQueue(set, zap.NewNop())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	queue.Drain(ctx, storage)
	require.Equal(t, "rowan|file_cards", set.entry)
	for _, entry := range []string{"invalid", "rowan|../file_cards", "rowan|file_cards|other"} {
		set.entry = entry
		queue.Drain(context.Background(), storage)
		require.Empty(t, set.entry)
	}
	require.Empty(t, storage.calls)
}
