package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-redis/redis/v8"
)

// Returning an existing receipt first reconciles an uncertain acknowledgement,
// including after the original lease expires. New admission requires its owner.
// Check destination type before writing: Lua runtime errors do not roll back
// earlier Redis commands.
var workflowHandoffScript = redis.NewScript(`
local admitted = redis.call('GET', KEYS[1])
if admitted then return admitted end
if redis.call('GET', KEYS[2]) ~= ARGV[1] then
 return redis.error_reply('workflow handoff lease is not owned')
end
if ARGV[3] ~= '' then
 local kind = redis.call('TYPE', KEYS[3]).ok
 if kind ~= 'none' and kind ~= 'list' then
  return redis.error_reply('workflow queue type is invalid')
 end
end
redis.call('SET', KEYS[1], ARGV[2])
if ARGV[3] ~= '' then redis.call('RPUSH', KEYS[3], ARGV[3]) end
return ARGV[2]
`)

var _ WorkflowHandoffQueue = (*RedisQueue)(nil)

func (q *RedisQueue) CommitWorkflowHandoff(ctx context.Context, h WorkflowHandoff) (string, error) {
	if !strings.HasPrefix(h.ReceiptKey, "frn:workflow:digest:receipt:") || !strings.HasPrefix(h.LeaseKey, "frn:workflow:digest:lease:") || h.ReceiptKey == h.LeaseKey || h.LeaseToken == "" {
		return "", fmt.Errorf("workflow handoff requires private receipt and owned lease")
	}
	var receipt map[string]json.RawMessage
	if err := json.Unmarshal([]byte(h.ReceiptValue), &receipt); err != nil || len(receipt) == 0 {
		return "", fmt.Errorf("workflow handoff requires an immutable object receipt")
	}
	var itemJSON []byte
	if h.Item != nil {
		if h.Item.ExecutionID == "" || h.Item.StepID == "" || h.Item.DigestAttemptID == "" {
			return "", fmt.Errorf("workflow handoff requires a complete continuation item")
		}
		var err error
		itemJSON, err = json.Marshal(h.Item)
		if err != nil {
			return "", fmt.Errorf("encode workflow handoff: %w", err)
		}
	}
	if q.client == nil {
		return "", fmt.Errorf("workflow queue unavailable")
	}
	receiptValue, err := workflowHandoffScript.Run(ctx, q.client, []string{h.ReceiptKey, h.LeaseKey, workflowQueueKey}, h.LeaseToken, h.ReceiptValue, string(itemJSON)).Text()
	if err != nil {
		return "", fmt.Errorf("commit workflow handoff: %w", err)
	}
	return receiptValue, nil
}
