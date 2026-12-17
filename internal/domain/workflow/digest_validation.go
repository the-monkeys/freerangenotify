package workflow

import (
	"fmt"
	"strings"
	"time"
)

// ValidateDigestConfig applies only to newly submitted Digest configuration.
// Status-only updates do not rewrite or reject retained legacy definitions.
func ValidateDigestConfig(config StepConfig) error {
	window, err := time.ParseDuration(config.Window)
	if err != nil || window <= 0 {
		return fmt.Errorf("Digest window must be a positive duration, such as 30s or 1h")
	}
	if strings.TrimSpace(config.DigestKey) == "" {
		return fmt.Errorf("Digest key is required")
	}
	if config.MaxBatch < 0 {
		return fmt.Errorf("Digest maximum batch must be zero or a positive integer")
	}
	return nil
}
func ValidateDigestSteps(steps []Step) error {
	for i, step := range steps {
		if step.Type == StepTypeDigest {
			if err := ValidateDigestConfig(step.Config); err != nil {
				return fmt.Errorf("step %d: %w", i+1, err)
			}
		}
	}
	return nil
}
