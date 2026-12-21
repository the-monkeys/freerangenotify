package filestore

import (
	"context"
	"errors"
	"strings"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"

	domainfile "github.com/the-monkeys/freerangenotify/internal/domain/file"
)

// Keep the existing Redis key and member format across rolling upgrades.
const cleanupKey = "frn:file_cleanup"

type CleanupQueue struct {
	client redis.Cmdable
	logger *zap.Logger
}

func NewCleanupQueue(client redis.Cmdable, logger *zap.Logger) *CleanupQueue {
	return &CleanupQueue{client: client, logger: logger}
}

func (q *CleanupQueue) EnqueueBlobDelete(ctx context.Context, appID, fileID string) {
	if err := q.client.SAdd(ctx, cleanupKey, appID+"|"+fileID).Err(); err != nil {
		q.logger.Error("file cleanup enqueue failed", zap.String("file_id", fileID), zap.Error(err))
	}
}

// Drain samples without removing entries. A failed attempt or a worker restart
// leaves the item pending. Concurrent workers can safely observe an absent blob.
func (q *CleanupQueue) Drain(ctx context.Context, store domainfile.FileStore) {
	entries, err := q.client.SRandMemberN(ctx, cleanupKey, 10).Result()
	if err != nil {
		q.logger.Warn("file cleanup read failed", zap.Error(err))
		return
	}
	for _, entry := range entries {
		if ctx.Err() != nil {
			return
		}
		appID, fileID, ok := strings.Cut(entry, "|")
		if ok && validateID(appID) == nil && validateID(fileID) == nil {
			if err := store.Delete(ctx, appID, fileID); err != nil && !errors.Is(err, domainfile.ErrFileNotFound) {
				q.logger.Warn("file cleanup will retry", zap.String("file_id", fileID), zap.Error(err))
				continue
			}
		} else {
			q.logger.Warn("invalid file cleanup reference discarded")
		}
		if err := q.client.SRem(ctx, cleanupKey, entry).Err(); err != nil {
			q.logger.Warn("file cleanup acknowledgement failed", zap.Error(err))
		}
	}
}
