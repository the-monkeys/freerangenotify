package jwt

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestRefreshRotationWithinOneSecond(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		manager := NewManager("unit-test-only", time.Minute, time.Hour)
		first, _, err := manager.GenerateRefreshToken("reader", "reader@example.test")
		if err != nil {
			t.Fatal(err)
		}
		second, _, err := manager.GenerateRefreshToken("reader", "reader@example.test")
		if err != nil {
			t.Fatal(err)
		}
		if first == second {
			t.Fatal("rotating a refresh token must produce a distinct credential")
		}
		for _, value := range []string{first, second} {
			claims, err := manager.ValidateToken(value)
			if err != nil || claims.UserID != "reader" || claims.ID == "" {
				t.Fatal("expected valid reader claims and a token ID")
			}
		}
		time.Sleep(time.Hour)
		if _, err := manager.ValidateToken(second); err == nil {
			t.Fatal("rotation must preserve expiry")
		}
	})
}

func TestExistingSessionWithoutTokenID(t *testing.T) {
	manager := NewManager("unit-test-only", time.Minute, time.Hour)
	legacy := &Claims{UserID: "reader", Email: "reader@example.test",
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
	value, err := jwt.NewWithClaims(jwt.SigningMethodHS256, legacy).SignedString(manager.secretKey)
	if err != nil {
		t.Fatal(err)
	}
	if claims, err := manager.ValidateToken(value); err != nil || claims.UserID != legacy.UserID {
		t.Fatal("existing session must remain valid")
	}
}
