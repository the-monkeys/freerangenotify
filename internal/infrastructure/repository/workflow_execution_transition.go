package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
)

var _ workflow.ExecutionTransitionRepository = (*WorkflowRepository)(nil)

// UpdateExecutionIfCurrent keeps the ordinary near-real-time refresh policy,
// but refuses to overwrite a changed execution (including cancellation).
// The partial document update retains fields written by compatible newer readers.
func (r *WorkflowRepository) UpdateExecutionIfCurrent(ctx context.Context, expected, replacement *workflow.WorkflowExecution) (bool, error) {
	if expected == nil || replacement == nil || expected.ID == "" || expected.AppID == "" {
		return false, fmt.Errorf("execution transition requires an identified expected state")
	}
	if expected.ID != replacement.ID || expected.AppID != replacement.AppID || expected.EnvironmentID != replacement.EnvironmentID || expected.WorkflowID != replacement.WorkflowID || expected.UserID != replacement.UserID || expected.TransactionID != replacement.TransactionID || !expected.StartedAt.Equal(replacement.StartedAt) {
		return false, fmt.Errorf("execution transition cannot change execution identity")
	}
	res, err := (esapi.GetRequest{Index: r.executions.indexName, DocumentID: expected.ID}).Do(ctx, r.executions.client)
	if err != nil {
		return false, fmt.Errorf("read execution transition: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return false, nil
	}
	if res.IsError() {
		return false, fmt.Errorf("read execution transition returned status %d", res.StatusCode)
	}
	var stored struct {
		Sequence    *int            `json:"_seq_no"`
		PrimaryTerm *int            `json:"_primary_term"`
		Source      json.RawMessage `json:"_source"`
	}
	if err := json.NewDecoder(res.Body).Decode(&stored); err != nil {
		return false, fmt.Errorf("decode execution transition: %w", err)
	}
	if stored.Sequence == nil || stored.PrimaryTerm == nil || *stored.Sequence < 0 || *stored.PrimaryTerm <= 0 || len(stored.Source) == 0 || bytes.Equal(stored.Source, []byte("null")) {
		return false, fmt.Errorf("execution transition revision is unavailable")
	}
	var current workflow.WorkflowExecution
	if err := json.Unmarshal(stored.Source, &current); err != nil {
		return false, fmt.Errorf("decode execution state: %w", err)
	}
	currentJSON, err := json.Marshal(&current)
	if err != nil {
		return false, err
	}
	expectedJSON, err := json.Marshal(expected)
	if err != nil {
		return false, err
	}
	if !bytes.Equal(currentJSON, expectedJSON) {
		return false, nil
	}
	next := *replacement
	next.UpdatedAt = time.Now()
	body, err := json.Marshal(map[string]any{"doc": &next})
	if err != nil {
		return false, fmt.Errorf("encode execution transition: %w", err)
	}
	updated, err := (esapi.UpdateRequest{Index: r.executions.indexName, DocumentID: expected.ID, Body: bytes.NewReader(body), IfSeqNo: stored.Sequence, IfPrimaryTerm: stored.PrimaryTerm, Refresh: string(r.executions.defaultRefresh)}).Do(ctx, r.executions.client)
	if err != nil {
		return false, fmt.Errorf("write execution transition: %w", err)
	}
	defer updated.Body.Close()
	if updated.StatusCode == 409 || updated.StatusCode == 404 {
		return false, nil
	}
	if updated.IsError() {
		return false, fmt.Errorf("write execution transition returned status %d", updated.StatusCode)
	}
	return true, nil
}
