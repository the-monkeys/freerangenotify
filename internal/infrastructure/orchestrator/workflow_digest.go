package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/queue"
	"go.uber.org/zap"
)

const workflowDigestLeaseTTL = time.Minute
const workflowDigestRetention = 7 * 24 * time.Hour

type workflowDigestChunk struct {
	ID      string                 `json:"id"`
	Members []workflowDigestMember `json:"members"`
}
type workflowDigestPlan struct {
	GroupID string                `json:"group_id"`
	Chunks  []workflowDigestChunk `json:"chunks"`
}
type workflowDigestReceipt struct {
	workflow.DigestContinuation
	ScopeHash string `json:"scope_hash"`
	Count     int    `json:"count"`
}

func copyDigestExecution(exec *workflow.WorkflowExecution) *workflow.WorkflowExecution {
	replacement := *exec
	replacement.StepResults = make(map[string]workflow.StepResult, len(exec.StepResults))
	for k, v := range exec.StepResults {
		replacement.StepResults[k] = v
	}
	return &replacement
}
func (e *Engine) digestTransition(ctx context.Context, expected, replacement *workflow.WorkflowExecution) error {
	repo, ok := e.workflowRepo.(workflow.ExecutionTransitionRepository)
	if !ok {
		return fmt.Errorf("workflow Digest requires conditional execution transitions")
	}
	changed, err := repo.UpdateExecutionIfCurrent(ctx, expected, replacement)
	if err != nil {
		return err
	}
	if !changed {
		return fmt.Errorf("workflow Digest execution changed; reload before retry")
	}
	return nil
}
func (e *Engine) failWorkflowDigest(ctx context.Context, exec *workflow.WorkflowExecution, stepID, message string) error {
	if exec.Status != workflow.ExecStatusRunning {
		return nil
	}
	now := time.Now()
	replacement := copyDigestExecution(exec)
	result := replacement.StepResults[stepID]
	result.StepID = stepID
	result.Status = workflow.StepStatusFailed
	result.Error = message
	result.CompletedAt = &now
	if result.StartedAt == nil {
		result.StartedAt = &now
	}
	replacement.StepResults[stepID] = result
	replacement.Status = workflow.ExecStatusFailed
	replacement.CompletedAt = &now
	replacement.UpdatedAt = now
	if _, ok := e.workflowRepo.(workflow.ExecutionTransitionRepository); !ok {
		return e.workflowRepo.UpdateExecution(ctx, replacement)
	}
	return e.digestTransition(ctx, exec, replacement)
}
func (e *Engine) executeWorkflowDigestStep(ctx context.Context, exec *workflow.WorkflowExecution, wf *workflow.Workflow, step *workflow.Step, logger *zap.Logger) {
	if _, err := validateWorkflowDigest(exec, wf, step); err != nil {
		_ = e.failWorkflowDigest(ctx, exec, step.ID, "Invalid Digest configuration")
		return
	}
	_, guarded := e.workflowRepo.(workflow.ExecutionTransitionRepository)
	_, handoff := e.wfQueue.(queue.WorkflowHandoffQueue)
	if e.redisClient == nil || !guarded || !handoff {
		_ = e.failWorkflowDigest(ctx, exec, step.ID, "Workflow Digest storage is unavailable")
		return
	}
	store := &workflowDigestStore{client: e.redisClient}
	// A recovery item stays at Digest until the immutable receipt authorizes the
	// actual next-step item. Do not reset registration or restart its window.
	if cont := exec.DigestContinuation; cont != nil && cont.DigestStepID == step.ID {
		raw, err := e.redisClient.Get(ctx, cont.ReceiptKey).Result()
		if err == nil {
			var receipt workflowDigestReceipt
			if json.Unmarshal([]byte(raw), &receipt) != nil || receipt.AttemptID != cont.AttemptID {
				logger.Error("Invalid Workflow Digest recovery receipt")
				return
			}
			if cont.NextStepID != "" {
				e.executeStep(ctx, &queue.WorkflowQueueItem{ExecutionID: exec.ID, StepID: cont.NextStepID, DigestAttemptID: cont.AttemptID, EnqueuedAt: time.Now()}, logger)
			}
			return
		}
		if err != redis.Nil {
			logger.Error("Workflow Digest receipt unavailable", zap.Error(err))
			return
		}
	}
	previous := exec.StepResults[step.ID]
	if previous.Status == workflow.StepStatusCompleted && exec.DigestContinuation == nil {
		_ = e.failWorkflowDigest(ctx, exec, step.ID, "Digest history requires reconciliation before retry")
		return
	}
	now := time.Now()
	replacement := copyDigestExecution(exec)
	started := previous.StartedAt
	if started == nil {
		started = &now
	}
	replacement.StepResults[step.ID] = workflow.StepResult{StepID: step.ID, Status: workflow.StepStatusRunning, StartedAt: started}
	replacement.UpdatedAt = now
	if previous.Status != workflow.StepStatusRunning {
		if err := e.digestTransition(ctx, exec, replacement); err != nil {
			logger.Error("Failed to persist Workflow Digest wait", zap.Error(err))
			return
		}
	}
	if _, err := store.register(ctx, replacement, wf, step, now); err != nil {
		logger.Error("Failed to register Workflow Digest", zap.Error(err))
	}
}
func (e *Engine) workflowDigestPoller(ctx context.Context) {
	defer e.wg.Done()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-e.stopChan:
			return
		case now := <-ticker.C:
			e.processWorkflowDigestsOnce(ctx, now)
		}
	}
}
func (e *Engine) processWorkflowDigestsOnce(ctx context.Context, now time.Time) {
	if e.redisClient == nil {
		return
	}
	store := &workflowDigestStore{client: e.redisClient}
	ids, err := store.due(ctx, now, 50)
	if err != nil {
		e.logger.Error("Failed to read due Workflow Digests", zap.Error(err))
		return
	}
	for _, id := range ids {
		groupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := e.flushWorkflowDigest(groupCtx, store, id, now)
		cancel()
		// Retry scheduling is separate from the original collection deadline. XX
		// cannot resurrect a retired group and gives later tenants a polling turn.
		retryCtx, retryCancel := context.WithTimeout(ctx, time.Second)
		retryErr := reschedulePendingWorkflowDigest.Run(retryCtx, e.redisClient, []string{workflowDigestDueKey}, id, now.Add(time.Second).UnixMilli()).Err()
		retryCancel()
		if retryErr != nil {
			e.logger.Error("Failed to schedule Workflow Digest retry", zap.Error(retryErr))
		}
		if err != nil {
			e.logger.Error("Workflow Digest remains pending", zap.String("group_id", id), zap.Error(err))
		}
	}
}
func (e *Engine) digestLease(ctx context.Context, store *workflowDigestStore, id, token string) error {
	owned, err := store.renew(ctx, id, token, workflowDigestLeaseTTL)
	if err != nil {
		return err
	}
	if !owned {
		return fmt.Errorf("workflow Digest lease expired")
	}
	return nil
}
func digestMemberInScope(exec *workflow.WorkflowExecution, group *workflowDigestGroup) bool {
	scope := group.Scope
	return exec != nil && exec.AppID == scope.AppID && normalizedEngineEnvironment(exec.EnvironmentID) == scope.EnvironmentID && exec.WorkflowID == scope.WorkflowID && exec.UserID == scope.UserID
}
func (e *Engine) loadDigestMember(ctx context.Context, member workflowDigestMember, group *workflowDigestGroup) (*workflow.WorkflowExecution, error) {
	exec, err := e.workflowRepo.GetExecution(ctx, member.ExecutionID)
	if err != nil {
		return nil, err
	}
	if !digestMemberInScope(exec, group) {
		return nil, fmt.Errorf("workflow Digest member is outside group scope")
	}
	return exec, nil
}
func digestNextStep(wf *workflow.Workflow, stepID string) string {
	for i, step := range wf.Steps {
		if step.ID == stepID {
			if step.OnSuccess != "" {
				return step.OnSuccess
			}
			if i+1 < len(wf.Steps) {
				return wf.Steps[i+1].ID
			}
			return ""
		}
	}
	return ""
}
func (e *Engine) buildDigestPlan(ctx context.Context, group *workflowDigestGroup, progress *workflowDigestProgress) (workflowDigestPlan, error) {
	plan := workflowDigestPlan{GroupID: group.ID}
	cursor, err := progress.cursor("build_cursor", len(group.Members))
	if err != nil {
		return plan, err
	}
	for i := cursor; i < len(group.Members); i++ {
		member := group.Members[i]
		exec, err := e.loadDigestMember(ctx, member, group)
		if err != nil {
			return plan, err
		}
		var eligible *workflowDigestMember
		if exec.Status == workflow.ExecStatusRunning {
			if exec.CurrentStepID != group.Scope.StepID {
				return plan, fmt.Errorf("workflow Digest member no longer waits at registered step")
			}
			eligible = &member
		}
		if err := e.digestLease(ctx, progress.store, group.ID, progress.lease); err != nil {
			return plan, err
		}
		if err := progress.set(ctx, "build_cursor", strconv.Itoa(i+1), eligible); err != nil {
			return plan, err
		}
	}
	members, err := progress.eligible(ctx)
	if err != nil {
		return plan, err
	}
	size := group.MaxBatch
	if size == 0 || size > len(members) {
		size = len(members)
	}
	if size == 0 {
		return plan, nil
	}
	for start := 0; start < len(members); start += size {
		end := start + size
		if end > len(members) {
			end = len(members)
		}
		plan.Chunks = append(plan.Chunks, workflowDigestChunk{ID: fmt.Sprint(start / size), Members: members[start:end]})
	}
	return plan, nil
}

