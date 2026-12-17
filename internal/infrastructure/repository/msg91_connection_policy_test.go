package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
)

func TestMSG91PolicyStoredOutsideDynamicIndexAndHydratedOnRead(t *testing.T) {
	var stored map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPut {
			if json.NewDecoder(r.Body).Decode(&stored) != nil {
				w.WriteHeader(400)
				return
			}
			w.WriteHeader(201)
			w.Write([]byte(`{"result":"created"}`))
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"_source": stored, "_seq_no": 0, "_primary_term": 1})
	}))
	defer server.Close()
	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{server.URL}, DisableRetry: true})
	require.NoError(t, err)
	repo := NewChannelConnectionRepository(client)
	c := &channelconnection.Connection{ID: "fixture", AppID: "a", EnvironmentID: "default", Channel: notification.ChannelSMS, Provider: "msg91", Revision: 1, MSG91: &channelconnection.MSG91ConnectionConfig{Templates: []channelconnection.MSG91TemplateBinding{{Purpose: "sms", TemplateID: "flow-a", Body: "2030-01-01"}}}}
	require.NoError(t, repo.Save(context.Background(), c, 0))
	current := stored["current"].(map[string]interface{})
	require.NotContains(t, current, "msg91", "template and variable values must not generate dynamic Elasticsearch fields/date types")
	read, err := repo.Get(context.Background(), c.ID)
	require.NoError(t, err)
	require.Equal(t, c.MSG91, read.MSG91)
	require.NotNil(t, c.MSG91, "saving must preserve the supplied connection")
}
