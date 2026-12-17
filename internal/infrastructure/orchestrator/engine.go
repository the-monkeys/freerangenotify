package orchestrator

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/metrics"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"go.uber.org/zap"
)

// Engine orchestrates workflow step execution.
type Engine struct {
	workflowRepo workflow.Repository
	notifService notification.Service
	wfQueue      queue.WorkflowQueue
	redisClient  *redis.Client
	logger       *zap.Logger
	metrics      *metrics.NotificationMetrics

	workerCount      int
	delayedBatchSize int
	wg               sync.WaitGroup
	stopChan         chan struct{}
}

// NewEngine creates a new workflow orchestrator engine.
func NewEngine(
	workflowRepo workflow.Repository,
	notifService notification.Service,
	wfQueue queue.WorkflowQueue,
	redisClient *redis.Client,
	logger *zap.Logger,
	metrics *metrics.NotificationMetrics,
	workerCount int,
	delayedBatchSize int,
) *Engine {
	if delayedBatchSize <= 0 {
		delayedBatchSize = 100
	}
	return &Engine{
		workflowRepo:     workflowRepo,
		notifService:     notifService,
		wfQueue:          wfQueue,
		redisClient:      redisClient,
		logger:           logger,
		metrics:          metrics,
		workerCount:      workerCount,
		delayedBatchSize: delayedBatchSize,
		stopChan:         make(chan struct{}),
	}
}

// Start launches workflow workers and the delayed step poller.
func (e *Engine) Start(ctx context.Context) {
	for i := 0; i < e.workerCount; i++ {
		e.wg.Add(1)
		go e.worker(ctx, i)
	}

	// Delayed step poller — moves delayed items to the main workflow queue
	e.wg.Add(1)
	go e.delayedPoller(ctx)

	if e.redisClient != nil {
		e.wg.Add(1)
		go e.workflowDigestPoller(ctx)
	}

	// Recovery — re-enqueues stale executions
	e.wg.Add(1)
	go e.recovery(ctx)

	e.logger.Info("Workflow engine started",
		zap.Int("worker_count", e.workerCount))
}

