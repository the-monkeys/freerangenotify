package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	"github.com/the-monkeys/freerangenotify/internal/domain/topic"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

type topicListTestLinks struct {
	resourcelink.Repository
	calls int
}

func (r *topicListTestLinks) GetAllLinkedResourceIDs(context.Context, string, resourcelink.ResourceType) ([]string, error) {
	r.calls++
	return []string{"shared"}, nil
}

type topicListTestService struct{ topic.Service }

func (topicListTestService) List(_ context.Context, appID, _ string, linkedIDs []string, _, _ int) ([]*topic.Topic, int64, error) {
	rows := []*topic.Topic{{ID: "own", AppID: appID}}
	for _, id := range linkedIDs {
		rows = append(rows, &topic.Topic{ID: id, AppID: "source"})
	}
	return rows, int64(len(rows)), nil
}

func TestTopicListLabelsLinkedTopicsAndCanExcludeThem(t *testing.T) {
	links := &topicListTestLinks{}
	handler := NewTopicHandler(topicListTestService{}, validator.New(), zap.NewNop())
	handler.SetLinkRepo(links)
	app := fiber.New()
	app.Get("/topics", func(c *fiber.Ctx) error {
		c.Locals("app_id", "target")
		return handler.List(c)
	})

	for _, tc := range []struct {
		path string
		want int
	}{
		{path: "/topics", want: 2},
		{path: "/topics?owned_only=true", want: 1},
	} {
		reply, err := app.Test(httptest.NewRequest(http.MethodGet, tc.path, nil))
		require.NoError(t, err)
		defer reply.Body.Close()
		require.Equal(t, http.StatusOK, reply.StatusCode)
		var payload struct {
			Data  []topicListItem `json:"data"`
			Total int             `json:"total"`
		}
		require.NoError(t, json.NewDecoder(reply.Body).Decode(&payload))
		require.Len(t, payload.Data, tc.want)
		require.Equal(t, tc.want, payload.Total)
		require.False(t, payload.Data[0].Linked)
		if tc.want == 2 {
			require.True(t, payload.Data[1].Linked)
			require.Equal(t, "shared", payload.Data[1].ID)
		}
	}
	require.Equal(t, 1, links.calls)
}
