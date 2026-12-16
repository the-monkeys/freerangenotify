package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/schedule"
	"go.uber.org/zap"
)

type scheduleEnvironmentRows struct {
	schedule.Repository
	row *schedule.WorkflowSchedule
}

func (r scheduleEnvironmentRows) GetByID(context.Context, string) (*schedule.WorkflowSchedule, error) {
	return r.row, nil
}

func TestScheduleEnvironmentScope(t *testing.T) {
	row := &schedule.WorkflowSchedule{ID: "morning", AppID: "cedar", EnvironmentID: "dev"}
	svc := NewScheduleService(scheduleEnvironmentRows{row: row}, nil, nil, zap.NewNop())
	def := context.Background()
	dev := channelconnection.WithEnvironment(def, "dev")
	_, err := svc.Get(def, row.ID, row.AppID)
	require.Error(t, err)
	_, err = svc.Get(dev, row.ID, row.AppID)
	require.NoError(t, err)
	row.EnvironmentID = ""
	_, err = svc.Get(dev, row.ID, row.AppID)
	require.Error(t, err)
	_, err = svc.Get(def, row.ID, row.AppID)
	require.NoError(t, err)
}
