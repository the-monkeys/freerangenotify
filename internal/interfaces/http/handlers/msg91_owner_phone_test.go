package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/pkg/validator"
	"go.uber.org/zap"
)

func TestMSG91ApplicationOwnerPhoneStatusIsAuthorizedAndPrivate(t *testing.T) {
	for _, tc := range []struct {
		name, actor          string
		verified             bool
		lookupError, missing bool
		status               int
	}{
		{"verified owner for member", "editor", true, false, false, 200},
		{"unverified owner for member", "editor", false, false, false, 200},
		{"owner", "owner", false, false, false, 200},
		{"lookup outage", "editor", false, true, false, 200},
		{"unconfigured lookup", "editor", false, false, true, 200},
		{"outsider", "outsider", true, false, false, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &overviewService{app: application.Application{AppID: "a", AdminUserID: "owner", APIKey: "historical-key"}}
			h := NewApplicationHandler(s, overviewMembers{}, nil, nil, validator.New(), zap.NewNop())
			var lookedUp []string
			if !tc.missing {
				h.SetOwnerPhoneStatusResolver(func(_ context.Context, id string) (bool, error) {
					lookedUp = append(lookedUp, id)
					if tc.lookupError {
						return false, fmt.Errorf("private owner phone +919876543210")
					}
					return tc.verified, nil
				})
			}
			f := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error { return c.SendStatus(403) }})
			f.Use(func(c *fiber.Ctx) error { c.Locals("user_id", tc.actor); return c.Next() })
			f.Get("/apps/:id", h.GetByID)
			resp, err := f.Test(httptest.NewRequest("GET", "/apps/a", nil))
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, tc.status, resp.StatusCode)
			raw, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NotContains(t, string(raw), "+919876543210")
			require.Zero(t, s.writes)
			if tc.status != 200 || tc.missing {
				require.Empty(t, lookedUp)
			} else {
				require.Equal(t, []string{"owner"}, lookedUp)
			}
			if tc.status == 200 {
				var body struct {
					Data map[string]interface{} `json:"data"`
				}
				require.NoError(t, json.Unmarshal(raw, &body))
				if tc.lookupError || tc.missing {
					require.NotContains(t, body.Data, "owner_phone_verified")
				} else {
					require.Equal(t, tc.verified, body.Data["owner_phone_verified"])
				}
			}
		})
	}
}

func TestMSG91ApplicationOwnerPhoneStatusSurvivesOverviewSave(t *testing.T) {
	s := &overviewService{app: application.Application{AppID: "a", AdminUserID: "owner", Description: "Before"}}
	h := NewApplicationHandler(s, overviewMembers{}, nil, nil, validator.New(), zap.NewNop())
	h.SetOwnerPhoneStatusResolver(func(context.Context, string) (bool, error) { return true, nil })
	f := fiber.New()
	f.Use(func(c *fiber.Ctx) error { c.Locals("user_id", "owner"); return c.Next() })
	f.Put("/apps/:id", h.Update)
	req := httptest.NewRequest("PUT", "/apps/a", strings.NewReader(`{"description":"After"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := f.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
	var body struct {
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, true, body.Data["owner_phone_verified"])
}
