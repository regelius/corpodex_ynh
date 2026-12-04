package store

import (
	"database/sql"
	"encoding/json"
)

// RecordVersionTx refreshes the version history and search index in the same
// transaction as a metadata, file, state or relationship change.
func RecordVersionTx(tx *sql.Tx, k, id string) error {
	out, e := read(tx, k, id)
	if e != nil {
		return e
	}
	b, e := json.Marshal(out)
	if e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO versions VALUES(?,?,?,?)", id, Rev(out), Text(out, "updated"), string(b)); e != nil {
		return e
	}
	if _, e = tx.Exec("DELETE FROM search_index WHERE id=?", id); e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO search_index VALUES(?,?,?)", id, k, string(b))
	return e
}
func (s *Store) RebuildIndex() error {
	tx, e := s.DB.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	r, e := tx.Query("SELECT id,kind FROM entities")
	if e != nil {
		return e
	}
	pairs := [][2]string{}
	for r.Next() {
		var p [2]string
		if e = r.Scan(&p[0], &p[1]); e != nil {
			r.Close()
			return e
		}
		pairs = append(pairs, p)
	}
	e = r.Err()
	r.Close()
	if e != nil {
		return e
	}
	if _, e = tx.Exec("DELETE FROM document_search"); e != nil {
		return e
	}
	if _, e = tx.Exec("DELETE FROM document_text"); e != nil {
		return e
	}
	if _, e = tx.Exec("DELETE FROM search_index"); e != nil {
		return e
	}
	for _, p := range pairs {
		o, e := read(tx, p[1], p[0])
		if e != nil {
			return e
		}
		b, e := json.Marshal(o)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO search_index VALUES(?,?,?)", p[0], p[1], string(b)); e != nil {
			return e
		}
	}
	if e = rebuildAdvancedSearch(tx); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), "rebuild_index", "", ""); e != nil {
		return e
	}
	return tx.Commit()
}
