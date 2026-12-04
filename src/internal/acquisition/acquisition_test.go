package acquisition

import (
	"net/netip"
	"net/url"
	"testing"
)

func TestDestinations(t *testing.T) {
	for _, x := range []string{"127.0.0.1", "10.2.3.4", "100.64.0.1", "169.254.169.254", "192.168.0.1", "::1", "::ffff:127.0.0.1", "fc00::1", "fe80::1", "64:ff9b::7f00:1", "2002:7f00:1::1", "192.0.2.1", "2001:db8::1"} {
		if PublicIP(netip.MustParseAddr(x)) {
			t.Errorf("allowed %s", x)
		}
	}
	for _, x := range []string{"https://localhost./foo", "file:///etc/passwd", "http://example.org:8080", "https://user@example.org", "http://[::ffff:127.0.0.1]/", "https://example.net/", "https://sub.example.net/", "http://2130706433/"} {
		u, e := url.Parse(x)
		if e == nil && Validate(u, "example.net") == nil {
			t.Errorf("allowed %s", x)
		}
	}
	u, _ := url.Parse("https://example.org/jobs")
	if Validate(u, "example.net") != nil {
		t.Fatal("public refused")
	}
}
func TestExtract(t *testing.T) {
	v, e := Extract(`<script type="application/ld+json">{"@graph":[{"@type":"JobPosting","title":"Analyste","description":"<p>Texte complet &amp; détail</p><script>evil()</script >","hiringOrganization":{"name":"Entreprise"},"datePosted":"2026-12-01T10:00:00Z"}]}</script>`)
	if e == nil && v["title"] != "Analyste" {
		t.Fatal(v)
	}
	v, e = Extract(`<script type="application/ld+json">{"@type":"JobPosting","title":"Analyste","description":"<p>Texte complet &amp; détail</p>","hiringOrganization":{"name":"Entreprise"},"datePosted":"2026-12-01T10:00:00Z","baseSalary":{"currency":"EUR","value":{"minValue":50000,"unitText":"YEAR"}}}</script>`)
	if e != nil || v["text"] != "Texte complet & détail" || v["salaryMin"] != "50000" || v["date"] != "2026-12-01" {
		t.Fatal(v, e)
	}
	if _, e := Extract(`<html>no structured data</html>`); e == nil {
		t.Fatal("expected fallback")
	}
}
