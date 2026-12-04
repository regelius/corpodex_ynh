package store

import (
	"context"
	"corpodex/internal/driver"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func ValidHash(h string) bool {
	if len(h) != 64 || h != strings.ToLower(h) {
		return false
	}
	_, e := hex.DecodeString(h)
	return e == nil
}
func (s *Store) Blob(h string) (string, error) {
	if !ValidHash(h) {
		return "", errors.New("empreinte invalide")
	}
	return filepath.Join(s.Dir, "documents", h[:2], h), nil
}
func VerifyBlob(path, hash string, size int64) error {
	st, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() || st.Size() != size {
		return errors.New("taille ou type invalide")
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return e
	}
	if hex.EncodeToString(h.Sum(nil)) != hash {
		return errors.New("empreinte incorrecte")
	}
	return nil
}

// Consistent SQL snapshot, then a cancellable scan of immutable blobs. A
// caller serving live writes must discard stale results before protection.
func (s *Store) CheckIntegrity() (Obj, error) {
	report, hashes, issues, e := integritySnapshot(s.DB)
	if e != nil {
		return nil, e
	}
	return s.checkBlobInventory(context.Background(), report, hashes, issues)
}
func integritySnapshot(q querier) (Obj, map[string]int64, []Obj, error) {
	report, e := databaseIntegrity(q)
	if e != nil {
		return nil, nil, nil, e
	}
	issues := []Obj{}
	hashes := map[string]int64{}
	rows, e := q.Query("SELECT hash,size FROM file_versions UNION SELECT hash,size FROM files")
	if e != nil {
		return nil, nil, nil, e
	}
	for rows.Next() {
		var h string
		var n int64
		if e = rows.Scan(&h, &n); e != nil {
			rows.Close()
			return nil, nil, nil, e
		}
		if old, ok := hashes[h]; ok && old != n {
			issues = append(issues, Obj{"kind": "inconsistent_size", "hash": h})
		}
		hashes[h] = n
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, nil, nil, e
	}
	var missingIndex, extraIndex, brokenFiles, missingTyped, wrongTyped int
	for _, check := range []struct {
		sql string
		out *int
	}{
		{"SELECT count(*) FROM (SELECT id,kind FROM entities EXCEPT SELECT id,kind FROM search_index)", &missingIndex},
		{"SELECT count(*) FROM (SELECT id,kind FROM search_index EXCEPT SELECT id,kind FROM entities)", &extraIndex},
		{"SELECT count(*) FROM files f WHERE NOT EXISTS(SELECT 1 FROM file_versions v WHERE v.id=f.id AND v.rev=f.rev AND v.hash=f.hash AND v.size=f.size AND v.filename=f.filename)", &brokenFiles},
	} {
		if e = q.QueryRow(check.sql).Scan(check.out); e != nil {
			return nil, nil, nil, e
		}
	}
	for _, k := range Kinds {
		var n int
		if e = q.QueryRow("SELECT count(*) FROM entities e WHERE e.kind=? AND NOT EXISTS(SELECT 1 FROM "+quote(k)+" t WHERE t.id=e.id)", k).Scan(&n); e != nil {
			return nil, nil, nil, e
		}
		missingTyped += n
		if e = q.QueryRow("SELECT count(*) FROM "+quote(k)+" t JOIN entities e ON e.id=t.id WHERE e.kind<>?", k).Scan(&n); e != nil {
			return nil, nil, nil, e
		}
		wrongTyped += n
	}
	for key, sql := range map[string]string{"records": "SELECT count(*) FROM entities", "versions": "SELECT count(*) FROM versions", "archived": "SELECT count(*) FROM entities WHERE state='archived'", "trash": "SELECT count(*) FROM entities WHERE state='trash'", "missingCurrentVersions": "SELECT count(*) FROM entities e WHERE NOT EXISTS(SELECT 1 FROM versions v WHERE v.id=e.id AND v.rev=e.rev)"} {
		var n int
		if e = q.QueryRow(sql).Scan(&n); e != nil {
			return nil, nil, nil, e
		}
		report[key] = n
	}
	report["missingIndex"] = missingIndex
	report["extraIndex"] = extraIndex
	report["brokenFileReferences"] = brokenFiles
	report["missingTypedRows"] = missingTyped
	report["wrongTypedRows"] = wrongTyped
	semantic, e := linkSemantics(q)
	if e != nil {
		return nil, nil, nil, e
	}
	report["semanticLinkIssues"] = semantic
	report["critical"] = semantic > 0 || report["sqlite"] != "ok" || report["foreignKeys"] != 0 || missingTyped > 0 || wrongTyped > 0 || brokenFiles > 0
	return report, hashes, issues, nil
}

func (s *Store) checkBlobInventory(ctx context.Context, report Obj, hashes map[string]int64, issues []Obj) (Obj, error) {
	var e error
	for h, n := range hashes {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		p, e := s.Blob(h)
		if e != nil {
			issues = append(issues, Obj{"kind": "invalid_hash", "hash": h})
			continue
		}
		if e = verifyBlobContext(ctx, p, h, n); e != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			kind := "altered_file"
			if errors.Is(e, os.ErrNotExist) {
				kind = "missing_file"
			}
			issues = append(issues, Obj{"kind": kind, "hash": h})
		}
	}
	root := filepath.Join(s.Dir, "documents")
	if _, e = os.Stat(root); e == nil {
		e = filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			h := filepath.Base(p)
			_, ok := hashes[h]
			expected, valid := s.Blob(h)
			if !ok || valid != nil || p != expected || d.Type()&os.ModeSymlink != 0 {
				rel, _ := filepath.Rel(root, p)
				issues = append(issues, Obj{"kind": "orphan_or_invalid_path", "file": rel})
			}
			return nil
		})
		if e != nil {
			return nil, e
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return nil, e
	}
	report["documentIssues"] = issues
	report["checkedBlobs"] = len(hashes)
	return report, nil
}

// A second SQLite connection is read-only and uses a WAL snapshot. Release
// the SQL transaction before hashing files, so it cannot retain WAL pages.
func (s *Store) CheckIntegrityReadOnly(ctx context.Context) (Obj, error) {
	dsn := driver.DSN(filepath.Join(s.Dir, "corpodex.sqlite"))
	if !driver.LocalTest {
		u, e := url.Parse(dsn)
		if e != nil {
			return nil, e
		}
		q := u.Query()
		q.Set("mode", "ro")
		q.Add("_pragma", "query_only(1)")
		u.RawQuery = q.Encode()
		dsn = u.String()
	}
	db, e := sql.Open(driver.Name, dsn)
	if e != nil {
		return nil, e
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, e = db.ExecContext(ctx, "PRAGMA query_only=ON"); e != nil {
		return nil, e
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	report, hashes, issues, e := integritySnapshot(tx)
	if e != nil {
		return nil, e
	}
	if e = tx.Rollback(); e != nil {
		return nil, e
	}
	return s.checkBlobInventory(ctx, report, hashes, issues)
}

type contextBlobReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextBlobReader) Read(p []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	return r.r.Read(p)
}
func verifyBlobContext(ctx context.Context, path, hash string, size int64) error {
	st, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() || st.Size() != size {
		return errors.New("taille ou type invalide")
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, contextBlobReader{ctx, f}); e != nil {
		return e
	}
	if hex.EncodeToString(h.Sum(nil)) != hash {
		return errors.New("empreinte incorrecte")
	}
	return nil
}
