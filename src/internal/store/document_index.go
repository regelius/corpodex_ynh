package store

import (
	"database/sql"
	"errors"
)

var documentSchema = []string{
	`CREATE TABLE IF NOT EXISTS document_text(id TEXT NOT NULL,rev INTEGER NOT NULL,hash TEXT NOT NULL,state TEXT NOT NULL CHECK(state IN ('ready','unsupported','error','limited')),body TEXT NOT NULL,PRIMARY KEY(id,rev),FOREIGN KEY(id,rev) REFERENCES file_versions(id,rev) ON DELETE CASCADE)`,
	`CREATE VIRTUAL TABLE IF NOT EXISTS document_search USING fts5(id UNINDEXED,fileRev UNINDEXED,body,tokenize='unicode61 remove_diacritics 2')`,
}

type Extraction struct {
	ID, Hash, Filename string
	Rev, Size          int64
}

// Derivable queue: all immutable versions without an extraction row. Failed
// extraction is terminal until an explicit rebuild; no tight retry loop.
func (s *Store) NextExtraction() (Extraction, error) {
	var x Extraction
	e := s.DB.QueryRow(`SELECT v.id,v.rev,v.hash,v.filename,v.size FROM file_versions v JOIN entities e ON e.id=v.id WHERE e.state<>'trash' AND NOT EXISTS(SELECT 1 FROM document_text t WHERE t.id=v.id AND t.rev=v.rev AND t.hash=v.hash) ORDER BY v.id,v.rev LIMIT 1`).Scan(&x.ID, &x.Rev, &x.Hash, &x.Filename, &x.Size)
	if errors.Is(e, sql.ErrNoRows) {
		return Extraction{}, nil
	}
	return x, e
}
func (s *Store) SaveExtraction(x Extraction, state, body string) error {
	if state != "ready" && state != "unsupported" && state != "error" && state != "limited" {
		return errors.New("état d'extraction invalide")
	}
	if len(body) > 128<<10 {
		return errors.New("texte extrait trop volumineux")
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var h string
	if e = tx.QueryRow("SELECT hash FROM file_versions WHERE id=? AND rev=?", x.ID, x.Rev).Scan(&h); e != nil {
		return e
	}
	if h != x.Hash {
		return ErrConflict
	}
	if _, e = tx.Exec("INSERT INTO document_text VALUES(?,?,?,?,?) ON CONFLICT(id,rev) DO UPDATE SET hash=excluded.hash,state=excluded.state,body=excluded.body", x.ID, x.Rev, x.Hash, state, body); e != nil {
		return e
	}
	if _, e = tx.Exec("DELETE FROM document_search WHERE id=? AND fileRev=?", x.ID, x.Rev); e != nil {
		return e
	}
	if body != "" && (state == "ready" || state == "limited") {
		if _, e = tx.Exec("INSERT INTO document_search VALUES(?,?,?)", x.ID, x.Rev, body); e != nil {
			return e
		}
	}
	return tx.Commit()
}
func (s *Store) DocumentPreview(id string, rev int64) (Obj, error) {
	var hash, name string
	var size int64
	var state, body sql.NullString
	e := s.DB.QueryRow(`SELECT v.hash,v.filename,v.size,t.state,t.body FROM file_versions v LEFT JOIN document_text t ON t.id=v.id AND t.rev=v.rev AND t.hash=v.hash WHERE v.id=? AND v.rev=?`, id, rev).Scan(&hash, &name, &size, &state, &body)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, ErrMissing
	}
	if e != nil {
		return nil, e
	}
	st := "pending"
	if state.Valid {
		st = state.String
	}
	return Obj{"fileRev": rev, "hash": hash, "filename": name, "size": size, "state": st, "text": body.String}, nil
}
func (s *Store) DocumentSearch(match string) ([]Obj, error) {
	r, e := s.DB.Query(`SELECT d.id,d.fileRev,snippet(document_search,2,'[',']',' … ',20) FROM document_search d JOIN entities e ON e.id=d.id JOIN file_versions v ON v.id=d.id AND v.rev=d.fileRev JOIN document_text t ON t.id=v.id AND t.rev=v.rev AND t.hash=v.hash WHERE document_search MATCH ? AND e.state<>'trash' ORDER BY rank LIMIT 100`, match)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	out := []Obj{}
	for r.Next() {
		var id, sn string
		var rev int64
		if e = r.Scan(&id, &rev, &sn); e != nil {
			return nil, e
		}
		out = append(out, Obj{"id": id, "matchFileRev": rev, "matchSnippet": sn})
	}
	return out, r.Err()
}
