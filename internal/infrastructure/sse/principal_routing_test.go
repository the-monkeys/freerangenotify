package sse

import (
	"testing"
	"time"

	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"go.uber.org/zap"
)

func expectScopedSSEEvent(t *testing.T, client *Client, expected bool) {
	t.Helper()
	select {
	case <-client.Chan:
		if !expected {
			t.Fatal("private SSE event crossed its application or principal boundary")
		}
	default:
		if expected {
			t.Fatal("the verified intended SSE client missed its event")
		}
	}
}

func TestSSEOrdinarySubscriberEventRequiresApplicationAndPrincipal(t *testing.T) {
	b := NewBroadcaster(nil, zap.NewNop())
	for _, tc := range []struct {
		name     string
		userID   string
		identity ClientIdentity
		want     bool
	}{
		{"owned scoped client", "recipient", ClientIdentity{AppID: "app-a", ExpiresAt: time.Now().Add(time.Minute)}, true},
		{"authenticated raw-key client", "recipient", ClientIdentity{AppID: "app-a"}, true},
		{"different app same user ID", "recipient", ClientIdentity{AppID: "app-b"}, false},
		{"unscoped legacy client", "recipient", ClientIdentity{}, false},
		{"dashboard same user ID", "recipient", ClientIdentity{Dashboard: true, AppID: "app-a", ExpiresAt: time.Now().Add(time.Minute)}, false},
		{"playground same user ID", "recipient", ClientIdentity{Playground: true, ExpiresAt: time.Now().Add(time.Minute)}, false},
		{"expired subscriber", "recipient", ClientIdentity{AppID: "app-a", ExpiresAt: time.Now().Add(-time.Minute)}, false},
		{"different recipient", "other", ClientIdentity{AppID: "app-a"}, false},
	} {
		client := b.addClient(tc.userID, tc.identity)
		t.Run(tc.name, func(t *testing.T) {
			b.routeMessage(&SSEMessage{Type: "notification", UserID: "recipient", Notification: &notification.Notification{AppID: "app-a", UserID: "recipient", Content: notification.Content{Body: "local-private"}}})
			expectScopedSSEEvent(t, client, tc.want)
		})
		b.RemoveClient(tc.userID, client)
	}
}

func TestSSEDashboardOrdinaryEventNeverReachesSubscriberOrExpiredClient(t *testing.T) {
	for _, tc := range []struct {
		name     string
		userID   string
		identity ClientIdentity
		want     bool
	}{
		{"verified dashboard", "owner", ClientIdentity{Dashboard: true, ExpiresAt: time.Now().Add(time.Minute)}, true},
		{"subscriber sharing account ID", "owner", ClientIdentity{AppID: "app-a"}, false},
		{"legacy sharing account ID", "owner", ClientIdentity{}, false},
		{"expired dashboard", "owner", ClientIdentity{Dashboard: true, ExpiresAt: time.Now().Add(-time.Minute)}, false},
		{"nonexpiring dashboard", "owner", ClientIdentity{Dashboard: true}, false},
		{"ambiguous dashboard playground identity", "owner", ClientIdentity{Dashboard: true, Playground: true, ExpiresAt: time.Now().Add(time.Minute)}, false},
		{"different account", "other", ClientIdentity{Dashboard: true, ExpiresAt: time.Now().Add(time.Minute)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBroadcaster(nil, zap.NewNop())
			client := b.addClient(tc.userID, tc.identity)
			// DashboardNotifier's existing envelope omits AppID; the embedded
			// notification binds the account event to its dashboard principal.
			b.routeMessage(&SSEMessage{Type: "notification", UserID: "owner", Notification: &notification.Notification{AppID: "dashboard", UserID: "owner", Content: notification.Content{Body: "local-account-event"}}})
			expectScopedSSEEvent(t, client, tc.want)
		})
	}
}

