package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/topic"
	"go.uber.org/zap"
)

type topicAssignmentRepository struct {
	topic.Repository
	stored topic.Topic
}

func (r *topicAssignmentRepository) GetByID(context.Context, string) (*topic.Topic, error) {
	loaded := r.stored
	return &loaded, nil
}

func (r *topicAssignmentRepository) Update(_ context.Context, updated *topic.Topic) error {
	r.stored = *updated
	return nil
}

func TestTopicUpdatePersistsWorkflowAssignment(t *testing.T) {
	replacement, cleared := "new-workflow", ""
	for _, tt := range []struct {
		name  string
		input *string
		want  string
	}{
		{"omitted preserves assignment", nil, "original-workflow"},
		{"selected workflow replaces assignment", &replacement, replacement},
		{"empty workflow clears assignment", &cleared, cleared},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &topicAssignmentRepository{stored: topic.Topic{
				ID: "test-topic", AppID: "test-app", OnSubscribeTriggerID: "original-workflow",
			}}
			service := NewTopicService(repo, zap.NewNop())
			updated, err := service.Update(context.Background(), "test-topic", "test-app",
				&topic.UpdateRequest{OnSubscribeTriggerID: tt.input})

			require.NoError(t, err)
			require.Equal(t, tt.want, updated.OnSubscribeTriggerID)
			require.Equal(t, tt.want, repo.stored.OnSubscribeTriggerID)
		})
	}
}
