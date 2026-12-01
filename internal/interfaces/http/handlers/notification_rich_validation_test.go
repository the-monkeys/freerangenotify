package handlers

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
)

func TestRichValidationHTTPClassification(t *testing.T) {
	fields := make([]notification.Field, 26)
	for i := range fields {
		fields[i] = notification.Field{Key: "Local", Value: "Fixture"}
	}
	for name, content := range map[string]notification.Content{
		"missing-field-value":    {Fields: []notification.Field{{Key: "Local"}}},
		"too-many-fields":        {Fields: fields},
		"invalid-poll":           {Poll: &notification.Poll{Question: "Local", Choices: []notification.PollChoice{{Label: "Only one"}}}},
		"invalid-action-control": {Actions: []notification.Action{{Type: "link", Label: "Missing URL"}}},
	} {
		for _, mode := range []string{"single", "bulk", "broadcast"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				validationErr := content.Validate()
				require.Error(t, validationErr)
				app, service := idempotencySendFixture(t, nil, "app-rich-validation")
				service.effect = func(*notification.Notification) error { return fmt.Errorf("invalid notification: %w", validationErr) }
				request := httptest.NewRequest("POST", "/"+mode, strings.NewReader(idempotencySendBody(mode)))
				request.Header.Set("Content-Type", "application/json")
				response, err := app.Test(request, -1)
				require.NoError(t, err)
				t.Cleanup(func() { response.Body.Close() })
				require.Equal(t, 400, response.StatusCode, "domain-rich validation must remain a client error through service wrapping")
				require.EqualValues(t, 1, service.calls.Load())
			})
		}
	}
}

func TestRichValidationHTTPKeepsOperationalErrorsAsServerFailures(t *testing.T) {
	app, service := idempotencySendFixture(t, nil, "app-rich-validation")
	service.effect = func(*notification.Notification) error { return errors.New("local storage unavailable") }
	request := httptest.NewRequest("POST", "/single", strings.NewReader(idempotencySendBody("single")))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request, -1)
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, 500, response.StatusCode)
}
