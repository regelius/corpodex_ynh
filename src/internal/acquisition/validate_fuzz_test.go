package acquisition

import (
	"net/netip"
	"net/url"
	"testing"
)

func FuzzValidateURL(f *testing.F) {
	for _, s := range []string{"http://127.0.0.1/", "http://[::ffff:127.0.0.1]/", "https://[fe80::1%25eth0]/", "https://corpodex.example.org/", "https://example.org:443/job", "http://user:pass@example.org/", "file:///etc/passwd", "https://example.org:9999/", "https://sub.corpodex.example.org/"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 8192 {
			t.Skip()
		}
		u, e := url.Parse(s)
		if e != nil || Validate(u, "corpodex.example.org") != nil {
			return
		}
		if u.User != nil || u.Opaque != "" || (u.Scheme != "https" && u.Scheme != "http") {
			t.Fatal("unsafe URL accepted")
		}
		if a, e := netip.ParseAddr(u.Hostname()); e == nil && !PublicIP(a) {
			t.Fatal("unsafe IP accepted")
		}
	})
}
