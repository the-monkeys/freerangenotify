package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/digest"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"go.uber.org/zap"
)

// Redis key patterns for digest
const (
	digestKeyPrefix       = "frn:digest:"
	scopedDigestKeyPrefix = "frn:digest-env:"
	digestFlushKey        = "frn:digest:flush"
	digestRuleToken       = "_digest_rule_queue_token"
)

// DigestManager manages notification digesting using Redis sorted sets.
type DigestManager struct {
	digestRepo   digest.Repository
	notifRepo    notification.Repository
	notifService notification.Service
	redisClient  *redis.Client
	logger       *zap.Logger

	wg       sync.WaitGroup
	stopChan chan struct{}
}

// NewDigestManager creates a new digest manager.
func NewDigestManager(
	digestRepo digest.Repository,
	notifRepo notification.Repository,
	notifService notification.Service,
	redisClient *redis.Client,
	logger *zap.Logger,
) *DigestManager {
	return &DigestManager{
		digestRepo:   digestRepo,
		notifRepo:    notifRepo,
		notifService: notifService,
		redisClient:  redisClient,
		logger:       logger,
		stopChan:     make(chan struct{}),
	}
}

// MatchesDigestRule checks if a notification should be digested.
// Returns the matching rule or nil if no rule matches.
func (dm *DigestManager) MatchesDigestRule(ctx context.Context, notif *notification.Notification) (*digest.DigestRule, string) {
	if notif.Metadata == nil {
		return nil, ""
	}
	digestKey, ok := notif.Metadata["digest_key"]
	if !ok {
		return nil, ""
	}

	keyStr, ok := digestKey.(string)
	if !ok || keyStr == "" {
		return nil, ""
	}

	ctx = channelconnection.WithEnvironment(ctx, notif.EnvironmentID)
	rule, err := dm.digestRepo.GetActiveByKey(ctx, notif.AppID, keyStr)
	if err != nil || rule == nil || rule.AppID != notif.AppID || !channelconnection.MatchesEnvironment(ctx, rule.EnvironmentID) {
		return nil, ""
	}

	return rule, keyStr
}

// Accumulate adds a notification payload to the digest accumulator.
// Redis key format: frn:digest:{app_id}:{digest_key}:{user_id}:{group_val} (digest_key enables rule lookup on flush).
func (dm *DigestManager) Accumulate(ctx context.Context, notif *notification.Notification, rule *digest.DigestRule, digestKeyValue string) error {
	// Determine the grouping value from the notification metadata
	groupVal := ""
	if v, ok := notif.Metadata[rule.DigestKey]; ok {
		groupVal = fmt.Sprintf("%v", v)
	}

	// Preserve the default key format, including already queued events.
	prefix := digestKeyPrefix
	if env := notif.EnvironmentID; env != "" && env != "default" {
		prefix = scopedDigestKeyPrefix + env + ":"
	}
	redisKey := fmt.Sprintf("%s%s:%s:%s:%s", prefix, notif.AppID, digestKeyValue, notif.UserID, groupVal)

	// Serialize notification payload for accumulation
	payload := map[string]interface{}{
		"notification_id": notif.NotificationID,
		"title":           notif.Content.Title,
		"body":            notif.Content.Body,
		"data":            notif.Content.Data,
		"category":        notif.Category,
		"created_at":      notif.CreatedAt.Format(time.RFC3339),
		digestRuleToken:   rule.ID + ":" + rule.QueueGeneration,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal digest payload: %w", err)
	}

	// Add to sorted set (score = timestamp)
	if err := dm.redisClient.ZAdd(ctx, redisKey, &redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: string(data),
	}).Err(); err != nil {
		return fmt.Errorf("failed to accumulate digest event: %w", err)
	}

	// Schedule flush if not already scheduled
	exists, _ := dm.redisClient.ZScore(ctx, digestFlushKey, redisKey).Result()
	if exists == 0 {
		window, err := time.ParseDuration(rule.Window)
		if err != nil {
			window = 1 * time.Hour // Safe default
		}
		flushAt := time.Now().Add(window)
		dm.redisClient.ZAdd(ctx, digestFlushKey, &redis.Z{
			Score:  float64(flushAt.Unix()),
			Member: redisKey,
		})
	}

	dm.logger.Info("Notification accumulated into digest",
		zap.String("notification_id", notif.NotificationID),
		zap.String("digest_key", redisKey))

	return nil
}

