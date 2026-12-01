package sse

import (
	"bufio"
	"bytes"
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// Block the initial connected frame so a notification can be queued while
// authorized, then hold that frame until the capability has expired.
type gatedSSEWriter struct {
	buffer  bytes.Buffer
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (w *gatedSSEWriter) Write(p []byte) (int, error) {
	w.once.Do(func() { close(w.started); <-w.release })
	return w.buffer.Write(p)
}

func TestSSETransportExpiredPrincipalEmitsNothing(t *testing.T) {
	for _, principal := range []string{"subscriber", "dashboard", "playground"} {
		t.Run(principal, func(t *testing.T) {
			b := NewBroadcaster(nil, zap.NewNop())
			identity := ClientIdentity{AppID: "local-app", Dashboard: principal == "dashboard", Playground: principal == "playground", ExpiresAt: time.Now().Add(-time.Second)}
			var output bytes.Buffer
			b.serveSSE(bufio.NewWriter(&output), "local-user", identity, nil)
			require.Empty(t, output.String(), "expired capabilities must not emit even the connected frame")
			require.Empty(t, b.clients, "closed streams must remove their registered client")
		})
	}
}

func TestSSETransportWithholdsPreviouslyQueuedMessageAfterExpiry(t *testing.T) {
	for _, principal := range []string{"subscriber", "dashboard", "playground"} {
		t.Run(principal, func(t *testing.T) {
			b := NewBroadcaster(nil, zap.NewNop())
			expires := time.Now().Add(time.Second)
			identity := ClientIdentity{AppID: "local-app", Dashboard: principal == "dashboard", Playground: principal == "playground", ExpiresAt: expires}
			writer := &gatedSSEWriter{started: make(chan struct{}), release: make(chan struct{})}
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan struct{})
			var release sync.Once
			unblock := func() { release.Do(func() { close(writer.release) }) }
			go func() { defer close(done); b.serveSSE(bufio.NewWriter(writer), "local-user", identity, ctx.Done()) }()
			t.Cleanup(func() {
				cancel()
				unblock()
				select {
				case <-done:
				case <-time.After(2 * time.Second):
					t.Error("stream cleanup did not finish")
				}
			})
			select {
			case <-writer.started:
			case <-time.After(2 * time.Second):
				t.Fatal("connected frame was not written")
			}
			require.True(t, time.Now().Before(expires), "fixture must enqueue before expiry")
			b.Broadcast("local-user", `{"body":"queued while authorized"}`)
			b.mu.RLock()
			queued := len(b.clients["local-user"][0].Chan)
			b.mu.RUnlock()
			require.Equal(t, 1, queued)
			<-time.After(time.Until(expires) + time.Millisecond)
			unblock()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("expired queued frame did not close the stream")
			}
			require.Contains(t, writer.buffer.String(), "event: connected")
			require.NotContains(t, writer.buffer.String(), "event: notification")
			require.NotContains(t, writer.buffer.String(), "queued while authorized")
			require.Empty(t, b.clients)
		})
	}
}

func TestSSETransportValidLegacyPrincipalStillDelivers(t *testing.T) {
	b := NewBroadcaster(nil, zap.NewNop())
	// A closed queue still yields its buffered message before EOF.
	writer := &gatedSSEWriter{started: make(chan struct{}), release: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	var release sync.Once
	unblock := func() { release.Do(func() { close(writer.release) }) }
	go func() {
		defer close(done)
		b.serveSSE(bufio.NewWriter(writer), "local-user", ClientIdentity{AppID: "local-app"}, ctx.Done())
	}()
	t.Cleanup(func() {
		cancel()
		unblock()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("stream cleanup did not finish")
		}
	})
	select {
	case <-writer.started:
	case <-time.After(2 * time.Second):
		t.Fatal("connected frame was not written")
	}
	b.Broadcast("local-user", `{"body":"owned valid event"}`)
	b.mu.RLock()
	client := b.clients["local-user"][0]
	b.mu.RUnlock()
	b.RemoveClient("local-user", client)
	unblock()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("buffered valid frame did not finish")
	}
	require.True(t, strings.Contains(writer.buffer.String(), "event: notification\ndata: {\"body\":\"owned valid event\"}"))
	require.Empty(t, b.clients)
}
