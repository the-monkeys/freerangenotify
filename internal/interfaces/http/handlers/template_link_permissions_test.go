package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/usecases"
	"go.uber.org/zap"
)

type linkedTemplateStore struct {
	template.Repository
	source template.Template
	writes int
}

func (r *linkedTemplateStore) GetByID(_ context.Context, id string) (*template.Template, error) {
	copy := r.source
	return &copy, nil
}
func (r *linkedTemplateStore) Update(_ context.Context, v *template.Template) error {
	r.writes++
	r.source = *v
	return nil
}

type consumerTemplateLink struct{ resourcelink.Repository }

func (consumerTemplateLink) Exists(_ context.Context, app string, typ resourcelink.ResourceType, id string) (bool, error) {
	return app == "reader" && typ == resourcelink.TypeTemplate && id == "welcome", nil
}

func TestTemplateLinkPermissions(t *testing.T) {
	for _, tc := range []struct {
		name, app, env, method string
		status                 int
	}{
		{"linked read", "reader", "default", http.MethodGet, http.StatusOK},
		{"linked edit", "reader", "default", http.MethodPut, http.StatusNotFound},
		{"unlinked edit", "other", "default", http.MethodPut, http.StatusNotFound},
		{"named environment read", "reader", "dev", http.MethodGet, http.StatusNotFound},
		{"named environment edit", "owner", "dev", http.MethodPut, http.StatusNotFound},
		{"owner edit", "owner", "default", http.MethodPut, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := template.Template{ID: "welcome", AppID: "owner", Name: "welcome", Body: "Welcome", Subject: "Original", Version: 4, Locale: "en", Status: "active"}
			repo := &linkedTemplateStore{source: original}
			logger := zap.NewNop()
			handler := NewTemplateHandler(usecases.NewTemplateService(repo, logger), nil, logger)
			handler.SetLinkRepo(consumerTemplateLink{})
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error {
				c.Locals("app_id", tc.app)
				c.Locals("environment_id", tc.env)
				return c.Next()
			})
			app.Get("/templates/:id", handler.GetTemplate)
			app.Put("/templates/:id", handler.UpdateTemplate)
			req := httptest.NewRequest(tc.method, "/templates/welcome", strings.NewReader(`{"subject":"Revised"}`))
			req.Header.Set("Content-Type", "application/json")
			res, err := app.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, tc.status, res.StatusCode)
			if tc.method == http.MethodPut && tc.status == http.StatusOK {
				original.Subject = "Revised"
				require.Equal(t, 1, repo.writes)
			} else {
				require.Zero(t, repo.writes)
			}
			require.Equal(t, original, repo.source)
		})
	}
}