// A changed definition is a durable disposition. Reverting the definition must
// not resurrect the remaining half of a group whose earlier members failed.
func (e *Engine) reconcileDigestDefinition(ctx context.Context, group *workflowDigestGroup, progress *workflowDigestProgress) (bool, error) {
	changed := progress.fields["definition_failed"] == "1"
	if !changed {
		wf, err := e.workflowRepo.GetWorkflow(ctx, group.Scope.WorkflowID)
		if err != nil {
			return false, err
		}
		if wf == nil {
			return false, fmt.Errorf("workflow Digest definition is unavailable")
		}
		fingerprint, err := workflowDigestDefinitionHash(wf)
		if err != nil {
			return false, err
		}
		changed = wf.AppID != group.Scope.AppID || normalizedEngineEnvironment(wf.EnvironmentID) != group.Scope.EnvironmentID || fingerprint != group.Scope.DefinitionHash
		if changed {
			if err := progress.set(ctx, "definition_failed", "1", nil); err != nil {
				return false, err
			}
		}
	}
	if !changed {
		return false, nil
	}
	cursor, err := progress.cursor("failure_cursor", len(group.Members))
	if err != nil {
		return true, err
	}
	for i := cursor; i < len(group.Members); i++ {
		exec, err := e.loadDigestMember(ctx, group.Members[i], group)
		if err != nil {
			return true, err
		}
		if exec.Status == workflow.ExecStatusRunning && exec.CurrentStepID == group.Scope.StepID {
			if err := e.digestLease(ctx, progress.store, group.ID, progress.lease); err != nil {
				return true, err
			}
			if err := e.failWorkflowDigest(ctx, exec, group.Scope.StepID, "Workflow changed while waiting for Digest"); err != nil {
				return true, err
			}
		}
		if err := progress.set(ctx, "failure_cursor", strconv.Itoa(i+1), nil); err != nil {
			return true, err
		}
	}
	return true, nil
}

