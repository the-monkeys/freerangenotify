package testutil

import (
	"testing"
	"time"
)

func TestBizFixtureCleanupTimeout(t *testing.T) {
	for _, tc := range []struct {
		value   string
		want    time.Duration
		invalid bool
	}{
		{"", 15 * time.Second, false},
		{"60s", time.Minute, false},
		{"2m", 2 * time.Minute, false},
		{"0", 0, true},
		{"-1s", 0, true},
		{"14s", 0, true},
		{"121s", 0, true},
		{"unlimited", 0, true},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("FRN_BIZ_TEST_CLEANUP_TIMEOUT", tc.value)
			got, err := bizFixtureCleanupTimeout()
			if tc.invalid {
				if err == nil {
					t.Fatal("invalid cleanup deadline must fail before deletion")
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("deadline = %s, error %v; want %s", got, err, tc.want)
			}
		})
	}
}
