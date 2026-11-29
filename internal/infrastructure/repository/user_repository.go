package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

// GetByIDs uses realtime mget in bounded batches rather than one HTTP call per recipient.
func (r *UserRepository) GetByIDs(ctx context.Context, ids []string) (map[string]*user.User, error) {
	users := make(map[string]*user.User, len(ids))
	for start := 0; start < len(ids); start += 500 {
		end := start + 500
		if end > len(ids) {
			end = len(ids)
		}
		body, err := json.Marshal(map[string]any{"ids": ids[start:end]})
		if err != nil {
			return nil, err
		}
		res, err := r.client.Mget(strings.NewReader(string(body)), r.client.Mget.WithContext(ctx), r.client.Mget.WithIndex(r.indexName))
		if err != nil {
			return nil, err
		}
		var result struct {
			Docs []struct {
				ID     string          `json:"_id"`
				Found  bool            `json:"found"`
				Source user.User       `json:"_source"`
				Error  json.RawMessage `json:"error"`
			} `json:"docs"`
		}
		decodeErr := json.NewDecoder(res.Body).Decode(&result)
		res.Body.Close()
		if res.IsError() || decodeErr != nil {
			return nil, fmt.Errorf("failed to load recipient batch")
		}
		if len(result.Docs) != end-start {
			return nil, fmt.Errorf("incomplete recipient batch")
		}
		for i, doc := range result.Docs {
			if doc.ID != ids[start+i] || len(doc.Error) > 0 {
				return nil, fmt.Errorf("recipient lookup failed")
			}
			if doc.Found {
				if doc.Source.UserID != doc.ID {
					return nil, fmt.Errorf("recipient identity mismatch")
				}
				u := doc.Source
				users[u.UserID] = &u
			}
		}
	}
	return users, nil
}

// UserRepository implements the user domain repository interface
type UserRepository struct {
	*BaseRepository
	billingWriteGuard        UserBillingWriteGuard
	billingBalanceAuthorizer func(context.Context, *user.User) error
}

// UserBillingWriteGuard fences customer writes during reviewed cutover. The
// boolean marks an upgraded app whose monetary scalar is a read-only mirror.
type UserBillingWriteGuard func(context.Context, string) (bool, func(), error)

func (r *UserRepository) SetBillingWriteGuard(guard UserBillingWriteGuard) {
	r.billingWriteGuard = guard
}
func (r *UserRepository) beginBillingWrite(ctx context.Context, appID string) (bool, func(), error) {
	if r.billingWriteGuard == nil {
		return false, func() {}, nil
	}
	return r.billingWriteGuard(ctx, appID)
}

// NewUserRepository creates a new user repository
func NewUserRepository(client *elasticsearch.Client, logger *zap.Logger) user.Repository {
	return &UserRepository{
		BaseRepository: NewBaseRepository(client, "users", logger, RefreshWaitFor),
	}
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, u *user.User) error {
	upgraded, done, err := r.beginBillingWrite(ctx, u.AppID)
	if err != nil {
		return err
	}
	defer done()
	if upgraded && (u.BalancePaisa != 0 || u.BizBalanceSequence != 0 || u.BizBalanceCurrency != "") {
		if r.billingBalanceAuthorizer == nil {
			return apperrors.Conflict("Initialize this customer's credit through the business billing balance API")
		}
		if err = r.billingBalanceAuthorizer(ctx, u); err != nil {
			return err
		}
	}
	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()
	if upgraded {
		data, err := json.Marshal(u)
		if err != nil {
			return err
		}
		res, err := r.client.Index("users", bytes.NewReader(data), r.client.Index.WithDocumentID(u.UserID), r.client.Index.WithOpType("create"), r.client.Index.WithRefresh(string(r.defaultRefresh)), r.client.Index.WithContext(ctx))
		if err != nil {
			return err
		}
		defer res.Body.Close()
		_, _ = io.Copy(io.Discard, res.Body)
		if res.StatusCode == 409 {
			return apperrors.Conflict("User already exists")
		}
		if res.IsError() {
			return fmt.Errorf("customer creation HTTP %d", res.StatusCode)
		}
		return nil
	}
	return r.BaseRepository.Create(ctx, u.UserID, u)
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, userID string) (*user.User, error) {
	doc, err := r.BaseRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var u user.User
	if err := mapToStruct(doc, &u); err != nil {
		return nil, fmt.Errorf("failed to map document to user: %w", err)
	}

	return &u, nil
}

