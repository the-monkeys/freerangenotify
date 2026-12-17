package usecases

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	sharedredis "github.com/the-monkeys/freerangenotify/internal/infrastructure/redis"
	appErrors "github.com/the-monkeys/freerangenotify/pkg/errors"
)

// A second copy of the test binary enters promotion while the first process
// is in its first write, before any destination write would be visible.
func TestEnvironmentPromotionAcrossProcesses(t *testing.T) {
	addr := os.Getenv("FRN_PROMOTION_REDIS_ADDR")
	if os.Getenv("FRN_PROMOTION_INTEGRATION") != "1" || addr == "" {
		t.Skip("requires disposable Redis")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	require.NoError(t, client.Ping(ctx).Err())
	templates, flows, req := promotionFixture()
	flows.source = append(flows.source, &workflow.Workflow{ID: "followup", AppID: "cedar", EnvironmentID: "dev", TriggerID: "followup"})
	repo := &interceptedPromotion{promotionTemplates: templates}
	lease := sharedredis.PromotionLease{Client: client}
	svc := NewCoordinatedEnvironmentService(promotionEnvironments{}, repo, &interruptedPromotion{flows}, zap.NewNop(), lease)
	if os.Getenv("FRN_PROMOTION_CHILD") == "1" {
		_, err := svc.Promote(ctx, "cedar", req)
		require.Empty(t, templates.writes, "a second process must not start writing")
		require.Empty(t, flows.writes)
		var conflict *appErrors.AppError
		require.ErrorAs(t, err, &conflict)
		require.Equal(t, 409, conflict.GetHTTPStatus())
		return
	}
	// A stale owner must not be able to renew or release a successor.
	acquired, err := lease.Acquire(ctx, "juniper", "new", time.Minute)
	require.NoError(t, err)
	require.True(t, acquired)
	require.NoError(t, lease.Release(ctx, "juniper", "old"))
	held, err := lease.Renew(ctx, "juniper", "old", time.Minute)
	require.NoError(t, err)
	require.False(t, held)
	held, err = lease.Renew(ctx, "juniper", "new", time.Minute)
	require.NoError(t, err)
	require.True(t, held)
	require.NoError(t, lease.Release(ctx, "juniper", "new"))
	ran := false
	repo.beforeWrite = func() {
		ran = true
		child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestEnvironmentPromotionAcrossProcesses$")
		child.Env = append(os.Environ(), "FRN_PROMOTION_CHILD=1")
		output, err := child.CombinedOutput()
		require.NoError(t, err, "%s", output)
	}
	_, err = svc.Promote(ctx, "cedar", req)
	require.True(t, ran)
	var partial *appErrors.AppError
	require.ErrorAs(t, err, &partial)
	require.Equal(t, 500, partial.GetHTTPStatus())
	require.False(t, partial.Retryable)
	require.Equal(t, 1, partial.Metadata["templates_promoted"])
	require.Equal(t, 1, partial.Metadata["workflows_promoted"])
	templates.target = templates.writes
	flows.target = flows.writes
	_, err = svc.Promote(ctx, "cedar", req)
	require.ErrorContains(t, err, "already uses this trigger")
	require.Len(t, templates.writes, 1)
	require.Len(t, flows.writes, 1)
}

type interruptedLease struct {
	failAcquire bool
	renewals    int
	released    bool
}

func (l *interruptedLease) Acquire(context.Context, string, string, time.Duration) (bool, error) {
	if l.failAcquire {
		return false, context.DeadlineExceeded
	}
	return true, nil
}
func (l *interruptedLease) Renew(context.Context, string, string, time.Duration) (bool, error) {
	l.renewals++
	return l.renewals == 1, nil
}
func (l *interruptedLease) Release(context.Context, string, string) error {
	l.released = true
	return nil
}

func TestEnvironmentPromotionStopsOnLeaseLoss(t *testing.T) {
	for _, unavailable := range []bool{false, true} {
		templates, flows, req := promotionFixture()
		lock := &interruptedLease{failAcquire: unavailable}
		svc := NewCoordinatedEnvironmentService(promotionEnvironments{}, templates, flows, zap.NewNop(), lock)
		_, err := svc.Promote(context.Background(), "cedar", req)
		require.Error(t, err)
		require.Empty(t, flows.writes)
		if unavailable {
			require.Empty(t, templates.writes)
			require.False(t, lock.released)
			continue
		}
		require.True(t, lock.released)
		require.Len(t, templates.writes, 1)
		var partial *appErrors.AppError
		require.ErrorAs(t, err, &partial)
		require.Equal(t, 1, partial.Metadata["templates_promoted"])
		require.Equal(t, 0, partial.Metadata["workflows_promoted"])
		require.False(t, partial.Retryable)
	}
}
