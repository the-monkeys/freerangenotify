package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"go.uber.org/zap"
)

type topicMembershipRepo struct{ topicAssignmentRepository }

func (r *topicMembershipRepo) AddSubscribers(context.Context, string, string, []string) error {
	return nil
}
func (r *topicMembershipRepo) AddNewSubscribers(context.Context, string, string, []string) ([]string, error) {
	return []string{"anika"}, nil
}

type subscriptionCapture struct {
	workflow.Service
	triggered []string
}

func (s *subscriptionCapture) Trigger(ctx context.Context, appID string, req *workflow.TriggerRequest) (*workflow.WorkflowExecution, error) {
	s.triggered = append(s.triggered, req.UserID)
	return nil, nil
}
func TestTopicMembershipFiresOnlyForNewSubscribers(t *testing.T) {
	repo := &topicMembershipRepo{}
	repo.stored.AppID = "cedar"
	repo.stored.OnSubscribeTriggerID = "sorting"
	capture := &subscriptionCapture{}
	service := &topicService{repo: repo, workflowSvc: capture, logger: zap.NewNop()}
	require.NoError(t, service.AddSubscribers(context.Background(), "desk", "cedar", []string{"freya", "anika", "freya"}))
	require.Equal(t, []string{"anika"}, capture.triggered)
}
