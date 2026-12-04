package server

import (
	"context"
	"corpodex/internal/auth"
	"corpodex/internal/store"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func (s *Server) audit(action string) {
	if s.protected.Load() {
		return
	}
	_, _ = s.S.DB.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", store.Now(), action, "", "security")
}
func (s *Server) checkPassword(p string) bool {
	var h string
	return s.S.DB.QueryRow("SELECT value FROM meta WHERE key='password'").Scan(&h) == nil && auth.Verify(p, h)
}
func (s *Server) totpSecret() (string, error) {
	var secret string
	e := s.S.DB.QueryRow("SELECT value FROM meta WHERE key='totp_secret'").Scan(&secret)
	if errors.Is(e, sql.ErrNoRows) {
		return "", nil
	}
	return secret, e
}

// The caller serializes writes and owns the transaction. Consuming a factor
// must not survive rollback of the operation it authorizes.
func consumeSecondFactor(tx *sql.Tx, secret, code string) bool {
	var lastText string
	if e := tx.QueryRow("SELECT value FROM meta WHERE key='totp_last'").Scan(&lastText); e != nil {
		return false
	}
	last, e := strconv.ParseInt(lastText, 10, 64)
	if e != nil {
		return false
	}
	if step, ok := auth.VerifyTOTP(secret, code, time.Now(), last); ok {
		_, e = tx.Exec("UPDATE meta SET value=? WHERE key='totp_last'", fmt.Sprint(step))
		return e == nil
	}
	if len(code) < 24 || len(code) > 26 {
		return false
	}
	res, e := tx.Exec("DELETE FROM recovery_codes WHERE digest=?", auth.RecoveryDigest(code))
	if e != nil {
		return false
	}
	n, e := res.RowsAffected()
	return e == nil && n == 1
}
func (s *Server) secondFactor(secret, code string) bool {
	tx, e := s.S.DB.Begin()
	if e != nil {
		return false
	}
	defer tx.Rollback()
	return consumeSecondFactor(tx, secret, code) && tx.Commit() == nil
}
func (s *Server) revokeOthers(key string) {
	s.mu.Lock()
	for k := range s.sessions {
		if k != key {
			delete(s.sessions, k)
		}
	}
	s.mu.Unlock()
	s.Notify()
}
func (s *Server) security(w http.ResponseWriter, r *http.Request, p, key string, a *session) bool {
	switch p {
	case "security":
		if r.Method == "GET" {
			secret, e := s.totpSecret()
			if e != nil {
				fail(w, 503, "configuration indisponible")
				return true
			}
			var n int
			_ = s.S.DB.QueryRow("SELECT count(*) FROM recovery_codes").Scan(&n)
			js(w, 200, store.Obj{"totp": secret != "", "recoveryRemaining": n})
			return true
		}
	case "sessions":
		if r.Method == "GET" {
			s.mu.Lock()
			out := []store.Obj{}
			now := time.Now()
			for k, v := range s.sessions {
				if now.Sub(v.Last) > 30*time.Minute || now.Sub(v.Created) > 12*time.Hour {
					delete(s.sessions, k)
					continue
				}
				out = append(out, store.Obj{"id": v.ID, "created": v.Created, "last": v.Last, "current": k == key})
			}
			s.mu.Unlock()
			js(w, 200, out)
			return true
		}
	case "sessions/revoke":
		if r.Method == "POST" {
			o, e := readJSON(w, r)
			if e != nil {
				errout(w, e)
				return true
			}
			id := store.Text(o, "id")
			found := false
			current := false
			s.mu.Lock()
			for k, v := range s.sessions {
				if v.ID == id {
					found = true
					current = k == key
					delete(s.sessions, k)
					break
				}
			}
			s.mu.Unlock()
			if !found {
				fail(w, 404, "session introuvable")
				return true
			}
			if current {
				s.cookie(w, "", -1)
			}
			s.Notify()
			s.audit("session_revoked")
			js(w, 200, store.Obj{"ok": true})
			return true
		}
	case "security/totp/start", "security/totp/confirm", "security/totp/disable":
		if r.Method != "POST" {
			break
		}
		o, e := readJSON(w, r)
		if e != nil {
			errout(w, e)
			return true
		}
		secret, e := s.totpSecret()
		if e != nil {
			fail(w, 503, "configuration indisponible")
			return true
		}
		// Reuse a conservative per-instance throttling window for reauthentication.
		if !s.allowReauth(key) {
			fail(w, 429, "trop de tentatives")
			return true
		}
		if !s.checkPassword(store.Text(o, "password")) {
			s.audit("reauth_failed")
			fail(w, 403, "réauthentification refusée")
			return true
		}
		if p == "security/totp/start" {
			if secret != "" {
				fail(w, 409, "TOTP déjà actif")
				return true
			}
			pending := auth.NewSecret()
			s.mu.Lock()
			if v := s.sessions[key]; v != nil {
				v.Pending = pending
				v.PendingUntil = time.Now().Add(10 * time.Minute)
			}
			s.mu.Unlock()
			var owner string
			if e = s.S.DB.QueryRow("SELECT value FROM meta WHERE key='owner'").Scan(&owner); e != nil {
				fail(w, 503, "configuration indisponible")
				return true
			}
			s.clearReauth(key)
			u := url.URL{Scheme: "otpauth", Host: "totp", Path: "/Corpodex:" + owner}
			q := u.Query()
			q.Set("secret", pending)
			q.Set("issuer", "Corpodex")
			q.Set("algorithm", "SHA1")
			q.Set("digits", "6")
			q.Set("period", "30")
			u.RawQuery = q.Encode()
			js(w, 200, store.Obj{"secret": pending, "uri": u.String()})
			return true
		}
		if p == "security/totp/confirm" {
			if secret != "" || a.Pending == "" || time.Now().After(a.PendingUntil) {
				fail(w, 409, "activation expirée ou déjà effectuée")
				return true
			}
			step, ok := auth.VerifyTOTP(a.Pending, store.Text(o, "code"), time.Now(), -1)
			if !ok {
				fail(w, 403, "code incorrect")
				return true
			}
			codes := auth.RecoveryCodes()
			tx, e := s.S.DB.Begin()
			if e != nil {
				errout(w, e)
				return true
			}
			defer tx.Rollback()
			_, e = tx.Exec("INSERT INTO meta VALUES('totp_secret',?),('totp_last',?)", a.Pending, fmt.Sprint(step))
			if e == nil {
				for _, c := range codes {
					if _, e = tx.Exec("INSERT INTO recovery_codes VALUES(?)", auth.RecoveryDigest(c)); e != nil {
						break
					}
				}
			}
			if e == nil {
				e = tx.Commit()
			}
			if e != nil {
				errout(w, e)
				return true
			}
			s.mu.Lock()
			if v := s.sessions[key]; v != nil {
				v.Pending = ""
			}
			s.mu.Unlock()
			s.revokeOthers(key)
			s.clearReauth(key)
			s.audit("totp_enabled")
			js(w, 200, store.Obj{"codes": codes})
			return true
		}
		if secret == "" {
			fail(w, 403, "second facteur refusé")
			return true
		}
		tx, e := s.S.DB.Begin()
		if e != nil {
			errout(w, e)
			return true
		}
		defer tx.Rollback()
		if !consumeSecondFactor(tx, secret, store.Text(o, "code")) {
			fail(w, 403, "second facteur refusé")
			return true
		}
		_, e = tx.Exec("DELETE FROM meta WHERE key IN ('totp_secret','totp_last')")
		if e == nil {
			_, e = tx.Exec("DELETE FROM recovery_codes")
		}
		if e == nil {
			e = tx.Commit()
		}
		if e != nil {
			errout(w, e)
			return true
		}
		s.clearReauth(key)
		s.revokeOthers(key)
		s.audit("totp_disabled")
		js(w, 200, store.Obj{"ok": true})
		return true
	}
	return false
}
func (s *Server) allowAttempt() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Now().After(s.failures.Until) {
		s.failures = attempt{0, time.Now().Add(5 * time.Minute)}
	}
	if s.failures.N >= 5 {
		return false
	}
	s.failures.N++
	return true
}

