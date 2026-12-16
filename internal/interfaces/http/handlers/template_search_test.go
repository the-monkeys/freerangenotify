package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"go.uber.org/zap"
)

type templateSearchRepository struct {
	template.Repository
	received *template.Filter
}

func (r *templateSearchRepository) List(_ context.Context, filter template.Filter) ([]*template.Template, int64, error) {
	r.received = &filter
	return []*template.Template{{
		ID: "existing-id", AppID: "owned", Name: "Invoice Final", Channel: "email",
		Body: "{{amount}}", Variables: []string{"amount"}, Metadata: map[string]interface{}{"existing": true},
		Version: 7, Status: "active", Locale: "en",
	}}, 12345, nil
}

type templateSearchLinks struct {
	resourcelink.Repository
	t *testing.T
}

func (r templateSearchLinks) GetAllLinkedResourceIDs(_ context.Context, appID string, resourceType resourcelink.ResourceType) ([]string, error) {
	require.Equal(r.t, "owned", appID)
	require.Equal(r.t, resourcelink.TypeTemplate, resourceType)
	return []string{"shared-id"}, nil
}

func newTemplateSearchTestApp(t *testing.T, repo *templateSearchRepository) *fiber.App {
	return scopedTemplateSearchApp(t, repo, "production")
}
func TestTemplateDefaultStillListsLinkedIDs(t *testing.T) {
	repo := &templateSearchRepository{}
	app := scopedTemplateSearchApp(t, repo, "default")
	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/v1/templates/", nil))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, []string{"shared-id"}, repo.received.LinkedIDs)
}
func scopedTemplateSearchApp(t *testing.T, repo *templateSearchRepository, env string) *fiber.App {
	t.Helper()
	logger := zap.NewNop()
	handler := NewTemplateHandler(usecases.NewTemplateService(repo, logger), nil, logger)
	handler.SetLinkRepo(templateSearchLinks{t: t})
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("app_id", "owned")
		c.Locals("environment_id", env)
		return c.Next()
	})
	app.Get("/v1/templates/", handler.ListTemplates)
	return app
}

func TestTemplateListSearchHTTPFilterAndResponse(t *testing.T) {
	repo := &templateSearchRepository{}
	app := newTemplateSearchTestApp(t, repo)
	query := url.Values{
		"app_id": {"foreign"}, "search": {" \tInVoIcE*?\\\u2003"}, "channel": {"email"},
		"name": {"Invoice Final"}, "status": {"inactive"}, "locale": {"en"},
		"from_date": {"2026-01-01T00:00:00Z"}, "to_date": {"2026-11-30T00:00:00Z"},
		"limit": {"20"}, "offset": {"40"},
	}
	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/v1/templates/?"+query.Encode(), nil))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.NotNil(t, repo.received)
	filter := repo.received
	require.Equal(t, "owned", filter.AppID, "request must not override authenticated ownership")
	require.Equal(t, "production", filter.EnvironmentID)
	require.Empty(t, filter.LinkedIDs, "app-level links are only available in default")
	require.Equal(t, "email", filter.Channel)
	require.Equal(t, "Invoice Final", filter.Name)
	require.Equal(t, "inactive", filter.Status)
	require.Equal(t, "en", filter.Locale)
	require.Equal(t, 20, filter.Limit)
	require.Equal(t, 40, filter.Offset)
	require.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), *filter.FromDate)
	require.Equal(t, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), *filter.ToDate)
	filterJSON, err := json.Marshal(filter)
	require.NoError(t, err)
	var fields map[string]interface{}
	require.NoError(t, json.Unmarshal(filterJSON, &fields))
	require.Equal(t, `InVoIcE*?\`, fields["search"], "trim whitespace but retain literal wildcard characters for the repository")
	var response dto.ListTemplatesResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&response))
	require.Equal(t, 12345, response.Total)
	require.Equal(t, 20, response.Limit)
	require.Equal(t, 40, response.Offset)
	require.Equal(t, []*dto.TemplateResponse{{
		ID: "existing-id", AppID: "owned", Name: "Invoice Final", Channel: "email",
		Body: "{{amount}}", Variables: []string{"amount"}, Metadata: map[string]interface{}{"existing": true},
		Version: 7, Status: "active", Locale: "en",
	}}, response.Templates)
}

func TestTemplateListSearchHTTPValidation(t *testing.T) {
	for _, test := range []struct {
		name   string
		query  string
		status int
		search string
	}{
		{name: "no search retains defaults", status: 200},
		{name: "empty", query: "search=", status: 200},
		{name: "whitespace", query: "search=" + url.QueryEscape(" \t\u2003\n"), status: 200},
		{name: "128 ASCII runes", query: "search=" + strings.Repeat("a", 128), status: 200, search: strings.Repeat("a", 128)},
		{name: "129 ASCII runes", query: "search=" + strings.Repeat("a", 129), status: 400},
		{name: "128 unicode runes", query: "search=" + url.QueryEscape(strings.Repeat("界", 128)), status: 200, search: strings.Repeat("界", 128)},
		{name: "129 unicode runes", query: "search=" + url.QueryEscape(strings.Repeat("界", 129)), status: 400},
		{name: "trim before validation", query: "search=" + url.QueryEscape(" \t"+strings.Repeat("界", 128)+"\u2003"), status: 200, search: strings.Repeat("界", 128)},
		{name: "invalid channel still rejected", query: "search=invoice&channel=invalid", status: 400},
		{name: "invalid limit still rejected", query: "search=invoice&limit=101", status: 400},
		{name: "negative offset still rejected", query: "search=invoice&offset=-1", status: 400},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &templateSearchRepository{}
			app := newTemplateSearchTestApp(t, repo)
			res, err := app.Test(httptest.NewRequest(http.MethodGet, "/v1/templates/?"+test.query, nil))
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, test.status, res.StatusCode)
			if test.status != http.StatusOK {
				require.Nil(t, repo.received, "invalid requests must not reach the repository")
				return
			}
			require.NotNil(t, repo.received)
			require.Equal(t, 50, repo.received.Limit)
			require.Zero(t, repo.received.Offset)
			data, err := json.Marshal(repo.received)
			require.NoError(t, err)
			var fields map[string]interface{}
			require.NoError(t, json.Unmarshal(data, &fields))
			if test.search == "" {
				require.NotContains(t, fields, "search")
			} else {
				require.Equal(t, test.search, fields["search"])
			}
		})
	}
}

func TestTemplateListSearchDTOValidation(t *testing.T) {
	for _, test := range []struct {
		name   string
		search string
		valid  bool
	}{
		{name: "optional empty search", valid: true},
		{name: "128 ASCII runes", search: strings.Repeat("a", 128), valid: true},
		{name: "129 ASCII runes", search: strings.Repeat("a", 129)},
		{name: "128 unicode runes", search: strings.Repeat("界", 128), valid: true},
		{name: "129 unicode runes", search: strings.Repeat("界", 129)},
	} {
		t.Run(test.name, func(t *testing.T) {
			data, err := json.Marshal(map[string]string{"search": test.search})
			require.NoError(t, err)
			var request dto.ListTemplatesRequest
			require.NoError(t, json.Unmarshal(data, &request))
			err = validateTemplate.Validate(request)
			if test.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err, "DTO must reject more than 128 runes without relying on the handler")
			}
		})
	}
}
