package notification

import (
	"testing"
	"time"
)

func TestRecurrenceDashboardCronPresets(t *testing.T) {
	last := time.Date(2030, time.January, 14, 10, 15, 0, 0, time.UTC)
	for _, expression := range []string{"0 * * * *", "0 */6 * * *", "0 */12 * * *", "0 9 * * *", "0 9 * * 1", "0 9 1,15 * *", "0 9 1 * *"} {
		t.Run(expression, func(t *testing.T) {
			next, err := (&Recurrence{CronExpression: expression}).CalculateNextRun(last)
			if err != nil || !next.After(last) || next.Second() != 0 {
				t.Fatalf("dashboard recurrence must produce a future minute-boundary run: next=%v err=%v", next, err)
			}
		})
	}
}

func TestRecurrenceExistingSecondsAndDescriptors(t *testing.T) {
	last := time.Date(2030, time.January, 14, 10, 15, 0, 0, time.UTC)
	for expression, expected := range map[string]time.Time{
		"15 * * * * *": last.Add(15 * time.Second),
		"@hourly":      time.Date(2030, time.January, 14, 11, 0, 0, 0, time.UTC),
		"@every 1h":    last.Add(time.Hour),
	} {
		t.Run(expression, func(t *testing.T) {
			next, err := (&Recurrence{CronExpression: expression}).CalculateNextRun(last)
			if err != nil || !next.Equal(expected) {
				t.Fatalf("supported legacy expression rejected: next=%v err=%v", next, err)
			}
		})
	}
	if _, err := (&Recurrence{CronExpression: "invalid"}).CalculateNextRun(last); err == nil {
		t.Fatal("invalid cron must remain rejected")
	}
}

func TestRecurrenceMalformedTimezonePrefix(t *testing.T) {
	for _, expression := range []string{"TZ=UTC", "CRON_TZ=Asia/Kolkata", "  TZ=UTC  ", "CRON_TZ=Asia/Kolkata\t"} {
		t.Run(expression, func(t *testing.T) {
			defer func() {
				if problem := recover(); problem != nil {
					t.Errorf("malformed recurrence must return an error, not panic: %v", problem)
				}
			}()
			_, err := (&Recurrence{CronExpression: expression}).CalculateNextRun(time.Now())
			if err == nil {
				t.Fatal("timezone prefix without a schedule must be rejected")
			}
		})
	}
}

func TestRecurrenceExplicitTimezoneRemainsSupported(t *testing.T) {
	last := time.Date(2030, time.January, 14, 0, 0, 0, 0, time.UTC)
	expected := time.Date(2030, time.January, 14, 3, 30, 0, 0, time.UTC)
	for _, expression := range []string{"TZ=Asia/Kolkata 0 9 * * *", "CRON_TZ=Asia/Kolkata 0 9 * * *"} {
		t.Run(expression, func(t *testing.T) {
			next, err := (&Recurrence{CronExpression: expression}).CalculateNextRun(last)
			if err != nil || !next.Equal(expected) {
				t.Fatalf("explicit timezone changed: next=%v expected=%v err=%v", next, expected, err)
			}
		})
	}
}