// StartFlushPoller starts the background goroutine that flushes mature digests.
func (dm *DigestManager) StartFlushPoller(ctx context.Context) {
	dm.wg.Add(1)
	go dm.flushPoller(ctx)
}

func (dm *DigestManager) flushPoller(ctx context.Context) {
	defer dm.wg.Done()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-dm.stopChan:
			return
		case <-ticker.C:
			dm.flushReady(ctx)
		}
	}
}

func (dm *DigestManager) flushReady(ctx context.Context) {
	now := float64(time.Now().Unix())
	results, err := dm.redisClient.ZRangeByScore(ctx, digestFlushKey, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   fmt.Sprintf("%f", now),
		Count: 50,
	}).Result()
	if err != nil {
		return
	}

	for _, redisKey := range results {
		if err := dm.flushOneDigest(ctx, redisKey); err != nil {
			dm.logger.Error("Failed to flush digest",
				zap.String("key", redisKey),
				zap.Error(err))
			continue
		}
	}
}

// A new event can arrive after the flush snapshot. Retire the schedule only
// when the accumulator is still empty in the same Redis operation.
var retireEmptyDigestSchedule = redis.NewScript(`
if redis.call('ZCARD', KEYS[1]) == 0 then
    return redis.call('ZREM', KEYS[2], KEYS[1])
end
return 0
`)

func (dm *DigestManager) finishDigestFlush(ctx context.Context, redisKey string) error {
	if _, err := retireEmptyDigestSchedule.Run(ctx, dm.redisClient, []string{redisKey, digestFlushKey}).Result(); err != nil {
		return fmt.Errorf("failed to reconcile digest schedule: %w", err)
	}
	return nil
}

type queuedDigestEvent struct {
	content   map[string]interface{}
	member    string
	ruleToken string
}

func (event queuedDigestEvent) matches(rule *digest.DigestRule) bool {
	if rule == nil || rule.Status != "active" {
		return false
	}
	// Older accumulators have no token. The first disable invalidates them too.
	if event.ruleToken == "" {
		return rule.QueueGeneration == ""
	}
	return event.ruleToken == rule.ID+":"+rule.QueueGeneration
}

func (dm *DigestManager) flushOneDigest(ctx context.Context, redisKey string) error {
	// Capture one collection window. Later arrivals belong to a subsequent flush.
	results, err := dm.redisClient.ZRangeByScore(ctx, redisKey, &redis.ZRangeBy{Min: "-inf", Max: "+inf"}).Result()
	if err != nil {
		return err
	}
	if len(results) == 0 {
		return dm.finishDigestFlush(ctx, redisKey)
	}

	var events []queuedDigestEvent
	for _, raw := range results {
		var event map[string]interface{}
		if err := json.Unmarshal([]byte(raw), &event); err != nil || event == nil {
			continue
		}
		ruleToken, _ := event[digestRuleToken].(string)
		delete(event, digestRuleToken)
		events = append(events, queuedDigestEvent{content: event, member: raw, ruleToken: ruleToken})
	}
	if len(events) == 0 {
		return fmt.Errorf("digest accumulator has no readable events")
	}

	parts := parseDigestKey(redisKey)
	if parts == nil {
		return fmt.Errorf("invalid digest accumulator key")
	}

	ctx = channelconnection.WithEnvironment(ctx, parts.environmentID)
	for len(events) > 0 {
		// Recheck after each chunk so a disabled rule cannot send the remainder.
		rule, err := dm.digestRepo.GetActiveByKey(ctx, parts.appID, parts.digestKey)
		if err != nil {
			return fmt.Errorf("failed to look up digest rule: %w", err)
		}
		if rule != nil && (rule.AppID != parts.appID || !channelconnection.MatchesEnvironment(ctx, rule.EnvironmentID)) {
			return fmt.Errorf("digest rule does not match the queued environment")
		}
		deliver := events[0].matches(rule)
		limit := len(events)
		if deliver && rule.MaxBatch > 0 && rule.MaxBatch < limit {
			limit = rule.MaxBatch
		}
		end := 1
		for end < limit && events[end].matches(rule) == deliver {
			end++
		}
		batch := events[:end]
		status := notification.StatusCancelled
		if deliver {
			content := make([]map[string]interface{}, 0, len(batch))
			for _, event := range batch {
				content = append(content, event.content)
			}
			req := notification.SendRequest{
				AppID: parts.appID, EnvironmentID: parts.environmentID, UserID: parts.userID, Channel: notification.Channel(rule.Channel),
				TemplateID: rule.TemplateID, Priority: notification.PriorityNormal,
				Title: fmt.Sprintf("You have %d new notifications", len(batch)),
				Body:  fmt.Sprintf("%d notifications have been batched for you.", len(batch)),
				Data:  map[string]interface{}{"events": content, "event_count": len(batch), "digest_group": parts.groupVal},
			}
			if _, err := dm.notifService.Send(ctx, req); err != nil {
				return fmt.Errorf("failed to send digest notification: %w", err)
			}
			status = notification.StatusDigested
		}
		if err := dm.completeDigestEvents(ctx, redisKey, batch, status); err != nil {
			return err
		}
		events = events[end:]
	}
	return dm.finishDigestFlush(ctx, redisKey)
}

