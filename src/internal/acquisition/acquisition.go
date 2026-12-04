// Package acquisition retrieves a public job page without trusting URL, DNS,
// redirects, remote HTML, or system proxy settings. No page scripts execute.
package acquisition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var ErrBlocked = errors.New("destination interdite")
var blocked = []netip.Prefix{}

func init() {
	for _, p := range []string{"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4", "::/96", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20", "fc00::/7", "fe80::/10", "ff00::/8"} {
		blocked = append(blocked, netip.MustParsePrefix(p))
	}
}
func PublicIP(a netip.Addr) bool {
	if !a.IsValid() || a.Zone() != "" {
		return false
	}
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	if a.Is6() && !netip.MustParsePrefix("2000::/3").Contains(a) {
		return false
	}
	for _, p := range blocked {
		if p.Contains(a) {
			return false
		}
	}
	return true
}
func hostname(h string) string { return strings.ToLower(strings.TrimSuffix(h, ".")) }
func Validate(u *url.URL, own string) error {
	if u == nil || u.Opaque != "" || u.User != nil || u.Hostname() == "" || len(u.String()) > 4096 || (u.Scheme != "https" && u.Scheme != "http") {
		return ErrBlocked
	}
	h := hostname(u.Hostname())
	own = hostname(own)
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") || strings.HasSuffix(h, ".home.arpa") || strings.ContainsAny(h, "%\\ \t\r\n") || h == own || (own != "" && strings.HasSuffix(h, "."+own)) {
		return ErrBlocked
	}
	if p := u.Port(); p != "" && ((u.Scheme == "https" && p != "443") || (u.Scheme == "http" && p != "80")) {
		return ErrBlocked
	}
	if a, e := netip.ParseAddr(h); e == nil {
		if !PublicIP(a) {
			return ErrBlocked
		}
	} else if !strings.Contains(h, ".") {
		return ErrBlocked
	}
	return nil
}

// All answers must be eligible. Dial by IP so the validation and connection
// cannot perform separate DNS resolutions (the TLS hostname remains original).
func safeAddresses(ctx context.Context, h string, denied map[netip.Addr]bool) ([]netip.Addr, error) {
	a, e := net.DefaultResolver.LookupNetIP(ctx, "ip", h)
	if e != nil || len(a) == 0 {
		return nil, errors.New("résolution indisponible")
	}
	for _, ip := range a {
		if !PublicIP(ip) || denied[ip.Unmap()] {
			return nil, ErrBlocked
		}
	}
	return a, nil
}
func Fetch(ctx context.Context, raw, own string) (map[string]string, error) {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || Validate(u, own) != nil {
		return nil, ErrBlocked
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	denied := map[netip.Addr]bool{}
	addresses, e := net.InterfaceAddrs()
	if e != nil {
		return nil, errors.New("contrôle réseau indisponible")
	}
	for _, a := range addresses {
		if p, e := netip.ParsePrefix(a.String()); e == nil {
			denied[p.Addr().Unmap()] = true
		}
	}
	// Resolve the configured server name too, to avoid fetching its public IP.
	if own != "" {
		if a, e := net.DefaultResolver.LookupNetIP(ctx, "ip", own); e == nil {
			for _, ip := range a {
				denied[ip.Unmap()] = true
			}
		} else {
			return nil, errors.New("résolution du serveur indisponible")
		}
	}
	d := net.Dialer{Timeout: 4 * time.Second}
	tr := &http.Transport{Proxy: nil, DisableKeepAlives: true, DisableCompression: true, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 6 * time.Second, MaxResponseHeaderBytes: 32768, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		h, p, e := net.SplitHostPort(addr)
		if e != nil {
			return nil, ErrBlocked
		}
		if p != "80" && p != "443" {
			return nil, ErrBlocked
		}
		ips, e := safeAddresses(ctx, h, denied)
		if e != nil {
			return nil, e
		}
		for _, ip := range ips {
			c, e := d.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), p))
			if e == nil {
				return c, nil
			}
		}
		return nil, errors.New("connexion impossible")
	}}
	defer tr.CloseIdleConnections()
	client := http.Client{Transport: tr, Timeout: 12 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 4 || Validate(r.URL, own) != nil || via[len(via)-1].URL.Scheme == "https" && r.URL.Scheme != "https" {
			return ErrBlocked
		}
		return nil
	}}
	req, e := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if e != nil {
		return nil, ErrBlocked
	}
	req.Header.Set("User-Agent", "Corpodex/0.1 (manual job acquisition)")
	req.Header.Set("Accept", "text/html, application/xhtml+xml")
	req.Header.Set("Accept-Encoding", "identity")
	resp, e := client.Do(req)
	if e != nil {
		if errors.Is(e, ErrBlocked) {
			return nil, ErrBlocked
		}
		return nil, errors.New("récupération impossible ; utiliser le collage")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("page indisponible (HTTP %d) ; utiliser le collage", resp.StatusCode)
	}
	typ, _, e := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if e != nil || (typ != "text/html" && typ != "application/xhtml+xml") {
		return nil, errors.New("page HTML requise")
	}
	if resp.ContentLength > 2<<20 || resp.Header.Get("Content-Encoding") != "" && resp.Header.Get("Content-Encoding") != "identity" {
		return nil, errors.New("réponse non prise en charge")
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, (2<<20)+1))
	if e != nil || len(b) > 2<<20 {
		return nil, errors.New("réponse trop volumineuse")
	}
	out, e := Extract(string(b))
	if e != nil {
		return nil, e
	}
	out["url"] = resp.Request.URL.String()
	out["source"] = resp.Request.URL.Hostname()
	return out, nil
}

