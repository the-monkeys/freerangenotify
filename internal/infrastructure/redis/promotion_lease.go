package redis

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

// PromotionLease coordinates API instances sharing the same Redis deployment.
type PromotionLease struct{ Client *redis.Client }

func promotionKey(appID string) string { return "frn:environment:promote:" + appID }

func (l PromotionLease) Acquire(ctx context.Context, appID, token string, ttl time.Duration) (bool, error) {
	return l.Client.SetNX(ctx, promotionKey(appID), token, ttl).Result()
}

var renewPromotion = redis.NewScript(`
 if redis.call('GET',KEYS[1]) ~= ARGV[1] then return 0 end
 return redis.call('PEXPIRE',KEYS[1],ARGV[2])
`)
var releasePromotion = redis.NewScript(`
 if redis.call('GET',KEYS[1]) ~= ARGV[1] then return 0 end
 return redis.call('DEL',KEYS[1])
`)

func (l PromotionLease) Renew(ctx context.Context, appID, token string, ttl time.Duration) (bool, error) {
	ok, err := renewPromotion.Run(ctx, l.Client, []string{promotionKey(appID)}, token, ttl.Milliseconds()).Int()
	return ok == 1, err
}

func (l PromotionLease) Release(ctx context.Context, appID, token string) error {
	return releasePromotion.Run(ctx, l.Client, []string{promotionKey(appID)}, token).Err()
}
