package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/esfilter"
)

// Environment scope must apply to both owned and linked users, outside the OR.
func requireUserScope(t *testing.T, must []map[string]any, environment string, count int) {
	t.Helper()
	require.Len(t, must, count)
	require.Equal(t, esfilter.Environment(environment), must[1])
}

func TestBuildUserQuery_AppIDOnly(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{AppID: "app-1"}
	q := repo.buildUserQuery(filter)

	query := q["query"].(map[string]interface{})
	boolQ := query["bool"].(map[string]interface{})
	must := boolQ["must"].([]map[string]interface{})

	requireUserScope(t, must, filter.EnvironmentID, 2)
	term := must[0]["term"].(map[string]interface{})
	assert.Equal(t, "app-1", term["app_id"])
}

func TestBuildUserQuery_LinkedUserIDs(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{
		AppID:         "target-app",
		LinkedUserIDs: []string{"user-1", "user-2", "user-3"},
	}
	q := repo.buildUserQuery(filter)

	query := q["query"].(map[string]interface{})
	boolQ := query["bool"].(map[string]interface{})
	must := boolQ["must"].([]map[string]interface{})

	requireUserScope(t, must, filter.EnvironmentID, 2)

	innerBool := must[0]["bool"].(map[string]interface{})
	should := innerBool["should"].([]map[string]interface{})
	assert.Len(t, should, 2)

	// First should clause: term filter for the app's own users
	appTerm := should[0]["term"].(map[string]interface{})
	assert.Equal(t, "target-app", appTerm["app_id"])

	// Second should clause: terms filter for linked user IDs
	linkedTerms := should[1]["terms"].(map[string]interface{})
	ids := linkedTerms["user_id"].([]string)
	assert.ElementsMatch(t, []string{"user-1", "user-2", "user-3"}, ids)

	// minimum_should_match must be 1
	assert.Equal(t, 1, innerBool["minimum_should_match"])
}

func TestBuildUserQuery_LinkedUserIDs_WithOtherFilters(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{
		AppID:         "target-app",
		LinkedUserIDs: []string{"user-1"},
		EnvironmentID: "development",
		Email:         "test@example.com",
		Timezone:      "UTC",
	}
	q := repo.buildUserQuery(filter)

	query := q["query"].(map[string]interface{})
	boolQ := query["bool"].(map[string]interface{})
	must := boolQ["must"].([]map[string]interface{})

	requireUserScope(t, must, filter.EnvironmentID, 4)

	// First is the bool.should for linked IDs
	innerBool := must[0]["bool"].(map[string]interface{})
	assert.NotNil(t, innerBool["should"])

	// Email filter
	emailTerm := must[2]["term"].(map[string]interface{})
	assert.Equal(t, "test@example.com", emailTerm["email"])

	// Timezone filter
	tzTerm := must[3]["term"].(map[string]interface{})
	assert.Equal(t, "UTC", tzTerm["timezone"])
}

func TestBuildUserQuery_EmptyLinkedUserIDs_FallsBackToAppID(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{
		AppID:         "my-app",
		LinkedUserIDs: []string{}, // empty
	}
	q := repo.buildUserQuery(filter)

	query := q["query"].(map[string]interface{})
	boolQ := query["bool"].(map[string]interface{})
	must := boolQ["must"].([]map[string]interface{})

	// With empty LinkedUserIDs, should fall back to simple term filter
	requireUserScope(t, must, filter.EnvironmentID, 2)
	term := must[0]["term"].(map[string]interface{})
	assert.Equal(t, "my-app", term["app_id"])
}

func TestBuildUserQuery_Pagination(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{
		AppID:  "app-1",
		Limit:  25,
		Offset: 50,
	}
	q := repo.buildUserQuery(filter)

	assert.Equal(t, 50, q["from"])
	assert.Equal(t, 25, q["size"])
}

func TestBuildUserQuery_NoFilters(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{}
	q := repo.buildUserQuery(filter)

	// With no filters, should be match_all
	query := q["query"].(map[string]interface{})
	_, hasMatchAll := query["match_all"]
	assert.True(t, hasMatchAll, "empty filter should produce match_all query")
}

func TestBuildUserQuery_ExternalID(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{
		AppID:      "app-1",
		ExternalID: "monkeys-user-123",
	}
	q := repo.buildUserQuery(filter)

	query := q["query"].(map[string]interface{})
	boolQ := query["bool"].(map[string]interface{})
	must := boolQ["must"].([]map[string]interface{})

	requireUserScope(t, must, filter.EnvironmentID, 3)

	appTerm := must[0]["term"].(map[string]interface{})
	assert.Equal(t, "app-1", appTerm["app_id"])

	extTerm := must[2]["term"].(map[string]interface{})
	assert.Equal(t, "monkeys-user-123", extTerm["external_id"])
}

func TestBuildUserQuery_ExternalID_WithEmail(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{
		AppID:      "app-1",
		ExternalID: "ext-456",
		Email:      "test@example.com",
	}
	q := repo.buildUserQuery(filter)

	query := q["query"].(map[string]interface{})
	boolQ := query["bool"].(map[string]interface{})
	must := boolQ["must"].([]map[string]interface{})

	requireUserScope(t, must, filter.EnvironmentID, 4)
	assert.Equal(t, map[string]any{"email": filter.Email}, must[2]["term"])
	assert.Equal(t, map[string]any{"external_id": filter.ExternalID}, must[3]["term"])
}

func TestBuildUserQuery_Search(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{
		AppID:  "app-1",
		Search: "john",
	}
	q := repo.buildUserQuery(filter)

	query := q["query"].(map[string]interface{})
	boolQ := query["bool"].(map[string]interface{})
	must := boolQ["must"].([]map[string]interface{})

	requireUserScope(t, must, filter.EnvironmentID, 3)

	appTerm := must[0]["term"].(map[string]interface{})
	assert.Equal(t, "app-1", appTerm["app_id"])

	searchBool := must[2]["bool"].(map[string]interface{})
	should := searchBool["should"].([]map[string]interface{})
	assert.Len(t, should, 6)
	assert.Equal(t, 1, searchBool["minimum_should_match"])

	emailWildcard := should[0]["wildcard"].(map[string]interface{})
	emailClause := emailWildcard["email"].(map[string]interface{})
	assert.Equal(t, "*john*", emailClause["value"])
	assert.Equal(t, true, emailClause["case_insensitive"])
}

func TestBuildUserQuery_Search_EscapesWildcards(t *testing.T) {
	repo := &UserRepository{}
	filter := user.UserFilter{
		AppID:  "app-1",
		Search: "a*b?",
	}
	q := repo.buildUserQuery(filter)

	query := q["query"].(map[string]interface{})
	boolQ := query["bool"].(map[string]interface{})
	must := boolQ["must"].([]map[string]interface{})
	requireUserScope(t, must, filter.EnvironmentID, 3)
	searchBool := must[2]["bool"].(map[string]interface{})
	should := searchBool["should"].([]map[string]interface{})
	emailWildcard := should[0]["wildcard"].(map[string]interface{})
	emailClause := emailWildcard["email"].(map[string]interface{})
	assert.Equal(t, `*a\*b\?*`, emailClause["value"])
}
