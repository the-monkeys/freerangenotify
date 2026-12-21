package services

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func msg91BudgetRedis(t *testing.T) *redis.Client {
	t.Helper()
	if os.Getenv("FRN_PHASE4_INTEGRATION") != "1" {
		t.Skip("requires disposable test Redis")
	}
	if os.Getenv("FRN_PHASE4_REDIS_ADDR") != "127.0.0.1:16389" {
		t.Fatal("only designated loopback test Redis allowed")
	}
	c := redis.NewClient(&redis.Options{Addr: "127.0.0.1:16389"})
	t.Cleanup(func() { c.Close() })
	return c
}
func msg91BudgetSnapshot() *channelconnection.Snapshot {
	return &channelconnection.Snapshot{AppID: "a", Provider: "msg91", AccountID: "fixture", SenderID: "FRNAPP", MSG91: &channelconnection.MSG91ConnectionConfig{Templates: []channelconnection.MSG91TemplateBinding{{Purpose: "sms", TemplateID: "flow-a", Body: "Hello Ada"}}, Limits: channelconnection.DeliveryLimits{MessagesPerMinute: 2, UnitsPerMinute: 3, DailyUnits: 10000, DailySpendMinor: 100000, CostMinorPerUnit: 10, Currency: "INR", MaxSegments: 3, RateReference: "https://example.test/rate", RateVerifiedAt: "2026-01-01T00:00:00Z"}}}
}
func TestMSG91SharedAccountBudgetConcurrency(t *testing.T) {
	client := msg91BudgetRedis(t)
	ctx := context.Background()
	now := time.Now().UTC()
	budget := &ChannelDeliveryBudget{Redis: client, Now: func() time.Time { return now }}
	snap := msg91BudgetSnapshot()
	snap.AccountID = uuid.NewString()
	var admitted atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			scope := *snap
			scope.AppID = fmt.Sprintf("app-%d", i)
			if budget.AcquireDeliveryBudget(WithDeliveryBudgetIdentity(ctx, fmt.Sprintf("send-%d", i)), &scope, 1) == nil {
				admitted.Add(1)
			}
		}(i)
	}
	wg.Wait()
	require.EqualValues(t, 2, admitted.Load(), "same sender/account ceiling must span applications")
	other := *snap
	other.AccountID = uuid.NewString()
	require.NoError(t, budget.AcquireDeliveryBudget(ctx, &other, 1))
	now = now.Add(61 * time.Second)
	snap.MSG91.Limits.DailySpendMinor = 20
	require.Error(t, budget.AcquireDeliveryBudget(ctx, snap, 1), "earlier accepted units already consumed this account's daily spend")
	otherSender := *snap
	otherSender.SenderID = "NEWAPP"
	require.Error(t, budget.AcquireDeliveryBudget(ctx, &otherSender, 1), "a new sender label must not reset shared credential daily spend")
}
