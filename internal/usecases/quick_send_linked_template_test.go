package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	"github.com/the-monkeys/freerangenotify/internal/interfaces/http/dto"
	"go.uber.org/zap"
)

type quickTemplateLinks struct {
	resourcelink.Repository
	rows    []*resourcelink.Link
	err     error
	revoked bool
}

func (r *quickTemplateLinks) ListByTarget(context.Context, string, *resourcelink.ResourceType) ([]*resourcelink.Link, error) {
	return r.rows, r.err
}

func (r *quickTemplateLinks) GetLinkedResourceIDs(_ context.Context, target, source string, resourceType resourcelink.ResourceType) ([]string, error) {
	if r.revoked {
		return nil, nil
	}
	var ids []string
	for _, row := range r.rows {
		if row.TargetAppID == target && row.SourceAppID == source && row.ResourceType == resourceType {
			ids = append(ids, row.ResourceID)
		}
	}
	return ids, r.err
}

type quickLinkedTemplates struct {
	*scopedTemplateLookup
	rows []*templateDomain.Template
}

func (r *quickLinkedTemplates) List(context.Context, templateDomain.Filter) ([]*templateDomain.Template, int64, error) {
	return r.rows, int64(len(r.rows)), nil
}

func TestQuickSendLinkedTemplateRequiresExactCurrentGrant(t *testing.T) {
	const templateID = "00000000-0000-4000-8000-000000000004"
	for _, tc := range []struct {
		name, ref, source, target, environment, templateEnvironment string
		storeErr, duplicate, foreignRecipient, ownedName, wrongType bool
		allowed, scheduled, revoked, wrongChannel, digest           bool
	}{
		{name: "name", allowed: true},
		{name: "ID and scheduled", ref: templateID, allowed: true, scheduled: true},
		{name: "unlinked", target: "other-target"},
		{name: "ID unlinked", ref: templateID, target: "other-target"},
		{name: "stale source", source: "previous-owner"},
		{name: "wrong resource type", wrongType: true},
		{name: "link revoked after lookup", revoked: true},
		{name: "wrong channel", wrongChannel: true},
		{name: "digest batching", digest: true},
		{name: "lookup unavailable", storeErr: true},
		{name: "ambiguous name", duplicate: true},
		{name: "target environment", environment: "development"},
		{name: "source environment", templateEnvironment: "development"},
		{name: "foreign recipient", foreignRecipient: true},
		{name: "owned name wins", ownedName: true, allowed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			tmpl := &templateDomain.Template{
				ID: templateID, AppID: "source-app", EnvironmentID: tc.templateEnvironment,
				Name: "service_notice", Subject: "Update for {{.name}}", Body: "A service notice",
				Channel: "email", Status: "active", Locale: "en",
			}
			link := &resourcelink.Link{
				SourceAppID: tmpl.AppID, TargetAppID: "app-1",
				ResourceType: resourcelink.TypeTemplate, ResourceID: tmpl.ID,
			}
			if tc.target != "" {
				link.TargetAppID = tc.target
			}
			if tc.source != "" {
				link.SourceAppID = tc.source
			}
			if tc.wrongType {
				link.ResourceType = resourcelink.TypeTopic
			}
			links := &quickTemplateLinks{rows: []*resourcelink.Link{link}, revoked: tc.revoked}
			repo := &quickLinkedTemplates{scopedTemplateLookup: &scopedTemplateLookup{byID: tmpl}, rows: []*templateDomain.Template{tmpl}}
			if tc.storeErr {
				links.err = errors.New("private storage details")
			}
			if tc.duplicate {
				second := *tmpl
				second.ID, second.AppID = "second-template", "second-source"
				links.rows = append(links.rows, &resourcelink.Link{SourceAppID: second.AppID, TargetAppID: "app-1", ResourceType: resourcelink.TypeTemplate, ResourceID: second.ID})
				repo.rows = append(repo.rows, &second)
			}
			if tc.ownedName {
				owned := *tmpl
				owned.AppID = "app-1"
				repo.byName, repo.byID = &owned, &owned
			}
			recipient := &user.User{UserID: "recipient", AppID: "app-1", Email: "jordan@example.test"}
			if tc.foreignRecipient {
				recipient.AppID = "other-target"
				recipient.UserID = "00000000-0000-4000-8000-000000000008"
			}
			users := map[string]*user.User{recipient.UserID: recipient}
			service, records, _ := newServiceForTest(users)
			queue := &recipientOwnershipQueue{}
			service.queue, service.templateRepo, service.templateLinks = queue, repo, links
			quick := NewQuickSendService(service, &mockUserRepoQS{users: users}, repo, nil, zap.NewNop())
			quick.templateLinks = links
			ref := tmpl.Name
			if tc.ref != "" {
				ref = tc.ref
			}
			to := recipient.Email
			if tc.foreignRecipient {
				to = recipient.UserID
			}
			req := &dto.QuickSendRequest{To: to, Template: ref, EnvironmentID: tc.environment, Data: map[string]interface{}{"name": "Jordan"}}
			if tc.wrongChannel {
				req.Channel = "sms"
			}
			if tc.digest {
				req.DigestKey = "service-updates"
			}
			if tc.scheduled {
				next := time.Now().Add(time.Hour)
				req.ScheduledAt = &next
			}
			result, err := quick.Send(ctx, "app-1", req)
			if !tc.allowed {
				require.Error(t, err)
				require.NotContains(t, err.Error(), "private storage details")
				require.Nil(t, result)
				require.Empty(t, records.created)
				require.Zero(t, queue.calls)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Len(t, records.created, 1)
			for _, record := range records.created {
				require.Equal(t, "app-1", record.AppID)
				require.Equal(t, templateID, record.TemplateID)
				if !tc.ownedName {
					require.Equal(t, tmpl.AppID, record.Metadata["linked_template_source_app_id"])
				}
			}
			require.Equal(t, 1, queue.calls)
		})
	}
}

func TestDirectSendCannotUseQuickSendGrantMetadata(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000004"
	recipient := &user.User{UserID: "recipient", AppID: "app-1", Email: "jordan@example.test"}
	service, records, _ := newServiceForTest(map[string]*user.User{recipient.UserID: recipient})
	queue := &recipientOwnershipQueue{}
	service.queue = queue
	service.templateRepo = &scopedTemplateLookup{byID: &templateDomain.Template{
		ID: id, AppID: "source-app", Status: "active", Channel: "email",
	}}
	service.templateLinks = &quickTemplateLinks{rows: []*resourcelink.Link{{
		SourceAppID: "source-app", TargetAppID: "app-1", ResourceType: resourcelink.TypeTemplate, ResourceID: id,
	}}}
	_, err := service.Send(context.Background(), notification.SendRequest{
		AppID: "app-1", UserID: recipient.UserID, TemplateID: id,
		Channel: notification.ChannelEmail, Priority: notification.PriorityNormal,
		Metadata: map[string]interface{}{"linked_template_source_app_id": "source-app"},
	})
	require.ErrorIs(t, err, notification.ErrTemplateNotFound)
	require.Empty(t, records.created)
	require.Zero(t, queue.calls)

	// Inline admission can carry other metadata, but the server owns this key.
	result, err := service.Send(context.Background(), notification.SendRequest{
		AppID: "app-1", UserID: recipient.UserID, Channel: notification.ChannelEmail,
		Priority: notification.PriorityNormal, Title: "Receipt", Body: "Your local receipt",
		Metadata: map[string]interface{}{"linked_template_source_app_id": "source-app"},
	})
	require.NoError(t, err)
	require.NotContains(t, result.Metadata, "linked_template_source_app_id")
}
