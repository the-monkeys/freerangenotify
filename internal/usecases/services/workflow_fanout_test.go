package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/topic"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"go.uber.org/zap"
)

type fanoutRepo struct {
	workflow.Repository
	lookups int
	writes  int
}

func (r *fanoutRepo) GetWorkflowByTrigger(_ context.Context, app, trigger string) (*workflow.Workflow, error) {
	r.lookups++
	wf := &workflow.Workflow{ID: "workshop", AppID: app, Status: workflow.WorkflowStatusActive, Steps: []workflow.Step{{ID: "wait"}}}
	if r.lookups == 1 {
		wf.Status = workflow.WorkflowStatusInactive
	}
	return wf, nil
}
func (r *fanoutRepo) CreateExecution(_ context.Context, e *workflow.WorkflowExecution) error {
	r.writes++
	if e.UserID == "write-lost" {
		return errors.New("lost write acknowledgement")
	}
	return nil
}

type fanoutQueue struct {
	queue.WorkflowQueue
	calls int
}

func (q *fanoutQueue) EnqueueWorkflow(context.Context, queue.WorkflowQueueItem) error {
	q.calls++
	if q.calls == 1 {
		return errors.New("lost queue acknowledgement")
	}
	return nil
}

type fanoutTopic struct {
	topic.Service
	ids []string
}

func (t fanoutTopic) GetSubscriberUserIDs(context.Context, string, string) ([]string, error) {
	return t.ids, nil
}

func TestWorkflowFanoutReportsRejectedAndUnknownWithoutReplay(t *testing.T) {
	ids := []string{"inactive", "write-lost", "queue-lost", "confirmed"}
	for _, byTopic := range []bool{false, true} {
		repo, q := &fanoutRepo{}, &fanoutQueue{}
		svc := &workflowService{repo: repo, queue: q, topicSvc: fanoutTopic{ids: ids}, logger: zap.NewNop()}
		var result any
		var err error
		if byTopic {
			result, err = svc.TriggerByTopic(context.Background(), "lark", &workflow.TriggerByTopicRequest{TopicID: "weekend", TriggerID: "print"})
		} else {
			result, err = svc.TriggerForUserIDs(context.Background(), "lark", "print", ids, nil)
		}
		require.NoError(t, err)
		data, err := json.Marshal(result)
		require.NoError(t, err)
		var body map[string]any
		require.NoError(t, json.Unmarshal(data, &body))
		require.Equal(t, float64(1), body["triggered"])
		require.Len(t, body["execution_ids"], 1)
		require.Equal(t, float64(1), body["rejected"])
		require.Equal(t, float64(2), body["unknown"])
		require.Equal(t, 4, repo.lookups)
		require.Equal(t, 3, repo.writes)
		require.Equal(t, 2, q.calls)
	}
}