func TestSSEPlaygroundDataEventRequiresItsActiveEphemeralPrincipal(t *testing.T) {
	for _, tc := range []struct {
		name     string
		userID   string
		identity ClientIdentity
		want     bool
	}{
		{"active playground", "sse-abcdef12", ClientIdentity{Playground: true, ExpiresAt: time.Now().Add(time.Minute)}, true},
		{"expired playground", "sse-abcdef12", ClientIdentity{Playground: true, ExpiresAt: time.Now().Add(-time.Minute)}, false},
		{"nonexpiring playground", "sse-abcdef12", ClientIdentity{Playground: true}, false},
		{"ambiguous playground dashboard identity", "sse-abcdef12", ClientIdentity{Playground: true, Dashboard: true, ExpiresAt: time.Now().Add(time.Minute)}, false},
		{"subscriber same ID", "sse-abcdef12", ClientIdentity{AppID: "app-a"}, false},
		{"legacy same ID", "sse-abcdef12", ClientIdentity{}, false},
		{"dashboard same ID", "sse-abcdef12", ClientIdentity{Dashboard: true, ExpiresAt: time.Now().Add(time.Minute)}, false},
		{"different playground", "sse-12345678", ClientIdentity{Playground: true, ExpiresAt: time.Now().Add(time.Minute)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBroadcaster(nil, zap.NewNop())
			client := b.addClient(tc.userID, tc.identity)
			b.routeMessage(&SSEMessage{Type: "notification", UserID: "sse-abcdef12", Data: map[string]interface{}{"body": "local-playground"}})
			expectScopedSSEEvent(t, client, tc.want)
		})
	}
}

func TestSSEOrdinaryEventRejectsUnscopedGlobalAndContradictoryBindings(t *testing.T) {
	for _, tc := range []struct {
		name    string
		message SSEMessage
	}{
		{"contradictory application", SSEMessage{Type: "notification", AppID: "app-b", UserID: "recipient", Notification: &notification.Notification{AppID: "app-a", UserID: "recipient"}}},
		{"contradictory recipient", SSEMessage{Type: "notification", UserID: "recipient", Notification: &notification.Notification{AppID: "app-a", UserID: "other"}}},
		{"no application binding", SSEMessage{Type: "notification", UserID: "recipient", Notification: &notification.Notification{UserID: "recipient"}}},
		{"no recipient binding", SSEMessage{Type: "notification", Notification: &notification.Notification{AppID: "app-a"}}},
		{"unscoped data global", SSEMessage{Type: "notification", Data: map[string]interface{}{"body": "private"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBroadcaster(nil, zap.NewNop())
			clients := []*Client{
				b.addClient("recipient", ClientIdentity{AppID: "app-a"}),
				b.addClient("recipient", ClientIdentity{AppID: "app-b"}),
				b.addClient("other", ClientIdentity{AppID: "app-a"}),
				b.AddDashboardClient("recipient", time.Now().Add(time.Minute)),
			}
			b.routeMessage(&tc.message)
			for _, client := range clients {
				expectScopedSSEEvent(t, client, false)
			}
		})
	}
}

func TestSSEOrdinaryEventSupportsExplicitOrEmbeddedBindings(t *testing.T) {
	for _, message := range []SSEMessage{
		{Type: "notification", Notification: &notification.Notification{AppID: "app-a", UserID: "recipient"}},
		{Type: "notification", AppID: "app-a", UserID: "recipient", Notification: &notification.Notification{}},
	} {
		b := NewBroadcaster(nil, zap.NewNop())
		owned := b.addClient("recipient", ClientIdentity{AppID: "app-a"})
		other := b.addClient("other", ClientIdentity{AppID: "app-a"})
		b.routeMessage(&message)
		expectScopedSSEEvent(t, owned, true)
		expectScopedSSEEvent(t, other, false)
	}
}

func TestSSEEnvironmentRouting(t *testing.T) {
	b := NewBroadcaster(nil, zap.NewNop())
	legacy := b.addClient("recipient", ClientIdentity{AppID: "cedar"})
	n := &notification.Notification{AppID: "cedar", UserID: "recipient", EnvironmentID: "development"}
	b.routeMessage(&SSEMessage{Type: "notification", Notification: n})
	expectScopedSSEEvent(t, legacy, false)
	dev := b.addClient("recipient", ClientIdentity{AppID: "cedar", EnvironmentID: "development"})
	b.routeMessage(&SSEMessage{Type: "notification", Notification: n})
	expectScopedSSEEvent(t, dev, true)
	expectScopedSSEEvent(t, legacy, false)
	b.routeMessage(&SSEMessage{Type: "notification", EnvironmentID: "staging", Notification: n})
	expectScopedSSEEvent(t, dev, false)
	n.EnvironmentID = "default"
	b.routeMessage(&SSEMessage{Type: "notification", Notification: n})
	expectScopedSSEEvent(t, legacy, true)
	expectScopedSSEEvent(t, dev, false)
}
