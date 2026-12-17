package database

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"go.uber.org/zap"
)

type templateListTransport func(*http.Request) (*http.Response, error)

func (f templateListTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestTemplateListSearchElasticsearchRequest(t *testing.T) {
	const defaultEnv = `{"bool":{"minimum_should_match":1,"should":[{"term":{"environment_id":"default"}},{"term":{"environment_id":""}},{"bool":{"must_not":[{"exists":{"field":"environment_id"}}]}},{"term":{"environment_id.keyword":""}}]}}`
	for _, test := range []struct {
		name    string
		filter  string
		must    string
		paging  string
		tracked bool
	}{
		{
			name:   "search and channel retain ownership environment and pagination",
			filter: `{"app_id":"owned","environment_id":"production","search":"InVoIcE","channel":"email","limit":20,"offset":40}`,
			must: `[
				{"term":{"app_id":"owned"}},
				{"bool":{"minimum_should_match":1,"should":[{"term":{"environment_id":"production"}},{"term":{"environment_id.keyword":"production"}}]}},
				{"term":{"channel":"email"}},
				{"wildcard":{"name":{"value":"*InVoIcE*","case_insensitive":true}}},
				{"term":{"status":"active"}}
			]`,
			paging: `"from":40,"size":20`, tracked: true,
		},
		{
			name:   "literal wildcard metacharacters and backslashes",
			filter: `{"search":"a*?\\b\\*"}`,
			must:   `[{"wildcard":{"name":{"value":"*a\\*\\?\\\\b\\\\\\**","case_insensitive":true}}},{"term":{"status":"active"}}]`,
			paging: `"from":0,"size":50`, tracked: true,
		},
		{
			name:   "trim surrounding unicode whitespace preserve interior spaces",
			filter: `{"search":" \t\u2003Invoice Reminder\u2003\n"}`,
			must:   `[{"wildcard":{"name":{"value":"*Invoice Reminder*","case_insensitive":true}}},{"term":{"status":"active"}}]`,
			paging: `"from":0,"size":50`, tracked: true,
		},
		{
			name:   "search composes with exact name status locale dates and linked templates",
			filter: `{"app_id":"owned","linked_ids":["shared"],"environment_id":"production","search":"invoice","name":"Invoice Final","status":"inactive","locale":"en","from_date":"2026-01-01T00:00:00Z","to_date":"2026-11-30T00:00:00Z","limit":7,"offset":2}`,
			must: `[
				{"bool":{"should":[{"term":{"app_id":"owned"}},{"terms":{"id":["shared"]}}],"minimum_should_match":1}},
				{"bool":{"minimum_should_match":1,"should":[{"term":{"environment_id":"production"}},{"term":{"environment_id.keyword":"production"}}]}},
				{"match":{"name":"Invoice Final"}},
				{"wildcard":{"name":{"value":"*invoice*","case_insensitive":true}}},
				{"term":{"status":"inactive"}},
				{"term":{"locale":"en"}},
				{"range":{"created_at":{"gte":"2026-01-01T00:00:00Z","lte":"2026-11-30T00:00:00Z"}}}
			]`,
			paging: `"from":2,"size":7`, tracked: true,
		},
		{
			name:   "explicit archived status remains selectable",
			filter: `{"app_id":"owned","search":"invoice","status":"archived"}`,
			must:   `[{"term":{"app_id":"owned"}},` + defaultEnv + `,{"wildcard":{"name":{"value":"*invoice*","case_insensitive":true}}},{"term":{"status":"archived"}}]`,
			paging: `"from":0,"size":50`, tracked: true,
		},
		{
			name:   "multiple apps retain scope with search",
			filter: `{"app_ids":["one","two"],"search":"invoice"}`,
			must:   `[{"terms":{"app_id":["one","two"]}},{"wildcard":{"name":{"value":"*invoice*","case_insensitive":true}}},{"term":{"status":"active"}}]`,
			paging: `"from":0,"size":50`, tracked: true,
		},
		{
			name:   "channel only requests exact filtered totals",
			filter: `{"app_id":"owned","channel":"email","limit":20}`,
			must:   `[{"term":{"app_id":"owned"}},` + defaultEnv + `,{"term":{"channel":"email"}},{"term":{"status":"active"}}]`,
			paging: `"from":0,"size":20`, tracked: true,
		},
		{
			name:   "existing name request stays unchanged",
			filter: `{"app_id":"owned","name":"Invoice*?\\Final","limit":9,"offset":3}`,
			must:   `[{"term":{"app_id":"owned"}},` + defaultEnv + `,{"match":{"name":"Invoice*?\\Final"}},{"term":{"status":"active"}}]`,
			paging: `"from":3,"size":9`,
		},
		{
			name:   "unfiltered request stays unchanged",
			filter: `{"app_id":"owned","environment_id":"default"}`,
			must:   `[{"term":{"app_id":"owned"}},` + defaultEnv + `,{"term":{"status":"active"}}]`,
			paging: `"from":0,"size":50`,
		},
		{
			name:   "empty search stays unfiltered",
			filter: `{"search":""}`,
			must:   `[{"term":{"status":"active"}}]`,
			paging: `"from":0,"size":50`,
		},
		{
			name:   "whitespace search stays unfiltered",
			filter: `{"search":" \t\u2003\n"}`,
			must:   `[{"term":{"status":"active"}}]`,
			paging: `"from":0,"size":50`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var filter template.Filter
			// Decode the domain's JSON contract so this test also runs before Search exists.
			require.NoError(t, json.Unmarshal([]byte(test.filter), &filter))
			var requestBody string
			calls := 0
			client, err := elasticsearch.NewClient(elasticsearch.Config{
				DisableRetry: true,
				Transport: templateListTransport(func(req *http.Request) (*http.Response, error) {
					calls++
					require.Equal(t, http.MethodPost, req.Method)
					require.Equal(t, "/templates/_search", req.URL.Path)
					body, err := io.ReadAll(req.Body)
					require.NoError(t, err)
					requestBody = string(body)
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"X-Elastic-Product": []string{"Elasticsearch"}},
						Body:       io.NopCloser(strings.NewReader(`{"hits":{"total":{"value":12345,"relation":"eq"},"hits":[{"_source":{"id":"existing-id","app_id":"owned","name":"Invoice Final","channel":"email","body":"{{amount}}","variables":["amount"],"metadata":{"existing":true},"version":7,"status":"active","locale":"en"}}]}}`)),
					}, nil
				}),
			})
			require.NoError(t, err)
			repo := NewTemplateRepository(&ElasticsearchClient{Client: client}, zap.NewNop())
			items, total, err := repo.List(context.Background(), filter)
			require.NoError(t, err)
			require.Equal(t, 1, calls, "list must issue one search and never write documents")
			require.EqualValues(t, 12345, total, "total is the full filtered collection, not the page length")
			require.Equal(t, []*template.Template{{
				ID: "existing-id", AppID: "owned", Name: "Invoice Final", Channel: "email",
				Body: "{{amount}}", Variables: []string{"amount"}, Metadata: map[string]interface{}{"existing": true},
				Version: 7, Status: "active", Locale: "en",
			}}, items)
			track := ""
			if test.tracked {
				track = `,"track_total_hits":true`
			}
			require.JSONEq(t, `{"query":{"bool":{"must":`+test.must+`}},"sort":[{"created_at":{"order":"desc"}}],`+test.paging+track+`}`, requestBody)
		})
	}
}
