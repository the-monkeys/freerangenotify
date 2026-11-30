package repository

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUserSearchPreservesLiteralWildcards(t *testing.T) {
	for _, clause := range buildUserSearchClause(`a*b?`)["bool"].(map[string]interface{})["should"].([]map[string]interface{}) {
		for _, spec := range clause["wildcard"].(map[string]interface{}) {
			require.Equal(t, `*a\*b\?*`, spec.(map[string]interface{})["value"])
		}
	}
}

func TestUserSearchSupportsWholeNameSubstrings(t *testing.T) {
	clauses := buildUserSearchClause("UI Subscriber")["bool"].(map[string]interface{})["should"].([]map[string]interface{})
	var wholeName map[string]interface{}
	for _, clause := range clauses {
		if wildcard, ok := clause["wildcard"].(map[string]interface{}); ok {
			if field, ok := wildcard["full_name.keyword"]; ok {
				wholeName = field.(map[string]interface{})
			}
		}
	}
	require.NotNil(t, wholeName, "whole names need the keyword representation, not only analyzed word tokens")
	require.Equal(t, "*UI Subscriber*", wholeName["value"])
}

func TestUserSearchSupportsLegacyAnalyzedNames(t *testing.T) {
	clauses := buildUserSearchClause("UI Subscriber")["bool"].(map[string]interface{})["should"].([]map[string]interface{})
	var phrase map[string]interface{}
	for _, clause := range clauses {
		if fields, ok := clause["match_phrase_prefix"].(map[string]interface{}); ok {
			phrase = fields["full_name"].(map[string]interface{})
		}
	}
	require.NotNil(t, phrase)
	require.Equal(t, "UI Subscriber", phrase["query"])
	require.Equal(t, 50, phrase["max_expansions"])
}

func TestUserSearchMultiwordName(t *testing.T) {
	if os.Getenv("FRN_OWNED_SEARCH_CHECK") != "1" {
		t.Skip("requires the owned local Overview subscriber fixture")
	}
	query := map[string]interface{}{"size": 10, "_source": []string{"user_id", "app_id"}, "query": map[string]interface{}{"bool": map[string]interface{}{"must": []interface{}{
		map[string]interface{}{"term": map[string]interface{}{"app_id": "3d8528fe-1f8b-51b5-8767-d9a010b5a059"}}, buildUserSearchClause("UI Subscriber"),
	}}}}
	body, err := json.Marshal(query)
	require.NoError(t, err)
	client := &http.Client{Timeout: 10 * time.Second}
	request, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:18763/users/_search", bytes.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	res, err := client.Do(request)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, 200, res.StatusCode)
	var result struct {
		Hits struct {
			Hits []struct {
				Source struct {
					ID    string `json:"user_id"`
					AppID string `json:"app_id"`
				} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&result))
	var ids []string
	for _, hit := range result.Hits.Hits {
		require.Equal(t, "3d8528fe-1f8b-51b5-8767-d9a010b5a059", hit.Source.AppID)
		ids = append(ids, hit.Source.ID)
	}
	require.Contains(t, ids, "subscriber-ui-create-20261130", "a normal multiword name must find the subscriber created in the UI")
}
