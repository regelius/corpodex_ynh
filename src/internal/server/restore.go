package server

import (
	"corpodex/internal/portablecrypt"
	"corpodex/internal/store"
	"io"
	"net/http"
	"os"
	"strings"
)

func (s *Server) restore(w http.ResponseWriter, r *http.Request) {
	var n int
	if e := s.S.DB.QueryRow("SELECT count(*) FROM entities").Scan(&n); e != nil {
		errout(w, e)
		return
	}
	if n != 0 {
		fail(w, 409, "restauration réservée à une instance vide")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, store.MaxArchive+(1<<20))
	f, e := os.CreateTemp(s.S.Dir, "restore-upload-")
	if e != nil {
		errout(w, e)
		return
	}
	defer os.Remove(f.Name())
	defer f.Close()
	var password string
	var size int64
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		m, e := r.MultipartReader()
		if e != nil {
			fail(w, 400, "formulaire invalide")
			return
		}
		seen := map[string]bool{}
		for {
			p, e := m.NextPart()
			if e == io.EOF {
				break
			}
			if e != nil {
				fail(w, 400, "formulaire invalide")
				return
			}
			name := p.FormName()
			if seen[name] || (name != "password" && name != "archive") {
				p.Close()
				fail(w, 400, "champ invalide")
				return
			}
			seen[name] = true
			if name == "password" {
				b, e := io.ReadAll(io.LimitReader(p, 257))
				if e != nil || len(b) > 256 {
					p.Close()
					fail(w, 400, "mot de passe invalide")
					return
				}
				password = string(b)
			} else {
				size, e = io.Copy(f, io.LimitReader(p, store.MaxArchive+portablecrypt.HeaderSize+17))
				if e != nil || size > store.MaxArchive+portablecrypt.HeaderSize+16 {
					p.Close()
					fail(w, 413, "archive trop volumineuse")
					return
				}
			}
			p.Close()
		}
	} else {
		size, e = io.Copy(f, io.LimitReader(r.Body, store.MaxArchive+1))
		if e != nil || size > store.MaxArchive {
			fail(w, 413, "archive trop volumineuse")
			return
		}
	}
	if size < 1 {
		fail(w, 400, "archive absente")
		return
	}
	if _, e = f.Seek(0, 0); e != nil {
		errout(w, e)
		return
	}
	var magic [8]byte
	_, e = io.ReadFull(f, magic[:])
	if e != nil {
		fail(w, 400, "archive invalide")
		return
	}
	if _, e = f.Seek(0, 0); e != nil {
		errout(w, e)
		return
	}
	path := f.Name()
	if portablecrypt.Encrypted(magic[:]) {
		out, e := os.CreateTemp(s.S.Dir, "restore-decrypted-")
		if e != nil {
			errout(w, e)
			return
		}
		defer os.Remove(out.Name())
		e = portablecrypt.Decrypt(f, out, password)
		ce := out.Close()
		if e != nil || ce != nil {
			s.audit("restore_decryption_failed")
			fail(w, 400, "mot de passe incorrect ou archive altérée")
			return
		}
		path = out.Name()
	}
	count, e := s.S.RestoreArchive(path)
	if e != nil {
		s.audit("restore_rejected")
		errout(w, e)
		return
	}
	s.Notify()
	js(w, 200, store.Obj{"ok": true, "records": count})
}
