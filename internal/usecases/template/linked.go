package template

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/domain/resourcelink"
	templateDomain "github.com/the-monkeys/freerangenotify/internal/domain/template"
)

var ErrLinkCheckUnavailable = errors.New("could not check linked template access")

// LinkedSourceKey records a link used at admission so delivery cannot fall back
// to stored content after the source template or its link disappears.
const LinkedSourceKey = "linked_template_source_app_id"

func defaultScope(environmentID string) bool {
	return environmentID == "" || environmentID == "default"
}

func eligibleLinkedTemplate(t *templateDomain.Template, target, environmentID string) bool {
	return target != "" && defaultScope(environmentID) && t != nil && t.ID != "" &&
		t.AppID != "" && t.AppID != target && defaultScope(t.EnvironmentID) && t.Status == "active"
}

// CheckTemplateLink verifies a live grant for this exact template and its
// current owner. Links have no environment scope, so only default scopes can
// use them for delivery.
func CheckTemplateLink(ctx context.Context, links resourcelink.Repository, t *templateDomain.Template, target, environmentID string) error {
	if links == nil || !eligibleLinkedTemplate(t, target, environmentID) {
		return notification.ErrTemplateNotFound
	}
	ids, err := links.GetLinkedResourceIDs(ctx, target, t.AppID, resourcelink.TypeTemplate)
	if err != nil {
		return ErrLinkCheckUnavailable
	}
	if !slices.Contains(ids, t.ID) {
		return notification.ErrTemplateNotFound
	}
	return nil
}

// FindLinkedTemplate is a fallback after the caller has checked owned templates.
// An exact ID pins the linked template. Names keep the existing locale preference
// and fail closed when more than one eligible link matches the preferred locale.
func FindLinkedTemplate(ctx context.Context, repo templateDomain.Repository, links resourcelink.Repository, target, environmentID, ref string) (*templateDomain.Template, error) {
	if links == nil || ref == "" || target == "" || !defaultScope(environmentID) {
		return nil, notification.ErrTemplateNotFound
	}
	if _, err := uuid.Parse(ref); err == nil {
		t, err := repo.GetByID(ctx, ref)
		if err != nil || t == nil || t.ID != ref {
			return nil, notification.ErrTemplateNotFound
		}
		if err := CheckTemplateLink(ctx, links, t, target, environmentID); err != nil {
			return nil, err
		}
		return t, nil
	}

	resourceType := resourcelink.TypeTemplate
	grants, err := links.ListByTarget(ctx, target, &resourceType)
	if err != nil {
		return nil, ErrLinkCheckUnavailable
	}
	sourcesByID := make(map[string]string)
	var ids []string
	for _, link := range grants {
		if link == nil || link.TargetAppID != target || link.SourceAppID == "" || link.SourceAppID == target ||
			link.ResourceType != resourceType || link.ResourceID == "" {
			continue
		}
		if source, ok := sourcesByID[link.ResourceID]; ok {
			if source != link.SourceAppID {
				// Conflicting ownership is not an authorization grant.
				sourcesByID[link.ResourceID] = ""
			}
			continue
		}
		sourcesByID[link.ResourceID] = link.SourceAppID
		ids = append(ids, link.ResourceID)
	}
	if len(ids) == 0 {
		return nil, notification.ErrTemplateNotFound
	}
	rows, total, err := repo.List(ctx, templateDomain.Filter{
		AppID: target, LinkedIDs: ids, Name: ref, Status: "active", Limit: 100,
	})
	if err != nil {
		return nil, ErrLinkCheckUnavailable
	}
	if total > int64(len(rows)) {
		return nil, notification.ErrTemplateNotFound
	}
	for _, locale := range []string{"en", ""} {
		var match *templateDomain.Template
		for _, t := range rows {
			if !eligibleLinkedTemplate(t, target, environmentID) || t.Name != ref || t.Locale != locale ||
				sourcesByID[t.ID] != t.AppID {
				continue
			}
			if match != nil && match.ID != t.ID {
				return nil, notification.ErrTemplateNotFound
			}
			match = t
		}
		if match != nil {
			return match, nil
		}
	}
	return nil, notification.ErrTemplateNotFound
}
