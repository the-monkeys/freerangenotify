package orchestrator

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/the-monkeys/freerangenotify/internal/domain/digest"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"go.uber.org/zap"
)

type digestBatchRules struct {
	digest.Repository
	rule *digest.DigestRule
}

func (r *digestBatchRules) GetActiveByKey(_ context.Context, appID, key string) (*digest.DigestRule, error) {
	if appID != r.rule.AppID || key != r.rule.DigestKey {
		return nil, fmt.Errorf("unexpected rule scope")
	}
	return r.rule, nil
}

type digestBatchNotifications struct {
	notification.Repository
	marked []string
}

func (r *digestBatchNotifications) BulkUpdateStatus(_ context.Context, ids []string, status notification.Status) error {
	if status != notification.StatusDigested {
		return fmt.Errorf("unexpected status %s", status)
	}
	r.marked = append(r.marked, ids...)
	return nil
}

type digestBatchSender struct {
	notification.Service
	sent          []notification.SendRequest
	calls, failAt int
	onSend        func()
}

func (s *digestBatchSender) Send(_ context.Context, req notification.SendRequest) (*notification.Notification, error) {
	s.calls++
	if s.onSend != nil {
		callback := s.onSend
		s.onSend = nil
		callback()
	}
	if s.calls == s.failAt {
		return nil, fmt.Errorf("synthetic chunk rejection before admission")
	}
	s.sent = append(s.sent, req)
	return &notification.Notification{}, nil
}

func digestBatchFixture(t *testing.T, cap int) (*DigestManager, *digestBatchSender, *digestBatchNotifications, string) {
	t.Helper()
	// Explicit opt-in is only set by the private network-disabled test build.
	addr := os.Getenv("FRN_DIGEST_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("requires isolated disposable Redis")
	}
	if addr != "127.0.0.1:16389" {
		t.Fatal("refuse non-isolated Redis address")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() { _ = client.Close() })
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	if n, err := client.ZCard(ctx, digestFlushKey).Result(); err != nil || n != 0 {
		t.Fatal("refuse a nonempty or unavailable shared flush schedule")
	}
	digestKey := "orders-" + fmt.Sprint(time.Now().UnixNano())
	key := "frn:digest:owned-app:" + digestKey + ":owned-user:"
	t.Cleanup(func() {
		_ = client.Del(ctx, key).Err()
		_ = client.ZRem(ctx, digestFlushKey, key).Err()
	})
	rule := &digest.DigestRule{ID: "owned-rule", AppID: "owned-app", DigestKey: digestKey, Window: "5m", Channel: "email", TemplateID: "owned-template", MaxBatch: cap, Status: "active"}
	sender := &digestBatchSender{}
	repo := &digestBatchNotifications{}
	dm := NewDigestManager(&digestBatchRules{rule: rule}, repo, sender, client, zap.NewNop())
	return dm, sender, repo, key
}

func digestBatchAdd(t *testing.T, dm *DigestManager, id string) {
	t.Helper()
	rule := dm.digestRepo.(*digestBatchRules).rule
	err := dm.Accumulate(context.Background(), &notification.Notification{NotificationID: id, AppID: "owned-app", UserID: "owned-user", Metadata: map[string]interface{}{"digest_key": rule.DigestKey}, Content: notification.Content{Title: id, Body: "Synthetic event"}, CreatedAt: time.Now()}, rule, rule.DigestKey)
	if err != nil {
		t.Fatal(err)
	}
}

func digestBatchReady(t *testing.T, dm *DigestManager, key string) {
	t.Helper()
	if err := dm.redisClient.ZAdd(context.Background(), digestFlushKey, &redis.Z{Score: 1, Member: key}).Err(); err != nil {
		t.Fatal(err)
	}
	dm.flushReady(context.Background())
}

