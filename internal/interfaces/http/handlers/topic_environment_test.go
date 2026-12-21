package handlers

import (
	"context"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"testing"
)

type topicMemberRows struct {
	user.Repository
	rows map[string]*user.User
}

func (r topicMemberRows) GetByIDs(context.Context, []string) (map[string]*user.User, error) {
	return r.rows, nil
}
func TestTopicMemberEnvironment(t *testing.T) {
	ctx := channelconnection.WithEnvironment(context.Background(), "dev")
	repo := topicMemberRows{rows: map[string]*user.User{
		"freya":     {AppID: "cedar", UserID: "freya", EnvironmentID: "dev"},
		"legacy":    {AppID: "cedar", UserID: "legacy"},
		"elsewhere": {AppID: "other", UserID: "elsewhere", EnvironmentID: "dev"},
	}}
	for _, id := range []string{"legacy", "elsewhere", "missing", "freya"} {
		ok, err := topicMembersInScope(ctx, repo, "cedar", []string{"freya", id})
		require.NoError(t, err)
		require.Equal(t, id == "freya", ok)
	}
	ok, err := topicMembersInScope(context.Background(), repo, "cedar", []string{"legacy"})
	require.NoError(t, err)
	require.True(t, ok)
}
