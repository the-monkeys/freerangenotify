package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/internal/domain/digest"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	"github.com/the-monkeys/freerangenotify/internal/domain/workflow"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

type importLinks struct {
	resourcelink.Repository
	targets map[string]string
	fail    bool
}

func (r *importLinks) Delete(_ context.Context, id string) error {
	delete(r.targets, id)
	return nil
}
func (r *importLinks) DeleteForTarget(_ context.Context, target, id string) (bool, error) {
	if r.fail {
		return false, errors.New("fixture unavailable")
	}
	if r.targets[id] != target {
		return false, nil
	}
	delete(r.targets, id)
	return true, nil
}
func importFixture(repo resourcelink.Repository) (*fiber.App, *ImportHandler) {
	svc := &overviewService{app: application.Application{AdminUserID: "owner"}}
	h := NewImportHandler(repo, svc, overviewMembers{}, nil, nil, zap.NewNop())
	a := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error {
		if appErr, ok := apperrors.AsAppError(err); ok {
			return c.Status(appErr.GetHTTPStatus()).JSON(fiber.Map{"error": appErr.Code})
		}
		return c.SendStatus(500)
	}})
	a.Use(func(c *fiber.Ctx) error { c.Locals("user_id", strings.Clone(c.Get("X-Test-Actor"))); return c.Next() })

	a.Delete("/apps/:id/links/:link_id", h.Unlink)
	a.Post("/apps/:id/import", h.Import)
	return a, h
}
func TestImportUnlinkScope(t *testing.T) {
	for _, tc := range []struct {
		actor, id string
		want      int
		fail      bool
	}{
		{"owner", "mine", 200, false}, {"admin", "mine", 200, false}, {"viewer", "mine", 403, false},
		{"owner", "other", 404, false}, {"owner", "missing", 404, false}, {"owner", "mine", 500, true},
	} {
		t.Run(tc.actor+"/"+tc.id, func(t *testing.T) {
			repo := &importLinks{targets: map[string]string{"mine": "willow", "other": "cedar"}, fail: tc.fail}
			app, _ := importFixture(repo)
			req := httptest.NewRequest(http.MethodDelete, "/apps/willow/links/"+tc.id, nil)
			req.Header.Set("X-Test-Actor", tc.actor)
			res, err := app.Test(req)
			require.NoError(t, err)
			defer res.Body.Close()
			require.Equal(t, tc.want, res.StatusCode)
			require.Equal(t, "cedar", repo.targets["other"])
			require.Equal(t, tc.want == 200, repo.targets["mine"] == "")
		})
	}
}

type importRecorder struct {
	resourcelink.Repository
	failure string
	rows    []*resourcelink.Link
}

func (r *importRecorder) Exists(_ context.Context, target string, kind resourcelink.ResourceType, id string) (bool, error) {
	if r.failure == "exists" {
		return false, errors.New("fixture unavailable")
	}
	for _, link := range r.rows {
		if link.TargetAppID == target && link.ResourceType == kind && link.ResourceID == id {
			return true, nil
		}
	}
	return false, nil
}
func (r *importRecorder) BulkCreate(_ context.Context, links []*resourcelink.Link) error {
	if r.failure == "partial" {
		r.rows = append(r.rows, links[0])
		return errors.New("fixture unavailable")
	}
	r.rows = append(r.rows, links...)
	return nil
}

type importWorkflows struct {
	workflow.Service
	repo *importRecorder
}

func (s importWorkflows) List(_ context.Context, app, env string, linked []string, limit, offset int) ([]*workflow.Workflow, int64, error) {
	if app != "cedar" || env != "" || len(linked) != 0 {
		return nil, 0, errors.New("unexpected scope")
	}
	if offset != 0 {
		switch s.repo.failure {
		case "read":
			return nil, 0, errors.New("fixture unavailable")
		case "repeat":
			offset = 0
		case "short":
			return nil, 101, nil
		}
	}
	var page []*workflow.Workflow
	for i := offset; i < 101 && i < offset+min(limit, 100); i++ {
		page = append(page, &workflow.Workflow{ID: fmt.Sprint("wf", i)})
	}
	return page, 101, nil
}

type importDigests struct{ digest.Service }

func (s importDigests) List(_ context.Context, app, env string, linked []string, limit, offset int) ([]*digest.DigestRule, int64, error) {
	if app != "cedar" || env != "" || len(linked) != 0 {
		return nil, 0, errors.New("unexpected scope")
	}
	var page []*digest.DigestRule
	for i := offset; i < 200 && i < offset+min(limit, 100); i++ {
		page = append(page, &digest.DigestRule{ID: fmt.Sprint("digest", i)})
	}
	return page, 200, nil
}

func TestImportCompleteOrReportFailure(t *testing.T) {
	for _, failure := range []string{"", "read", "exists", "partial", "short", "repeat", "disabled"} {
		t.Run("failure="+failure, func(t *testing.T) {
			repo := &importRecorder{failure: failure}
			a, h := importFixture(repo)
			h.SetWorkflowService(importWorkflows{repo: repo})
			if failure != "disabled" {
				h.SetDigestService(importDigests{})
			}
			submit := func(status int) resourcelink.ImportResult {
				body := `{"source_app_id":"cedar","resources":["workflows","digest_rules"]}`
				if len(repo.rows) == 301 {
					body = `{"source_app_id":"cedar","resources":["workflows","digest_rules","workflows"]}`
				}
				req := httptest.NewRequest(http.MethodPost, "/apps/willow/import", strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-Test-Actor", "owner")
				res, err := a.Test(req)
				require.NoError(t, err)
				defer res.Body.Close()
				require.Equal(t, status, res.StatusCode)
				var result struct {
					Success bool
					Data    resourcelink.ImportResult
				}
				require.NoError(t, json.NewDecoder(res.Body).Decode(&result))
				require.Equal(t, status == 200, result.Success)
				return result.Data
			}
			if failure != "" {
				status := 500
				if failure == "disabled" {
					status = 400
				}
				submit(status)
				if failure == "partial" {
					require.Len(t, repo.rows, 1)
				} else {
					require.Empty(t, repo.rows)
				}
				repo.failure = ""
				h.SetDigestService(importDigests{})
			}
			prior := len(repo.rows)
			result := submit(200)
			require.Equal(t, 101-prior, result.Linked[resourcelink.TypeWorkflow])
			require.Equal(t, 200, result.Linked[resourcelink.TypeDigest])
			require.Equal(t, prior, result.Skipped[resourcelink.TypeWorkflow])
			require.Len(t, repo.rows, 301)
			for _, row := range repo.rows {
				require.Equal(t, "cedar", row.SourceAppID)
				require.Equal(t, "willow", row.TargetAppID)
			}
			again := submit(200)
			require.Equal(t, 101, again.Skipped[resourcelink.TypeWorkflow])
			require.Equal(t, 200, again.Skipped[resourcelink.TypeDigest])
			require.Len(t, repo.rows, 301)
		})
	}
}
