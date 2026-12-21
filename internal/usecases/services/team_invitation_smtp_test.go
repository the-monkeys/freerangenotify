package services

import (
	"bufio"
	"fmt"
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"go.uber.org/zap"
)

func TestTeamInvitationUsesConfiguredRelayWithoutCredentials(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FREERANGE_PROVIDERS_SMTP_HOST", host)
	t.Setenv("FREERANGE_PROVIDERS_SMTP_PORT", port)
	t.Setenv("FREERANGE_PROVIDERS_SMTP_FROM_EMAIL", "team@example.test")
	t.Setenv("FREERANGE_PROVIDERS_SMTP_USERNAME", "")
	t.Setenv("FREERANGE_PROVIDERS_SMTP_PASSWORD", "")
	t.Setenv("FREERANGE_FRONTEND_URL", "http://127.0.0.1:18762")

	captured := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		reader := textproto.NewReader(bufio.NewReader(conn))
		fmt.Fprint(conn, "220 local test relay\r\n")
		for {
			line, err := reader.ReadLine()
			if err != nil {
				return
			}
			switch command, _, _ := strings.Cut(line, " "); command {
			case "EHLO", "HELO", "MAIL", "RCPT":
				fmt.Fprint(conn, "250 OK\r\n")
			case "DATA":
				fmt.Fprint(conn, "354 Send message\r\n")
				message, err := reader.ReadDotBytes()
				if err != nil {
					return
				}
				captured <- string(message)
				fmt.Fprint(conn, "250 Accepted\r\n")
			case "QUIT":
				fmt.Fprint(conn, "221 Goodbye\r\n")
				return
			default:
				fmt.Fprint(conn, "502 Command unavailable\r\n")
			}
		}
	}()

	svc := &teamService{logger: zap.NewNop()}
	if err := svc.sendInvitationEmail("mia.chen@example.test", "Northstar Test Lab", auth.RoleViewer, false); err != nil {
		t.Fatal(err)
	}
	select {
	case mail := <-captured:
		for _, expected := range []string{"To: mia.chen@example.test", "Northstar Test Lab", "http://127.0.0.1:18762/register"} {
			if !strings.Contains(mail, expected) {
				t.Errorf("invitation did not contain %q", expected)
			}
		}
	default:
		t.Fatal("relay did not receive the invitation")
	}
}