// Shutdown gracefully stops the engine.
func (e *Engine) Shutdown(ctx context.Context) error {
	close(e.stopChan)
	done := make(chan struct{})
	go func() { e.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (e *Engine) worker(ctx context.Context, id int) {
	defer e.wg.Done()
	logger := e.logger.With(zap.Int("wf_worker_id", id))

	for {
		select {
		case <-ctx.Done():
			return
		case <-e.stopChan:
			return
		default:
			item, err := e.wfQueue.DequeueWorkflow(ctx)
			if err != nil || item == nil {
				time.Sleep(1 * time.Second)
				continue
			}
			e.executeStep(ctx, item, logger)
		}
	}
}

func (e *Engine) executeStep(ctx context.Context, item *queue.WorkflowQueueItem, logger *zap.Logger) {
	exec, err := e.workflowRepo.GetExecution(ctx, item.ExecutionID)
	if err != nil {
		logger.Error("Failed to get workflow execution", zap.Error(err))
		return
	}

	if exec.Status != workflow.ExecStatusRunning {
		logger.Info("Execution is not running, skipping",
			zap.String("execution_id", exec.ID),
			zap.String("status", string(exec.Status)))
		return
	}

	wf, err := e.workflowRepo.GetWorkflow(ctx, exec.WorkflowID)
	if err != nil {
		logger.Error("Failed to get workflow", zap.Error(err))
		return
	}

	executionEnv := exec.EnvironmentID
	if executionEnv == "" {
		executionEnv = "default"
	}
	workflowEnv := wf.EnvironmentID
	if workflowEnv == "" {
		workflowEnv = "default"
	}
	if wf.AppID != exec.AppID || workflowEnv != executionEnv {
		e.failExecution(ctx, exec, "workflow environment differs from admitted execution; reconcile before retrying")
		return
	}
	// Reject already-consumed continuations before checking a newer definition.
	if prev, ok := exec.StepResults[item.StepID]; ok && prev.Status == workflow.StepStatusCompleted && exec.CurrentStepID != item.StepID {
		return
	}
	// Older executions have no admission hash. Keep their original queue contract.
	if exec.AdmittedStepsHash != "" {
		hash, err := wf.StepsHash()
		if err != nil || hash != exec.AdmittedStepsHash {
			const reason = "Workflow steps changed after this run started. Review the new steps before starting another run."
			if err := e.failWorkflowStep(ctx, exec, exec.CurrentStepID, reason); err != nil {
				logger.Error("Failed to record changed workflow steps", zap.Error(err))
			}
			return
		}
	}
	if item.DigestAttemptID != "" {
		promoted, err := e.resumeWorkflowDigestContinuation(ctx, exec, wf, item)
		if err != nil {
			logger.Error("Workflow Digest continuation rejected", zap.Error(err))
			return
		}
		if !promoted {
			return
		}
	} else if exec.DigestContinuation != nil && exec.CurrentStepID == exec.DigestContinuation.DigestStepID && item.StepID != exec.CurrentStepID {
		return // Ordinary recovery must never bypass a prepared handoff.
	}
	// Find the current step
	var step *workflow.Step
	for i := range wf.Steps {
		if wf.Steps[i].ID == item.StepID {
			step = &wf.Steps[i]
			break
		}
	}

	if step == nil {
		logger.Error("Step not found in workflow",
			zap.String("step_id", item.StepID))
		e.failExecution(ctx, exec, "step not found: "+item.StepID)
		return
	}

	// Check skip_if condition
	if step.SkipIf != nil {
		skip, conditionErr := e.evaluateCondition(ctx, step.SkipIf, exec)
		if conditionErr != nil {
			e.failCondition(ctx, exec, step, conditionErr, logger)
			return
		}
		if skip {
			logger.Info("Step skipped by condition", zap.String("step_id", step.ID))
			e.advanceToNext(ctx, exec, wf, step, workflow.StepStatusSkipped, logger)
			return
		}
	}

	// Execute based on step type
	now := time.Now()
	result := workflow.StepResult{
		StepID:    step.ID,
		Status:    workflow.StepStatusRunning,
		StartedAt: &now,
	}

	switch step.Type {
	case workflow.StepTypeChannel:
		notifID, err := e.executeChannelStep(ctx, exec, step)
		if err != nil {
			result.Status = workflow.StepStatusFailed
			result.Error = err.Error()
		} else {
			result.Status = workflow.StepStatusCompleted
			result.NotificationID = notifID
		}

	case workflow.StepTypeDelay:
		e.executeDelayStep(ctx, exec, wf, step, logger)
		return // Don't advance — the delayed item will re-enter the queue

	case workflow.StepTypeDigest:
		e.executeWorkflowDigestStep(ctx, exec, wf, step, logger)
		return

	case workflow.StepTypeCondition:
		// Evaluate condition and advance to either on_success or on_failure
		matched, conditionErr := e.evaluateCondition(ctx, step.Config.Condition, exec)
		if conditionErr != nil {
			e.failCondition(ctx, exec, step, conditionErr, logger)
			return
		}
		result.Status = workflow.StepStatusCompleted
		completedAt := time.Now()
		result.CompletedAt = &completedAt
		exec.StepResults[step.ID] = result

		nextStepID := step.OnFailure
		if matched {
			nextStepID = step.OnSuccess
		}
		if nextStepID == "" {
			e.completeExecution(ctx, exec)
			return
		}
		exec.CurrentStepID = nextStepID
		exec.UpdatedAt = time.Now()
		e.workflowRepo.UpdateExecution(ctx, exec)
		e.wfQueue.EnqueueWorkflow(ctx, queue.WorkflowQueueItem{
			ExecutionID: exec.ID,
			StepID:      nextStepID,
			EnqueuedAt:  time.Now(),
		})
		return

	default:
		result.Status = workflow.StepStatusFailed
		result.Error = fmt.Sprintf("unknown step type: %s", step.Type)
	}

	completedAt := time.Now()
	result.CompletedAt = &completedAt
	exec.StepResults[step.ID] = result

	e.advanceToNext(ctx, exec, wf, step, result.Status, logger)
}

// executeChannelStep sends a notification using the existing notification.Service.
// This is the critical backward compatibility point — we reuse Send() which
// goes through the exact same validation, queue, and provider pipeline.
func (e *Engine) executeChannelStep(ctx context.Context, exec *workflow.WorkflowExecution, step *workflow.Step) (string, error) {
	ctx = channelconnection.WithEnvironment(ctx, exec.EnvironmentID)
	req := notification.SendRequest{
		AppID:         exec.AppID,
		EnvironmentID: channelconnection.EnvironmentID(ctx),
		UserID:        exec.UserID,
		Channel:       notification.Channel(step.Config.Channel),
		Priority:      notification.PriorityNormal,
		TemplateID:    step.Config.TemplateID,
		Data:          exec.Payload,
	}

	notif, err := e.notifService.Send(ctx, req)
	if err != nil {
		return "", err
	}
	return notif.NotificationID, nil
}

// executeDelayStep resumes the waiting step at its original deadline, then advances.
func (e *Engine) executeDelayStep(ctx context.Context, exec *workflow.WorkflowExecution, wf *workflow.Workflow, step *workflow.Step, logger *zap.Logger) {
	d, err := time.ParseDuration(step.Config.Duration)
	if err != nil {
		logger.Error("Invalid delay duration", zap.String("duration", step.Config.Duration))
		e.failExecution(ctx, exec, "invalid delay duration: "+step.Config.Duration)
		return
	}
	if exec.StepResults == nil {
		exec.StepResults = make(map[string]workflow.StepResult)
	}
	previous, exists := exec.StepResults[step.ID]
	if exists && previous.Status == workflow.StepStatusCompleted && exec.CurrentStepID != step.ID {
		// A timer already consumed before advancing must not enqueue the next step again.
		return
	}
	now := time.Now()
	startedAt := now
	if exists && previous.StartedAt != nil {
		startedAt = *previous.StartedAt
	}
	executeAt := startedAt.Add(d)
	if now.Before(executeAt) {
		exec.StepResults[step.ID] = workflow.StepResult{StepID: step.ID, Status: workflow.StepStatusRunning, StartedAt: &startedAt}
		exec.UpdatedAt = now
		if err := e.workflowRepo.UpdateExecution(ctx, exec); err != nil {
			logger.Error("Failed to persist workflow delay", zap.Error(err))
			return
		}
		// Stable fields produce the same Redis sorted-set member during early recovery.
		if err := e.wfQueue.EnqueueWorkflowDelayed(ctx, queue.WorkflowQueueItem{
			ExecutionID: exec.ID, StepID: step.ID, EnqueuedAt: startedAt,
		}, executeAt); err != nil {
			logger.Error("Failed to schedule workflow delay", zap.Error(err))
			return
		}
		logger.Info("Delay step scheduled", zap.String("execution_id", exec.ID), zap.String("step_id", step.ID), zap.Time("execute_at", executeAt))
		return
	}
	exec.StepResults[step.ID] = workflow.StepResult{
		StepID: step.ID, Status: workflow.StepStatusCompleted, StartedAt: &startedAt, CompletedAt: &now,
	}
	e.advanceToNext(ctx, exec, wf, step, workflow.StepStatusCompleted, logger)
}

func (e *Engine) advanceToNext(ctx context.Context, exec *workflow.WorkflowExecution, wf *workflow.Workflow, currentStep *workflow.Step, status workflow.StepStatus, logger *zap.Logger) {
	nextStepID := ""
	if status == workflow.StepStatusCompleted || status == workflow.StepStatusSkipped {
		nextStepID = currentStep.OnSuccess
	} else if status == workflow.StepStatusFailed {
		nextStepID = currentStep.OnFailure
	}

	// Fallback: if on_success/on_failure not set, use next step by order (UI often omits these)
	if nextStepID == "" && (status == workflow.StepStatusCompleted || status == workflow.StepStatusSkipped) {
		for i := range wf.Steps {
			if wf.Steps[i].ID == currentStep.ID && i+1 < len(wf.Steps) {
				nextStepID = wf.Steps[i+1].ID
				logger.Info("Step on_success empty, using next step by order",
					zap.String("current_step", currentStep.ID),
					zap.String("next_step_id", nextStepID))
				break
			}
		}
	}

	if nextStepID == "" {
		// No next step — workflow is done
		if status == workflow.StepStatusFailed {
			e.failExecution(ctx, exec, "step failed: "+currentStep.ID)
		} else {
			e.completeExecution(ctx, exec)
		}
		return
	}

	exec.CurrentStepID = nextStepID
	exec.UpdatedAt = time.Now()
	e.workflowRepo.UpdateExecution(ctx, exec)

	e.wfQueue.EnqueueWorkflow(ctx, queue.WorkflowQueueItem{
		ExecutionID: exec.ID,
		StepID:      nextStepID,
		EnqueuedAt:  time.Now(),
	})
}

func (e *Engine) completeExecution(ctx context.Context, exec *workflow.WorkflowExecution) {
	now := time.Now()
	exec.Status = workflow.ExecStatusCompleted
	exec.CompletedAt = &now
	exec.UpdatedAt = now
	e.workflowRepo.UpdateExecution(ctx, exec)
}

func (e *Engine) failExecution(ctx context.Context, exec *workflow.WorkflowExecution, reason string) {
	now := time.Now()
	exec.Status = workflow.ExecStatusFailed
	exec.CompletedAt = &now
	exec.UpdatedAt = now
	e.workflowRepo.UpdateExecution(ctx, exec)

	e.logger.Error("Workflow execution failed",
		zap.String("execution_id", exec.ID),
		zap.String("reason", reason))
}

// Read state comes from the notification referenced by this execution's step.
// The application/environment boundary is enforced without reinterpreting legacy
// external recipient aliases as canonical user IDs.
func (e *Engine) evaluateCondition(ctx context.Context, cond *workflow.Condition, exec *workflow.WorkflowExecution) (bool, error) {
	if cond == nil || cond.Operator != workflow.OpNotRead {
		return e.evaluateValueCondition(cond, exec), nil
	}
	result, exists := exec.StepResults[cond.Field]
	if !exists {
		return true, nil
	} // Retain the existing missing-step contract.
	if result.NotificationID == "" || result.Status != workflow.StepStatusCompleted {
		return false, nil
	}
	if e.notifService == nil {
		return false, fmt.Errorf("notification read lookup unavailable")
	}
	n, err := e.notifService.Get(channelconnection.WithEnvironment(ctx, exec.EnvironmentID), result.NotificationID, exec.AppID)
	if err != nil {
		return false, err
	}
	if n == nil || n.AppID != exec.AppID || normalizedEngineEnvironment(n.EnvironmentID) != normalizedEngineEnvironment(exec.EnvironmentID) {
		return false, fmt.Errorf("notification read lookup is outside execution scope")
	}
	return n.Status != notification.StatusRead && n.ReadAt == nil, nil
}

func normalizedEngineEnvironment(id string) string {
	if id == "" {
		return "default"
	}
	return id
}

func (e *Engine) failCondition(ctx context.Context, exec *workflow.WorkflowExecution, step *workflow.Step, err error, logger *zap.Logger) {
	now := time.Now()
	if exec.StepResults == nil {
		exec.StepResults = make(map[string]workflow.StepResult)
	}
	exec.StepResults[step.ID] = workflow.StepResult{StepID: step.ID, Status: workflow.StepStatusFailed, StartedAt: &now, CompletedAt: &now, Error: "Unable to evaluate workflow condition"}
	logger.Error("Workflow condition evaluation failed", zap.String("execution_id", exec.ID), zap.String("step_id", step.ID), zap.Error(err))
	e.failExecution(ctx, exec, "Unable to evaluate workflow condition")
}

func (e *Engine) evaluateValueCondition(cond *workflow.Condition, exec *workflow.WorkflowExecution) bool {
	if cond == nil {
		return false
	}

	// Resolve field value from payload or step results
	val := e.resolveField(cond.Field, exec)

	switch cond.Operator {
	case workflow.OpEquals:
		return fmt.Sprintf("%v", val) == fmt.Sprintf("%v", cond.Value)
	case workflow.OpNotEquals:
		return fmt.Sprintf("%v", val) != fmt.Sprintf("%v", cond.Value)
	case workflow.OpContains:
		return strings.Contains(fmt.Sprintf("%v", val), fmt.Sprintf("%v", cond.Value))
	case workflow.OpExists:
		return val != nil
	case workflow.OpGreaterThan:
		a, _ := strconv.ParseFloat(fmt.Sprintf("%v", val), 64)
		b, _ := strconv.ParseFloat(fmt.Sprintf("%v", cond.Value), 64)
		return a > b
	case workflow.OpLessThan:
		a, _ := strconv.ParseFloat(fmt.Sprintf("%v", val), 64)
		b, _ := strconv.ParseFloat(fmt.Sprintf("%v", cond.Value), 64)
		return a < b
	default:
		return false
	}
}

func (e *Engine) resolveField(field string, exec *workflow.WorkflowExecution) any {
	parts := strings.SplitN(field, ".", 2)
	if len(parts) < 2 {
		if v, ok := exec.Payload[field]; ok {
			return v
		}
		return nil
	}

	switch parts[0] {
	case "payload":
		return exec.Payload[parts[1]]
	case "steps":
		stepParts := strings.SplitN(parts[1], ".", 2)
		if result, ok := exec.StepResults[stepParts[0]]; ok {
			if len(stepParts) == 2 {
				switch stepParts[1] {
				case "status":
					return string(result.Status)
				case "notification_id":
					return result.NotificationID
				case "error":
					return result.Error
				}
			}
			return result
		}
	}
	return nil
}

// delayedPoller moves delayed workflow items to the main queue when their time arrives.
func (e *Engine) delayedPoller(ctx context.Context) {
	defer e.wg.Done()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-e.stopChan:
			return
		case <-ticker.C:
			e.processDelayedOnce(ctx)
		}
	}
}

