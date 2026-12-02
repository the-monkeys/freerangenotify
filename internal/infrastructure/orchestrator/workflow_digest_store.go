package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
)

const workflowDigestPrefix = "frn:workflow:digest:"
const workflowDigestDueKey = workflowDigestPrefix + "due"

func workflowDigestGroupKey(id string) string   { return workflowDigestPrefix + "group:" + id }
func workflowDigestLeaseKey(id string) string   { return workflowDigestPrefix + "lease:" + id }
func workflowDigestMembersKey(id string) string { return workflowDigestPrefix + "members:" + id }
func workflowDigestOrderKey(id string) string   { return workflowDigestPrefix + "order:" + id }
func workflowDigestPlanKey(id string) string    { return workflowDigestPrefix + "plan:" + id }

type workflowDigestStore struct{ client *redis.Client }
type workflowDigestScope struct {
	AppID          string          `json:"app_id"`
	EnvironmentID  string          `json:"environment_id"`
	WorkflowID     string          `json:"workflow_id"`
	DefinitionHash string          `json:"definition_hash"`
	StepID         string          `json:"step_id"`
	UserID         string          `json:"user_id"`
	DigestKey      string          `json:"digest_key"`
	GroupPresent   bool            `json:"group_present"`
	GroupValue     json.RawMessage `json:"group_value"`
}
type workflowDigestMember struct {
	ExecutionID     string         `json:"execution_id"`
	RegistrationKey string         `json:"registration_key"`
	Payload         map[string]any `json:"payload"`
}
type workflowDigestGroup struct {
	ID        string                 `json:"id"`
	Scope     workflowDigestScope    `json:"scope"`
	ScopeHash string                 `json:"scope_hash"`
	Workflow  *workflow.Workflow     `json:"workflow"`
	MaxBatch  int                    `json:"max_batch"`
	StartedAt time.Time              `json:"started_at"`
	Deadline  time.Time              `json:"deadline"`
	Sealed    bool                   `json:"sealed"`
	Members   []workflowDigestMember `json:"-"`
}