func digestAggregatePayload(chunk workflowDigestChunk, group *workflowDigestGroup) map[string]any {
	data := map[string]any{}
	for k, v := range chunk.Members[0].Payload {
		data[k] = v
	}
	events := make([]map[string]any, 0, len(chunk.Members))
	for _, member := range chunk.Members {
		events = append(events, member.Payload)
	}
	var groupValue any
	_ = json.Unmarshal(group.Scope.GroupValue, &groupValue)
	data["events"] = events
	data["event_count"] = len(events)
	data["digest_group"] = groupValue
	data["Events"] = events
	data["Count"] = len(events)
	if len(events) > 0 {
		data["FirstEvent"] = events[0]
		data["LastEvent"] = events[len(events)-1]
	}
	return data
}

var saveWorkflowDigestAttempt = redis.NewScript(`
if redis.call('GET',KEYS[1])~=ARGV[1] then return redis.error_reply('workflow Digest lease is not owned') end
if redis.call('EXISTS',KEYS[3])==1 then return 0 end
local prior=redis.call('GET',KEYS[2]) or ''
if prior~=ARGV[2] then return 0 end
redis.call('SET',KEYS[2],ARGV[3]);return 1
`)

func (e *Engine) flushWorkflowDigest(ctx context.Context, store *workflowDigestStore, id string, now time.Time) error {
	token, owned, err := store.acquire(ctx, id, workflowDigestLeaseTTL)
	if err != nil || !owned {
		return err
	}
	defer store.release(context.WithoutCancel(ctx), id, token)
	group, err := store.seal(ctx, id, token, now)
	if err != nil {
		return err
	}
	progress, err := loadWorkflowDigestProgress(ctx, store, id, token)
	if err != nil {
		return err
	}
	changed, err := e.reconcileDigestDefinition(ctx, group, progress)
	if err != nil {
		return err
	}
	raw, err := e.redisClient.Get(ctx, workflowDigestPlanKey(id)).Result()
	if changed {
		receipts := []string{}
		if err == nil {
			var plan workflowDigestPlan
			if decodeErr := json.Unmarshal([]byte(raw), &plan); decodeErr != nil {
				return decodeErr
			}
			for _, chunk := range plan.Chunks {
				receipts = append(receipts, workflowDigestPrefix+"receipt:"+id+":"+chunk.ID)
			}
		} else if err != redis.Nil {
			return err
		}
		return store.retire(ctx, id, token, receipts, workflowDigestRetention)
	}
	if err == redis.Nil {
		plan, buildErr := e.buildDigestPlan(ctx, group, progress)
		if buildErr != nil {
			return buildErr
		}
		encoded, encodeErr := json.Marshal(plan)
		if encodeErr != nil {
			return encodeErr
		}
		raw, err = store.putPlan(ctx, id, token, string(encoded))
	}
	if err != nil {
		return err
	}
	var plan workflowDigestPlan
	if err := json.Unmarshal([]byte(raw), &plan); err != nil {
		return err
	}
	if plan.GroupID != id {
		return fmt.Errorf("workflow Digest plan identity differs")
	}
	finished := true
	receipts := []string{}
	for _, chunk := range plan.Chunks {
		receiptKey := workflowDigestPrefix + "receipt:" + id + ":" + chunk.ID
		receipts = append(receipts, receiptKey)
		if progress.fields["settled:"+chunk.ID] == "1" {
			continue
		}
		if err := e.digestLease(ctx, store, id, token); err != nil {
			return err
		}
		complete, err := e.flushWorkflowDigestChunk(ctx, store, group, chunk, token, receiptKey, progress)
		if err != nil {
			return err
		}
		if !complete {
			finished = false
		} else if err := progress.set(ctx, "settled:"+chunk.ID, "1", nil); err != nil {
			return err
		}
	}
	if finished {
		return store.retire(ctx, id, token, receipts, workflowDigestRetention)
	}
	return nil
}
func (e *Engine) flushWorkflowDigestChunk(ctx context.Context, store *workflowDigestStore, group *workflowDigestGroup, chunk workflowDigestChunk, lease, receiptKey string, progress *workflowDigestProgress) (bool, error) {
	raw, err := e.redisClient.Get(ctx, receiptKey).Result()
	if err != nil && err != redis.Nil {
		return false, err
	}
	if err == redis.Nil {
		attemptKey := workflowDigestPrefix + "attempt:" + group.ID + ":" + chunk.ID
		prior, readErr := e.redisClient.Get(ctx, attemptKey).Result()
		if readErr != nil && readErr != redis.Nil {
			return false, readErr
		}
		var receipt workflowDigestReceipt
		if readErr == nil {
			if err := json.Unmarshal([]byte(prior), &receipt); err != nil {
				return false, err
			}
		}
		var leader *workflow.WorkflowExecution
		if receipt.LeaderID != "" {
			for _, member := range chunk.Members {
				if member.ExecutionID == receipt.LeaderID {
					leader, err = e.loadDigestMember(ctx, member, group)
					if err != nil {
						return false, err
					}
					break
				}
			}
		}
		if leader == nil || leader.Status != workflow.ExecStatusRunning {
			leader = nil
			electionField := "election:" + chunk.ID
			cursor, err := progress.cursor(electionField, len(chunk.Members))
			if err != nil {
				return false, err
			}
			for i := cursor; i < len(chunk.Members); i++ {
				member := chunk.Members[i]
				candidate, err := e.loadDigestMember(ctx, member, group)
				if err != nil {
					return false, err
				}
				if candidate.Status == workflow.ExecStatusRunning && candidate.CurrentStepID == group.Scope.StepID {
					leader = candidate
					break
				}
				if err := progress.set(ctx, electionField, strconv.Itoa(i+1), nil); err != nil {
					return false, err
				}
			}
			if leader == nil {
				// All frozen contributors were cancelled before an admission attempt.
				receipt = workflowDigestReceipt{DigestContinuation: workflow.DigestContinuation{GroupID: group.ID, BatchID: chunk.ID, AttemptID: uuid.NewString(), DigestStepID: group.Scope.StepID, ReceiptKey: receiptKey}, ScopeHash: group.ScopeHash, Count: len(chunk.Members)}
			} else {
				payload := digestAggregatePayload(chunk, group)
				hash, err := workflowDigestHash(payload)
				if err != nil {
					return false, err
				}
				receipt = workflowDigestReceipt{DigestContinuation: workflow.DigestContinuation{GroupID: group.ID, BatchID: chunk.ID, AttemptID: uuid.NewString(), DigestStepID: group.Scope.StepID, LeaderID: leader.ID, NextStepID: digestNextStep(group.Workflow, group.Scope.StepID), ReceiptKey: receiptKey, PayloadHash: hash}, ScopeHash: group.ScopeHash, Count: len(chunk.Members)}
			}
			encoded, err := json.Marshal(receipt)
			if err != nil {
				return false, err
			}
			changed, err := saveWorkflowDigestAttempt.Run(ctx, e.redisClient, []string{workflowDigestLeaseKey(group.ID), attemptKey, receiptKey}, lease, prior, string(encoded)).Int()
			if err != nil {
				return false, err
			}
			if changed != 1 {
				return false, fmt.Errorf("workflow Digest attempt changed; reload admission")
			}
		}
		if leader != nil {
			if leader.CurrentStepID != group.Scope.StepID {
				return false, fmt.Errorf("workflow Digest leader left its prepared step")
			}
			payload := digestAggregatePayload(chunk, group)
			replacement := copyDigestExecution(leader)
			replacement.Payload = payload
			cont := receipt.DigestContinuation
			replacement.DigestContinuation = &cont
			replacement.UpdatedAt = time.Now()
			if leader.DigestContinuation == nil || leader.DigestContinuation.AttemptID != receipt.AttemptID {
				if err := e.digestLease(ctx, store, group.ID, lease); err != nil {
					return false, err
				}
				if err := e.digestTransition(ctx, leader, replacement); err != nil {
					return false, err
				}
			}
			fresh, err := e.workflowRepo.GetExecution(ctx, leader.ID)
			if err != nil {
				return false, err
			}
			if fresh.Status != workflow.ExecStatusRunning {
				return false, fmt.Errorf("workflow Digest leader cancelled before handoff")
			}
		}
		encoded, err := json.Marshal(receipt)
		if err != nil {
			return false, err
		}
		var item *queue.WorkflowQueueItem
		if leader != nil && receipt.NextStepID != "" {
			item = &queue.WorkflowQueueItem{ExecutionID: receipt.LeaderID, StepID: receipt.NextStepID, DigestAttemptID: receipt.AttemptID, EnqueuedAt: group.Deadline}
		}
		handoff, ok := e.wfQueue.(queue.WorkflowHandoffQueue)
		if !ok {
			return false, fmt.Errorf("workflow Digest queue handoff unavailable")
		}
		if err := e.digestLease(ctx, store, group.ID, lease); err != nil {
			return false, err
		}
		raw, err = handoff.CommitWorkflowHandoff(ctx, queue.WorkflowHandoff{ReceiptKey: receiptKey, ReceiptValue: string(encoded), LeaseKey: workflowDigestLeaseKey(group.ID), LeaseToken: lease, Item: item})
		if err != nil {
			return false, err
		}
	}
	var receipt workflowDigestReceipt
	if err := json.Unmarshal([]byte(raw), &receipt); err != nil {
		return false, err
	}
	if receipt.GroupID != group.ID || receipt.BatchID != chunk.ID || receipt.ScopeHash != group.ScopeHash || receipt.Count != len(chunk.Members) {
		return false, fmt.Errorf("workflow Digest receipt differs from chunk")
	}
	field := "members:" + chunk.ID
	cursor, err := progress.cursor(field, len(chunk.Members))
	if err != nil {
		return false, err
	}
	for i := cursor; i < len(chunk.Members); i++ {
		member := chunk.Members[i]
		exec, err := e.loadDigestMember(ctx, member, group)
		if err != nil {
			return false, err
		}
		if exec.Status == workflow.ExecStatusRunning && !(exec.ID == receipt.LeaderID && receipt.NextStepID != "") {
			if exec.CurrentStepID != group.Scope.StepID {
				return false, fmt.Errorf("workflow Digest follower left its step")
			}
			replacement := copyDigestExecution(exec)
			now := time.Now()
			result := replacement.StepResults[group.Scope.StepID]
			result.StepID = group.Scope.StepID
			result.Status = workflow.StepStatusCompleted
			result.CompletedAt = &now
			result.DigestCount = receipt.Count
			result.DigestBatchID = group.ID + ":" + chunk.ID
			result.DigestExecutionID = receipt.LeaderID
			replacement.StepResults[group.Scope.StepID] = result
			replacement.Status = workflow.ExecStatusCompleted
			replacement.CompletedAt = &now
			replacement.UpdatedAt = now
			if err := e.digestLease(ctx, store, group.ID, lease); err != nil {
				return false, err
			}
			if err := e.digestTransition(ctx, exec, replacement); err != nil {
				return false, err
			}
		}
		if err := progress.set(ctx, field, strconv.Itoa(i+1), nil); err != nil {
			return false, err
		}
	}
	settled := true
	if receipt.LeaderID != "" && receipt.NextStepID != "" {
		leader, err := e.workflowRepo.GetExecution(ctx, receipt.LeaderID)
		if err != nil {
			return false, err
		}
		if !digestMemberInScope(leader, group) {
			return false, fmt.Errorf("workflow Digest leader changed scope")
		}
		settled = leader.Status != workflow.ExecStatusRunning || leader.CurrentStepID != group.Scope.StepID
	}

	return settled, nil
}
func (e *Engine) resumeWorkflowDigestContinuation(ctx context.Context, exec *workflow.WorkflowExecution, wf *workflow.Workflow, item *queue.WorkflowQueueItem) (bool, error) {
	cont := exec.DigestContinuation
	if e.redisClient == nil || cont == nil || cont.AttemptID != item.DigestAttemptID || cont.LeaderID != exec.ID || cont.NextStepID != item.StepID {
		return false, fmt.Errorf("workflow Digest item is not its prepared continuation")
	}
	if exec.CurrentStepID != cont.DigestStepID && exec.CurrentStepID != cont.NextStepID {
		return false, nil
	}
	store := &workflowDigestStore{client: e.redisClient}
	group, err := store.load(ctx, cont.GroupID)
	if err != nil {
		return false, err
	}
	if !digestMemberInScope(exec, group) {
		return false, fmt.Errorf("workflow Digest continuation is outside its group")
	}
	fingerprint, err := workflowDigestDefinitionHash(wf)
	if err != nil {
		return false, err
	}
	if fingerprint != group.Scope.DefinitionHash {
		_ = e.failWorkflowDigest(ctx, exec, cont.DigestStepID, "Workflow changed while waiting for Digest")
		return false, nil
	}
	raw, err := e.redisClient.Get(ctx, cont.ReceiptKey).Bytes()
	if err != nil {
		return false, err
	}
	var receipt workflowDigestReceipt
	if err := json.Unmarshal(raw, &receipt); err != nil {
		return false, err
	}
	hash, err := workflowDigestHash(exec.Payload)
	if err != nil {
		return false, err
	}
	if receipt.DigestContinuation != *cont || receipt.ScopeHash != group.ScopeHash || hash != cont.PayloadHash {
		return false, fmt.Errorf("workflow Digest continuation receipt does not match payload")
	}
	if exec.CurrentStepID == cont.NextStepID {
		return true, nil
	}
	replacement := copyDigestExecution(exec)
	now := time.Now()
	replacement.CurrentStepID = cont.NextStepID
	replacement.UpdatedAt = now
	result := replacement.StepResults[cont.DigestStepID]
	result.StepID = cont.DigestStepID
	result.Status = workflow.StepStatusCompleted
	result.CompletedAt = &now
	result.DigestCount = receipt.Count
	result.DigestBatchID = cont.GroupID + ":" + cont.BatchID
	result.DigestExecutionID = exec.ID
	replacement.StepResults[cont.DigestStepID] = result
	if err := e.digestTransition(ctx, exec, replacement); err != nil {
		return false, err
	}
	*exec = *replacement
	return true, nil
}