func (dm *DigestManager) completeDigestEvents(ctx context.Context, redisKey string, events []queuedDigestEvent, status notification.Status) error {
	ids := make([]string, 0, len(events))
	members := make([]interface{}, 0, len(events))
	for _, event := range events {
		members = append(members, event.member)
		if id, ok := event.content["notification_id"].(string); ok && id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 && dm.notifRepo != nil {
		if err := dm.notifRepo.BulkUpdateStatus(ctx, ids, status); err != nil {
			if status == notification.StatusCancelled {
				return fmt.Errorf("failed to mark digest events as cancelled: %w", err)
			}
			// The digest was already submitted. Avoid resending it on a failed history update.
			dm.logger.Warn("Failed to mark notifications as digested", zap.Strings("notification_ids", ids), zap.Error(err))
		}
	}
	// Only retire exact members of the completed chunk so new arrivals stay queued.
	if err := dm.redisClient.ZRem(ctx, redisKey, members...).Err(); err != nil {
		return fmt.Errorf("failed to acknowledge digest events: %w", err)
	}
	if status == notification.StatusCancelled {
		dm.logger.Info("Digest events cancelled", zap.String("key", redisKey), zap.Int("event_count", len(events)))
	} else {
		dm.logger.Info("Digest flushed", zap.String("key", redisKey), zap.Int("event_count", len(events)))
	}
	return nil
}

// Shutdown gracefully stops the digest manager.
func (dm *DigestManager) Shutdown() {
	close(dm.stopChan)
	dm.wg.Wait()
}

// digestKeyParts holds parsed components of a digest Redis key.
type digestKeyParts struct {
	environmentID string
	appID         string
	digestKey     string
	userID        string
	groupVal      string
}

// parseDigestKey extracts app_id, digest_key, user_id, and group_val from a digest Redis key.
// Key format: frn:digest:{app_id}:{digest_key}:{user_id}:{group_val}
func parseDigestKey(key string) *digestKeyParts {
	remainder, legacy := strings.CutPrefix(key, digestKeyPrefix)
	var env string
	if !legacy {
		scoped, ok := strings.CutPrefix(key, scopedDigestKeyPrefix)
		if !ok {
			return nil
		}
		env, remainder, ok = strings.Cut(scoped, ":")
		if !ok || env == "" || env == "default" {
			return nil
		}
	}
	parts := splitN(remainder, ":", 4)
	if len(parts) < 3 {
		return nil
	}
	result := &digestKeyParts{
		environmentID: env,
		appID:         parts[0],
		digestKey:     parts[1],
		userID:        parts[2],
	}
	if len(parts) == 4 {
		result.groupVal = parts[3]
	}
	return result
}

// splitN splits a string into at most n parts by sep.
func splitN(s, sep string, n int) []string {
	result := make([]string, 0, n)
	for i := 0; i < n-1; i++ {
		idx := indexOf(s, sep)
		if idx < 0 {
			break
		}
		result = append(result, s[:idx])
		s = s[idx+len(sep):]
	}
	result = append(result, s)
	return result
}

// indexOf returns the index of sep in s, or -1 if not found.
func indexOf(s, sep string) int {
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			return i
		}
	}
	return -1
}
