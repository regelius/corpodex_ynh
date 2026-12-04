package server

import (
	"context"
	"corpodex/internal/store"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrivateProxyContract(t *testing.T) {
	db, e := store.Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.DB.Close()
	if e = InitOwner(context.Background(), db, "owner", "Recette-Test-2026-Only!"); e != nil {
		t.Fatal(e)
	}
	s, e := New(db, "https://corpodex.example.org", "/corpodex")
	if e != nil {
		t.Fatal(e)
	}
	invoke := func(method, path, host, origin, csrf, body string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://corpodex.example.org"+path, strings.NewReader(body))
		r.Host = host
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if csrf != "" {
			r.Header.Set("X-CSRF-Token", csrf)
		}
		r.Header.Set("X-Forwarded-Host", "forged.example.org")
		r.Header.Set("YNH_USER", "owner")
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	host := "corpodex.example.org"
	origin := "https://" + host
	assert := func(w *httptest.ResponseRecorder, n int) {
		t.Helper()
		if w.Code != n {
			t.Fatalf("want %d got %d: %s", n, w.Code, w.Body.String())
		}
	}
	assert(invoke("GET", "/corpodex/api/v1/snapshot", host, "", "", "", nil), 401)
	assert(invoke("GET", "/corpodex/api/v1/snapshot", "forged.example.org", "", "", "", nil), 421)
	assert(invoke("GET", "/api/v1/snapshot", host, "", "", "", nil), 404)
	w := invoke("GET", "/corpodex", host, "", "", "", nil)
	assert(w, 303)
	if w.Header().Get("Location") != "/corpodex/" {
		t.Fatal("wrong redirect")
	}
	assert(invoke("GET", "/corpodex/", host, "", "", "", nil), 200)
	login := `{"username":"owner","password":"Recette-Test-2026-Only!"}`
	assert(invoke("POST", "/corpodex/api/v1/login", host, "https://forged.example.org", "", login, nil), 403)
	w = invoke("POST", "/corpodex/api/v1/login", host, origin, "", login, nil)
	assert(w, 200)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("cookie missing")
	}
	c := cookies[0]
	if !c.Secure || !c.HttpOnly || c.Path != "/corpodex/" || c.Domain != "" || c.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie unsafe: %v", c)
	}
	w = invoke("GET", "/corpodex/api/v1/session", host, "", "", "", c)
	assert(w, 200)
	var v map[string]any
	if e = json.Unmarshal(w.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	csrf := v["csrf"].(string)
	if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Strict-Transport-Security") == "" {
		t.Fatal("security headers missing")
	}
	assert(invoke("POST", "/corpodex/api/v1/companies", host, origin, "invalid", `{"name":"Test"}`, c), 403)
	assert(invoke("POST", "/corpodex/api/v1/companies", host, "https://forged.example.org", csrf, `{"name":"Test"}`, c), 403)
	assert(invoke("POST", "/corpodex/api/v1/companies", host, origin, csrf, `{"name":"Test"}`, c), 200)
	assert(invoke("POST", "/corpodex/api/v1/logout", host, origin, csrf, "{}", c), 200)
	assert(invoke("GET", "/corpodex/api/v1/snapshot", host, "", "", "", c), 401)
}
