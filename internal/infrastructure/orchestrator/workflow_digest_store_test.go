package orchestrator

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
)

func workflowDigestStoreFixture(t *testing.T) (*workflowDigestStore, *redis.Client, context.Context) {
	t.Helper()
	addr := os.Getenv("FRN_WORKFLOW_DIGEST_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("requires private ephemeral workflow Digest Redis")
	}
	require.Equal(t, "127.0.0.1:16386", addr)
	ctx := context.Background()
	client := redis.NewClient(&redis.Options{Addr: addr})
	require.NoError(t, client.Ping(ctx).Err())
	require.EqualValues(t, 0, client.DBSize(ctx).Val(), "refuse nonempty/shared Redis")
	t.Cleanup(func() {
		keys, err := client.Keys(ctx, "frn:workflow:digest:*").Result()
		if err == nil && len(keys) > 0 {
			_ = client.Del(ctx, keys...).Err()
		}
		_ = client.Del(ctx, "frn:queue:workflow").Err()
		_ = client.Close()
	})
	return &workflowDigestStore{client: client}, client, ctx
}
func workflowDigestInputs(id string) (*workflow.WorkflowExecution, *workflow.Workflow, *workflow.Step) {
	step := workflow.Step{ID: "digest", Type: workflow.StepTypeDigest, Config: workflow.StepConfig{DigestKey: "project", Window: "10s", MaxBatch: 0}}
	wf := &workflow.Workflow{ID: "wf", AppID: "app", Version: 1, Steps: []workflow.Step{step, {ID: "email", Type: workflow.StepTypeChannel, Config: workflow.StepConfig{Channel: "email", TemplateID: "owned-template"}}}}
	exec := &workflow.WorkflowExecution{ID: id, WorkflowID: wf.ID, AppID: wf.AppID, UserID: "user", CurrentStepID: step.ID, Status: workflow.ExecStatusRunning, Payload: map[string]any{"project": "one", "title": "same event"}}
	return exec, wf, &wf.Steps[0]
}
func TestWorkflowDigestStoreAccumulatesDistinctExecutionsAndPreservesDeadline(t *testing.T) {
	store, _, ctx := workflowDigestStoreFixture(t)
	e, w, s := workflowDigestInputs("e1")
	now := time.Now().UTC()
	first, err := store.register(ctx, e, w, s, now)
	require.NoError(t, err)
	e.ID = "e2"
	second, err := store.register(ctx, e, w, s, now.Add(5*time.Second))
	require.NoError(t, err)
	require.Equal(t, first.ID, second.ID)
	require.Equal(t, now.Add(10*time.Second).UnixMilli(), second.Deadline.UnixMilli())
	e.Payload["title"] = "retry must not replace original"
	retry, err := store.register(ctx, e, w, s, now.Add(time.Hour))
	require.NoError(t, err)
	require.Equal(t, first.ID, retry.ID)
	group, err := store.load(ctx, first.ID)
	require.NoError(t, err)
	require.Len(t, group.Members, 2)
	require.Equal(t, []string{"e1", "e2"}, []string{group.Members[0].ExecutionID, group.Members[1].ExecutionID})
	require.Equal(t, "same event", group.Members[1].Payload["title"])
}
func TestWorkflowDigestStoreScopeIsolation(t *testing.T) {
	store, _, ctx := workflowDigestStoreFixture(t)
	baseE, baseW, baseS := workflowDigestInputs("base")
	first, err := store.register(ctx, baseE, baseW, baseS, time.Now())
	require.NoError(t, err)
	for _, kind := range []string{"app", "environment", "workflow", "version", "definition", "step", "user", "key", "group", "delimiter", "missing group"} {
		t.Run(kind, func(t *testing.T) {
			e, w, s := workflowDigestInputs(kind)
			switch kind {
			case "app":
				e.AppID = "other"
				w.AppID = e.AppID
			case "environment":
				e.EnvironmentID = "stage"
				w.EnvironmentID = e.EnvironmentID
			case "workflow":
				e.WorkflowID = "other"
				w.ID = e.WorkflowID
			case "version":
				w.Version++
			case "definition":
				w.Steps[1].Config.TemplateID = "different"
			case "step":
				s.ID = "different"
				e.CurrentStepID = s.ID
			case "user":
				e.UserID = "other"
			case "key":
				s.Config.DigestKey = "other"
			case "group":
				e.Payload["project"] = "two"
			case "delimiter":
				e.Payload["project"] = "one:user:other"
			case "missing group":
				delete(e.Payload, "project")
			}
			group, err := store.register(ctx, e, w, s, time.Now())
			require.NoError(t, err)
			require.NotEqual(t, first.ID, group.ID)
		})
	}
}
func TestWorkflowDigestStoreConcurrentRegistrationAndRestart(t *testing.T) {
	store, client, ctx := workflowDigestStoreFixture(t)
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	now := time.Now()
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			e, w, s := workflowDigestInputs(fmt.Sprint(i))
			_, err := store.register(ctx, e, w, s, now)
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	restarted := &workflowDigestStore{client: client}
	due, err := restarted.due(ctx, now.Add(11*time.Second), 50)
	require.NoError(t, err)
	require.Len(t, due, 1)
	group, err := restarted.load(ctx, due[0])
	require.NoError(t, err)
	require.Len(t, group.Members, 20)
}
func TestWorkflowDigestStoreSealDetachesWindowAndProtectsLease(t *testing.T) {
	store, _, ctx := workflowDigestStoreFixture(t)
	e, w, s := workflowDigestInputs("e1")
	now := time.Now()
	first, err := store.register(ctx, e, w, s, now)
	require.NoError(t, err)
	lease, ok, err := store.acquire(ctx, first.ID, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	_, ok, err = store.acquire(ctx, first.ID, time.Minute)
	require.NoError(t, err)
	require.False(t, ok)
	_, err = store.seal(ctx, first.ID, "foreign", now.Add(time.Minute))
	require.Error(t, err)
	_, err = store.seal(ctx, first.ID, lease, now)
	require.Error(t, err, "cannot seal before deadline")
	sealed, err := store.seal(ctx, first.ID, lease, now.Add(11*time.Second))
	require.NoError(t, err)
	require.True(t, sealed.Sealed)
	require.Len(t, sealed.Members, 1)
	e.ID = "late"
	next, err := store.register(ctx, e, w, s, now.Add(12*time.Second))
	require.NoError(t, err)
	require.NotEqual(t, first.ID, next.ID)
	require.Equal(t, now.Add(22*time.Second).UnixMilli(), next.Deadline.UnixMilli())
	e.ID = "e1"
	replay, err := store.register(ctx, e, w, s, now.Add(time.Hour))
	require.NoError(t, err)
	require.Equal(t, first.ID, replay.ID)
	require.NoError(t, store.release(ctx, first.ID, "foreign"))
	renewed, err := store.renew(ctx, first.ID, lease, time.Minute)
	require.NoError(t, err)
	require.True(t, renewed)
	require.NoError(t, store.release(ctx, first.ID, lease))
	renewed, err = store.renew(ctx, first.ID, lease, time.Minute)
	require.NoError(t, err)
	require.False(t, renewed)
}
func TestWorkflowDigestStorePlanIsImmutableAndRetiresOnlyWithLease(t *testing.T) {
	store, client, ctx := workflowDigestStoreFixture(t)
	e, w, s := workflowDigestInputs("e")
	now := time.Now()
	g, err := store.register(ctx, e, w, s, now)
	require.NoError(t, err)
	lease, ok, err := store.acquire(ctx, g.ID, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	_, err = store.seal(ctx, g.ID, lease, now.Add(time.Minute))
	require.NoError(t, err)
	first, err := store.putPlan(ctx, g.ID, lease, `{"chunks":[{"id":"one"}]}`)
	require.NoError(t, err)
	again, err := store.putPlan(ctx, g.ID, lease, `{"chunks":[]}`)
	require.NoError(t, err)
	require.Equal(t, first, again)
	_, err = store.putPlan(ctx, g.ID, "foreign", `{}`)
	require.Error(t, err)
	require.Error(t, store.retire(ctx, g.ID, "foreign", nil, 7*24*time.Hour))
	due, err := store.due(ctx, now.Add(time.Minute), 50)
	require.NoError(t, err)
	require.Contains(t, due, g.ID)
	require.NoError(t, store.retire(ctx, g.ID, lease, nil, 7*24*time.Hour))
	due, err = store.due(ctx, now.Add(time.Minute), 50)
	require.NoError(t, err)
	require.NotContains(t, due, g.ID)
	require.True(t, client.TTL(ctx, workflowDigestGroupKey(g.ID)).Val() > 0, "retain completed evidence")
}
func TestWorkflowDigestStoreRejectsInvalidConfiguration(t *testing.T) {
	store, client, ctx := workflowDigestStoreFixture(t)
	for _, kind := range []string{"empty key", "empty window", "zero", "negative", "malformed", "negative cap", "foreign app", "foreign environment", "missing user"} {
		t.Run(kind, func(t *testing.T) {
			e, w, s := workflowDigestInputs(kind)
			switch kind {
			case "empty key":
				s.Config.DigestKey = " "
			case "empty window":
				s.Config.Window = ""
			case "zero":
				s.Config.Window = "0s"
			case "negative":
				s.Config.Window = "-1s"
			case "malformed":
				s.Config.Window = "later"
			case "negative cap":
				s.Config.MaxBatch = -1
			case "foreign app":
				w.AppID = "other"
			case "foreign environment":
				w.EnvironmentID = "other"
			case "missing user":
				e.UserID = ""
			}
			_, err := store.register(ctx, e, w, s, time.Now())
			require.Error(t, err)
			require.EqualValues(t, 0, client.DBSize(ctx).Val())
		})
	}
}

func TestWorkflowDigestStoreDoesNotSealBeforeSubmillisecondDeadline(t *testing.T) {
	store, _, ctx := workflowDigestStoreFixture(t)
	e, w, step := workflowDigestInputs("one")
	step.Config.Window = "1us"
	now := time.Date(2026, 12, 2, 0, 0, 0, 100, time.UTC)
	group, err := store.register(ctx, e, w, step, now)
	require.NoError(t, err)
	lease, owned, err := store.acquire(ctx, group.ID, time.Minute)
	require.NoError(t, err)
	require.True(t, owned)
	_, err = store.seal(ctx, group.ID, lease, group.Deadline.Add(-time.Nanosecond))
	require.Error(t, err, "a millisecond scheduling score must not shorten the actual window")
}
