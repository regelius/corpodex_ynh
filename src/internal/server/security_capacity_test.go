package server

import (
	"context"
	"corpodex/internal/auth"
	"corpodex/internal/store"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFactorConsumptionAndCapacity(t *testing.T) {
	db, e := store.Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.DB.Close()
	const password = "Recette-Only-Password!"
	if e = InitOwner(context.Background(), db, "owner", password); e != nil {
		t.Fatal(e)
	}
	s, e := New(db, "https://corpodex.example.org", "")
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	secret := auth.NewSecret()
	code, _ := auth.Code(secret, now.Unix()/30)
	recovery := auth.RecoveryCodes()[0]
	if _, e = db.DB.Exec("INSERT INTO meta VALUES('totp_secret',?),('totp_last','-1')", secret); e != nil {
		t.Fatal(e)
	}
	if _, e = db.DB.Exec("INSERT INTO recovery_codes VALUES(?)", auth.RecoveryDigest(recovery)); e != nil {
		t.Fatal(e)
	}
	prior := &http.Cookie{Name: "corpodex_session", Value: auth.Random(32)}
	key := auth.Digest(prior.Value)
	s.sessions[key] = &session{CSRF: "csrf", ID: "session1", Created: now, Last: now}
	for i := 1; i < 32; i++ {
		s.sessions[auth.Random(32)] = &session{Created: now, Last: now}
	}
	login := func(c *http.Cookie, factor string, want int) *http.Cookie {
		t.Helper()
		b, _ := json.Marshal(store.Obj{"username": "owner", "password": password, "code": factor})
		r := httptest.NewRequest("POST", s.Origin+"/api/v1/login", strings.NewReader(string(b)))
		r.Header.Set("Origin", s.Origin)
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("want %d got %d: %s", want, w.Code, w.Body.String())
		}
		if want == 200 {
			return w.Result().Cookies()[0]
		}
		return nil
	}
	factorState := func() (string, int) {
		t.Helper()
		var last string
		var n int
		if e := db.DB.QueryRow("SELECT value FROM meta WHERE key='totp_last'").Scan(&last); e != nil {
			t.Fatal(e)
		}
		if e := db.DB.QueryRow("SELECT count(*) FROM recovery_codes").Scan(&n); e != nil {
			t.Fatal(e)
		}
		return last, n
	}
	login(nil, code, 429)
	login(nil, recovery, 429)
	if last, n := factorState(); last != "-1" || n != 1 {
		t.Fatalf("factor consumed at ceiling: %s %d", last, n)
	}
	login(prior, "wrong", 401)
	if s.sessions[key] == nil || len(s.sessions) != 32 {
		t.Fatal("failed replacement erased live session")
	}
	fresh := login(prior, code, 200)
	if len(s.sessions) != 32 || s.sessions[key] != nil {
		t.Fatal("replacement not atomic in session map")
	}
	freshKey := auth.Digest(fresh.Value)
	if _, e = db.DB.Exec(`CREATE TRIGGER test_disable_failure BEFORE DELETE ON meta WHEN old.key='totp_secret' BEGIN SELECT RAISE(ABORT,'fixture failure'); END`); e != nil {
		t.Fatal(e)
	}
	disable := func(want int) {
		t.Helper()
		b, _ := json.Marshal(store.Obj{"password": password, "code": recovery})
		r := httptest.NewRequest("POST", s.Origin+"/api/v1/security/totp/disable", strings.NewReader(string(b)))
		r.Header.Set("Origin", s.Origin)
		r.Header.Set("X-CSRF-Token", s.sessions[freshKey].CSRF)
		r.AddCookie(fresh)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("disable: want %d got %d: %s", want, w.Code, w.Body.String())
		}
	}
	disable(400)
	if _, n := factorState(); n != 1 {
		t.Fatal("failed transaction consumed recovery code")
	}
	if _, e = db.DB.Exec(`DROP TRIGGER test_disable_failure`); e != nil {
		t.Fatal(e)
	}
	disable(200)
	if len(s.sessions) != 1 {
		t.Fatal("other sessions not revoked")
	}
	if v, e := s.totpSecret(); e != nil || v != "" {
		t.Fatal("TOTP not disabled")
	}
}
