package repository

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
)

type executionTransitionCapability interface {
	UpdateExecutionIfCurrent(context.Context, *workflow.WorkflowExecution, *workflow.WorkflowExecution) (bool, error)
}

func transitionFixture() *workflow.WorkflowExecution {
	return &workflow.WorkflowExecution{ID: "e", WorkflowID: "wf", AppID: "app", UserID: "user", Status: workflow.ExecStatusRunning, CurrentStepID: "digest", StartedAt: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2026, 12, 2, 0, 1, 0, 0, time.UTC), Payload: map[string]any{"number": float64(1)}}
}
func TestWorkflowExecutionTransitionUsesOptimisticConcurrency(t *testing.T) {
	before := transitionFixture()
	after := *before
	after.CurrentStepID = "next"
	reads, writes := 0, 0
	repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet {
			reads++
			require.Equal(t, "/workflow_executions/_doc/e", r.URL.Path)
			source, _ := json.Marshal(before)
			return workflowHistoryResponse(r, 200, `{"_seq_no":17,"_primary_term":3,"_source":`+string(source)+`}`), nil
		}
		writes++
		require.Equal(t, "/workflow_executions/_update/e", r.URL.Path)
		require.Equal(t, "17", r.URL.Query().Get("if_seq_no"))
		require.Equal(t, "3", r.URL.Query().Get("if_primary_term"))
		require.Empty(t, r.URL.Query().Get("retry_on_conflict"))
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		doc := body["doc"].(map[string]any)
		require.Equal(t, "next", doc["current_step_id"])
		require.Equal(t, "app", doc["app_id"])
		require.NotEqual(t, before.UpdatedAt.Format(time.RFC3339Nano), doc["updated_at"])
		return workflowHistoryResponse(r, 200, `{"result":"updated"}`), nil
	})
	capability, ok := any(repo).(executionTransitionCapability)
	require.True(t, ok, "repository must offer guarded execution transitions")
	changed, err := capability.UpdateExecutionIfCurrent(context.Background(), before, &after)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, 1, reads)
	require.Equal(t, 1, writes)
	require.Equal(t, "digest", before.CurrentStepID)
	require.Equal(t, before.UpdatedAt, after.UpdatedAt, "do not mutate caller replacement")
}
func TestWorkflowExecutionTransitionRejectsChangedStateWithoutWrite(t *testing.T) {
	for _, kind := range []string{"cancelled", "payload", "step", "updated", "scope"} {
		t.Run(kind, func(t *testing.T) {
			before := transitionFixture()
			after := *before
			current := *before
			switch kind {
			case "cancelled":
				current.Status = workflow.ExecStatusCancelled
			case "payload":
				current.Payload = map[string]any{"number": float64(2)}
			case "step":
				current.CurrentStepID = "next"
			case "updated":
				current.UpdatedAt = current.UpdatedAt.Add(time.Second)
			case "scope":
				current.AppID = "other"
			}
			calls := 0
			repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
				calls++
				require.Equal(t, http.MethodGet, r.Method)
				source, _ := json.Marshal(current)
				return workflowHistoryResponse(r, 200, `{"_seq_no":18,"_primary_term":3,"_source":`+string(source)+`}`), nil
			})
			capability, ok := any(repo).(executionTransitionCapability)
			require.True(t, ok)
			changed, err := capability.UpdateExecutionIfCurrent(context.Background(), before, &after)
			require.NoError(t, err)
			require.False(t, changed)
			require.Equal(t, 1, calls)
		})
	}
}
func TestWorkflowExecutionTransitionConflictAndFailures(t *testing.T) {
	for _, kind := range []string{"conflict", "get404", "get500", "write500", "transport", "missing revision", "malformed source"} {
		t.Run(kind, func(t *testing.T) {
			before := transitionFixture()
			after := *before
			calls := 0
			repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
				calls++
				if kind == "transport" {
					return nil, errors.New("synthetic unavailable")
				}
				if r.Method == http.MethodGet {
					if kind == "get404" {
						return workflowHistoryResponse(r, 404, `{}`), nil
					}
					if kind == "get500" {
						return workflowHistoryResponse(r, 500, `{}`), nil
					}
					if kind == "missing revision" {
						return workflowHistoryResponse(r, 200, `{"_source":{}}`), nil
					}
					if kind == "malformed source" {
						return workflowHistoryResponse(r, 200, `{"_seq_no":1,"_primary_term":1,"_source":"invalid"}`), nil
					}
					source, _ := json.Marshal(before)
					return workflowHistoryResponse(r, 200, `{"_seq_no":1,"_primary_term":1,"_source":`+string(source)+`}`), nil
				}
				status := 409
				if kind == "write500" {
					status = 500
				}
				return workflowHistoryResponse(r, status, `{}`), nil
			})
			capability, ok := any(repo).(executionTransitionCapability)
			require.True(t, ok)
			changed, err := capability.UpdateExecutionIfCurrent(context.Background(), before, &after)
			require.False(t, changed)
			if kind == "conflict" || kind == "get404" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
func TestWorkflowExecutionTransitionRefusesIdentityChanges(t *testing.T) {
	for _, field := range []string{"id", "app", "environment", "workflow", "user", "transaction", "started", "nil"} {
		t.Run(field, func(t *testing.T) {
			before := transitionFixture()
			after := *before
			switch field {
			case "id":
				after.ID = "other"
			case "app":
				after.AppID = "other"
			case "environment":
				after.EnvironmentID = "other"
			case "workflow":
				after.WorkflowID = "other"
			case "user":
				after.UserID = "other"
			case "transaction":
				after.TransactionID = "other"
			case "started":
				after.StartedAt = after.StartedAt.Add(time.Second)
			}
			calls := 0
			repo := workflowHistoryRepository(t, func(r *http.Request) (*http.Response, error) {
				calls++
				return workflowHistoryResponse(r, 200, `{}`), nil
			})
			capability, ok := any(repo).(executionTransitionCapability)
			require.True(t, ok)
			if field == "nil" {
				before = nil
			}
			changed, err := capability.UpdateExecutionIfCurrent(context.Background(), before, &after)
			require.Error(t, err)
			require.False(t, changed)
			require.Zero(t, calls)
		})
	}
}
