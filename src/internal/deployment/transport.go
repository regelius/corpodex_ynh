// Package deployment validates the boundary between the development server and
// the private production listener inherited from systemd.
package deployment

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var hostname = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9.-]*[A-Za-z0-9])?$`)
var prefixPath = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)*$`)

func ValidateOrigin(origin, prefix string) error {
	u, e := url.Parse(origin)
	if e != nil || u.Host == "" || u.User != nil || u.Opaque != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || u.Path != "" || (u.Scheme != "http" && u.Scheme != "https") || origin != u.Scheme+"://"+u.Host {
		return errors.New("origine publique invalide")
	}
	host := u.Hostname()
	if host == "" || (net.ParseIP(host) == nil && !hostname.MatchString(host)) {
		return errors.New("nom d'hote invalide")
	}
	if p := u.Port(); p != "" {
		n, e := strconv.Atoi(p)
		if e != nil || n < 1 || n > 65535 {
			return errors.New("port invalide")
		}
	}
	if strings.HasSuffix(u.Host, ":") {
		return errors.New("port vide")
	}
	if prefix != "" && (path.Clean(prefix) != prefix || !prefixPath.MatchString(prefix)) {
		return errors.New("chemin d'installation invalide")
	}
	return nil
}

// Validate does not accept a public TCP listener or plaintext behind a proxy.
// A localtest build can never be exposed via the production transport.
func Validate(local bool, listen, origin, prefix string, activated bool) error {
	if e := ValidateOrigin(origin, prefix); e != nil {
		return e
	}
	if activated {
		if local {
			return errors.New("binaire laboratoire interdit en production")
		}
		if !strings.HasPrefix(origin, "https://") {
			return errors.New("HTTPS obligatoire en production")
		}
		return nil
	}
	h, p, e := net.SplitHostPort(listen)
	if e != nil || net.ParseIP(h) == nil || !net.ParseIP(h).IsLoopback() {
		return errors.New("ecoute limitee au loopback")
	}
	n, e := strconv.Atoi(p)
	if e != nil || n < 1 || n > 65535 {
		return errors.New("port local invalide")
	}
	if origin != "http://"+listen || prefix != "" {
		return errors.New("mode local : origine et chemin imposes")
	}
	return nil
}

// ActivatedListener accepts exactly one Unix stream socket created by systemd.
// Its access control is enforced by SocketUser/SocketGroup/SocketMode in the
// package, not by untrusted X-Forwarded-* headers. No fallback to TCP.
func ActivatedListener() (net.Listener, error) {
	if os.Getenv("LISTEN_PID") != strconv.Itoa(os.Getpid()) || os.Getenv("LISTEN_FDS") != "1" {
		return nil, errors.New("socket systemd absent ou ambigu")
	}
	os.Unsetenv("LISTEN_PID")
	os.Unsetenv("LISTEN_FDS")
	os.Unsetenv("LISTEN_FDNAMES")
	f := os.NewFile(3, "systemd-listener")
	if f == nil {
		return nil, errors.New("descripteur systemd absent")
	}
	defer f.Close()
	l, e := net.FileListener(f)
	if e != nil {
		return nil, fmt.Errorf("socket systemd invalide: %w", e)
	}
	u, ok := l.(*net.UnixListener)
	if !ok || u.Addr().Network() != "unix" {
		l.Close()
		return nil, errors.New("socket Unix stream requis")
	}
	u.SetUnlinkOnClose(false)
	return u, nil
}
