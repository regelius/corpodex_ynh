package server

import (
	"context"
	"corpodex/internal/document"
	"corpodex/internal/store"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Process one bounded, immutable version outside the request and write lock.
// PDF is processed only by the separately qualified, fail-closed worker.
func (s *Server) indexOneDocument() {
	if s.protected.Load() {
		return
	}
	x, e := s.S.NextExtraction()
	if e != nil {
		log.Print("document index queue failed")
		return
	}
	if x.ID == "" {
		return
	}
	state, body := "ready", ""
	path, e := s.S.Blob(x.Hash)
	if e != nil || store.VerifyBlob(path, x.Hash, x.Size) != nil {
		state = "error"
	} else {
		var limited bool
		if strings.EqualFold(filepath.Ext(x.Filename), ".pdf") && s.PDFExtraction {
			if !s.pdfRenderMu.TryLock() {
				return
			}
			body, limited, e = document.ExtractPDF(context.Background(), path, filepath.Join(s.S.Dir, "staging"))
			s.pdfRenderMu.Unlock()
		} else {
			body, limited, e = document.Extract(path, x.Filename)
		}
		if errors.Is(e, document.ErrUnsupported) || errors.Is(e, document.ErrPDFIsolation) {
			state = "unsupported"
			body = ""
		} else if e != nil {
			state = "error"
			body = ""
		} else if limited {
			state = "limited"
		}
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if s.protected.Load() {
		return
	}
	if e = s.S.SaveExtraction(x, state, body); e != nil {
		log.Print("document index write failed")
		return
	}
	s.Notify()
}
func (s *Server) previewDocument(w http.ResponseWriter, r *http.Request, id string) {
	o, e := s.S.Get("docs", id)
	if e != nil {
		errout(w, e)
		return
	}
	var rev int64
	v := r.URL.Query().Get("version")
	if v == "" {
		if e = s.S.DB.QueryRow("SELECT rev FROM files WHERE id=?", id).Scan(&rev); e != nil {
			errout(w, e)
			return
		}
	} else {
		rev, e = strconv.ParseInt(v, 10, 64)
		if e != nil || rev <= 0 {
			fail(w, 400, "version invalide")
			return
		}
	}
	p, e := s.S.DocumentPreview(id, rev)
	if e != nil {
		errout(w, e)
		return
	}
	p["title"] = store.Text(o, "name")
	p["image"] = false
	p["pdfVisual"] = s.PDFExtraction && strings.EqualFold(filepath.Ext(store.Text(p, "filename")), ".pdf")
	switch strings.ToLower(filepath.Ext(store.Text(p, "filename"))) {
	case ".docx", ".xlsx", ".pptx":
		p["officeVisual"] = true
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		p["image"] = true
	}
	js(w, 200, p)
}

// Render a single immutable version; no untrusted URL or filename is accepted.
// A single in-flight render bounds memory and parser CPU. No rendered image is
// retained on disk or in a browser cache. Recheck authentication before output.
func (s *Server) pdfPage(w http.ResponseWriter, r *http.Request, id string) {
	if !s.PDFExtraction {
		fail(w, 503, "isolation PDF indisponible")
		return
	}
	page, e := strconv.Atoi(r.URL.Query().Get("page"))
	if e != nil || page < 1 || page > 10000 {
		fail(w, 400, "page invalide")
		return
	}
	rev, e := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if e != nil || rev < 1 {
		fail(w, 400, "version invalide")
		return
	}
	if !s.pdfRenderMu.TryLock() {
		fail(w, 429, "rendu PDF deja en cours")
		return
	}
	defer s.pdfRenderMu.Unlock()
	p, e := s.S.DocumentPreview(id, rev)
	if e != nil {
		errout(w, e)
		return
	}
	if !strings.EqualFold(filepath.Ext(store.Text(p, "filename")), ".pdf") {
		fail(w, 400, "PDF requis")
		return
	}
	h := store.Text(p, "hash")
	path, e := s.S.Blob(h)
	if e != nil {
		errout(w, e)
		return
	}
	size, ok := p["size"].(int64)
	if !ok || store.VerifyBlob(path, h, size) != nil {
		fail(w, 409, "fichier absent ou altere")
		return
	}
	raw, e := document.RenderPDFPage(r.Context(), path, filepath.Join(s.S.Dir, "staging"), page)
	if e != nil {
		if errors.Is(e, document.ErrPDFIsolation) {
			fail(w, 503, "isolation PDF indisponible")
		} else {
			fail(w, 422, "page indisponible ou PDF invalide")
		}
		return
	}
	if _, a := s.session(r, false); a == nil {
		fail(w, 401, "session expiree")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", "inline")
	w.Write(raw)
}

// Like PDF, the structural preview never returns an active file. Serialize
// expensive parsers and check the owner session again before sending data.
func (s *Server) officePreview(w http.ResponseWriter, r *http.Request, id string) {
	rev, e := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if e != nil || rev < 1 {
		fail(w, 400, "version invalide")
		return
	}
	if !s.pdfRenderMu.TryLock() {
		fail(w, 429, "rendu documentaire deja en cours")
		return
	}
	defer s.pdfRenderMu.Unlock()
	p, e := s.S.DocumentPreview(id, rev)
	if e != nil {
		errout(w, e)
		return
	}
	h := store.Text(p, "hash")
	f, e := s.S.Blob(h)
	if e != nil {
		errout(w, e)
		return
	}
	size, ok := p["size"].(int64)
	if !ok || store.VerifyBlob(f, h, size) != nil {
		fail(w, 409, "fichier absent ou altere")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	o, e := document.OfficePreview(ctx, f, store.Text(p, "filename"))
	if e != nil {
		fail(w, 422, "apercu Office indisponible")
		return
	}
	if _, a := s.session(r, false); a == nil {
		fail(w, 401, "session expiree")
		return
	}
	js(w, 200, o)
}
