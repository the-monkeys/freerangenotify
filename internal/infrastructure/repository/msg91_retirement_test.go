package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
)

func TestMSG91RetirementPendingCallbacksExcludeRetiredWork(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.Header().Set("Content-Type", "application/json")
		var request struct {
			Query struct {
				Bool struct {
					MustNot []map[string]map[string]interface{} `json:"must_not"`
				} `json:"bool"`
			} `json:"query"`
		}
		if json.NewDecoder(r.Body).Decode(&request) != nil {
			t.Error("invalid callback search")
		}
		filtered := false
		for _, clause := range request.Query.Bool.MustNot {
			if values, ok := clause["terms"]["event.binding.provider.keyword"].([]interface{}); ok {
				twilio, alias := false, false
				for _, v := range values {
					if v == "twilio" {
						twilio = true
					}
					if v == "whatsapp" {
						alias = true
					}
				}
				filtered = twilio && alias
			}
		}
		if filtered {
			fmt.Fprint(w, `{"hits":{"hits":[{"_id":"meta-event"}]}}`)
		} else {
			fmt.Fprint(w, `{"hits":{"hits":[{"_id":"retired-event"},{"_id":"meta-event"}]}}`)
		}
	}))
	defer server.Close()
	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
	require.NoError(t, err)
	ids, err := NewChannelEventRepository(client).PendingEvents(context.Background(), time.Now(), 100)
	require.NoError(t, err)
	require.Equal(t, []string{"meta-event"}, ids)
}

func TestMSG91RetirementCallbackRecoveryDoesNotClaimOrRewriteOldEvent(t *testing.T) {
	var writes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			writes.Add(1)
		}
		fmt.Fprint(w, `{"_seq_no":1,"_primary_term":1,"_source":{"id":"old-event","event":{"binding":{"provider":"twilio"}},"state":"pending"}}`)
	}))
	defer server.Close()
	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
	require.NoError(t, err)
	_, err = NewChannelEventRepository(client).ClaimEvent(context.Background(), "old-event", time.Now())
	require.ErrorContains(t, err, "provider_retired")
	require.Zero(t, writes.Load())
}
