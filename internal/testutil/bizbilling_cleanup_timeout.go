package testutil

import (
	"fmt"
	"os"
	"time"
)

// A slower owned local fixture can opt into a longer deadline without
// removing cleanup checks or changing the default used by other runs.
func bizFixtureCleanupTimeout() (time.Duration, error) {
	value := os.Getenv("FRN_BIZ_TEST_CLEANUP_TIMEOUT")
	if value == "" {
		return 15 * time.Second, nil
	}
	deadline, err := time.ParseDuration(value)
	if err != nil || deadline < 15*time.Second || deadline > 2*time.Minute {
		return 0, fmt.Errorf("FRN_BIZ_TEST_CLEANUP_TIMEOUT must be between 15s and 2m")
	}
	return deadline, nil
}
