package notification

import (
	"fmt"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// validateRecurrence rejects a new series that cannot honor its first occurrence.
// A nil rule preserves the existing one-time notification contract.
func validateRecurrence(rule *Recurrence, first *time.Time) error {
	if rule == nil {
		return nil
	}
	if rule.Count < 0 || rule.CurrentCount < 0 || (rule.Count > 0 && rule.CurrentCount >= rule.Count) {
		return ErrInvalidRecurrence
	}
	// Check the cron independently of the end boundary: an explicit first
	// occurrence may precede that boundary even when the next cron run does not.
	// An impossible calendar rule must still reject rather than become one-time.
	scheduleRule := *rule
	scheduleRule.EndDate = nil
	next, err := scheduleRule.CalculateNextRun(time.Now())
	if err != nil || next.IsZero() {
		return ErrInvalidRecurrence
	}
	if first == nil && rule.EndDate != nil && next.After(*rule.EndDate) {
		return ErrInvalidRecurrence
	}
	if first != nil && rule.EndDate != nil && first.After(*rule.EndDate) {
		return ErrInvalidRecurrence
	}
	return nil
}

// CalculateNextRun calculates the next run time based on recurrence rules
func (r *Recurrence) CalculateNextRun(lastRun time.Time) (time.Time, error) {
	expression := strings.TrimSpace(r.CronExpression)
	if expression == "" {
		return time.Time{}, fmt.Errorf("empty cron expression")
	}
	// The cron parser expects a space after a timezone prefix and otherwise
	// slices with a negative index. Reject incomplete public input first.
	if (strings.HasPrefix(expression, "TZ=") || strings.HasPrefix(expression, "CRON_TZ=")) && !strings.Contains(expression, " ") {
		return time.Time{}, fmt.Errorf("timezone prefix requires a cron expression")
	}

	// Check if we've reached the max count
	if r.Count > 0 && r.CurrentCount >= r.Count {
		return time.Time{}, nil // No more runs
	}

	parser := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	schedule, err := parser.Parse(expression)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid cron expression: %w", err)
	}

	nextTime := schedule.Next(lastRun)

	// Check if we've passed the end date
	if r.EndDate != nil && nextTime.After(*r.EndDate) {
		return time.Time{}, nil // No more runs
	}

	return nextTime, nil
}

// ShouldRun returns true if the notification should run again
func (r *Recurrence) ShouldRun(now time.Time) bool {
	if r.Count > 0 && r.CurrentCount >= r.Count {
		return false
	}
	if r.EndDate != nil && now.After(*r.EndDate) {
		return false
	}
	return true
}
