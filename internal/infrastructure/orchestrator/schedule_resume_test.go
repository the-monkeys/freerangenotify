package orchestrator

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/schedule"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
	"go.uber.org/zap"
)

type scheduleFixture struct{ fakeScheduleRepo }

func (r *scheduleFixture) GetByID(context.Context, string) (*schedule.WorkflowSchedule, error) {
	return r.items[0], nil
}

type calendarSink struct {
	fakeWorkflowService
	times []string
}

func (s *calendarSink) TriggerForUserIDs(_ context.Context, _, _ string, ids []string, payload map[string]any) (*workflow.TriggerForUserIDsResult, error) {
	s.times = append(s.times, payload["scheduled_at"].(string))
	return &workflow.TriggerForUserIDsResult{Triggered: len(ids)}, nil
}
func clockFixture(row *schedule.WorkflowSchedule) (*SchedulePoller, *scheduleFixture, *calendarSink) {
	repo := &scheduleFixture{fakeScheduleRepo{items: []*schedule.WorkflowSchedule{row}}}
	sink := &calendarSink{}
	poller := NewSchedulePoller(repo, sink, nil, &fakeUserRepo{users: []*user.User{{UserID: "iris", AppID: "app"}}}, zap.NewNop(), SchedulePollerConfig{})
	return poller, repo, sink
}
func TestScheduleResumeDoesNotReplayPausedMinutes(t *testing.T) {
	ctx := context.Background()
	last := time.Now().UTC().Truncate(time.Minute).Add(-12 * time.Minute)
	for _, prior := range []*time.Time{nil, &last} {
		row := &schedule.WorkflowSchedule{ID: "sort", AppID: "app", CreatedAt: last, LastRunAt: prior, Status: "inactive", TargetType: schedule.TargetAll, Cron: "* * * * *"}
		p, repo, sink := clockFixture(row)
		svc := services.NewScheduleService(repo, nil, nil, zap.NewNop())
		active := "active"
		_, err := svc.Update(ctx, "sort", "app", &schedule.UpdateRequest{Status: &active})
		require.NoError(t, err)
		require.Equal(t, prior, row.LastRunAt)
		require.NotNil(t, row.ResumedAt)
		resumed := *row.ResumedAt
		p.runTickAt(ctx, resumed)
		require.Empty(t, sink.times)
		require.Equal(t, prior, row.LastRunAt)
		_, err = svc.Update(ctx, "sort", "app", &schedule.UpdateRequest{Status: &active})
		require.NoError(t, err)
		require.Equal(t, resumed, *row.ResumedAt)
		due := resumed.Truncate(time.Minute).Add(time.Minute)
		p.runTickAt(ctx, due.Add(time.Minute))
		p.runTickAt(ctx, due.Add(time.Minute))
		require.Equal(t, []string{due.Format(time.RFC3339), due.Add(time.Minute).Format(time.RFC3339)}, sink.times)
	}
}

func TestScheduleClockBoundaries(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, zone, expr, from, through string
		want                            []string
	}{
		{"UTC default", "", "0 9 * * *", "2026-12-01T08:59:59Z", "2026-12-01T09:00:03Z", []string{"2026-12-01T09:00:00Z"}},
		{"half hour", "Asia/Kolkata", "0 9 * * *", "2026-12-01T03:29:59Z", "2026-12-01T03:30:00Z", []string{"2026-12-01T03:30:00Z"}},
		{"spring gap", "America/New_York", "30 2 * * *", "2026-03-08T06:00:00Z", "2026-03-08T08:00:00Z", nil},
		{"fall repeated hour", "America/New_York", "30 1 * * *", "2026-11-01T05:00:00Z", "2026-11-01T07:00:00Z", []string{"2026-11-01T05:30:00Z", "2026-11-01T06:30:00Z"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start, err := time.Parse(time.RFC3339, tc.from)
			require.NoError(t, err)
			end, err := time.Parse(time.RFC3339, tc.through)
			require.NoError(t, err)
			row := &schedule.WorkflowSchedule{ID: "old", AppID: "app", Status: "active", TargetType: schedule.TargetAll, Cron: tc.expr, Timezone: tc.zone, CreatedAt: start, Payload: map[string]any{"label": "dispatch"}}
			poller, _, sink := clockFixture(row)
			poller.runTickAt(ctx, end)
			poller.runTickAt(ctx, end)
			require.Equal(t, tc.want, sink.times)
			require.Equal(t, map[string]any{"label": "dispatch"}, row.Payload)
		})
	}
}

type progressOnlyScheduleRepo struct {
	fakeScheduleRepo
	id string
	at time.Time
}

func (p *progressOnlyScheduleRepo) RecordLastRun(_ context.Context, id string, at time.Time) error {
	p.id, p.at = id, at
	return nil
}

func TestScheduleProgressDoesNotSaveStaleDefinition(t *testing.T) {
	repo := &progressOnlyScheduleRepo{}
	now := time.Now().UTC()
	p := NewSchedulePoller(repo, nil, nil, nil, zap.NewNop(), SchedulePollerConfig{})
	p.updateLastRun(context.Background(), &schedule.WorkflowSchedule{ID: "old", Status: "active"}, now)
	require.Equal(t, "old", repo.id)
	require.Equal(t, now, repo.at)
	require.Nil(t, repo.updatedLastRun, "full update could reactivate a paused schedule")
}
