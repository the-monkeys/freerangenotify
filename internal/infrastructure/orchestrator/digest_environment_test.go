package orchestrator

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/digest"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"go.uber.org/zap"
)

func TestDigestRuleEnvironmentScope(t *testing.T) {
	rule := &digest.DigestRule{AppID: "cedar", EnvironmentID: "", DigestKey: "desk", Status: "active"}
	dm := NewDigestManager(&digestBatchRules{rule: rule}, nil, nil, nil, zap.NewNop())
	n := &notification.Notification{AppID: "cedar", EnvironmentID: "dev", Metadata: map[string]any{"digest_key": "desk"}}
	got, _ := dm.MatchesDigestRule(context.Background(), n)
	require.Nil(t, got)
	rule.EnvironmentID = "dev"
	got, _ = dm.MatchesDigestRule(context.Background(), n)
	require.Same(t, rule, got)
}
func TestDigestBatchScopedRestart(t *testing.T) {
	ctx := context.Background()
	dm, sender, repo, legacyKey := digestBatchFixture(t, 2)
	rules := dm.digestRepo.(*digestBatchRules)
	rule := rules.rule
	rule.EnvironmentID = "dev"
	n := &notification.Notification{NotificationID: "dev-event", AppID: rule.AppID, UserID: "owned-user", EnvironmentID: "dev", Metadata: map[string]any{"digest_key": rule.DigestKey}}
	require.NoError(t, dm.Accumulate(ctx, n, rule, rule.DigestKey))
	keys, err := dm.redisClient.ZRange(ctx, digestFlushKey, 0, -1).Result()
	require.NoError(t, err)
	require.Len(t, keys, 1)
	key := keys[0]
	require.NotEqual(t, legacyKey, key)
	restarted := NewDigestManager(rules, repo, sender, dm.redisClient, zap.NewNop())
	require.NoError(t, restarted.flushOneDigest(ctx, key))
	require.Len(t, sender.sent, 1)
	require.Equal(t, "dev", sender.sent[0].EnvironmentID)
	require.Equal(t, "owned-user", sender.sent[0].UserID)
	require.Equal(t, []string{"dev-event"}, repo.marked)
}
