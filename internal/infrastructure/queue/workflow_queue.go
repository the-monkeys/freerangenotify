package queue

import (
	"context"
	"time"
)

// WorkflowQueueItem represents a workflow execution step in the queue.
type WorkflowQueueItem struct {
	ExecutionID     string    `json:"execution_id"`
	StepID          string    `json:"step_id"`
	EnqueuedAt      time.Time `json:"enqueued_at"`
	DigestAttemptID string    `json:"digest_attempt_id,omitempty"`
}

// WorkflowQueue extends Queue with workflow-specific operations.
// Any Queue implementation that also supports workflow processing
// should implement this interface.
type WorkflowQueue interface {
	Queue // Embeds existing Queue — backward compatible

	EnqueueWorkflow(ctx context.Context, item WorkflowQueueItem) error
	DequeueWorkflow(ctx context.Context) (*WorkflowQueueItem, error)
	EnqueueWorkflowDelayed(ctx context.Context, item WorkflowQueueItem, executeAt time.Time) error
	GetDelayedWorkflowItems(ctx context.Context, limit int64) ([]WorkflowQueueItem, error)
}

// WorkflowHandoff is an immutable coordinator admission protected by a Redis
// lease. A nil Item records a terminal batch without dispatching another step.
type WorkflowHandoff struct {
	ReceiptKey   string
	ReceiptValue string
	LeaseKey     string
	LeaseToken   string
	Item         *WorkflowQueueItem
}

// WorkflowHandoffQueue is optional; legacy workflow queue clients are unchanged.
type WorkflowHandoffQueue interface {
	CommitWorkflowHandoff(ctx context.Context, handoff WorkflowHandoff) (string, error)
}
