package server

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestLocalSMTPProtocol(t *testing.T) {
	for _, accept := range []bool{true, false} {
		t.Run(fmt.Sprint(accept), func(t *testing.T) {
			conn, peer := net.Pipe()
			defer conn.Close()
			defer peer.Close()
			_ = peer.SetDeadline(time.Now().Add(4 * time.Second))
			done := make(chan error, 1)
			go func() {
				rd := bufio.NewReader(peer)
				wr := func(s string) error { _, e := fmt.Fprint(peer, s+"\r\n"); return e }
				expect := func(prefix string) error {
					l, e := rd.ReadString('\n')
					if e != nil {
						return e
					}
					if !strings.HasPrefix(l, prefix) {
						return fmt.Errorf("unexpected SMTP command %q", l)
					}
					return nil
				}
				exchange := func() error {
					if e := wr("220 localhost ESMTP"); e != nil {
						return e
					}
					if e := expect("EHLO localhost"); e != nil {
						return e
					}
					if e := wr("250 localhost"); e != nil {
						return e
					}
					if e := expect("MAIL FROM:<corpodex@host.example.test>"); e != nil {
						return e
					}
					if e := wr("250 OK"); e != nil {
						return e
					}
					if e := expect("RCPT TO:<owner@example.test>"); e != nil {
						return e
					}
					if e := wr("250 OK"); e != nil {
						return e
					}
					if e := expect("DATA"); e != nil {
						return e
					}
					if e := wr("354 End with dot"); e != nil {
						return e
					}
					var body strings.Builder
					for {
						l, e := rd.ReadString('\n')
						if e != nil {
							return e
						}
						if l == ".\r\n" {
							break
						}
						body.WriteString(l)
					}
					b := body.String()
					if !strings.Contains(b, "To: owner@example.test\r\n") || !strings.Contains(b, "Un rappel est disponible") || strings.Contains(b, "Bcc:") {
						return fmt.Errorf("invalid message")
					}
					if !accept {
						return wr("554 Rejected")
					}
					if e := wr("250 accepted"); e != nil {
						return e
					}
					if e := expect("QUIT"); e != nil {
						return e
					}
					return wr("221 bye")
				}
				done <- exchange()
			}()
			e := submitReminder(context.Background(), "owner@example.test", "corpodex@host.example.test", func(context.Context) (net.Conn, error) { return conn, nil })
			if (e == nil) != accept {
				t.Fatalf("unexpected result %v", e)
			}
			if e := <-done; e != nil {
				t.Fatal(e)
			}
		})
	}
}
func TestLocalSMTPRejectsHeaderInjection(t *testing.T) {
	for _, s := range []string{"owner@example.test\r\nBcc: other@example.test", "two@example.test,other@example.test", "display <owner@example.test>"} {
		if e := submitReminder(context.Background(), s, "corpodex@host.example.test", func(context.Context) (net.Conn, error) { t.Fatal("dial on invalid address"); return nil, nil }); e == nil {
			t.Fatal("invalid address accepted")
		}
	}
}
