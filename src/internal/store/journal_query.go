package store

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Technical journal: exact parameters only, bounded keyset pagination. The
// business version history is not changed by viewing or pruning this log.
func (s *Store) JournalPage(v url.Values) (Obj, error) {
	var args []any
	where := []string{"1=1"}
	if k := v.Get("action"); k != "" {
		if len(k) > 80 || strings.ContainsAny(k, "\x00\r\n") {
			return nil, errors.New("action invalide")
		}
		where = append(where, "action=?")
		args = append(args, k)
	}
	if id := v.Get("id"); id != "" {
		if !uuidPattern.MatchString(id) {
			return nil, errors.New("identifiant invalide")
		}
		where = append(where, "entity=?")
		args = append(args, id)
	}
	if v.Get("from") != "" && v.Get("to") != "" && v.Get("from") > v.Get("to") {
		return nil, errors.New("période invalide")
	}
	for _, k := range []string{"from", "to"} {
		if date := v.Get(k); date != "" {
			d, e := time.Parse("2006-01-02", date)
			if e != nil {
				return nil, errors.New("date invalide")
			}
			if k == "from" {
				where = append(where, "at>=?")
				args = append(args, d.Format("2006-01-02"))
			} else {
				where = append(where, "at<?")
				args = append(args, d.AddDate(0, 0, 1).Format("2006-01-02"))
			}
		}
	}
	if b := v.Get("before"); b != "" {
		n, e := strconv.ParseInt(b, 10, 64)
		if e != nil || n <= 0 {
			return nil, errors.New("curseur invalide")
		}
		where = append(where, "seq<?")
		args = append(args, n)
	}
	rows, e := s.DB.Query("SELECT seq,at,action,entity,detail FROM journal WHERE "+strings.Join(where, " AND ")+" ORDER BY seq DESC LIMIT 101", args...)
	if e != nil {
		return nil, e
	}
	a := []Obj{}
	var cursor int64
	for rows.Next() {
		var seq int64
		var at, action, id, detail string
		if e = rows.Scan(&seq, &at, &action, &id, &detail); e != nil {
			rows.Close()
			return nil, e
		}
		a = append(a, Obj{"seq": seq, "at": at, "action": action, "id": id, "detail": detail})
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	if len(a) > 100 {
		a = a[:100]
		cursor = a[99]["seq"].(int64)
	}
	rows, e = s.DB.Query("SELECT DISTINCT action FROM journal ORDER BY action LIMIT 200")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	actions := []string{}
	for rows.Next() {
		var x string
		if e = rows.Scan(&x); e != nil {
			return nil, e
		}
		actions = append(actions, x)
	}
	return Obj{"entries": a, "next": cursor, "actions": actions}, rows.Err()
}
