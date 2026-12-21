package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"go.uber.org/zap"
)

type teamRoleStore struct {
	auth.MembershipRepository
	member  auth.AppMembership
	writes  int
	listErr error
}

func (s *teamRoleStore) GetByID(context.Context, string) (*auth.AppMembership, error) {
	return &s.member, nil
}
func (s *teamRoleStore) GetByAppAndUser(context.Context, string, string) (*auth.AppMembership, error) {
	return nil, nil
}
func (s *teamRoleStore) ListByApp(context.Context, string) ([]*auth.AppMembership, error) {
	return []*auth.AppMembership{&s.member, {AppID: "app", MembershipID: "another", Role: auth.RoleOwner}}, s.listErr
}
func (s *teamRoleStore) Create(context.Context, *auth.AppMembership) error { s.writes++; return nil }
func (s *teamRoleStore) Update(context.Context, *auth.AppMembership) error { s.writes++; return nil }
func (s *teamRoleStore) Delete(context.Context, string) error              { s.writes++; return nil }

func TestTeamOwnerBoundary(t *testing.T) {
	t.Setenv("FREERANGE_PROVIDERS_SMTP_HOST", "")
	for _, action := range []string{"invite", "promote", "demote", "remove"} {
		t.Run(action, func(t *testing.T) {
			store := &teamRoleStore{member: auth.AppMembership{AppID: "app", Role: auth.RoleViewer}}
			svc := NewTeamService(store, nil, zap.NewNop())
			ctx := auth.WithTeamRole(context.Background(), "app", auth.RoleAdmin)
			var err error
			switch action {
			case "invite":
				_, err = svc.InviteMember(ctx, "app", &auth.InviteMemberRequest{Role: auth.RoleOwner, Email: "ana@example.com"}, "actor", "Cedar")
			case "promote":
				_, err = svc.UpdateRole(ctx, "app", "member", &auth.UpdateMemberRoleRequest{Role: auth.RoleOwner})
			case "demote":
				store.member.Role = auth.RoleOwner
				_, err = svc.UpdateRole(ctx, "app", "member", &auth.UpdateMemberRoleRequest{Role: auth.RoleEditor})
			case "remove":
				store.member.Role = auth.RoleOwner
				err = svc.RemoveMember(ctx, "app", "member")
			}
			require.Error(t, err)
			require.Zero(t, store.writes)
		})
	}
}

func TestTeamOwnerListFailurePreservesMembership(t *testing.T) {
	store := &teamRoleStore{member: auth.AppMembership{AppID: "app", Role: auth.RoleOwner}, listErr: errors.New("unavailable")}
	svc := NewTeamService(store, nil, zap.NewNop())
	ctx := auth.WithTeamRole(context.Background(), "app", auth.RoleOwner)
	_, err := svc.UpdateRole(ctx, "app", "member", &auth.UpdateMemberRoleRequest{Role: auth.RoleViewer})
	require.Error(t, err)
	require.Error(t, svc.RemoveMember(ctx, "app", "member"))
	require.Equal(t, auth.RoleOwner, store.member.Role)
	require.Zero(t, store.writes)
}

func TestTeamLegacyRoleChanges(t *testing.T) {
	store := &teamRoleStore{member: auth.AppMembership{AppID: "app", MembershipID: "member", Role: auth.RoleViewer}}
	svc := NewTeamService(store, nil, zap.NewNop())
	admin := auth.WithTeamRole(context.Background(), "app", auth.RoleAdmin)
	_, err := svc.UpdateRole(admin, "app", "member", &auth.UpdateMemberRoleRequest{Role: auth.RoleEditor})
	require.NoError(t, err)
	owner := auth.WithTeamRole(context.Background(), "app", auth.RoleOwner)
	_, err = svc.UpdateRole(owner, "app", "member", &auth.UpdateMemberRoleRequest{Role: auth.RoleOwner})
	require.NoError(t, err)
	require.Error(t, svc.RemoveMember(auth.WithTeamRole(context.Background(), "other", auth.RoleOwner), "app", "member"))
	require.Error(t, svc.RemoveMember(context.Background(), "app", "member"))
	require.NoError(t, svc.RemoveMember(owner, "app", "member"))
	require.Equal(t, 3, store.writes)
}

func TestTeamCannotRemoveOnlyOwner(t *testing.T) {
	// Only the target owner exists, even if returned twice in the inventory.
	store := &teamRoleStore{member: auth.AppMembership{AppID: "app", MembershipID: "another", Role: auth.RoleOwner}}
	svc := NewTeamService(store, nil, zap.NewNop())
	ctx := auth.WithTeamRole(context.Background(), "app", auth.RoleOwner)
	require.Error(t, svc.RemoveMember(ctx, "app", "another"))
	_, err := svc.UpdateRole(ctx, "app", "another", &auth.UpdateMemberRoleRequest{Role: auth.RoleAdmin})
	require.Error(t, err)
	require.Zero(t, store.writes)
}