// processDelayedOnce moves due delayed workflow items to the main queue (single tick).
func (e *Engine) processDelayedOnce(ctx context.Context) {
	items, err := e.wfQueue.GetDelayedWorkflowItems(ctx, int64(e.delayedBatchSize))
	if err != nil {
		e.logger.Error("Failed to get delayed workflow items", zap.Error(err))
		return
	}
	for _, item := range items {
		if err := e.wfQueue.EnqueueWorkflow(ctx, item); err != nil {
			e.logger.Error("Failed to re-enqueue delayed workflow item", zap.Error(err))
		} else {
			e.logger.Info("Delayed workflow item moved to queue",
				zap.String("execution_id", item.ExecutionID),
				zap.String("step_id", item.StepID))
		}
	}
}

// recovery scans for stale executions and re-enqueues them.
func (e *Engine) recovery(ctx context.Context) {
	defer e.wg.Done()
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-e.stopChan:
			return
		case <-ticker.C:
			staleSince := time.Now().Add(-5 * time.Minute)
			stale, err := e.workflowRepo.GetStaleExecutions(ctx, staleSince, 50)
			if err != nil {
				e.logger.Error("Failed to get stale executions", zap.Error(err))
				continue
			}
			for _, exec := range stale {
				e.logger.Warn("Recovering stale workflow execution",
					zap.String("execution_id", exec.ID),
					zap.String("current_step", exec.CurrentStepID))
				e.wfQueue.EnqueueWorkflow(ctx, queue.WorkflowQueueItem{
					ExecutionID: exec.ID,
					StepID:      exec.CurrentStepID,
					EnqueuedAt:  time.Now(),
				})
			}
		}
	}
}
