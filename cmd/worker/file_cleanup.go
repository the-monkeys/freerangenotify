package main

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"

	domainfile "github.com/the-monkeys/freerangenotify/internal/domain/file"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/filestore"
)

// StartFileCleanupLoop drains the cleanup set every 5 minutes.
// Blocks until ctx is cancelled.
func StartFileCleanupLoop(ctx context.Context, rdb *redis.Client, store domainfile.FileStore, logger *zap.Logger) {
	queue := filestore.NewCleanupQueue(rdb, logger)
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			queue.Drain(ctx, store)
		}
	}
}
