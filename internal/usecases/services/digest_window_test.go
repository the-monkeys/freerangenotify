package services

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/the-monkeys/freerangenotify/internal/domain/digest"
	appErrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
)

type digestWindowRepository struct {
	rule             *digest.DigestRule
	creates, updates int
}

func (r *digestWindowRepository) Create(_ context.Context, rule *digest.DigestRule) error {
	r.creates++
	r.rule = rule
	return nil
}
func (r *digestWindowRepository) GetByID(context.Context, string) (*digest.DigestRule, error) {
	return r.rule, nil
}
func (r *digestWindowRepository) GetActiveByKey(context.Context, string, string) (*digest.DigestRule, error) {
	return r.rule, nil
}
func (r *digestWindowRepository) List(context.Context, string, string, []string, int, int) ([]*digest.DigestRule, int64, error) {
	return nil, 0, nil
}
func (r *digestWindowRepository) Update(_ context.Context, rule *digest.DigestRule) error {
	r.updates++
	r.rule = rule
	return nil
}
func (r *digestWindowRepository) Delete(context.Context, string) error { return nil }

func TestDigestWindowRejectsNonPositiveBeforeMutation(t *testing.T) {
	for _, window := range []string{"0", "0s", "-5m", "-1ns", "not-duration"} {
		for _, operation := range []string{"create", "update"} {
			t.Run(operation+"/"+window, func(t *testing.T) {
				original := digest.DigestRule{ID: "owned-rule", AppID: "owned-app", Name: "Original rule", Window: "5m", Status: "inactive"}
				repo := &digestWindowRepository{rule: &original}
				before := original
				svc := NewDigestService(repo, zap.NewNop())
				var err error
				if operation == "create" {
					_, err = svc.Create(context.Background(), "owned-app", &digest.CreateRequest{Name: "New rule", DigestKey: "orders", Window: window, Channel: "email", TemplateID: "owned-template"})
				} else {
					name := "Changed rule"
					_, err = svc.Update(context.Background(), "owned-rule", "owned-app", &digest.UpdateRequest{Name: &name, Window: &window})
				}
				var appErr *appErrors.AppError
				if !errors.As(err, &appErr) || appErr.GetHTTPStatus() != 400 {
					t.Fatalf("want typed400 for %q, got %v", window, err)
				}
				if repo.creates != 0 || repo.updates != 0 {
					t.Fatal("Invalid window reached repository write")
				}
				if !reflect.DeepEqual(before, *repo.rule) {
					t.Fatal("Rejected update changed the retrieved rule")
				}
			})
		}
	}
}

func TestDigestWindowPreservesPositiveDurationsAndStatusOnlyUpdates(t *testing.T) {
	for _, window := range []string{"1ns", "1.5s", "5m", "24h"} {
		t.Run(window, func(t *testing.T) {
			repo := &digestWindowRepository{}
			svc := NewDigestService(repo, zap.NewNop())
			rule, err := svc.Create(context.Background(), "owned-app", &digest.CreateRequest{Name: "New rule", DigestKey: "orders", Window: window, Channel: "email", TemplateID: "owned-template", MaxBatch: 50})
			if err != nil || rule.Window != window || repo.creates != 1 {
				t.Fatalf("Positive create failed: %v", err)
			}
			next := "30m"
			if _, err = svc.Update(context.Background(), rule.ID, "owned-app", &digest.UpdateRequest{Window: &next}); err != nil || repo.rule.Window != next {
				t.Fatalf("Positive update failed: %v", err)
			}
			status := "inactive"
			if _, err = svc.Update(context.Background(), rule.ID, "owned-app", &digest.UpdateRequest{Status: &status}); err != nil || repo.rule.Window != next || repo.rule.Status != status {
				t.Fatalf("Status-only update changed window: %v", err)
			}
		})
	}
}

func TestDigestWindowForeignUpdateRemainsNotFound(t *testing.T) {
	rule := digest.DigestRule{ID: "owned-rule", AppID: "owned-app", Window: "5m"}
	repo := &digestWindowRepository{rule: &rule}
	window := "0s"
	_, err := NewDigestService(repo, zap.NewNop()).Update(context.Background(), rule.ID, "foreign-app", &digest.UpdateRequest{Window: &window})
	var appErr *appErrors.AppError
	if !errors.As(err, &appErr) || appErr.GetHTTPStatus() != 404 || repo.updates != 0 {
		t.Fatalf("Foreign request should be404 without writes, got %v", err)
	}
}

func TestDigestRuleDisableInvalidatesQueueAcrossReenable(t *testing.T) {
	ctx := context.Background()
	rule := digest.DigestRule{ID: "owned-rule", AppID: "owned-app", Status: "active"}
	repo := &digestWindowRepository{rule: &rule}
	svc := NewDigestService(repo, zap.NewNop())
	active, inactive := "active", "inactive"

	if _, err := svc.Update(ctx, rule.ID, rule.AppID, &digest.UpdateRequest{Status: &inactive}); err != nil {
		t.Fatal(err)
	}
	generation := repo.rule.QueueGeneration
	if generation == "" {
		t.Fatal("Disabling must invalidate already queued events")
	}
	for _, status := range []*string{&inactive, &active} {
		if _, err := svc.Update(ctx, rule.ID, rule.AppID, &digest.UpdateRequest{Status: status}); err != nil {
			t.Fatal(err)
		}
		if repo.rule.QueueGeneration != generation {
			t.Fatalf("Status update to %q lost the disabled generation", *status)
		}
	}
	if _, err := svc.Update(ctx, rule.ID, rule.AppID, &digest.UpdateRequest{Status: &inactive}); err != nil {
		t.Fatal(err)
	}
	if repo.rule.QueueGeneration == "" || repo.rule.QueueGeneration == generation {
		t.Fatal("A subsequent disable must invalidate the newly queued events")
	}
}
