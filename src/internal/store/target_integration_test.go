//go:build !localtest

package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"corpodex/internal/driver"
)

func TestTargetSQLiteWAL(t *testing.T) {
	d := t.TempDir()
	s, err := Open(d)
	if err != nil {
		t.Fatal(err)
	}
	defer s.DB.Close()
	var version, mode, integrity string
	for q, dst := range map[string]*string{"SELECT sqlite_version()": &version, "PRAGMA journal_mode": &mode, "PRAGMA integrity_check": &integrity} {
		if err := s.DB.QueryRow(q).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	if !walVersionOK(version) || mode != "wal" || integrity != "ok" {
		t.Fatalf("SQLite=%s journal=%s integrity=%s", version, mode, integrity)
	}
	// Open a second independent database/sql handle: connection-level pragmas
	// must not depend on the first Store.init call.
	db, err := sql.Open(driver.Name, driver.DSN(filepath.Join(d, "corpodex.sqlite")))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for q, want := range map[string]int{"PRAGMA foreign_keys": 1, "PRAGMA busy_timeout": 5000, "PRAGMA synchronous": 2} {
		var got int
		if err := db.QueryRow(q).Scan(&got); err != nil || got != want {
			t.Fatalf("%s got %d want %d err=%v", q, got, want, err)
		}
	}
	if _, err := db.Exec("INSERT INTO links VALUES ('missing','company','missing')"); err == nil {
		t.Fatal("foreign key violation accepted")
	}
	t.Logf("SQLite %s; journal %s; integrity %s; second connection PRAGMA and FK validated", version, mode, integrity)
}
