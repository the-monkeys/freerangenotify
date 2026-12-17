package repository

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
)

func TestMSG91PhoneProofRollbackCannotResurrectConsumedProof(t *testing.T) {
	if os.Getenv("FRN_PHONE_OTP_INTEGRATION") != "1" {
		t.Skip("requires disposable phone proof Redis")
	}
	if os.Getenv("FRN_PHONE_OTP_REDIS_ADDR") != "127.0.0.1:16388" {
		t.Fatal("only designated phone proof Redis allowed")
	}
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:16388"})
	defer client.Close()
	ctx := context.Background()
	repo := NewOTPRepository(client)
	proofs, ok := repo.(interface {
		ReplacePhoneOTP(context.Context, string, *auth.PendingRegistration) (*auth.PendingRegistration, time.Time, error)
		RestorePhoneOTP(context.Context, string, *auth.PendingRegistration, *auth.PendingRegistration, time.Time) error
		VerifyPhoneOTPProof(context.Context, string, string, string) (*auth.PendingRegistration, error)
	})
	require.True(t, ok)
	for attempt := 0; attempt < 10; attempt++ {
		uid := "rollback-" + uuid.NewString()
		old := &auth.PendingRegistration{Email: "+919876543210", OTPCode: "654321", CreatedAt: time.Now().UTC()}
		next := &auth.PendingRegistration{Email: old.Email, OTPCode: "123456", CreatedAt: time.Now().UTC().Add(time.Millisecond)}
		require.NoError(t, repo.StorePhoneOTP(ctx, uid, old))
		var previous *auth.PendingRegistration
		var expiry time.Time
		var replaceErr error
		var successes atomic.Int32
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			if _, err := proofs.VerifyPhoneOTPProof(ctx, uid, old.Email, old.OTPCode); err == nil {
				successes.Add(1)
			}
		}()
		go func() {
			defer wg.Done()
			<-start
			previous, expiry, replaceErr = proofs.ReplacePhoneOTP(ctx, uid, next)
		}()
		close(start)
		wg.Wait()
		require.NoError(t, replaceErr)
		require.NoError(t, proofs.RestorePhoneOTP(ctx, uid, next, previous, expiry))
		if _, err := proofs.VerifyPhoneOTPProof(ctx, uid, old.Email, old.OTPCode); err == nil {
			successes.Add(1)
		}
		require.EqualValues(t, 1, successes.Load(), "a consumed original proof cannot be restored and accepted a second time")
		_, err := proofs.VerifyPhoneOTPProof(ctx, uid, old.Email, old.OTPCode)
		require.Error(t, err)
	}
}

func TestMSG91PhoneProofExpiredCodeAndRollbackRemainExpired(t *testing.T) {
	if os.Getenv("FRN_PHONE_OTP_INTEGRATION") != "1" {
		t.Skip("requires disposable phone proof Redis")
	}
	if os.Getenv("FRN_PHONE_OTP_REDIS_ADDR") != "127.0.0.1:16388" {
		t.Fatal("only designated phone proof Redis allowed")
	}
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:16388"})
	defer client.Close()
	repo := NewOTPRepository(client)
	proofs := repo.(interface {
		ReplacePhoneOTP(context.Context, string, *auth.PendingRegistration) (*auth.PendingRegistration, time.Time, error)
		RestorePhoneOTP(context.Context, string, *auth.PendingRegistration, *auth.PendingRegistration, time.Time) error
		VerifyPhoneOTPProof(context.Context, string, string, string) (*auth.PendingRegistration, error)
	})
	ctx := context.Background()
	uid := "expired-" + uuid.NewString()
	old := &auth.PendingRegistration{Email: "+919876543210", OTPCode: "654321", CreatedAt: time.Now().UTC().Add(-11 * time.Minute)}
	require.NoError(t, repo.StorePhoneOTP(ctx, uid, old))
	_, err := proofs.VerifyPhoneOTPProof(ctx, uid, old.Email, old.OTPCode)
	require.Error(t, err)
	require.NoError(t, repo.StorePhoneOTP(ctx, uid, old))
	next := &auth.PendingRegistration{Email: old.Email, OTPCode: "123456", CreatedAt: time.Now().UTC()}
	previous, deadline, err := proofs.ReplacePhoneOTP(ctx, uid, next)
	require.NoError(t, err)
	require.NoError(t, proofs.RestorePhoneOTP(ctx, uid, next, previous, deadline))
	remaining, err := repo.GetPhoneOTP(ctx, uid)
	require.NoError(t, err)
	require.Nil(t, remaining, "a physical Redis TTL longer than the original proof's valid lifetime cannot revive it")
}
