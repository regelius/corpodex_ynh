package server

import (
	"archive/zip"
	"context"
	"corpodex/internal/acquisition"
	"corpodex/internal/auth"
	"corpodex/internal/deployment"
	"corpodex/internal/document"
	"corpodex/internal/portablecrypt"
	"corpodex/internal/store"
	"corpodex/web"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const Version = "0.2.1"

type session struct {
	CSRF, ID, Pending, RestoreWord string
	RestoreUntil                   time.Time
	PurgeWord, PurgeKind, PurgeID  string
	PurgeRev                       int64
	PurgeUntil                     time.Time
	Reauth                         attempt
	Streams                        int
	PendingUntil                   time.Time
	Created, Last                  time.Time
}
type attempt struct {
	N     int
	Until time.Time
}
type Server struct {
	S                *store.Store
	Origin, Prefix   string
	Secure           bool
	mu               sync.Mutex
	loginMu          sync.Mutex
	sessions         map[string]*session
	failures         attempt
	changes          chan struct{}
	writeMu          sync.Mutex
	protected        atomic.Bool
	LocalMail        bool
	streamCount      int
	PDFExtraction    bool
	pdfRenderMu      sync.Mutex
	integrityMu      sync.Mutex
	integrityJob     diagnosticStatus
	dataEpoch        atomic.Uint64
	journalPrunedAt  time.Time
	journalPruneDays int
}

func New(s *store.Store, origin, prefix string) (*Server, error) {
	if e := deployment.ValidateOrigin(origin, prefix); e != nil {
		return nil, e
	}
	u, _ := url.Parse(origin)
	v := &Server{S: s, Origin: origin, Prefix: prefix, Secure: u.Scheme == "https", sessions: map[string]*session{}, changes: make(chan struct{})}
	diag, e := s.CheckIntegrity()
	if e != nil {
		return nil, e
	}
	critical, _ := diag["critical"].(bool)
	v.protected.Store(critical)
	v.integrityJob = diagnosticStatus{State: "complete", Finished: time.Now().UTC(), Report: diag}
	if !critical {
		if e = s.RecoverReminderMail(); e != nil {
			return nil, e
		}
	}
	return v, nil
}
func (s *Server) Notify() {
	s.dataEpoch.Add(1)
	s.mu.Lock()
	close(s.changes)
	s.changes = make(chan struct{})
	s.mu.Unlock()
}
func (s *Server) Change() <-chan struct{} { s.mu.Lock(); defer s.mu.Unlock(); return s.changes }
func js(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if e := json.NewEncoder(w).Encode(v); e != nil {
		log.Print("response failed")
	}
}
func fail(w http.ResponseWriter, c int, m string) { js(w, c, store.Obj{"error": m}) }
func readJSONLimit(w http.ResponseWriter, r *http.Request, limit int64) (store.Obj, error) {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	b, e := io.ReadAll(r.Body)
	if e != nil {
		return nil, errors.New("JSON invalide ou trop volumineux")
	}
	o, e := store.DecodeRequest(b)
	if e != nil {
		return nil, errors.New("JSON invalide")
	}
	return o, nil
}
func readJSON(w http.ResponseWriter, r *http.Request) (store.Obj, error) {
	return readJSONLimit(w, r, 2<<20)
}
func errout(w http.ResponseWriter, e error) {
	if errors.Is(e, store.ErrConflict) {
		fail(w, 409, e.Error())
		return
	}
	if errors.Is(e, store.ErrMissing) || errors.Is(e, sql.ErrNoRows) {
		fail(w, 404, "introuvable")
		return
	}
	var pe *os.PathError
	var le *os.LinkError
	if errors.As(e, &pe) || errors.As(e, &le) {
		log.Print("file operation failed")
		fail(w, 400, "opération fichier refusée")
		return
	}
	m := e.Error()
	if strings.Contains(m, "sqlite") || strings.Contains(m, "SQL logic") || strings.Contains(m, "constraint failed") {
		log.Print("database operation failed")
		m = "opération refusée par la base"
	}
	fail(w, 400, m)
}
func (s *Server) cookie(w http.ResponseWriter, t string, max int) {
	http.SetCookie(w, &http.Cookie{Name: "corpodex_session", Value: t, Path: s.Prefix + "/", HttpOnly: true, Secure: s.Secure, SameSite: http.SameSiteStrictMode, MaxAge: max})
}
func (s *Server) session(r *http.Request, touch bool) (string, *session) {
	c, e := r.Cookie("corpodex_session")
	if e != nil || len(c.Value) != 64 {
		return "", nil
	}
	key := auth.Digest(c.Value)
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.sessions[key]
	if a == nil {
		return "", nil
	}
	if time.Since(a.Last) > 30*time.Minute || time.Since(a.Created) > 12*time.Hour {
		delete(s.sessions, key)
		return "", nil
	}
	if touch {
		a.Last = time.Now()
	}
	b := *a
	return key, &b
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u, _ := url.Parse(s.Origin)
	if r.Host != u.Host {
		fail(w, 421, "hôte non autorisé")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; frame-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if s.Secure {
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
	}
	p := r.URL.Path
	if s.Prefix != "" {
		if p == s.Prefix {
			http.Redirect(w, r, s.Prefix+"/", http.StatusSeeOther)
			return
		}
		if !strings.HasPrefix(p, s.Prefix+"/") {
			http.NotFound(w, r)
			return
		}
		p = strings.TrimPrefix(p, s.Prefix)
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		if r.Header.Get("Origin") != s.Origin {
			fail(w, 403, "origine refusée")
			return
		}
	}
	if p == "/api/v1/login" && r.Method == "POST" {
		// Never let an unauthenticated slow body monopolize the business write lock.
		if !s.loginMu.TryLock() {
			fail(w, 429, "authentification deja en cours")
			return
		}
		defer s.loginMu.Unlock()
		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(time.Now().Add(10 * time.Second))
		o, e := readJSONLimit(w, r, 8192)
		_ = rc.SetReadDeadline(time.Time{})
		if e != nil {
			errout(w, e)
			return
		}
		s.writeMu.Lock()
		defer s.writeMu.Unlock()
		s.login(w, r, o)
		return
	}
	if p == "/style.css" || p == "/login.html" || p == "/login.js" {
		if p == "/login.html" {
			s.loginAsset(w, r)
			return
		}
		s.asset(w, r, p[1:])
		return
	}
	// Background SSE, index refreshes and browser notification polling must not
	// extend an unattended session. Only explicit activity and user writes do.
	key, a := s.session(r, false)
	if p == "/" && r.Method == "GET" {
		if a == nil {
			s.loginAsset(w, r)
		} else {
			if r.URL.Query().Get("legacy") == "1" {
				s.asset(w, r, "index.html")
			} else {
				s.asset(w, r, "repertoire.html")
			}
		}
		return
	}
	if a == nil {
		fail(w, 401, "authentification requise")
		return
	}
	if p == "/app.js" || p == "/repertoire.js" || p == "/repertoire.css" {
		s.asset(w, r, p[1:])
		return
	}
	if !strings.HasPrefix(p, "/api/v1/") {
		http.NotFound(w, r)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("X-CSRF-Token") != a.CSRF {
		s.audit("csrf_refused")
		fail(w, 403, "CSRF refusé")
		return
	}
	p = strings.TrimPrefix(p, "/api/v1/")
	if r.Method != "GET" && r.Method != "HEAD" {
		s.writeMu.Lock()
		defer s.writeMu.Unlock()
		if p != "integrity/run" {
			s.dataEpoch.Add(1)
		}
		key, a = s.session(r, p != "preferences" && p != "draft")
		if a == nil {
			fail(w, 401, "session expirée")
			return
		}
	}
	if s.protected.Load() && r.Method != "GET" && r.Method != "HEAD" && p != "logout" && p != "sessions/revoke" && p != "integrity/run" {
		fail(w, 503, "mode de protection : écritures suspendues")
		return
	}
	if s.security(w, r, p, key, a) {
		return
	}
	if s.reportRoutes(w, r, p) {
		return
	}
	if s.relationRoutes(w, r, p) {
		return
	}
	switch p {
	case "repertoire/tags":
		if r.Method == "GET" {
			s.writeMu.Lock()
			defer s.writeMu.Unlock()
			o, e := s.S.RepertoireTags()
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "repertoire/offer", "repertoire/apply", "repertoire/status", "repertoire/exchange", "repertoire/recruiter":
		if r.Method == "POST" {
			o, e := readJSON(w, r)
			if e == nil {
				o, e = s.S.Repertoire(strings.TrimPrefix(p, "repertoire/"), o)
			}
			if e != nil {
				errout(w, e)
			} else {
				s.Notify()
				js(w, 200, o)
			}
			return
		}
	case "session/activity":
		if r.Method == "POST" {
			js(w, 200, store.Obj{"ok": true})
			return
		}
	case "session":
		if r.Method == "GET" {
			var owner string
			if e := s.S.DB.QueryRow("SELECT value FROM meta WHERE key='owner'").Scan(&owner); e != nil {
				errout(w, e)
				return
			}
			js(w, 200, store.Obj{"csrf": a.CSRF, "version": Version, "releaseDate": "2026-12-04", "owner": owner, "protected": s.protected.Load(), "pdfExtraction": s.PDFExtraction})
			return
		}
	case "logout":
		if r.Method == "POST" {
			s.mu.Lock()
			delete(s.sessions, key)
			s.mu.Unlock()
			s.cookie(w, "", -1)
			s.audit("logout")
			s.Notify()
			js(w, 200, store.Obj{"ok": true})
			return
		}
	case "stream":
		if r.Method == "GET" {
			s.stream(w, r, key)
			return
		}
	case "storage":
		if r.Method == "GET" {
			s.storageSummary(w)
			return
		}
	case "documents/import":
		if r.Method == "POST" {
			s.importDocument(w, r, "")
			return
		}
	case "snapshot":
		if r.Method == "GET" {
			s.writeMu.Lock()
			defer s.writeMu.Unlock()
			o, e := s.S.Snapshot()
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "notifications/status":
		if r.Method == "GET" {
			o, e := s.S.NoticeStatus(time.Now())
			if e != nil {
				errout(w, e)
			} else {
				o["localMailAvailable"] = s.LocalMail
				js(w, 200, o)
			}
			return
		}
	case "draft":
		if r.Method == "GET" {
			o, e := s.S.Draft(r.URL.Query().Get("key"))
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
		if r.Method == "PATCH" || r.Method == "DELETE" {
			o, e := readJSON(w, r)
			if e == nil {
				o, e = s.S.SaveDraft(r.URL.Query().Get("key"), o, r.Method == "DELETE")
			}
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "catalogs/merge-tags":
		if r.Method == "POST" {
			o, e := readJSON(w, r)
			if e == nil {
				o, e = s.S.MergeTags(o)
			}
			if e != nil {
				errout(w, e)
			} else {
				s.Notify()
				js(w, 200, o)
			}
			return
		}
	case "activity-history":
		if r.Method == "GET" {
			o, e := s.S.ActivityHistory()
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
		if r.Method == "POST" || r.Method == "DELETE" {
			o, e := readJSONLimit(w, r, 8192)
			if e == nil {
				o, e = s.S.ChangeActivity(o, r.Method == "DELETE")
			}
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "preferences":
		if r.Method == "GET" {
			o, e := s.S.Prefs()
			delete(o, "drafts")
			delete(o, "activityHistory")
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
		if r.Method == "PATCH" {
			o, e := readJSON(w, r)
			if e == nil {
				o, e = s.S.SavePrefs(o)
			}
			if e != nil {
				errout(w, e)
			} else {
				s.Notify()
				js(w, 200, o)
			}
			return
		}
	case "acquisition":
		if r.Method == "POST" {
			o, e := readJSON(w, r)
			if e != nil {
				errout(w, e)
				return
			}
			v, e := acquisition.Fetch(r.Context(), store.Text(o, "url"), u.Hostname())
			if e != nil {
				s.audit("acquisition_refused_or_failed")
				errout(w, e)
				return
			}
			js(w, 200, v)
			return
		}
	case "statistics":
		if r.Method == "GET" {
			s.writeMu.Lock()
			defer s.writeMu.Unlock()
			f, e := store.ParseStatFilter(r.URL.Query())
			if e != nil {
				errout(w, e)
				return
			}
			o, e := s.S.Statistics(f)
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "search/advanced":
		if r.Method == "GET" {
			f, e := store.ParseSearchCriteria(r.URL.Query())
			if e != nil {
				errout(w, e)
				return
			}
			o, e := s.S.AdvancedSearch(r.Context(), f)
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "search":
		if r.Method == "GET" {
			o, e := s.S.Search(r.URL.Query().Get("q"))
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "archives/restore":
		if r.Method == "POST" {
			o, e := readJSONLimit(w, r, 128<<10)
			if e != nil {
				errout(w, e)
				return
			}
			n, e := s.S.RestoreArchived(o["records"])
			if e != nil {
				errout(w, e)
				return
			}
			s.Notify()
			js(w, 200, store.Obj{"restored": n})
			return
		}
	case "integrity/status":
		if r.Method == "GET" {
			js(w, 200, s.diagnosticStatus())
			return
		}
	case "integrity/run":
		if r.Method == "POST" {
			if !s.startDiagnostic() {
				fail(w, 409, "diagnostic déjà en cours")
				return
			}
			js(w, 202, s.diagnosticStatus())
			return
		}
	case "journal/query":
		if r.Method == "GET" {
			o, e := s.S.JournalPage(r.URL.Query())
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "integrity":
		if r.Method == "GET" {
			s.writeMu.Lock()
			defer s.writeMu.Unlock()
			s.dataEpoch.Add(1)
			o, e := s.S.CheckIntegrity()
			if e != nil {
				s.protected.Store(true)
				fail(w, 503, "diagnostic impossible : écritures suspendues")
			} else {
				critical, _ := o["critical"].(bool)
				s.protected.Store(critical)
				o["protected"] = critical
				s.integrityMu.Lock()
				if s.integrityJob.State != "running" {
					s.integrityJob = diagnosticStatus{State: "complete", Finished: time.Now().UTC(), Report: o}
				}
				s.integrityMu.Unlock()
				js(w, 200, o)
			}
			return
		}
	case "integrity/rebuild-index":
		if r.Method == "POST" {
			if e := s.S.RebuildIndex(); e != nil {
				errout(w, e)
			} else {
				s.Notify()
				js(w, 200, store.Obj{"ok": true})
			}
			return
		}
	case "journal":
		if r.Method == "GET" {
			o, e := s.S.Journal()
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "reminders":
		if r.Method == "GET" {
			o, e := s.S.Reminders()
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "reminders/action":
		if r.Method == "POST" {
			o, e := readJSON(w, r)
			if e != nil {
				errout(w, e)
				return
			}
			minutes := 0
			if v := store.Rev(store.Obj{"rev": o["minutes"]}); v >= 1 && v <= 10080 {
				minutes = int(v)
			}
			if e = s.S.ReminderAction(store.Text(o, "id"), store.Text(o, "action"), minutes, time.Now()); e != nil {
				errout(w, e)
			} else {
				s.Notify()
				js(w, 200, store.Obj{"ok": true})
			}
			return
		}
	case "notifications":
		if r.Method == "GET" {
			o, e := s.notifications()
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
			return
		}
	case "purge/challenge":
		if r.Method == "POST" {
			o, e := readJSON(w, r)
			if e == nil {
				e = s.S.CanPurge(store.Text(o, "kind"), store.Text(o, "id"), store.Rev(o))
			}
			if e != nil {
				errout(w, e)
				return
			}
			word := strings.ToUpper(auth.Random(4))
			s.mu.Lock()
			if v := s.sessions[key]; v != nil {
				v.PurgeWord = word
				v.PurgeKind = store.Text(o, "kind")
				v.PurgeID = store.Text(o, "id")
				v.PurgeRev = store.Rev(o)
				v.PurgeUntil = time.Now().Add(5 * time.Minute)
			}
			s.mu.Unlock()
			js(w, 200, store.Obj{"word": word})
			return
		}
	case "purge":
		if r.Method == "POST" {
			o, e := readJSON(w, r)
			if e != nil {
				errout(w, e)
				return
			}
			if a.PurgeWord == "" || time.Now().After(a.PurgeUntil) || store.Text(o, "word") != a.PurgeWord || store.Text(o, "kind") != a.PurgeKind || store.Text(o, "id") != a.PurgeID || store.Rev(o) != a.PurgeRev {
				fail(w, 403, "confirmation invalide")
				return
			}
			s.mu.Lock()
			if v := s.sessions[key]; v != nil {
				v.PurgeWord = ""
			}
			s.mu.Unlock()
			out, e := s.S.Purge(a.PurgeKind, a.PurgeID, a.PurgeRev)
			if e != nil {
				errout(w, e)
			} else {
				s.Notify()
				js(w, 200, out)
			}
			return
		}
	case "restore/challenge":
		if r.Method == "POST" {
			var n int
			if e := s.S.DB.QueryRow("SELECT count(*) FROM entities").Scan(&n); e != nil {
				errout(w, e)
				return
			}
			if n != 0 {
				fail(w, 409, "restauration réservée à une instance vide")
				return
			}
			word := strings.ToUpper(auth.Random(4))
			s.mu.Lock()
			if v := s.sessions[key]; v != nil {
				v.RestoreWord = word
				v.RestoreUntil = time.Now().Add(5 * time.Minute)
			}
			s.mu.Unlock()
			js(w, 200, store.Obj{"word": word})
			return
		}
	case "restore":
		if r.Method == "POST" {
			if a.RestoreWord == "" || time.Now().After(a.RestoreUntil) || r.Header.Get("X-Confirmation") != a.RestoreWord {
				fail(w, 403, "confirmation invalide")
				return
			}
			s.mu.Lock()
			if v := s.sessions[key]; v != nil {
				v.RestoreWord = ""
			}
			s.mu.Unlock()
			s.restore(w, r)
			return
		}
	case "export":
		if r.Method == "POST" {
			o, e := readJSON(w, r)
			if e != nil {
				errout(w, e)
				return
			}
			password := store.Text(o, "password")
			if len(password) < 12 || len(password) > 256 {
				fail(w, 400, "mot de passe : 12 à 256 octets")
				return
			}
			s.export(w, r, password)
			return
		}
		if r.Method == "GET" {
			s.writeMu.Lock()
			defer s.writeMu.Unlock()
			s.export(w, r, "")
			return
		}
	}
	parts := strings.Split(p, "/")
	k := parts[0]
	if _, ok := store.Specs[k]; !ok {
		http.NotFound(w, r)
		return
	}
	id := ""
	if len(parts) > 1 {
		id = parts[1]
	}
	if len(parts) == 3 {
		switch parts[2] {
		case "versions":
			if r.Method == "GET" {
				if _, e := s.S.Get(k, id); e != nil {
					errout(w, e)
					return
				}
				o, e := s.S.Versions(id)
				if e != nil {
					errout(w, e)
				} else {
					js(w, 200, o)
				}
				return
			}
		case "state":
			if r.Method == "PATCH" {
				o, e := readJSON(w, r)
				if e == nil {
					e = s.S.State(k, id, store.Text(o, "state"), store.Rev(o))
				}
				if e != nil {
					errout(w, e)
				} else {
					s.Notify()
					js(w, 200, store.Obj{"ok": true})
				}
				return
			}
		case "replace-with-file":
			if k == "docs" && r.Method == "POST" {
				s.importDocument(w, r, id)
				return
			}
		case "restore-file-version":
			if k == "docs" && r.Method == "POST" {
				o, e := readJSON(w, r)
				if e == nil {
					o, e = s.S.RestoreFileVersion(id, store.Rev(o), store.Rev(store.Obj{"rev": o["fileRev"]}))
				}
				if e != nil {
					errout(w, e)
				} else {
					s.Notify()
					js(w, 200, o)
				}
				return
			}
		case "office-preview":
			if k == "docs" && r.Method == "GET" {
				s.officePreview(w, r, id)
				return
			}
		case "pdf-page":
			if k == "docs" && r.Method == "GET" {
				s.pdfPage(w, r, id)
				return
			}
		case "preview":
			if k == "docs" && r.Method == "GET" {
				s.previewDocument(w, r, id)
				return
			}
		case "file":
			if k == "docs" {
				if r.Method == "POST" {
					s.upload(w, r, id)
					return
				}
				if r.Method == "GET" {
					s.download(w, r, id)
					return
				}
			}
		}
		http.NotFound(w, r)
		return
	}
	if len(parts) > 2 {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case "GET":
		if id == "" {
			o, e := s.S.List(k)
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
		} else {
			o, e := s.S.Get(k, id)
			if e != nil {
				errout(w, e)
			} else {
				js(w, 200, o)
			}
		}
	case "POST", "PATCH":
		if (r.Method == "POST") != (id == "") {
			fail(w, 405, "méthode refusée")
			return
		}
		o, e := readJSON(w, r)
		if e == nil {
			o, e = s.S.Save(k, id, o)
		}
		if e != nil {
			errout(w, e)
		} else {
			s.Notify()
			js(w, 200, o)
		}
	default:
		fail(w, 405, "méthode refusée")
	}
}

// The public login page exposes only a fixed language choice, not private
// profile content. Language is server-owned and remains consistent on devices.
func (s *Server) loginAsset(w http.ResponseWriter, r *http.Request) {
	name := "login.html"
	if p, e := s.S.Prefs(); e == nil && store.Text(p, "language") == "en" {
		name = "login-en.html"
	}
	s.asset(w, r, name)
}
func (s *Server) asset(w http.ResponseWriter, r *http.Request, n string) {
	if r.Method != "GET" && r.Method != "HEAD" {
		fail(w, 405, "méthode refusée")
		return
	}
	b, e := web.Files.ReadFile(n)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(n)))
	w.Write(b)
}
func (s *Server) login(w http.ResponseWriter, r *http.Request, o store.Obj) {
	if !s.allowAttempt() {
		fail(w, 429, "trop de tentatives, réessayer ultérieurement")
		return
	}
	var e error
	var name, hash string
	if e = s.S.DB.QueryRow("SELECT value FROM meta WHERE key='owner'").Scan(&name); e != nil {
		fail(w, 503, "compte non initialisé")
		return
	}
	if e = s.S.DB.QueryRow("SELECT value FROM meta WHERE key='password'").Scan(&hash); e != nil {
		fail(w, 503, "compte non initialisé")
		return
	}
	ok := auth.Verify(store.Text(o, "password"), hash)
	if !ok || store.Text(o, "username") != name {
		s.audit("login_failed")
		fail(w, 401, "identifiants incorrects")
		return
	}
	secret, e := s.totpSecret()
	if e != nil {
		fail(w, 503, "configuration indisponible")
		return
	}
	// loginMu and writeMu serialize all session creation and security writes.
	// GET requests can only expire sessions; no new slot can be occupied
	// between this capacity check and the commit of the factor.
	priorKey := ""
	if prior, e := r.Cookie("corpodex_session"); e == nil && len(prior.Value) == 64 {
		priorKey = auth.Digest(prior.Value)
	}
	s.mu.Lock()
	for k, x := range s.sessions {
		if time.Since(x.Created) > 12*time.Hour || time.Since(x.Last) > 30*time.Minute {
			delete(s.sessions, k)
		}
	}
	full := len(s.sessions) >= 32 && s.sessions[priorKey] == nil
	s.mu.Unlock()
	if full {
		fail(w, 429, "trop de sessions")
		return
	}
	token := auth.Random(32)
	a := &session{CSRF: auth.Random(32), ID: auth.Random(16), Created: time.Now(), Last: time.Now()}
	if secret != "" && (s.protected.Load() || !s.secondFactor(secret, store.Text(o, "code"))) {
		s.audit("second_factor_failed")
		js(w, 401, store.Obj{"error": "Second facteur requis ou incorrect", "totpRequired": true})
		return
	}
	s.mu.Lock()
	s.failures = attempt{}
	delete(s.sessions, priorKey)
	s.sessions[auth.Digest(token)] = a
	s.mu.Unlock()
	s.cookie(w, token, 0)
	s.audit("login")
	js(w, 200, store.Obj{"ok": true})
}
func (s *Server) stream(w http.ResponseWriter, r *http.Request, key string) {
	_, ok := w.(http.Flusher)
	if !ok {
		fail(w, 500, "flux indisponible")
		return
	}
	s.mu.Lock()
	v := s.sessions[key]
	if v == nil || v.Streams >= 3 || s.streamCount >= 64 {
		s.mu.Unlock()
		fail(w, 429, "trop de flux")
		return
	}
	v.Streams++
	s.streamCount++
	var ch <-chan struct{} = s.changes
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.streamCount--
		if v := s.sessions[key]; v != nil {
			v.Streams--
		}
		s.mu.Unlock()
	}()
	rc := http.NewResponseController(w)
	write := func(message string) bool {
		_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
		_, e := fmt.Fprint(w, message)
		if e != nil {
			return false
		}
		if rc.Flush() != nil {
			return false
		}
		_ = rc.SetWriteDeadline(time.Time{})
		return r.Context().Err() == nil
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)
	if !write("event: ready\ndata: {}\n\n") {
		return
	}
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			if k, a := s.session(r, false); k != key || a == nil {
				return
			}
			if !write(": keepalive\n\n") {
				return
			}
		case <-ch:
			ch = s.Change()
			if k, a := s.session(r, false); k != key || a == nil {
				return
			}
			if !write("event: change\ndata: {}\n\n") {
				return
			}
		}
	}
}
func validHash(h string) bool {
	if len(h) != 64 {
		return false
	}
	_, e := hex.DecodeString(h)
	return e == nil && h == strings.ToLower(h)
}
func (s *Server) blob(h string) string { return filepath.Join(s.S.Dir, "documents", h[:2], h) }
func (s *Server) upload(w http.ResponseWriter, r *http.Request, id string) {
	o, e := s.S.Get("docs", id)
	if e != nil || store.Text(o, "state") == "trash" {
		fail(w, 404, "document introuvable")
		return
	}
	rv, e := strconv.ParseInt(r.Header.Get("X-Revision"), 10, 64)
	if e != nil || rv != store.Rev(o) {
		fail(w, 409, "conflit de révision")
		return
	}
	limit, e := s.S.DocumentLimit()
	if e != nil {
		errout(w, e)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	rawName, _ := url.PathUnescape(r.Header.Get("X-Filename"))
	name := filepath.Base(strings.ReplaceAll(rawName, "\\", "/"))
	if name == "" || name == "." || name == ".." || len(name) > 255 || strings.ContainsAny(name, "\x00\r\n") {
		fail(w, 400, "nom de fichier invalide")
		return
	}
	dir := filepath.Join(s.S.Dir, "staging")
	if e = os.MkdirAll(dir, 0700); e != nil {
		errout(w, e)
		return
	}
	f, e := os.CreateTemp(dir, "upload-")
	if e != nil {
		errout(w, e)
		return
	}
	defer os.Remove(f.Name())
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), r.Body)
	if e == nil {
		e = f.Sync()
	}
	f.Close()
	if e != nil || n == 0 {
		fail(w, 400, "fichier vide ou trop volumineux")
		return
	}
	if e = document.Validate(f.Name(), name); e != nil {
		s.audit("document_rejected")
		errout(w, e)
		return
	}
	digest := hex.EncodeToString(h.Sum(nil))
	created, e := s.publishDocumentBlob(f.Name(), digest, n)
	committed := false
	defer func() {
		if created && !committed {
			s.discardUnreferencedBlob(digest)
		}
	}()
	if e != nil {
		errout(w, e)
		return
	}
	tx, e := s.S.DB.Begin()
	if e != nil {
		errout(w, e)
		return
	}
	defer tx.Rollback()
	var fr int64
	if e = tx.QueryRow("SELECT COALESCE(max(rev),0)+1 FROM file_versions WHERE id=?", id).Scan(&fr); e != nil {
		errout(w, e)
		return
	}
	if _, e = tx.Exec("INSERT INTO file_versions VALUES(?,?,?,?,?)", id, fr, digest, name, n); e == nil {
		_, e = tx.Exec("INSERT INTO files VALUES(?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET rev=excluded.rev,hash=excluded.hash,filename=excluded.filename,size=excluded.size", id, fr, digest, name, n)
	}
	if e == nil {
		_, e = tx.Exec("UPDATE entities SET rev=rev+1,updated=? WHERE id=?", store.Now(), id)
	}
	if e == nil {
		e = store.RecordVersionTx(tx, "docs", id)
	}
	if e == nil {
		_, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", store.Now(), "file_version", id, "")
	}
	if e == nil {
		e = tx.Commit()
	}
	if e != nil {
		errout(w, e)
		return
	}
	committed = true
	s.Notify()
	js(w, 200, store.Obj{"hash": digest, "filename": name, "size": n, "fileRev": fr})
}
func (s *Server) download(w http.ResponseWriter, r *http.Request, id string) {
	o, e := s.S.Get("docs", id)
	if e != nil {
		errout(w, e)
		return
	}
	h := store.Text(o, "hash")
	name := store.Text(o, "filename")
	var size int64
	if e = s.S.DB.QueryRow("SELECT size FROM files WHERE id=?", id).Scan(&size); e != nil {
		fail(w, 404, "fichier absent")
		return
	}
	if v := r.URL.Query().Get("version"); v != "" {
		rv, e := strconv.Atoi(v)
		if e != nil {
			fail(w, 400, "version invalide")
			return
		}
		if e = s.S.DB.QueryRow("SELECT hash,filename,size FROM file_versions WHERE id=? AND rev=?", id, rv).Scan(&h, &name, &size); e != nil {
			errout(w, e)
			return
		}
	}
	if !validHash(h) {
		fail(w, 404, "fichier absent")
		return
	}
	if e = store.VerifyBlob(s.blob(h), h, size); e != nil {
		fail(w, 409, "fichier absent ou altéré")
		return
	}
	f, e := os.Open(s.blob(h))
	if e != nil {
		fail(w, 404, "fichier absent")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	if r.URL.Query().Get("image") == "1" {
		typ := map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp"}[strings.ToLower(filepath.Ext(name))]
		if typ == "" {
			fail(w, 400, "aperçu image non pris en charge")
			return
		}
		w.Header().Set("Content-Type", typ)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": name}))
	}
	info, e := f.Stat()
	if e != nil {
		fail(w, 500, "fichier inaccessible")
		return
	}
	http.ServeContent(w, r, name, info.ModTime(), f)
}
func (s *Server) notifications() ([]store.Obj, error) {
	a, e := s.S.List("tasks")
	if e != nil {
		return nil, e
	}
	out := []store.Obj{}
	today := time.Now().Format("2006-01-02")
	for _, o := range a {
		if store.Text(o, "state") == "active" && store.Text(o, "status") != "Terminée" && store.Text(o, "status") != "Annulée" && store.Text(o, "date") != "" && store.Text(o, "date") <= today {
			out = append(out, o)
		}
	}
	return out, nil
}
func (s *Server) export(w http.ResponseWriter, r *http.Request, password string) {
	snap, e := s.S.Snapshot()
	if e != nil {
		errout(w, e)
		return
	}
	prefs, e := s.S.Prefs()
	if e != nil {
		errout(w, e)
		return
	}
	vers := map[string][]store.Obj{}
	for kind, a := range snap {
		for _, o := range a {
			id := store.Text(o, "id")
			v, e := s.S.Versions(id)
			if e != nil {
				errout(w, e)
				return
			}
			// Older versions of Corpodex sometimes lacked the current
			// snapshot after a document upload. Reconstruct only the present
			// revision, from authoritative current data; never invent prior history.
			found := false
			for _, historical := range v {
				if store.Rev(historical) == store.Rev(o) {
					if !store.SameCurrentRecord(kind, o, historical) {
						fail(w, 409, "version courante divergente")
						return
					}
					found = true
					break
				}
			}
			if !found {
				v = append([]store.Obj{o}, v...)
			}
			vers[id] = v
		}
	}
	rows, e := s.S.DB.Query("SELECT id,rev,hash,filename,size FROM file_versions ORDER BY id,rev")
	if e != nil {
		errout(w, e)
		return
	}
	files := []store.Obj{}
	hashes := map[string]int64{}
	for rows.Next() {
		var id, h, n string
		var rv, z int64
		if e = rows.Scan(&id, &rv, &h, &n, &z); e != nil {
			rows.Close()
			errout(w, e)
			return
		}
		files = append(files, store.Obj{"id": id, "rev": rv, "hash": h, "filename": n, "size": z})
		if old, ok := hashes[h]; ok && old != z {
			rows.Close()
			fail(w, 409, "tailles documentaires incohérentes")
			return
		}
		hashes[h] = z
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		errout(w, e)
		return
	}
	f, e := os.CreateTemp(s.S.Dir, "export-")
	if e != nil {
		errout(w, e)
		return
	}
	defer os.Remove(f.Name())
	defer f.Close()
	z := zip.NewWriter(f)
	manifest := map[string]string{}
	write := func(n string, rd io.Reader) error {
		p, e := z.Create(n)
		if e != nil {
			return e
		}
		h := sha256.New()
		_, e = io.Copy(io.MultiWriter(p, h), rd)
		manifest[n] = hex.EncodeToString(h.Sum(nil))
		return e
	}
	notices, e := s.S.AllReminders()
	if e != nil {
		errout(w, e)
		return
	}
	ext, e := s.S.Relations()
	if e != nil {
		errout(w, e)
		return
	}
	payload := store.Obj{"format": 6, "records": snap, "versions": vers, "preferences": prefs, "files": files, "reminders": notices, "relations": ext}
	b, e := json.MarshalIndent(payload, "", "  ")
	if e != nil {
		errout(w, e)
		return
	}
	if len(b) > 64<<20 || len(hashes) > 49998 {
		fail(w, 413, "limite de portabilité du laboratoire dépassée")
		return
	}
	total := int64(len(b))
	for h, size := range hashes {
		if !validHash(h) {
			fail(w, 409, "empreinte invalide")
			return
		}
		st, e := os.Stat(s.blob(h))
		if e != nil || !st.Mode().IsRegular() || st.Size() != size {
			fail(w, 409, "document absent ou taille incorrecte")
			return
		}
		total += st.Size()
		if total > 510<<20 {
			fail(w, 413, "limite de portabilité dépassée")
			return
		}
	}
	if e = write("data.json", strings.NewReader(string(b))); e != nil {
		errout(w, e)
		return
	}
	for h := range hashes {
		if !validHash(h) {
			fail(w, 400, "empreinte invalide")
			return
		}
		p, e := os.Open(s.blob(h))
		if e != nil {
			errout(w, e)
			return
		}
		e = write("documents/"+h, p)
		p.Close()
		if e != nil || manifest["documents/"+h] != h {
			fail(w, 409, "intégrité documentaire invalide")
			return
		}
	}
	b, _ = json.MarshalIndent(manifest, "", "  ")
	if e = write("manifest.json", strings.NewReader(string(b))); e == nil {
		e = z.Close()
	}
	if e != nil {
		errout(w, e)
		return
	}
	if st, e := f.Stat(); e != nil || st.Size() > store.MaxArchive {
		fail(w, 413, "archive trop volumineuse pour cette version")
		return
	}
	if _, e = f.Seek(0, 0); e != nil {
		fail(w, 500, "archive inaccessible")
		return
	}
	if password != "" {
		enc, e := os.CreateTemp(s.S.Dir, "encrypted-")
		if e != nil {
			errout(w, e)
			return
		}
		defer os.Remove(enc.Name())
		defer enc.Close()
		if e = portablecrypt.Encrypt(f, enc, password); e != nil {
			errout(w, e)
			return
		}
		if _, e = enc.Seek(0, 0); e != nil {
			fail(w, 500, "archive inaccessible")
			return
		}
		s.audit("encrypted_export")
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="Corpodex_portabilite.cdx"`)
		io.Copy(w, enc)
		return
	}
	s.audit("portability_export")
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="Corpodex_portabilite.zip"`)
	io.Copy(w, f)
}
func InitOwner(ctx context.Context, s *store.Store, name, password string) error {
	return InitOwnerLanguage(ctx, s, name, password, "")
}

func InitOwnerLanguage(ctx context.Context, s *store.Store, name, password, language string) error {
	if language != "" && language != "fr" && language != "en" {
		return errors.New("langue invalide")
	}
	if len(name) < 1 || len(name) > 128 || strings.TrimSpace(name) != name {
		return errors.New("identifiant invalide")
	}
	h, e := auth.Hash(password)
	if e != nil {
		return e
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.Exec("INSERT INTO meta VALUES('owner',?)", name); e != nil {
		return errors.New("compte déjà initialisé")
	}
	if _, e = tx.Exec("INSERT INTO meta VALUES('password',?)", h); e != nil {
		return e
	}
	if language != "" {
		var raw string
		if e = tx.QueryRow("SELECT body FROM prefs WHERE id=1").Scan(&raw); e != nil {
			return e
		}
		var p store.Obj
		if e = json.Unmarshal([]byte(raw), &p); e != nil || p == nil {
			return errors.New("profil invalide")
		}
		p["language"] = language
		b, e := json.Marshal(p)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE prefs SET body=?,rev=rev+1 WHERE id=1", string(b)); e != nil {
			return e
		}
	}
	return tx.Commit()
}
