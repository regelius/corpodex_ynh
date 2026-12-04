package store

// Optional private histories. The two histories are independent of one another
// and of the desktop revision, like drafts. They are never populated by polling.
import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

const historyLimit = 50

func validateActivityHistory(o Obj) error {
	for _, k := range []string{"historySearch", "historyRecords"} {
		if v, ok := o[k]; ok {
			if _, ok := v.(bool); !ok {
				return errors.New("préférence historique invalide")
			}
		}
	}
	if raw, ok := o["activityHistory"]; ok {
		m, ok := raw.(map[string]any)
		if !ok || len(m) > 2 {
			return errors.New("historique invalide")
		}
		for k, v := range m {
			a, ok := v.([]any)
			if !ok || len(a) > historyLimit || (k != "search" && k != "records") {
				return errors.New("historique invalide")
			}
			for _, row := range a {
				r, ok := row.(map[string]any)
				if !ok || !hasTime(Text(r, "at")) {
					return errors.New("historique invalide")
				}
				if k == "search" {
					if len(r) != 2 || !validHistoryQuery(Text(r, "query")) {
						return errors.New("historique invalide")
					}
				} else {
					if _, ok := Specs[Text(r, "kind")]; !ok || len(r) != 3 || !uuidPattern.MatchString(Text(r, "id")) {
						return errors.New("historique invalide")
					}
				}
			}
		}
	}
	return nil
}
func validHistoryQuery(q string) bool {
	return strings.TrimSpace(q) == q && q != "" && len(q) <= 500 && utf8.ValidString(q) && !strings.ContainsAny(q, "\x00\r\n")
}
func activityMap(o Obj) map[string]any {
	if m, ok := o["activityHistory"].(map[string]any); ok {
		return m
	}
	return map[string]any{}
}
func (s *Store) ActivityHistory() (Obj, error) {
	p, e := s.Prefs()
	if e != nil {
		return nil, e
	}
	m := activityMap(p)
	out := Obj{"search": []any{}, "records": []any{}, "historySearch": p["historySearch"] == true, "historyRecords": p["historyRecords"] == true}
	for _, k := range []string{"search", "records"} {
		if a, ok := m[k].([]any); ok {
			out[k] = a
		}
	}
	return out, nil
}
func (s *Store) ChangeActivity(o Obj, clear bool) (Obj, error) {
	k := Text(o, "history")
	if k != "search" && k != "records" {
		return nil, errors.New("historique inconnu")
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	p, r, e := profileTx(tx)
	if e != nil {
		return nil, e
	}
	m := activityMap(p)
	if clear {
		delete(m, k)
	} else {
		enabled := "historySearch"
		if k == "records" {
			enabled = "historyRecords"
		}
		if p[enabled] != true {
			return Obj{"ok": true, "recorded": false}, nil
		}
		entry := Obj{"at": Now()}
		var match func(Obj) bool
		if k == "search" {
			q := Text(o, "query")
			if !validHistoryQuery(q) {
				return nil, errors.New("recherche invalide")
			}
			entry["query"] = q
			match = func(x Obj) bool { return Text(x, "query") == q }
		} else {
			kind, id := Text(o, "kind"), Text(o, "id")
			v, e := read(tx, kind, id)
			if e != nil {
				return nil, e
			}
			if Text(v, "state") == "trash" {
				return nil, errors.New("fiche en corbeille")
			}
			entry["kind"] = kind
			entry["id"] = id
			match = func(x Obj) bool { return Text(x, "kind") == kind && Text(x, "id") == id }
		}
		a, _ := m[k].([]any)
		next := []any{entry}
		for _, v := range a {
			if row, ok := v.(map[string]any); ok && !match(row) && len(next) < historyLimit {
				next = append(next, row)
			}
		}
		m[k] = next
	}
	p["activityHistory"] = m
	b, e := json.Marshal(p)
	if e != nil || len(b) > 500000 {
		return nil, errors.New("espace profil saturé")
	}
	if _, e = tx.Exec("UPDATE prefs SET body=? WHERE id=1 AND rev=?", string(b), r); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return Obj{"ok": true, "recorded": !clear}, nil
}

// Remove the exact record from the optional private history in the same SQL
// transaction as a definitive deletion; do not touch the independent searches.
func forgetActivityTx(tx *sql.Tx, kind, id string) error {
	p, r, e := profileTx(tx)
	if e != nil {
		return e
	}
	m := activityMap(p)
	a, ok := m["records"].([]any)
	if !ok {
		return nil
	}
	next := []any{}
	for _, v := range a {
		row, ok := v.(map[string]any)
		if !ok || Text(row, "kind") != kind || Text(row, "id") != id {
			next = append(next, v)
		}
	}
	if len(next) == len(a) {
		return nil
	}
	m["records"] = next
	p["activityHistory"] = m
	b, e := json.Marshal(p)
	if e != nil {
		return e
	}
	_, e = tx.Exec("UPDATE prefs SET body=? WHERE id=1 AND rev=?", string(b), r)
	return e
}