func workflowDigestHash(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
func workflowDigestDefinitionHash(wf *workflow.Workflow) (string, error) {
	return workflowDigestHash(struct {
		Version int             `json:"version"`
		Steps   []workflow.Step `json:"steps"`
	}{wf.Version, wf.Steps})
}
func validateWorkflowDigest(exec *workflow.WorkflowExecution, wf *workflow.Workflow, step *workflow.Step) (time.Duration, error) {
	if exec == nil || wf == nil || step == nil || exec.ID == "" || exec.AppID == "" || exec.UserID == "" || wf.ID == "" || step.ID == "" || step.Type != workflow.StepTypeDigest || exec.WorkflowID != wf.ID || exec.AppID != wf.AppID || normalizedEngineEnvironment(exec.EnvironmentID) != normalizedEngineEnvironment(wf.EnvironmentID) || exec.CurrentStepID != step.ID || exec.Status != workflow.ExecStatusRunning {
		return 0, fmt.Errorf("workflow Digest execution scope is invalid")
	}
	if err := workflow.ValidateDigestConfig(step.Config); err != nil {
		return 0, err
	}
	window, _ := time.ParseDuration(step.Config.Window)
	return window, nil
}

var registerWorkflowDigestScript = redis.NewScript(`
local registered=redis.call('GET',KEYS[1])
if registered then return registered end
local id=redis.call('GET',KEYS[2])
if not id then
 id=ARGV[1]
 redis.call('SET',ARGV[2]..'group:'..id,ARGV[3])
 redis.call('SET',KEYS[2],id)
 redis.call('ZADD',KEYS[3],ARGV[4],id)
end
if redis.call('HSETNX',ARGV[2]..'members:'..id,ARGV[5],ARGV[6])==1 then
 redis.call('RPUSH',ARGV[2]..'order:'..id,ARGV[5])
end
redis.call('SET',KEYS[1],id)
return id
`)

func (s *workflowDigestStore) register(ctx context.Context, exec *workflow.WorkflowExecution, wf *workflow.Workflow, step *workflow.Step, now time.Time) (*workflowDigestGroup, error) {
	window, err := validateWorkflowDigest(exec, wf, step)
	if err != nil {
		return nil, err
	}
	if s == nil || s.client == nil {
		return nil, fmt.Errorf("workflow Digest storage unavailable")
	}
	fingerprint, err := workflowDigestDefinitionHash(wf)
	if err != nil {
		return nil, err
	}
	groupValue, present := exec.Payload[step.Config.DigestKey]
	rawValue, err := json.Marshal(groupValue)
	if err != nil {
		return nil, err
	}
	scope := workflowDigestScope{AppID: exec.AppID, EnvironmentID: normalizedEngineEnvironment(exec.EnvironmentID), WorkflowID: wf.ID, DefinitionHash: fingerprint, StepID: step.ID, UserID: exec.UserID, DigestKey: step.Config.DigestKey, GroupPresent: present, GroupValue: rawValue}
	scopeHash, err := workflowDigestHash(scope)
	if err != nil {
		return nil, err
	}
	registrationHash, err := workflowDigestHash([]string{scope.AppID, scope.EnvironmentID, scope.WorkflowID, scope.StepID, exec.ID})
	if err != nil {
		return nil, err
	}
	registrationKey := workflowDigestPrefix + "registration:" + registrationHash
	group := workflowDigestGroup{ID: uuid.NewString(), Scope: scope, ScopeHash: scopeHash, Workflow: wf, MaxBatch: step.Config.MaxBatch, StartedAt: now.UTC(), Deadline: now.Add(window).UTC()}
	raw, err := json.Marshal(group)
	if err != nil {
		return nil, err
	}
	member, err := json.Marshal(workflowDigestMember{ExecutionID: exec.ID, RegistrationKey: registrationKey, Payload: exec.Payload})
	if err != nil {
		return nil, err
	}
	id, err := registerWorkflowDigestScript.Run(ctx, s.client, []string{registrationKey, workflowDigestPrefix + "open:" + scopeHash, workflowDigestDueKey}, group.ID, workflowDigestPrefix, string(raw), group.Deadline.UnixMilli(), exec.ID, string(member)).Text()
	if err != nil {
		return nil, fmt.Errorf("register workflow Digest: %w", err)
	}
	return s.load(ctx, id)
}
func (s *workflowDigestStore) load(ctx context.Context, id string) (*workflowDigestGroup, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("invalid workflow Digest group")
	}
	raw, err := s.client.Get(ctx, workflowDigestGroupKey(id)).Bytes()
	if err != nil {
		return nil, err
	}
	var group workflowDigestGroup
	if err := json.Unmarshal(raw, &group); err != nil {
		return nil, err
	}
	if group.ID != id || group.Workflow == nil {
		return nil, fmt.Errorf("workflow Digest metadata is invalid")
	}
	order, err := s.client.LRange(ctx, workflowDigestOrderKey(id), 0, -1).Result()
	if err != nil {
		return nil, err
	}
	if len(order) == 0 {
		return &group, nil
	}
	values, err := s.client.HMGet(ctx, workflowDigestMembersKey(id), order...).Result()
	if err != nil {
		return nil, err
	}
	for i, value := range values {
		raw, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("workflow Digest member missing")
		}
		var member workflowDigestMember
		if err := json.Unmarshal([]byte(raw), &member); err != nil {
			return nil, err
		}
		if member.ExecutionID != order[i] {
			return nil, fmt.Errorf("workflow Digest member identity differs")
		}
		group.Members = append(group.Members, member)
	}
	return &group, nil
}
func (s *workflowDigestStore) due(ctx context.Context, now time.Time, limit int64) ([]string, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("workflow Digest due limit must be positive")
	}
	return s.client.ZRangeByScore(ctx, workflowDigestDueKey, &redis.ZRangeBy{Min: "-inf", Max: fmt.Sprint(now.UnixMilli()), Count: limit}).Result()
}
func (s *workflowDigestStore) acquire(ctx context.Context, id string, ttl time.Duration) (string, bool, error) {
	if _, err := uuid.Parse(id); err != nil || ttl <= 0 {
		return "", false, fmt.Errorf("workflow Digest lease is invalid")
	}
	token := uuid.NewString()
	ok, err := s.client.SetNX(ctx, workflowDigestLeaseKey(id), token, ttl).Result()
	return token, ok, err
}

var renewWorkflowDigestLease = redis.NewScript(`if redis.call('GET',KEYS[1])~=ARGV[1] then return 0 end;return redis.call('PEXPIRE',KEYS[1],ARGV[2])`)
var releaseWorkflowDigestLease = redis.NewScript(`if redis.call('GET',KEYS[1])~=ARGV[1] then return 0 end;return redis.call('DEL',KEYS[1])`)

