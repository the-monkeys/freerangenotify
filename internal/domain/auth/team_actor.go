package auth

import "context"

type teamRoleKey struct{ appID string }

// WithTeamRole carries the middleware-verified role only for this application.
func WithTeamRole(ctx context.Context, appID string, role Role) context.Context {
	return context.WithValue(ctx, teamRoleKey{appID}, role)
}

func IsTeamOwner(ctx context.Context, appID string) bool {
	return appID != "" && ctx.Value(teamRoleKey{appID}) == RoleOwner
}