func digestBatchIDs(t *testing.T, sent []notification.SendRequest) []string {
	t.Helper()
	var ids []string
	for _, req := range sent {
		if req.AppID != "owned-app" || req.UserID != "owned-user" || req.Channel != notification.ChannelEmail || req.TemplateID != "owned-template" {
			t.Fatal("Consolidated message lost routing scope")
		}
		events, ok := req.Data["events"].([]map[string]interface{})
		if !ok {
			t.Fatal("Missing original event payloads")
		}
		if req.Data["event_count"] != len(events) {
			t.Fatal("Rendered count differs from events")
		}
		for _, event := range events {
			id, ok := event["notification_id"].(string)
			if !ok {
				t.Fatal("Missing source event ID")
			}
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

func TestDigestBatchCapPreservesEveryEvent(t *testing.T) {
	for _, tc := range []struct {
		cap  int
		want []int
	}{{1, []int{1, 1, 1, 1, 1}}, {2, []int{2, 2, 1}}, {0, []int{5}}} {
		t.Run(fmt.Sprint(tc.cap), func(t *testing.T) {
			dm, sender, repo, key := digestBatchFixture(t, tc.cap)
			for i := 1; i <= 5; i++ {
				digestBatchAdd(t, dm, fmt.Sprint(i))
			}
			digestBatchReady(t, dm, key)
			var counts []int
			for _, req := range sender.sent {
				counts = append(counts, req.Data["event_count"].(int))
			}
			if !reflect.DeepEqual(counts, tc.want) {
				t.Fatalf("want capped messages %v, got %v", tc.want, counts)
			}
			want := []string{"1", "2", "3", "4", "5"}
			if !reflect.DeepEqual(digestBatchIDs(t, sender.sent), want) {
				t.Fatal("Missing/duplicated input events")
			}
			sort.Strings(repo.marked)
			if !reflect.DeepEqual(repo.marked, want) {
				t.Fatal("Wrong source status updates")
			}
			if n := dm.redisClient.ZCard(context.Background(), key).Val(); n != 0 {
				t.Fatalf("Unexpected remaining events: %d", n)
			}
			if err := dm.redisClient.ZScore(context.Background(), digestFlushKey, key).Err(); err != redis.Nil {
				t.Fatal("Empty accumulator remains scheduled")
			}
		})
	}
}

func TestDigestBatchFailedLaterChunkKeepsProgress(t *testing.T) {
	dm, sender, repo, key := digestBatchFixture(t, 2)
	for i := 1; i <= 3; i++ {
		digestBatchAdd(t, dm, fmt.Sprint(i))
	}
	sender.failAt = 2
	if err := dm.flushOneDigest(context.Background(), key); err == nil {
		t.Fatal("Expected synthetic second-chunk failure")
	}
	if n := dm.redisClient.ZCard(context.Background(), key).Val(); n != 1 {
		t.Fatalf("Only rejected chunk should remain, got %d events", n)
	}
	if len(repo.marked) != 2 {
		t.Fatal("Only successful chunk should be marked")
	}
	digestBatchReady(t, dm, key)
	if !reflect.DeepEqual(digestBatchIDs(t, sender.sent), []string{"1", "2", "3"}) {
		t.Fatal("Retry lost or repeated already admitted events")
	}
}

func TestDigestBatchArrivalDuringSendRemainsScheduled(t *testing.T) {
	dm, sender, _, key := digestBatchFixture(t, 2)
	for i := 1; i <= 3; i++ {
		digestBatchAdd(t, dm, fmt.Sprint(i))
	}
	sender.onSend = func() { digestBatchAdd(t, dm, "4") }
	digestBatchReady(t, dm, key)
	if n := dm.redisClient.ZCard(context.Background(), key).Val(); n != 1 {
		t.Fatalf("Concurrent arrival was lost/included outside captured window: %d", n)
	}
	if err := dm.redisClient.ZScore(context.Background(), digestFlushKey, key).Err(); err != nil {
		t.Fatal("Concurrent arrival lost its flush schedule")
	}
	dm.flushReady(context.Background())
	if !reflect.DeepEqual(digestBatchIDs(t, sender.sent), []string{"1", "2", "3", "4"}) {
		t.Fatal("Later flush lost or duplicated an event")
	}
}

func TestDigestBatchFirstFailureKeepsAllEvents(t *testing.T) {
	dm, sender, repo, key := digestBatchFixture(t, 2)
	for i := 1; i <= 3; i++ {
		digestBatchAdd(t, dm, fmt.Sprint(i))
	}
	sender.failAt = 1
	if err := dm.flushOneDigest(context.Background(), key); err == nil {
		t.Fatal("Expected synthetic first-chunk rejection")
	}
	if len(repo.marked) != 0 || dm.redisClient.ZCard(context.Background(), key).Val() != 3 {
		t.Fatal("Rejected send changed original events/statuses")
	}
	digestBatchReady(t, dm, key)
	if !reflect.DeepEqual(digestBatchIDs(t, sender.sent), []string{"1", "2", "3"}) {
		t.Fatal("Retry lost or duplicated events")
	}
}

func TestDigestBatchEmptyScheduleIsRetiredWithoutSend(t *testing.T) {
	dm, sender, _, key := digestBatchFixture(t, 2)
	digestBatchReady(t, dm, key)
	if sender.calls != 0 {
		t.Fatal("Empty accumulator should not send")
	}
	if err := dm.redisClient.ZScore(context.Background(), digestFlushKey, key).Err(); err != redis.Nil {
		t.Fatal("Empty schedule was not retired")
	}
}

func TestDigestBatchMalformedMembersAreNotDiscarded(t *testing.T) {
	for _, withValid := range []bool{false, true} {
		t.Run(fmt.Sprint(withValid), func(t *testing.T) {
			dm, sender, _, key := digestBatchFixture(t, 2)
			if withValid {
				digestBatchAdd(t, dm, "1")
			}
			if err := dm.redisClient.ZAdd(context.Background(), key, &redis.Z{Score: 1, Member: "malformed-event"}).Err(); err != nil {
				t.Fatal(err)
			}
			digestBatchReady(t, dm, key)
			if dm.redisClient.ZCard(context.Background(), key).Val() != 1 {
				t.Fatal("Unreadable original member was discarded")
			}
			if dm.redisClient.ZScore(context.Background(), digestFlushKey, key).Err() != nil {
				t.Fatal("Retained data lost its schedule")
			}
			if withValid {
				if !reflect.DeepEqual(digestBatchIDs(t, sender.sent), []string{"1"}) {
					t.Fatal("Valid member was lost")
				}
			} else if sender.calls != 0 {
				t.Fatal("Unreadable data caused a fabricated empty summary")
			}
		})
	}
}
