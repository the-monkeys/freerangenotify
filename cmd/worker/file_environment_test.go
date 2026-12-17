package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	domainfile "github.com/the-monkeys/freerangenotify/internal/domain/file"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/infrastructure/providers"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
)

type receiptFiles struct {
	domainfile.Repository
	seen string
}

func (r *receiptFiles) GetByID(ctx context.Context, app, id string) (*domainfile.FileObject, error) {
	r.seen = channelconnection.EnvironmentID(ctx)
	return &domainfile.FileObject{FileID: id, AppID: app}, nil
}

func TestFileEnvironmentWorkerScopesBytesAndLinks(t *testing.T) {
	repo := &receiptFiles{}
	files := services.NewFileService(nil, repo, services.FileServiceConfig{}, nil)
	p := &NotificationProcessor{}
	p.SetAttachmentResolver(services.NewAttachmentResolver(files, services.AttachmentResolverConfig{}, nil))
	p.SetFileDownloadURL(func(ctx context.Context, app, id string) string {
		return channelconnection.EnvironmentID(ctx) + "/" + app + "/" + id
	})
	atts := []notification.Attachment{{FileID: "harbor"}}
	n := &notification.Notification{AppID: "cedar", EnvironmentID: "development", Content: notification.Content{Attachments: atts}}
	ctx := p.withAttachmentResolver(context.Background(), n)
	link := ctx.Value(providers.FileDownloadURLKey).(providers.FileDownloadURLFunc)
	require.Equal(t, "development/cedar/harbor", link("cedar", "harbor"))
	require.Empty(t, link("other", "harbor"))
	resolve := ctx.Value(providers.AttachmentResolverKey).(providers.AttachmentResolveFunc)
	_, err := resolve(context.Background(), atts)
	require.Equal(t, "development", repo.seen)
	require.ErrorIs(t, err, domainfile.ErrFileNotFound)
}