// Authenticated reauthentication must not be disabled by anonymous login
// failures, nor may successful reauthentication clear the login throttle.
func (s *Server) allowReauth(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.sessions[key]
	if v == nil {
		return false
	}
	if time.Now().After(v.Reauth.Until) {
		v.Reauth = attempt{0, time.Now().Add(5 * time.Minute)}
	}
	if v.Reauth.N >= 5 {
		return false
	}
	v.Reauth.N++
	return true
}
func (s *Server) clearReauth(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v := s.sessions[key]; v != nil {
		v.Reauth = attempt{}
	}
}

// Offline administrator recovery. The caller must hold the exclusive instance lock.
func ResetOwner(ctx context.Context, s *store.Store, password string, resetMFA bool) error {
	h, e := auth.Hash(password)
	if e != nil {
		return e
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	res, e := tx.Exec("UPDATE meta SET value=? WHERE key='password'", h)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil || n != 1 {
		return errors.New("compte absent")
	}
	if resetMFA {
		if _, e = tx.Exec("DELETE FROM meta WHERE key IN ('totp_secret','totp_last')"); e != nil {
			return e
		}
		if _, e = tx.Exec("DELETE FROM recovery_codes"); e != nil {
			return e
		}
	}
	_, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", store.Now(), "owner_recovery", "", "security")
	if e != nil {
		return e
	}
	return tx.Commit()
}
