package server

import (
	"corpodex/internal/document"
	"corpodex/internal/store"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// A document and its first file (or replacement) are published together.
// This route is called only under ServeHTTP's authenticated write lock.
func (s *Server) importDocument(w http.ResponseWriter, r *http.Request, id string) {
	limit, e := s.S.DocumentLimit()
	if e != nil {
		errout(w, e)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit+(2<<20)+(64<<10))
	reader, e := r.MultipartReader()
	if e != nil {
		fail(w, 400, "formulaire documentaire invalide")
		return
	}
	meta, e := reader.NextPart()
	if e != nil || meta.FormName() != "metadata" || meta.FileName() != "" {
		fail(w, 400, "metadonnees requises")
		return
	}
	b, e := io.ReadAll(io.LimitReader(meta, (2<<20)+1))
	if e != nil || len(b) > 2<<20 {
		fail(w, 400, "metadonnees trop volumineuses")
		return
	}
	meta.Close()
	o, e := store.DecodeRequest(b)
	if e != nil {
		fail(w, 400, "JSON invalide")
		return
	}
	part, e := reader.NextPart()
	if e != nil || part.FormName() != "file" || part.FileName() == "" {
		fail(w, 400, "fichier requis")
		return
	}
	name := filepath.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
	if name == "" || name == "." || name == ".." || len(name) > 255 || strings.ContainsAny(name, "\x00\r\n") {
		fail(w, 400, "nom de fichier invalide")
		return
	}
	stage := filepath.Join(s.S.Dir, "staging")
	if e = os.MkdirAll(stage, 0700); e != nil {
		errout(w, e)
		return
	}
	f, e := os.CreateTemp(stage, "atomic-upload-")
	if e != nil {
		errout(w, e)
		return
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(part, limit+1))
	if e != nil || n == 0 || n > limit {
		fail(w, 400, "fichier vide ou trop volumineux")
		return
	}
	if e = f.Sync(); e != nil {
		errout(w, e)
		return
	}
	if e = f.Close(); e != nil {
		errout(w, e)
		return
	}
	if next, ne := reader.NextPart(); ne != io.EOF || next != nil {
		fail(w, 400, "partie supplementaire interdite")
		return
	}
	if e = document.Validate(f.Name(), name); e != nil {
		s.audit("document_rejected")
		errout(w, e)
		return
	}
	hash := hex.EncodeToString(h.Sum(nil))
	created, e := s.publishDocumentBlob(f.Name(), hash, n)
	committed := false
	defer func() {
		if created && !committed {
			s.discardUnreferencedBlob(hash)
		}
	}()
	if e != nil {
		errout(w, e)
		return
	}
	out, e := s.S.SaveDocument(id, o, store.DocumentFile{Hash: hash, Filename: name, Size: n})
	if e != nil {
		errout(w, e)
		return
	}
	committed = true
	s.Notify()
	js(w, 200, out)
}

// Publish bytes before referencing them in SQLite. Synchronize directory
// entries up to the data directory, including a newly created hash prefix.
// A failed transaction may remove only bytes created by this request and
// only after a successful reference check. An uncertain commit retains bytes.
func (s *Server) publishDocumentBlob(stage, hash string, size int64) (created bool, err error) {
	dest := s.blob(hash)
	parent := filepath.Dir(dest)
	if err = os.MkdirAll(parent, 0700); err != nil {
		return
	}
	if _, err = os.Lstat(dest); errors.Is(err, os.ErrNotExist) {
		if err = os.Rename(stage, dest); err != nil {
			return
		}
		created = true
	} else if err != nil {
		return
	} else if err = store.VerifyBlob(dest, hash, size); err != nil {
		return false, store.ErrConflict
	}
	for _, path := range []string{parent, filepath.Dir(parent), s.S.Dir} {
		d, e := os.Open(path)
		if e != nil {
			return created, e
		}
		e = d.Sync()
		d.Close()
		if e != nil {
			return created, e
		}
	}
	return created, nil
}
func (s *Server) discardUnreferencedBlob(hash string) {
	var refs int
	if s.S.DB.QueryRow("SELECT (SELECT count(*) FROM file_versions WHERE hash=?)+(SELECT count(*) FROM files WHERE hash=?)", hash, hash).Scan(&refs) == nil && refs == 0 {
		_ = os.Remove(s.blob(hash))
	}
}

func (s *Server) storageSummary(w http.ResponseWriter) {
	o, e := s.S.StorageSummary()
	if e != nil {
		errout(w, e)
		return
	}
	var fs syscall.Statfs_t
	if syscall.Statfs(s.S.Dir, &fs) == nil {
		o["availableBytes"] = uint64(fs.Bavail) * uint64(fs.Bsize)
	}
	for _, name := range []string{"corpodex.sqlite", "corpodex.sqlite-wal", "corpodex.sqlite-shm"} {
		if st, e := os.Stat(filepath.Join(s.S.Dir, name)); e == nil {
			o[name] = st.Size()
		}
	}
	js(w, 200, o)
}
