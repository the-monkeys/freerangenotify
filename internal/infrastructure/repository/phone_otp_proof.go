package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"time"
)

func (r *redisOTPRepository) DeletePhoneOTPIfCodeMatches(ctx context.Context, uid, code string) error {
	return r.client.Eval(ctx, `local raw=redis.call('GET',KEYS[1]);if not raw then return 0 end;local p=cjson.decode(raw);if p.otp_code==ARGV[1] then redis.call('DEL',KEYS[1]) end;return 1`, []string{r.phoneKey(uid)}, code).Err()
}

// Snapshot and replacement are one transaction: a consumed proof cannot be
// captured by a stale read and resurrected after a rejected resend.
func (r *redisOTPRepository) ReplacePhoneOTP(ctx context.Context, uid string, next *auth.PendingRegistration) (*auth.PendingRegistration, time.Time, error) {
	raw, err := json.Marshal(next)
	if err != nil || next == nil {
		return nil, time.Time{}, fmt.Errorf("Phone verification proof invalid")
	}
	const replace = `local old=redis.call('GET',KEYS[1]);local expiry=redis.call('PEXPIRETIME',KEYS[1]);redis.call('SET',KEYS[1],ARGV[1],'PX',ARGV[2]);return {old or '',expiry}`
	result, err := r.client.Eval(ctx, replace, []string{r.phoneKey(uid)}, string(raw), otpTTL.Milliseconds()).Slice()
	if err != nil || len(result) != 2 {
		return nil, time.Time{}, fmt.Errorf("Phone verification proof replacement unavailable")
	}
	previousRaw, _ := result[0].(string)
	if previousRaw == "" {
		return nil, time.Time{}, nil
	}
	var previous auth.PendingRegistration
	expiry, ok := result[1].(int64)
	if json.Unmarshal([]byte(previousRaw), &previous) != nil || !ok || expiry <= 0 || previous.CreatedAt.IsZero() || previous.Attempts < 0 || previous.Attempts >= 5 {
		return nil, time.Time{}, nil
	}
	deadline := time.UnixMilli(expiry)
	if proofExpiry := previous.CreatedAt.Add(10 * time.Minute); proofExpiry.Before(deadline) {
		deadline = proofExpiry
	}
	return &previous, deadline, nil
}

// Restore only the failed replacement, preserving the old proof's attempts and
// original absolute expiry. A newer or consumed proof is never overwritten.
func (r *redisOTPRepository) RestorePhoneOTP(ctx context.Context, uid string, expected, previous *auth.PendingRegistration, deadline time.Time) error {
	if expected == nil {
		return fmt.Errorf("Phone verification proof invalid")
	}
	prior := ""
	if previous != nil {
		raw, err := json.Marshal(previous)
		if err != nil {
			return fmt.Errorf("Phone verification proof invalid")
		}
		prior = string(raw)
	}
	const restore = `local raw=redis.call('GET',KEYS[1]);if not raw then return 0 end;local p=cjson.decode(raw);if p.otp_code~=ARGV[1] or p.created_at~=ARGV[2] or p.email~=ARGV[3] then return 0 end;
 local clock=redis.call('TIME');local now=tonumber(clock[1])*1000+math.floor(tonumber(clock[2])/1000);
 if ARGV[4]~='' and tonumber(ARGV[5])>now then redis.call('SET',KEYS[1],ARGV[4]);redis.call('PEXPIREAT',KEYS[1],ARGV[5]);else redis.call('DEL',KEYS[1]) end;return 1`
	if err := r.client.Eval(ctx, restore, []string{r.phoneKey(uid)}, expected.OTPCode, expected.CreatedAt.Format(time.RFC3339Nano), expected.Email, prior, deadline.UnixMilli()).Err(); err != nil {
		return fmt.Errorf("Phone verification proof restoration unavailable")
	}
	return nil
}

// Read the timestamp in Go (including legacy timezone offsets); the Lua CAS
// binds the decision to that exact proof, preserves TTL, and consumes success.
func (r *redisOTPRepository) VerifyPhoneOTPProof(ctx context.Context, uid, phone, code string) (*auth.PendingRegistration, error) {
	raw, err := r.client.Get(ctx, r.phoneKey(uid)).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("No pending phone verification found")
	}
	if err != nil {
		return nil, fmt.Errorf("Phone verification storage unavailable")
	}
	var pending auth.PendingRegistration
	if json.Unmarshal(raw, &pending) != nil {
		return nil, fmt.Errorf("Phone verification proof invalid")
	}
	expired := 0
	if pending.CreatedAt.IsZero() || !time.Now().Before(pending.CreatedAt.Add(10*time.Minute)) {
		expired = 1
	}
	const verify = `local raw=redis.call('GET',KEYS[1]);if not raw then return 0 end;local p=cjson.decode(raw);
 if p.created_at~=ARGV[3] then return -4 end;
 if ARGV[4]=='1' then redis.call('DEL',KEYS[1]);return -3 end;
 local attempts=tonumber(p.attempts or 0);if attempts<0 or attempts>=5 then redis.call('DEL',KEYS[1]);return -2 end;
 if p.email~=ARGV[1] then return -1 end;
 if p.otp_code~=ARGV[2] then p.attempts=attempts+1;if p.attempts>=5 then redis.call('DEL',KEYS[1]);else local ttl=redis.call('PTTL',KEYS[1]);if ttl>0 then redis.call('SET',KEYS[1],cjson.encode(p),'PX',ttl) end end;return -1 end;
 redis.call('DEL',KEYS[1]);return 1;`
	state, err := r.client.Eval(ctx, verify, []string{r.phoneKey(uid)}, phone, code, pending.CreatedAt.Format(time.RFC3339Nano), expired).Int()
	if err != nil {
		return nil, fmt.Errorf("Phone verification storage unavailable")
	}
	if state != 1 {
		return nil, fmt.Errorf("Verification code invalid, expired or attempt limit reached")
	}
	return &pending, nil
}
