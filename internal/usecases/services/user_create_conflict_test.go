package services

import (
	"context"
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/user"
	apperrors "github.com/the-monkeys/freerangenotify/pkg/errors"
	"go.uber.org/zap"
	"testing"
)

type conflictingUserCreateRepository struct{ user.Repository }

func (conflictingUserCreateRepository) GetByEmail(context.Context, string, string) (*user.User, error) {
	return nil, nil
}
func (conflictingUserCreateRepository) Create(context.Context, *user.User) error {
	return apperrors.Conflict("User already exists")
}

func TestUserCreatePropagatesIdentityConflict(t *testing.T) {
	service := NewUserService(conflictingUserCreateRepository{}, zap.NewNop())
	err := service.Create(context.Background(), &user.User{UserID: "owned-collision", AppID: "owned-app", Email: "local@example.test"})
	var conflict *apperrors.AppError
	require.ErrorAs(t, err, &conflict)
	require.Equal(t, string(apperrors.ErrCodeConflict), conflict.Code)
}
