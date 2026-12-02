package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func handoffFixture(t *testing.T) (*RedisQueue, *redis.Client, WorkflowHandoff) {
	t.Helper()
	addr := os.Getenv("FRN_WORKFLOW_DIGEST_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("requires private ephemeral workflow Digest Redis")
	}
	require.Equal(t, "127.0.0.1:16386", addr, "refuse a shared runtime Redis")
	c := redis.NewClient(&redis.Options{Addr: addr})
	ctx := context.Background()
	require.NoError(t, c.Ping(ctx).Err())
	require.EqualValues(t, 0, c.Exists(ctx, workflowQueueKey).Val(), "refuse a populated workflow queue")
	id := fmt.Sprint(time.Now().UnixNano())
	h := WorkflowHandoff{ReceiptKey: "frn:workflow:digest:receipt:" + id, ReceiptValue: `{"attempt_id":"a","leader_id":"e","step_id":"channel"}`, LeaseKey: "frn:workflow:digest:lease:" + id, LeaseToken: "owned-token", Item: &WorkflowQueueItem{ExecutionID: "e", StepID: "channel", DigestAttemptID: "a", EnqueuedAt: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)}}
	require.NoError(t, c.Set(ctx, h.LeaseKey, h.LeaseToken, time.Minute).Err())
	t.Cleanup(func() { _ = c.Del(ctx, h.ReceiptKey, h.LeaseKey, workflowQueueKey).Err(); _ = c.Close() })
	return NewRedisQueue(c, zap.NewNop()), c, h
}
func TestWorkflowHandoffIsAtomicAndIdempotent(t *testing.T) {
	q, c, h := handoffFixture(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			receipt, err := q.CommitWorkflowHandoff(ctx, h)
			if err == nil && receipt != h.ReceiptValue {
				err = fmt.Errorf("wrong receipt")
			}
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	require.EqualValues(t, 1, c.LLen(ctx, workflowQueueKey).Val())
	raw := c.LIndex(ctx, workflowQueueKey, 0).Val()
	var item WorkflowQueueItem
	require.NoError(t, json.Unmarshal([]byte(raw), &item))
	require.Equal(t, *h.Item, item)
	require.Equal(t, h.ReceiptValue, c.Get(ctx, h.ReceiptKey).Val())
}
func TestWorkflowHandoffReturnsAdmittedAttemptAfterLostAcknowledgement(t *testing.T) {
	q, c, h := handoffFixture(t)
	ctx := context.Background()
	receipt, err := q.CommitWorkflowHandoff(ctx, h)
	require.NoError(t, err)
	require.Equal(t, h.ReceiptValue, receipt)
	require.NoError(t, c.Del(ctx, h.LeaseKey).Err())
	h.ReceiptValue = `{"attempt_id":"replacement","leader_id":"other"}`
	h.Item.ExecutionID = "other"
	h.LeaseToken = "expired"
	receipt, err = q.CommitWorkflowHandoff(ctx, h)
	require.NoError(t, err)
	require.Equal(t, `{"attempt_id":"a","leader_id":"e","step_id":"channel"}`, receipt)
	require.EqualValues(t, 1, c.LLen(ctx, workflowQueueKey).Val())
}
func TestWorkflowHandoffRejectsMissingOrForeignLease(t *testing.T) {
	for _, kind := range []string{"missing", "foreign"} {
		t.Run(kind, func(t *testing.T) {
			q, c, h := handoffFixture(t)
			ctx := context.Background()
			if kind == "missing" {
				require.NoError(t, c.Del(ctx, h.LeaseKey).Err())
			} else {
				h.LeaseToken = "not-owner"
			}
			_, err := q.CommitWorkflowHandoff(ctx, h)
			require.Error(t, err)
			require.EqualValues(t, 0, c.Exists(ctx, h.ReceiptKey).Val())
			require.EqualValues(t, 0, c.LLen(ctx, workflowQueueKey).Val())
		})
	}
}
func TestWorkflowHandoffTerminalAndWrongTypePreserveProgress(t *testing.T) {
	for _, kind := range []string{"terminal", "wrong queue type"} {
		t.Run(kind, func(t *testing.T) {
			q, c, h := handoffFixture(t)
			ctx := context.Background()
			if kind == "terminal" {
				h.Item = nil
				_, err := q.CommitWorkflowHandoff(ctx, h)
				require.NoError(t, err)
				require.Equal(t, h.ReceiptValue, c.Get(ctx, h.ReceiptKey).Val())
				require.EqualValues(t, 0, c.Exists(ctx, workflowQueueKey).Val())
			} else {
				require.NoError(t, c.Set(ctx, workflowQueueKey, "preserve-this", 0).Err())
				_, err := q.CommitWorkflowHandoff(ctx, h)
				require.Error(t, err)
				require.Equal(t, "preserve-this", c.Get(ctx, workflowQueueKey).Val())
				require.EqualValues(t, 0, c.Exists(ctx, h.ReceiptKey).Val())
			}
		})
	}
}
func TestWorkflowHandoffLegacyQueueJSONUnchanged(t *testing.T) {
	raw, err := json.Marshal(WorkflowQueueItem{ExecutionID: "e", StepID: "s", EnqueuedAt: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	require.JSONEq(t, `{"execution_id":"e","step_id":"s","enqueued_at":"2026-12-02T00:00:00Z"}`, string(raw))
}

func TestWorkflowHandoffRejectsInvalidInternalArguments(t *testing.T) {
	base := WorkflowHandoff{ReceiptKey: "frn:workflow:digest:receipt:test", ReceiptValue: `{"attempt_id":"a"}`, LeaseKey: "frn:workflow:digest:lease:test", LeaseToken: "token", Item: &WorkflowQueueItem{ExecutionID: "e", StepID: "s", DigestAttemptID: "a"}}
	for _, kind := range []string{"receipt key", "lease key", "token", "receipt JSON", "receipt scalar", "execution", "step", "attempt"} {
		t.Run(kind, func(t *testing.T) {
			h := base
			item := *base.Item
			h.Item = &item
			switch kind {
			case "receipt key":
				h.ReceiptKey = workflowQueueKey
			case "lease key":
				h.LeaseKey = h.ReceiptKey
			case "token":
				h.LeaseToken = ""
			case "receipt JSON":
				h.ReceiptValue = "invalid"
			case "receipt scalar":
				h.ReceiptValue = `"value"`
			case "execution":
				h.Item.ExecutionID = ""
			case "step":
				h.Item.StepID = ""
			case "attempt":
				h.Item.DigestAttemptID = ""
			}
			q := &RedisQueue{}
			_, err := q.CommitWorkflowHandoff(context.Background(), h)
			require.Error(t, err)
		})
	}
}
