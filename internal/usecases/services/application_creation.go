package services

import (
	"context"
	"encoding/hex"
	"regexp"

	"github.com/google/uuid"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"github.com/the-monkeys/freerangenotify/pkg/errors"
)

var applicationCreationKey = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,256}$`)

// CreateIdempotent uses the application document itself as the durable receipt.
// The create-only write elects one winner across processes, without a separate
// cache/lock or another stored copy of the one-time API credentials.
func (s *ApplicationServiceImpl) CreateIdempotent(ctx context.Context, app *application.Application, key, requestHash string) error {
	if !applicationCreationKey.MatchString(key) {
		return errors.BadRequest("Idempotency-Key must contain 1–256 letters, digits, dots, underscores, colons or hyphens")
	}
	if app.AdminUserID == "" {
		return errors.Unauthorized("User not authenticated")
	}
	if decoded, err := hex.DecodeString(requestHash); err != nil || len(decoded) != 32 {
		return errors.BadRequest("Invalid application creation fingerprint")
	}
	actor := app.AdminUserID
	appID := uuid.NewSHA1(uuid.NameSpaceURL, []byte("freerangenotify:application:create:"+actor+"\x00"+key)).String()
	if err := s.prepareApplicationCreation(app, appID); err != nil {
		return err
	}
	app.CreationRequestHash = requestHash
	if err := s.repo.Create(ctx, app); err != nil {
		// A conflict or a lost write acknowledgement may mean the first request
		// already completed. Read it by ID; never issue a replacement write.
		existing, readErr := s.repo.GetByID(ctx, appID)
		if readErr != nil || existing == nil {
			return errors.DatabaseError("create application", err)
		}
		if existing.AdminUserID != actor || existing.CreationRequestHash != requestHash {
			return errors.Conflict("This creation request was already used with different details. Refresh applications before starting again.")
		}
		*app = *existing
	}
	return nil
}
