package channelconnection

import "context"

type environmentContextKey struct{}

func WithEnvironment(ctx context.Context, id string) context.Context {
	if id == "" {
		id = "default"
	}
	return context.WithValue(ctx, environmentContextKey{}, id)
}
func EnvironmentID(ctx context.Context) string {
	id, _ := ctx.Value(environmentContextKey{}).(string)
	if id == "" {
		return "default"
	}
	return id
}

// MatchesEnvironment treats records created before environments existed as default-only.
func MatchesEnvironment(ctx context.Context, stored string) bool {
	if stored == "" {
		stored = "default"
	}
	return EnvironmentID(ctx) == stored
}