// GetByEmail retrieves a user by email within an app
func (r *UserRepository) GetByEmail(ctx context.Context, appID, email string) (*user.User, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"term": map[string]interface{}{
							"app_id": appID,
						},
					},
					{
						"term": map[string]interface{}{
							"email": email,
						},
					},
				},
			},
		},
	}

	result, err := r.BaseRepository.Search(ctx, query)
	if err != nil {
		return nil, err
	}

	if result.Total == 0 {
		return nil, apperrors.NotFound("User", "lookup")
	}

	var u user.User
	if err := mapToStruct(result.Hits[0], &u); err != nil {
		return nil, fmt.Errorf("failed to map document to user: %w", err)
	}

	return &u, nil
}

// GetByExternalID retrieves a user by external_id within an app
func (r *UserRepository) GetByExternalID(ctx context.Context, appID, externalID string) (*user.User, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"term": map[string]interface{}{
							"app_id": appID,
						},
					},
					{
						"term": map[string]interface{}{
							"external_id": externalID,
						},
					},
				},
			},
		},
	}

	result, err := r.BaseRepository.Search(ctx, query)
	if err != nil {
		return nil, err
	}

	if result.Total == 0 {
		return nil, apperrors.NotFound("User", "lookup")
	}

	var u user.User
	if err := mapToStruct(result.Hits[0], &u); err != nil {
		return nil, fmt.Errorf("failed to map document to user: %w", err)
	}

	return &u, nil
}

// Update updates an existing user
func (r *UserRepository) Update(ctx context.Context, u *user.User) error {
	upgraded, done, err := r.beginBillingWrite(ctx, u.AppID)
	if err != nil {
		return err
	}
	defer done()
	u.UpdatedAt = time.Now()
	data, err := json.Marshal(u)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(data, &fields); err != nil {
		return err
	}
	// Only the payment credit CAS may append these readonly receipts.
	delete(fields, "legacy_payment_credits")
	// An explicit zero must clear the previous stored credit.
	fields["balance_paisa"], err = json.Marshal(u.BalancePaisa)
	if err != nil {
		return err
	}
	if upgraded {
		delete(fields, "balance_paisa")
		delete(fields, "biz_balance_sequence")
		delete(fields, "biz_balance_currency")
		return r.BaseRepository.Update(ctx, u.UserID, fields)
	}
	return r.updateLegacyProfile(ctx, u, fields)
}

