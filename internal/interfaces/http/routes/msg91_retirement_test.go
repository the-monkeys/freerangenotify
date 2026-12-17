package routes_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	documentation "github.com/the-monkeys/freerangenotify/internal/documentation"
)

func TestMSG91RetiredRoutesHaveExplicitLegacyContracts(t *testing.T) {
	var retired []string
	for _, route := range documentation.RouteInventory(true) {
		if strings.Contains(route, "/v1/twilio/") {
			retired = append(retired, route)
		}
	}
	require.ElementsMatch(t, []string{
		"GET /v1/twilio/templates", "POST /v1/twilio/templates",
		"GET /v1/twilio/templates/{contentSid}", "PUT /v1/twilio/templates/{contentSid}", "DELETE /v1/twilio/templates/{contentSid}",
		"POST /v1/twilio/templates/{contentSid}/approve", "GET /v1/twilio/templates/{contentSid}/approval",
		"POST /v1/twilio/templates/{contentSid}/sync", "POST /v1/twilio/templates/{contentSid}/preview",
	}, retired)
}
