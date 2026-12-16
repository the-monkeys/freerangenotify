package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/template"
	"go.uber.org/zap"
)

func TestTemplateEnvironmentBoundary(t *testing.T) {
	const id = "c86a6935-387f-49a8-97ad-647bd32342cf"
	for _, env := range []string{"", "default", "dev"} {
		tmpl := &template.Template{ID: id, AppID: "app", EnvironmentID: env, Name: "welcome", Locale: "en", Body: "hello", Status: "active"}
		repo := &mockTemplateRepo{templates: []*template.Template{tmpl}}
		svc := NewTemplateService(repo, zap.NewNop())
		same := channelconnection.WithEnvironment(context.Background(), env)
		other := "dev"
		if env == "dev" {
			other = "default"
		}
		ctx := channelconnection.WithEnvironment(context.Background(), other)
		_, err := svc.GetByID(same, id, "app")
		require.NoError(t, err)
		_, err = svc.GetByID(ctx, id, "app")
		require.Error(t, err)
		_, err = svc.GetByName(ctx, "app", "welcome", "en")
		require.Error(t, err)
		_, err = svc.Update(ctx, id, "app", &template.UpdateRequest{})
		require.Error(t, err)
		require.Error(t, svc.Delete(ctx, id, "app"))
		_, _, err = svc.Render(ctx, id, "app", nil, false)
		require.Error(t, err)
		_, err = svc.GetByIDReadOnly(ctx, id)
		require.Error(t, err)
		_, err = svc.UpdateLinked(ctx, id, &template.UpdateRequest{})
		require.Error(t, err)
		_, err = svc.CreateVersion(ctx, id, "app", "tester")
		require.Error(t, err)
		_, err = svc.Rollback(ctx, id, "app", 1, "tester")
		require.Error(t, err)
		send := &NotificationService{templateRepo: repo}
		quick := &QuickSendService{templateRepo: repo}
		for _, ref := range []string{id, "welcome"} {
			_, err = send.resolveSendTemplate(context.Background(), "app", other, ref)
			require.Error(t, err)
			_, err = quick.resolveTemplate(context.Background(), "app", other, ref)
			require.Error(t, err)
		}
	}
}
