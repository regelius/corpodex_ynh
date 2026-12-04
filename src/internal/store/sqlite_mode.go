package store

import (
	"fmt"
	"strconv"
	"strings"
)

// The target must not use a WAL engine affected by SQLite's WAL-reset bug.
// Conservatively require the upstream 3.51.3 fix or newer; exclude the
// withdrawn 3.52 branch. Backports to older branches are not selected here.
func walVersionOK(v string) bool {
	p := strings.Split(v, ".")
	if len(p) != 3 {
		return false
	}
	n := [3]int{}
	for i, x := range p {
		y, e := strconv.Atoi(x)
		if e != nil || y < 0 {
			return false
		}
		n[i] = y
	}
	return n[0] > 3 || n[0] == 3 && (n[1] >= 53 || n[1] == 51 && n[2] >= 3)
}
func (s *Store) selectJournal(local bool) error {
	mode := "DELETE"
	if !local {
		var v string
		if e := s.DB.QueryRow("SELECT sqlite_version()").Scan(&v); e != nil {
			return e
		}
		if !walVersionOK(v) {
			return fmt.Errorf("SQLite %s non qualifié pour WAL", v)
		}
		mode = "WAL"
	}
	var got string
	if e := s.DB.QueryRow("PRAGMA journal_mode=" + mode).Scan(&got); e != nil {
		return e
	}
	if !strings.EqualFold(got, mode) {
		return fmt.Errorf("mode SQLite attendu %s, obtenu %s", mode, got)
	}
	return nil
}
