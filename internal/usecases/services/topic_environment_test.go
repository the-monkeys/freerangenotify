package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/topic"
	"go.uber.org/zap"
)

type scopeTopicRepo struct{ topicAssignmentRepository }

func (r *scopeTopicRepo) GetByKey(ctx context.Context, appID, key string) (*topic.Topic, error) {
	return r.GetByID(ctx, key)
}
func TestTopicEnvironmentBoundaries(t *testing.T) {
	for _, tc := range []struct {
		stored, selected string
		allowed          bool
	}{
		{"", "default", true}, {"default", "", true}, {"dev", "dev", true}, {"dev", "", false}, {"", "dev", false}, {"dev", "staging", false},
	} {
		t.Run(tc.stored+"-to-"+tc.selected, func(t *testing.T) {
			repo := &scopeTopicRepo{}
			repo.stored = topic.Topic{ID: "sorting", AppID: "cedar", EnvironmentID: tc.stored, Key: "sort", Name: "Original"}
			s := NewTopicService(repo, zap.NewNop())
			ctx := channelconnection.WithEnvironment(context.Background(), tc.selected)
			_, getErr := s.Get(ctx, "sorting", "cedar")
			_, keyErr := s.GetByKey(ctx, "cedar", "sort")
			name := "Updated"
			_, editErr := s.Update(ctx, "sorting", "cedar", &topic.UpdateRequest{Name: &name})
			for _, err := range []error{getErr, keyErr, editErr} {
				if tc.allowed {
					require.NoError(t, err)
				} else {
					require.Error(t, err)
				}
			}
			if !tc.allowed {
				require.Equal(t, "Original", repo.stored.Name)
			}
		})
	}
}