var scripts = regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script\s*>`)
var ldtype = regexp.MustCompile(`(?i)\btype\s*=\s*(?:"application/ld\+json"|'application/ld\+json'|application/ld\+json(?:\s|$))`)
var blocks = regexp.MustCompile(`(?is)<(?:script|style)\b[^>]*>.*?</(?:script|style)\s*>`)
var breaks = regexp.MustCompile(`(?i)</?(?:br|p|div|li|h[1-6]|tr)\b[^>]*>`)
var tags = regexp.MustCompile(`(?s)<[^>]*>`)

func plain(v string) string {
	v = blocks.ReplaceAllString(v, "")
	v = breaks.ReplaceAllString(v, "\n")
	v = html.UnescapeString(tags.ReplaceAllString(v, ""))
	out := []string{}
	for _, line := range strings.Split(v, "\n") {
		if s := strings.TrimSpace(line); s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, "\n")
}
func str(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	}
	return ""
}
func obj(v any) map[string]any { x, _ := v.(map[string]any); return x }
func date(v any) string {
	s := str(v)
	if len(s) < 10 {
		return ""
	}
	s = s[:10]
	if _, e := time.Parse("2006-01-02", s); e != nil {
		return ""
	}
	return s
}
func isJob(v any) bool {
	if s, ok := v.(string); ok {
		return s == "JobPosting" || s == "https://schema.org/JobPosting" || s == "http://schema.org/JobPosting"
	}
	if a, ok := v.([]any); ok {
		for _, x := range a {
			if isJob(x) {
				return true
			}
		}
	}
	return false
}
func find(v any, depth int) map[string]any {
	if depth > 24 {
		return nil
	}
	switch x := v.(type) {
	case map[string]any:
		if isJob(x["@type"]) {
			return x
		}
		for _, v := range x {
			if o := find(v, depth+1); o != nil {
				return o
			}
		}
	case []any:
		for _, v := range x {
			if o := find(v, depth+1); o != nil {
				return o
			}
		}
	}
	return nil
}
func Extract(page string) (map[string]string, error) {
	if len(page) > 2<<20 {
		return nil, errors.New("contenu trop volumineux")
	}
	for _, m := range scripts.FindAllStringSubmatch(page, 64) {
		if !ldtype.MatchString(m[1]) {
			continue
		}
		d := json.NewDecoder(strings.NewReader(m[2]))
		d.UseNumber()
		var root any
		if d.Decode(&root) != nil {
			continue
		}
		o := find(root, 0)
		if o == nil {
			continue
		}
		title, desc := plain(str(o["title"])), plain(str(o["description"]))
		if title == "" || desc == "" || len(title) > 4096 || len(desc) > 1_000_000 {
			continue
		}
		out := map[string]string{"title": title, "text": desc, "date": date(o["datePosted"]), "deadline": date(o["validThrough"]), "companyHint": plain(str(obj(o["hiringOrganization"])["name"])), "ref": str(obj(o["identifier"])["value"]), "contract": str(o["employmentType"])}
		if a, ok := o["employmentType"].([]any); ok {
			b := []string{}
			for _, x := range a {
				b = append(b, str(x))
			}
			out["contract"] = strings.Join(b, ", ")
		}
		loc := o["jobLocation"]
		if a, ok := loc.([]any); ok && len(a) > 0 {
			loc = a[0]
		}
		address := obj(obj(loc)["address"])
		out["location"] = strings.Trim(strings.Join([]string{str(address["addressLocality"]), str(address["addressRegion"]), str(address["addressCountry"])}, " "), " ")
		if str(o["jobLocationType"]) == "TELECOMMUTE" {
			out["remote"] = "Télétravail"
		}
		sal := obj(o["baseSalary"])
		v := obj(sal["value"])
		out["currency"] = str(sal["currency"])
		out["salaryMin"] = str(v["minValue"])
		out["salaryMax"] = str(v["maxValue"])
		out["salary"] = str(v["value"])
		out["salaryPeriod"] = str(v["unitText"])
		return out, nil
	}
	return nil, errors.New("aucune annonce structurée exploitable ; utiliser le collage")
}
