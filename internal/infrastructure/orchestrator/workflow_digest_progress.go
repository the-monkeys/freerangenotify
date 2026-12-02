package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/go-redis/redis/v8"
)

func workflowDigestProgressKey(id string) string { return workflowDigestPrefix + "progress:" + id }
func workflowDigestEligibleKey(id string) string { return workflowDigestPrefix + "eligible:" + id }

type workflowDigestProgress struct {
	store          *workflowDigestStore
	groupID, lease string
	fields         map[string]string
}

func loadWorkflowDigestProgress(ctx context.Context, store *workflowDigestStore, id, lease string) (*workflowDigestProgress, error) {
	fields, err := store.client.HGetAll(ctx, workflowDigestProgressKey(id)).Result()
	if err != nil {
		return nil, err
	}
	return &workflowDigestProgress{store: store, groupID: id, lease: lease, fields: fields}, nil
}
func (p *workflowDigestProgress) cursor(field string, max int) (int, error) {
	raw := p.fields[field]
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > max {
		return 0, fmt.Errorf("workflow Digest progress cursor is invalid")
	}
	return n, nil
}

var saveWorkflowDigestProgress = redis.NewScript(`
if redis.call('GET',KEYS[1])~=ARGV[1] then return redis.error_reply('workflow Digest lease is not owned') end
local prior=redis.call('HGET',KEYS[2],ARGV[2]) or ''
if prior~=ARGV[3] then return redis.error_reply('workflow Digest progress changed') end
if ARGV[5]~='' then redis.call('RPUSH',KEYS[3],ARGV[5]) end
redis.call('HSET',KEYS[2],ARGV[2],ARGV[4]);return 1
`)

func (p *workflowDigestProgress) set(ctx context.Context, field, value string, eligible *workflowDigestMember) error {
	member := ""
	if eligible != nil {
		raw, err := json.Marshal(eligible)
		if err != nil {
			return err
		}
		member = string(raw)
	}
	err := saveWorkflowDigestProgress.Run(ctx, p.store.client, []string{workflowDigestLeaseKey(p.groupID), workflowDigestProgressKey(p.groupID), workflowDigestEligibleKey(p.groupID)}, p.lease, field, p.fields[field], value, member).Err()
	if err == nil {
		p.fields[field] = value
	}
	return err
}
func (p *workflowDigestProgress) eligible(ctx context.Context) ([]workflowDigestMember, error) {
	rows, err := p.store.client.LRange(ctx, workflowDigestEligibleKey(p.groupID), 0, -1).Result()
	if err != nil {
		return nil, err
	}
	members := make([]workflowDigestMember, 0, len(rows))
	for _, raw := range rows {
		var member workflowDigestMember
		if err := json.Unmarshal([]byte(raw), &member); err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	return members, nil
}

var reschedulePendingWorkflowDigest = redis.NewScript(`
if redis.call('ZSCORE',KEYS[1],ARGV[1]) then return redis.call('ZADD',KEYS[1],'XX',ARGV[2],ARGV[1]) end
return 0
`)
