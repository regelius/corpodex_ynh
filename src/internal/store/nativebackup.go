package store

// Native backups are for the server administrator. Unlike portability archives,
// they include the password hash, TOTP configuration, recovery codes and journal.
// The CLI holds the same exclusive instance lock as the service. They are never
// exposed through HTTP and never include transient sessions or staging files.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const nativeManifestName = "native-manifest.json"

type nativeEntry struct {
	Size int64  `json:"size"`
	Hash string `json:"sha256"`
}
type nativeManifest struct {
	Format  int                    `json:"format"`
	Created string                 `json:"created"`
	Files   map[string]nativeEntry `json:"files"`
}

func backupRelOK(rel string) bool {
	if rel == "corpodex.sqlite" {
		return true
	}
	p := strings.Split(rel, "/")
	if len(p) == 3 && p[0] == "documents" {
		return ValidHash(p[2]) && p[1] == p[2][:2]
	}
	// The current version has no personal asset store yet. Do not silently drop
	// an unknown persistent directory when this feature is implemented later.
	return false
}
func syncDir(p string) error {
	f, e := os.Open(p)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}
func digestFile(p string) (nativeEntry, error) {
	st, e := os.Lstat(p)
	if e != nil {
		return nativeEntry{}, e
	}
	if !st.Mode().IsRegular() {
		return nativeEntry{}, errors.New("fichier non regulier")
	}
	f, e := os.Open(p)
	if e != nil {
		return nativeEntry{}, e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, f)
	if e != nil {
		return nativeEntry{}, e
	}
	if n != st.Size() {
		return nativeEntry{}, errors.New("taille modifiee")
	}
	return nativeEntry{n, hex.EncodeToString(h.Sum(nil))}, nil
}
func copyNativeFile(src, dst string, expected *nativeEntry) (nativeEntry, error) {
	st, e := os.Lstat(src)
	if e != nil {
		return nativeEntry{}, e
	}
	if !st.Mode().IsRegular() {
		return nativeEntry{}, errors.New("fichier non regulier")
	}
	if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
		return nativeEntry{}, e
	}
	f, e := os.Open(src)
	if e != nil {
		return nativeEntry{}, e
	}
	defer f.Close()
	out, e := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return nativeEntry{}, e
	}
	defer out.Close()
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(out, h), f)
	if e != nil {
		return nativeEntry{}, e
	}
	v := nativeEntry{n, hex.EncodeToString(h.Sum(nil))}
	if n != st.Size() || (expected != nil && *expected != v) {
		return nativeEntry{}, errors.New("integrite de copie invalide")
	}
	if e = out.Sync(); e != nil {
		return nativeEntry{}, e
	}
	if e = out.Close(); e != nil {
		return nativeEntry{}, e
	}
	return v, syncDir(filepath.Dir(dst))
}
func nativeStage(dest string) (string, string, error) {
	dest, e := filepath.Abs(dest)
	if e != nil {
		return "", "", e
	}
	if _, e = os.Lstat(dest); !errors.Is(e, os.ErrNotExist) {
		return "", "", errors.New("destination doit etre nouvelle")
	}
	parent := filepath.Dir(dest)
	st, e := os.Lstat(parent)
	if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return "", "", errors.New("repertoire parent invalide")
	}
	tmp, e := os.MkdirTemp(parent, ".cdx-native-")
	return dest, tmp, e
}
func ensureOutside(source, dest string) error {
	a, e := filepath.Abs(source)
	if e != nil {
		return e
	}
	a, e = filepath.EvalSymlinks(a)
	if e != nil {
		return e
	}
	b, e := filepath.Abs(dest)
	if e != nil {
		return e
	}
	p, e := filepath.EvalSymlinks(filepath.Dir(b))
	if e != nil {
		return e
	}
	b = filepath.Join(p, filepath.Base(b))
	rel, e := filepath.Rel(a, b)
	if e != nil {
		return e
	}
	if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return errors.New("destination dans la source interdite")
	}
	return nil
}
func commitNative(tmp, dest string) error {
	// A new directory is required. Never overwrite an existing instance. The
	// parent is administrator-controlled; the service is stopped during restore.
	if _, e := os.Lstat(dest); !errors.Is(e, os.ErrNotExist) {
		return errors.New("destination apparue pendant operation")
	}
	if e := syncDir(tmp); e != nil {
		return e
	}
	if e := os.Rename(tmp, dest); e != nil {
		return e
	}
	return syncDir(filepath.Dir(dest))
}
func (s *Store) NativeBackup(destination string) error {
	if e := ensureOutside(s.Dir, destination); e != nil {
		return e
	}
	// Require a coherent source. No backup is labelled safe if a referenced blob
	// is missing/altered or a business constraint fails.
	diag, e := s.CheckIntegrity()
	if e != nil {
		return e
	}
	issues, ok := diag["documentIssues"].([]Obj)
	if !ok || len(issues) > 0 || diag["critical"] == true {
		return errors.New("integrite source invalide ; sauvegarde refusee")
	}
	var n int
	if e = s.DB.QueryRow("SELECT count(*) FROM meta WHERE key IN ('owner','password')").Scan(&n); e != nil || n != 2 {
		return errors.New("compte proprietaire absent")
	}
	if entries, e := os.ReadDir(s.Dir); e != nil {
		return e
	} else {
		for _, d := range entries {
			if d.IsDir() && d.Name() != "documents" && d.Name() != "staging" {
				return fmt.Errorf("repertoire de donnees non classe : %s", d.Name())
			}
		}
	}
	dest, tmp, e := nativeStage(destination)
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	m := nativeManifest{Format: 1, Created: Now(), Files: map[string]nativeEntry{}}
	dbpath := filepath.Join(tmp, "corpodex.sqlite")
	if _, e = s.DB.Exec("VACUUM INTO ?", dbpath); e != nil {
		return e
	}
	if e = os.Chmod(dbpath, 0600); e != nil {
		return e
	}
	f, e := os.OpenFile(dbpath, os.O_RDWR, 0)
	if e != nil {
		return e
	}
	e = f.Sync()
	f.Close()
	if e != nil {
		return e
	}
	entry, e := digestFile(dbpath)
	if e != nil {
		return e
	}
	m.Files["corpodex.sqlite"] = entry
	root := filepath.Join(s.Dir, "documents")
	if _, e = os.Lstat(root); e == nil {
		e = filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			rel, e := filepath.Rel(s.Dir, p)
			if e != nil {
				return e
			}
			rel = filepath.ToSlash(rel)
			if !backupRelOK(rel) {
				return errors.New("chemin documentaire inattendu")
			}
			entry, e := copyNativeFile(p, filepath.Join(tmp, filepath.FromSlash(rel)), nil)
			if e != nil {
				return e
			}
			if entry.Hash != filepath.Base(rel) {
				return errors.New("document altere pendant sauvegarde")
			}
			m.Files[rel] = entry
			return nil
		})
		if e != nil {
			return e
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return e
	}
	b, e := json.MarshalIndent(m, "", "  ")
	if e != nil {
		return e
	}
	mf, e := os.OpenFile(filepath.Join(tmp, nativeManifestName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	if _, e = mf.Write(b); e == nil {
		e = mf.Sync()
	}
	ce := mf.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = VerifyNativeBackup(tmp); e != nil {
		return e
	}
	return commitNative(tmp, dest)
}
func readNativeManifest(dir string) (nativeManifest, error) {
	m := nativeManifest{}
	st, e := os.Lstat(dir)
	if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return m, errors.New("source de sauvegarde invalide")
	}
	p := filepath.Join(dir, nativeManifestName)
	st, e = os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 32<<20 {
		return m, errors.New("manifeste invalide")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return m, e
	}
	if e = strictJSON(b, &m); e != nil {
		return m, e
	}
	if m.Format != 1 || !hasTime(m.Created) || len(m.Files) == 0 {
		return m, errors.New("version de sauvegarde invalide")
	}
	if _, ok := m.Files["corpodex.sqlite"]; !ok {
		return m, errors.New("base absente")
	}
	for k, v := range m.Files {
		if !backupRelOK(k) || !ValidHash(v.Hash) || v.Size < 0 || (strings.HasPrefix(k, "documents/") && v.Hash != filepath.Base(k)) {
			return m, errors.New("entree de sauvegarde invalide")
		}
	}
	return m, nil
}
func VerifyNativeBackup(dir string) error {
	m, e := readNativeManifest(dir)
	if e != nil {
		return e
	}
	seen := map[string]bool{}
	e = filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		rel, e := filepath.Rel(dir, p)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if rel == nativeManifestName {
			return nil
		}
		v, ok := m.Files[rel]
		if !ok {
			return errors.New("fichier non declare")
		}
		if seen[rel] {
			return errors.New("fichier duplique")
		}
		got, e := digestFile(p)
		if e != nil || got != v {
			return fmt.Errorf("empreinte de sauvegarde invalide : %s", rel)
		}
		seen[rel] = true
		return nil
	})
	if e != nil {
		return e
	}
	if len(seen) != len(m.Files) {
		return errors.New("fichier de sauvegarde manquant")
	}
	return nil
}
func RestoreNativeBackup(source, destination string) error {
	if e := ensureOutside(source, destination); e != nil {
		return e
	}
	if e := VerifyNativeBackup(source); e != nil {
		return e
	}
	m, e := readNativeManifest(source)
	if e != nil {
		return e
	}
	dest, tmp, e := nativeStage(destination)
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	for k, v := range m.Files {
		if _, e = copyNativeFile(filepath.Join(source, filepath.FromSlash(k)), filepath.Join(tmp, filepath.FromSlash(k)), &v); e != nil {
			return e
		}
	}
	// Open only the staged copy: an incompatible schema, bad SQL or missing
	// reference never replaces the existing instance or modifies the backup.
	s, e := Open(tmp)
	if e != nil {
		return e
	}
	diag, e := s.CheckIntegrity()
	var n int
	ownerErr := s.DB.QueryRow("SELECT count(*) FROM meta WHERE key IN ('owner','password')").Scan(&n)
	ce := s.DB.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	issues, ok := diag["documentIssues"].([]Obj)
	if ownerErr != nil || n != 2 || diag["critical"] == true || !ok || len(issues) > 0 {
		return errors.New("restauration techniquement incoherente")
	}
	return commitNative(tmp, dest)
}
