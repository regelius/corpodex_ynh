package server

import (
	"context"
	"corpodex/internal/store"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/url"
	"strings"
	"time"
)

// The deployment transport is the local MTA's SMTP listener, not a setgid
// sendmail/postdrop subprocess (which conflicts with NoNewPrivileges). The
// only permitted production endpoint is the IPv4 loopback on port 25. No
// professional content or credentials leave the process. The application
// additionally requires the owner's opt-in before reserving any reminder.
func sendLocalReminder(ctx context.Context, address, origin string) error {
	u, e := url.Parse(origin)
	if e != nil {
		return errors.New("origine invalide")
	}
	return submitReminder(ctx, address, "corpodex@"+u.Hostname(), func(ctx context.Context) (net.Conn, error) {
		d := net.Dialer{Timeout: 3 * time.Second}
		return d.DialContext(ctx, "tcp4", "127.0.0.1:25")
	})
}

// Dial injection is private and used only by the local protocol fixture.
func submitReminder(ctx context.Context, address, sender string, dial func(context.Context) (net.Conn, error)) error {
	if !store.ValidMailAddress(address) || !store.ValidMailAddress(sender) {
		return errors.New("adresse invalide")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	c, e := dial(ctx)
	if e != nil {
		return e
	}
	defer c.Close()
	deadline, _ := ctx.Deadline()
	if e = c.SetDeadline(deadline); e != nil {
		return e
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	client, e := smtp.NewClient(c, "localhost")
	if e != nil {
		return e
	}
	defer client.Close()
	if e = client.Hello("localhost"); e != nil {
		return e
	}
	if e = client.Mail(sender); e != nil {
		return e
	}
	if e = client.Rcpt(address); e != nil {
		return e
	}
	w, e := client.Data()
	if e != nil {
		return e
	}
	msg := fmt.Sprintf("From: Corpodex <%s>\r\nTo: %s\r\nSubject: Corpodex - rappel\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nUn rappel est disponible dans votre espace Corpodex. Connectez-vous pour le consulter.\r\n", sender, address, time.Now().Format(time.RFC1123Z))
	if _, e = strings.NewReader(msg).WriteTo(w); e != nil {
		return e
	}
	if e = w.Close(); e != nil {
		return e
	}
	// The final 250 DATA response is acceptance, even if QUIT is interrupted.
	_ = client.Quit()
	return nil
}
