package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
)

// A purge is permitted only after reversible trash and after current AND
// historical references to the entity have been checked. The caller must
// separately authenticate and verify a single-use operation-specific challenge.
func canPurge(tx *sql.Tx, k, id string, rev int64) error {
	o, e := read(tx, k, id)
	if e != nil {
		return e
	}
	if Rev(o) != rev {
		return ErrConflict
	}
	if Text(o, "state") != "trash" {
		return errors.New("placer d'abord dans la corbeille")
	}
	if e = checkMutable(tx, id); e != nil {
		return e
	}
	if k == "events" && Text(o, "automatic") == "true" {
		return errors.New("événement automatique protégé")
	}
	locked, e := dependent(tx, id)
	if e != nil {
		return e
	}
	if locked {
		return errors.New("dépendance historique protégée")
	}
	var n int
	if e = tx.QueryRow(`SELECT count(*) FROM links WHERE target=?`, id).Scan(&n); e != nil {
		return e
	}
	if n != 0 {
		return errors.New("entité encore référencée")
	}
	// Only typed reference paths count; textual notes containing an ID are not a link.
	if e = tx.QueryRow(`SELECT count(*) FROM versions v WHERE v.id<>? AND EXISTS(SELECT 1 FROM json_tree(v.snapshot) j WHERE j.type='text' AND j.atom=? AND (j.fullkey IN ('$.company','$.contact','$.offer','$.app','$.campaign','$.event','$.task','$.previousTask') OR j.path IN ('$.companies','$.contacts','$.campaigns','$.offers','$.apps','$.events','$.tasks')))`, id, id).Scan(&n); e != nil {
		return e
	}
	if n != 0 {
		return errors.New("entité référencée par une version historique")
	}
	// Undo records can contain IDs outside their two participants. Conservatively
	// block removal if they mention this ID, even when the merge is undone.
	if e = tx.QueryRow(`SELECT count(*) FROM merges WHERE instr(body,?)>0`, id).Scan(&n); e != nil {
		return e
	}
	if n != 0 {
		return errors.New("entité référencée par une fusion historique")
	}
	return nil
}
func (s *Store) CanPurge(k, id string, rev int64) error {
	tx, e := s.DB.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	return canPurge(tx, k, id, rev)
}
func (s *Store) Purge(k, id string, rev int64) (Obj, error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = canPurge(tx, k, id, rev); e != nil {
		return nil, e
	}
	rows, e := tx.Query(`SELECT DISTINCT hash FROM file_versions WHERE id=?`, id)
	if e != nil {
		return nil, e
	}
	hashes := []string{}
	for rows.Next() {
		var h string
		if e = rows.Scan(&h); e != nil {
			rows.Close()
			return nil, e
		}
		hashes = append(hashes, h)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	for _, q := range []string{`DELETE FROM search_index WHERE id=?`, `DELETE FROM document_search WHERE id=?`, `DELETE FROM document_text WHERE id=?`, `DELETE FROM entities WHERE id=?`} {
		if _, e = tx.Exec(q, id); e != nil {
			return nil, e
		}
	}
	if e = forgetActivityTx(tx, k, id); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(`INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)`, Now(), "purge", id, k); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	// Files may be deduplicated across records and versions. Do not remove any
	// still referenced blob. A failed unlink is a recoverable orphan, not a DB rollback.
	issues := 0
	for _, h := range hashes {
		var n int
		if e = s.DB.QueryRow(`SELECT count(*) FROM file_versions WHERE hash=?`, h).Scan(&n); e != nil {
			issues++
			continue
		}
		if n != 0 {
			continue
		}
		p, e := s.Blob(h)
		if e != nil {
			issues++
			continue
		}
		if e = os.Remove(p); e != nil && !errors.Is(e, os.ErrNotExist) {
			issues++
		}
	}
	return Obj{"ok": true, "orphanCleanupIssues": issues}, nil
}
func (s *Store) RestoreFileVersion(id string, rev, fileRev int64) (Obj, error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	o, e := read(tx, "docs", id)
	if e != nil {
		return nil, e
	}
	if Rev(o) != rev {
		return nil, ErrConflict
	}
	if Text(o, "state") == "trash" {
		return nil, errors.New("restaurer la fiche d'abord")
	}
	if e = checkMutable(tx, id); e != nil {
		return nil, e
	}
	var hash, name string
	var size, newRev int64
	if e = tx.QueryRow(`SELECT hash,filename,size FROM file_versions WHERE id=? AND rev=?`, id, fileRev).Scan(&hash, &name, &size); e != nil {
		return nil, e
	}
	p, e := s.Blob(hash)
	if e != nil || VerifyBlob(p, hash, size) != nil {
		return nil, errors.New("fichier absent ou altéré")
	}
	if e = tx.QueryRow(`SELECT max(rev)+1 FROM file_versions WHERE id=?`, id).Scan(&newRev); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(`INSERT INTO file_versions VALUES(?,?,?,?,?)`, id, newRev, hash, name, size); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(`UPDATE files SET rev=?,hash=?,filename=?,size=? WHERE id=?`, newRev, hash, name, size, id); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(`UPDATE entities SET rev=rev+1,updated=? WHERE id=?`, Now(), id); e != nil {
		return nil, e
	}
	if e = RecordVersionTx(tx, "docs", id); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(`INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)`, Now(), "restore_file_version", id, fmt.Sprintf("%d -> %d", fileRev, newRev)); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return Obj{"fileRev": newRev, "rev": rev + 1, "hash": hash}, nil
}