func (s *workflowDigestStore) renew(ctx context.Context, id, token string, ttl time.Duration) (bool, error) {
	if ttl <= 0 {
		return false, fmt.Errorf("workflow Digest lease duration is invalid")
	}
	n, err := renewWorkflowDigestLease.Run(ctx, s.client, []string{workflowDigestLeaseKey(id)}, token, ttl.Milliseconds()).Int()
	return n == 1, err
}
func (s *workflowDigestStore) release(ctx context.Context, id, token string) error {
	return releaseWorkflowDigestLease.Run(ctx, s.client, []string{workflowDigestLeaseKey(id)}, token).Err()
}

var sealWorkflowDigestScript = redis.NewScript(`
if redis.call('GET',KEYS[1])~=ARGV[1] then return redis.error_reply('workflow Digest lease is not owned') end
local raw=redis.call('GET',KEYS[2])
if not raw then return redis.error_reply('workflow Digest group is missing') end
local meta=cjson.decode(raw)
if meta.sealed then return 1 end
if tonumber(ARGV[2])<tonumber(ARGV[3]) then return redis.error_reply('workflow Digest window is open') end
redis.call('SET',KEYS[2],ARGV[4])
if redis.call('GET',KEYS[3])==ARGV[5] then redis.call('DEL',KEYS[3]) end
return 1
`)

func (s *workflowDigestStore) seal(ctx context.Context, id, token string, now time.Time) (*workflowDigestGroup, error) {
	group, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	if !group.Sealed && now.Before(group.Deadline) {
		return nil, fmt.Errorf("workflow Digest window is still open")
	}

	group.Sealed = true
	raw, err := json.Marshal(group)
	if err != nil {
		return nil, err
	}
	if err := sealWorkflowDigestScript.Run(ctx, s.client, []string{workflowDigestLeaseKey(id), workflowDigestGroupKey(id), workflowDigestPrefix + "open:" + group.ScopeHash}, token, now.UnixMilli(), group.Deadline.UnixMilli(), string(raw), id).Err(); err != nil {
		return nil, err
	}
	return s.load(ctx, id)
}

var putWorkflowDigestPlan = redis.NewScript(`
if redis.call('GET',KEYS[1])~=ARGV[1] then return redis.error_reply('workflow Digest lease is not owned') end
local prior=redis.call('GET',KEYS[2]);if prior then return prior end
redis.call('SET',KEYS[2],ARGV[2]);return ARGV[2]
`)

func (s *workflowDigestStore) putPlan(ctx context.Context, id, token, value string) (string, error) {
	if !json.Valid([]byte(value)) {
		return "", fmt.Errorf("workflow Digest plan is invalid")
	}
	return putWorkflowDigestPlan.Run(ctx, s.client, []string{workflowDigestLeaseKey(id), workflowDigestPlanKey(id), workflowDigestProgressKey(id), workflowDigestEligibleKey(id)}, token, value).Text()
}

var retireWorkflowDigestScript = redis.NewScript(`
if redis.call('GET',KEYS[1])~=ARGV[1] then return redis.error_reply('workflow Digest lease is not owned') end
redis.call('ZREM',KEYS[2],ARGV[2])
for i=3,#KEYS do redis.call('PEXPIRE',KEYS[i],ARGV[3]) end
return 1
`)

func (s *workflowDigestStore) retire(ctx context.Context, id, token string, receipts []string, retention time.Duration) error {
	if retention <= 0 {
		return fmt.Errorf("workflow Digest retention must be positive")
	}
	group, err := s.load(ctx, id)
	if err != nil {
		return err
	}
	if !group.Sealed {
		return fmt.Errorf("cannot retire an open workflow Digest group")
	}
	keys := []string{workflowDigestLeaseKey(id), workflowDigestDueKey, workflowDigestGroupKey(id), workflowDigestMembersKey(id), workflowDigestOrderKey(id), workflowDigestPlanKey(id), workflowDigestProgressKey(id), workflowDigestEligibleKey(id)}
	for _, member := range group.Members {
		if !strings.HasPrefix(member.RegistrationKey, workflowDigestPrefix+"registration:") {
			return fmt.Errorf("workflow Digest registration key is invalid")
		}
		keys = append(keys, member.RegistrationKey)
	}
	for _, key := range receipts {
		if !strings.HasPrefix(key, workflowDigestPrefix+"receipt:"+id+":") {
			return fmt.Errorf("workflow Digest receipt is outside group")
		}
		keys = append(keys, key, strings.Replace(key, workflowDigestPrefix+"receipt:", workflowDigestPrefix+"attempt:", 1))
	}
	return retireWorkflowDigestScript.Run(ctx, s.client, keys, token, id, retention.Milliseconds()).Err()
}