// Profile edits and payment credits share a document. Checking the observed
// receipt list and document revision prevents a stale profile from overwriting
// newer credit. Keep Elasticsearch's original recursive partial-doc merge.
func (r *UserRepository) updateLegacyProfile(ctx context.Context, u *user.User, fields map[string]json.RawMessage) error {
	current, err := r.client.Get(r.indexName, u.UserID, r.client.Get.WithContext(ctx), r.client.Get.WithSourceIncludes("legacy_payment_credits"))
	if err != nil {
		return err
	}
	if current.IsError() {
		current.Body.Close()
		return fmt.Errorf("user credit lookup HTTP %d", current.StatusCode)
	}
	var version struct {
		SeqNo       int64     `json:"_seq_no"`
		PrimaryTerm int64     `json:"_primary_term"`
		Source      user.User `json:"_source"`
	}
	err = json.NewDecoder(current.Body).Decode(&version)
	current.Body.Close()
	if err != nil {
		return err
	}
	if !slices.Equal(version.Source.LegacyCreditIDs, u.LegacyCreditIDs) {
		return apperrors.Conflict("This customer's credit changed. Refresh the customer before saving.")
	}
	seq, term := int(version.SeqNo), int(version.PrimaryTerm)
	if int64(seq) != version.SeqNo || int64(term) != version.PrimaryTerm || seq < 0 || term < 1 {
		return fmt.Errorf("invalid user document revision")
	}
	body, err := json.Marshal(map[string]any{"doc": fields})
	if err != nil {
		return err
	}
	res, err := r.client.Update(r.indexName, u.UserID, bytes.NewReader(body), r.client.Update.WithContext(ctx), r.client.Update.WithRefresh(string(r.defaultRefresh)), r.client.Update.WithIfSeqNo(seq), r.client.Update.WithIfPrimaryTerm(term))
	if err != nil {
		return fmt.Errorf("user update outcome unknown: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return apperrors.NotFound("User", u.UserID)
	}
	if res.StatusCode == 409 {
		return apperrors.Conflict("This customer's credit changed. Refresh the customer before saving.")
	}
	if res.IsError() {
		return fmt.Errorf("user update HTTP %d", res.StatusCode)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	return nil
}

// Delete deletes a user
func (r *UserRepository) Delete(ctx context.Context, userID string) error {
	return r.BaseRepository.Delete(ctx, userID)
}

// List lists users with pagination and filtering
func (r *UserRepository) List(ctx context.Context, filter user.UserFilter) ([]*user.User, error) {
	query := r.buildUserQuery(filter)

	result, err := r.BaseRepository.Search(ctx, query)
	if err != nil {
		return nil, err
	}

	var users []*user.User
	for _, hit := range result.Hits {
		var u user.User
		if err := mapToStruct(hit, &u); err != nil {
			r.logger.Error("Failed to map document to user", zap.Error(err))
			continue
		}
		users = append(users, &u)
	}

	return users, nil
}

// Count counts users matching the filter
func (r *UserRepository) Count(ctx context.Context, filter user.UserFilter) (int64, error) {
	query := r.buildUserQuery(filter)
	result, err := r.BaseRepository.Search(ctx, query)
	if err != nil {
		return 0, err
	}
	return result.Total, nil
}

// BulkCreate creates multiple users at once
func (r *UserRepository) BulkCreate(ctx context.Context, users []*user.User) error {
	outcomes, err := r.BulkCreateResults(ctx, users)
	if err != nil {
		return err
	}
	for _, itemErr := range outcomes {
		if itemErr != nil {
			return itemErr
		}
	}
	return nil
}
func (r *UserRepository) BulkCreateResults(ctx context.Context, users []*user.User) ([]error, error) {
	type admission struct {
		upgraded bool
		err      error
	}
	admissions := map[string]admission{}
	for _, u := range users {
		if _, known := admissions[u.AppID]; known {
			continue
		}
		upgraded, done, err := r.beginBillingWrite(ctx, u.AppID)
		if err == nil {
			defer done()
		}
		admissions[u.AppID] = admission{upgraded, err}
	}
	docs := make([]BulkDocument, 0, len(users))
	positions := make([]int, 0, len(users))
	outcomes := make([]error, len(users))
	for i, u := range users {
		admission := admissions[u.AppID]
		if admission.err != nil {
			outcomes[i] = admission.err
			continue
		}
		if admission.upgraded && (u.BalancePaisa != 0 || u.BizBalanceSequence != 0 || u.BizBalanceCurrency != "") {
			if r.billingBalanceAuthorizer == nil {
				outcomes[i] = apperrors.Conflict("Initialize customer credit through the business billing balance API")
				continue
			}
			if err := r.billingBalanceAuthorizer(ctx, u); err != nil {
				outcomes[i] = err
				continue
			}
		}
		docs = append(docs, BulkDocument{ID: u.UserID, Document: u, CreateOnly: admission.upgraded})
		positions = append(positions, i)
	}
	if len(docs) == 0 {
		return outcomes, nil
	}
	results, err := r.BaseRepository.BulkCreateResults(ctx, docs)
	if err != nil {
		return nil, err
	}
	if len(results) != len(positions) {
		return nil, fmt.Errorf("incomplete customer bulk result")
	}
	for i, position := range positions {
		outcomes[position] = results[i]
	}
	return outcomes, nil
}

// LookupEmails batches exact, app-scoped identities without changing email case policy.
func (r *UserRepository) LookupEmails(ctx context.Context, appID, environmentID string, emails []string) (map[string]*user.User, error) {
	found := make(map[string]*user.User)
	if len(emails) == 0 {
		return found, nil
	}
	filters := []map[string]any{{"term": map[string]any{"app_id": appID}}, {"terms": map[string]any{"email": emails}}}
	if environmentID != "" && environmentID != "default" {
		filters = append(filters, map[string]any{"term": map[string]any{"environment_id": environmentID}})
	}
	for offset := 0; ; {
		result, err := r.Search(ctx, map[string]any{"query": map[string]any{"bool": map[string]any{"filter": filters}}, "size": 1000, "from": offset, "sort": []any{map[string]any{"user_id": "asc"}}})
		if err != nil {
			return nil, err
		}
		for _, hit := range result.Hits {
			var u user.User
			if err := mapToStruct(hit, &u); err != nil {
				return nil, err
			}
			if found[u.Email] == nil {
				found[u.Email] = &u
			}
		}
		offset += len(result.Hits)
		if int64(offset) >= result.Total {
			return found, nil
		}
		if len(result.Hits) == 0 || offset >= 10000 {
			return nil, fmt.Errorf("email lookup incomplete; no users written")
		}
	}
}

// GetUsersByApp retrieves all users for a specific application
func (r *UserRepository) GetUsersByApp(ctx context.Context, appID string, filter user.UserFilter) ([]*user.User, error) {
	// Override or ensure appID filter
	filter.AppID = appID
	return r.List(ctx, filter)
}

// AddDevice adds a device to a user
func (r *UserRepository) AddDevice(ctx context.Context, userID string, device user.Device) error {
	// First get the user
	u, err := r.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Add or update device
	deviceExists := false
	for i, d := range u.Devices {
		if d.DeviceID == device.DeviceID {
			u.Devices[i] = device
			deviceExists = true
			break
		}
	}

	if !deviceExists {
		u.Devices = append(u.Devices, device)
	}

	// Update user
	return r.Update(ctx, u)
}

// RemoveDevice removes a device from a user
func (r *UserRepository) RemoveDevice(ctx context.Context, userID, deviceID string) error {
	// First get the user
	u, err := r.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Remove device
	for i, d := range u.Devices {
		if d.DeviceID == deviceID {
			u.Devices = append(u.Devices[:i], u.Devices[i+1:]...)
			break
		}
	}

	// Update user
	return r.Update(ctx, u)
}

// UpdatePreferences updates user preferences
func (r *UserRepository) UpdatePreferences(ctx context.Context, userID string, preferences user.Preferences) error {
	// First get the user
	u, err := r.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Update preferences
	u.Preferences = preferences

	// Update user
	return r.Update(ctx, u)
}

// buildUserQuery builds Elasticsearch query from filter
func (r *UserRepository) buildUserQuery(filter user.UserFilter) map[string]interface{} {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
		},
	}

	var filters []map[string]interface{}

	if len(filter.LinkedUserIDs) > 0 && filter.AppID != "" {
		// Show the app's own users plus specifically-linked users
		filters = append(filters, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{"term": map[string]interface{}{"app_id": filter.AppID}},
					{"terms": map[string]interface{}{"user_id": filter.LinkedUserIDs}},
				},
				"minimum_should_match": 1,
			},
		})
	} else if filter.AppID != "" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"app_id": filter.AppID,
			},
		})
	} else if len(filter.AppIDs) > 0 {
		filters = append(filters, map[string]interface{}{
			"terms": map[string]interface{}{
				"app_id": filter.AppIDs,
			},
		})
	}

	if filter.EnvironmentID != "" && filter.EnvironmentID != "default" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"environment_id": filter.EnvironmentID,
			},
		})
	}

	if filter.Email != "" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"email": filter.Email,
			},
		})
	}

	if filter.ExternalID != "" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"external_id": filter.ExternalID,
			},
		})
	}

	if filter.Timezone != "" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"timezone": filter.Timezone,
			},
		})
	}

	if filter.Language != "" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{
				"language": filter.Language,
			},
		})
	}

	if filter.Search != "" {
		filters = append(filters, buildUserSearchClause(filter.Search))
	}

	if len(filters) > 0 {
		query["query"] = map[string]interface{}{
			"bool": map[string]interface{}{
				"must": filters,
			},
		}
	}

	// Add pagination
	if filter.Offset > 0 {
		query["from"] = filter.Offset
	}
	if filter.Limit > 0 {
		query["size"] = filter.Limit
	}

	// Add sorting
	query["sort"] = []map[string]interface{}{
		{
			"created_at": map[string]interface{}{
				"order": "desc",
			},
		},
	}

	return query
}

// buildUserSearchClause matches partial text across common user identifier fields.
func buildUserSearchClause(search string) map[string]interface{} {
	pattern := "*" + escapeElasticsearchWildcard(search) + "*"
	searchFields := []string{"email", "full_name", "user_id", "external_id", "phone"}
	should := make([]map[string]interface{}, 0, len(searchFields))
	for _, field := range searchFields {
		should = append(should, map[string]interface{}{
			"wildcard": map[string]interface{}{
				field: map[string]interface{}{
					"value":            pattern,
					"case_insensitive": true,
				},
			},
		})
	}
	return map[string]interface{}{
		"bool": map[string]interface{}{
			"should":               should,
			"minimum_should_match": 1,
		},
	}
}

func escapeElasticsearchWildcard(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `*`, `\*`)
	s = strings.ReplaceAll(s, `?`, `\?`)
	return s
}

func (r *UserRepository) SetBillingBalanceAuthorizer(authorize func(context.Context, *user.User) error) {
	r.billingBalanceAuthorizer = authorize
}
