//go:build !localtest

package driver

import (
	_ "modernc.org/sqlite"
	"net/url"
	"path/filepath"
)

// Apply integrity settings to EVERY database/sql connection, including a
// replacement connection after a driver failure.
func DSN(filename string) string {
	p, e := filepath.Abs(filename)
	if e != nil {
		panic(e)
	}
	u := url.URL{Scheme: "file", Path: p}
	q := u.Query()
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "synchronous(FULL)")
	u.RawQuery = q.Encode()
	return u.String()
}

const Name = "sqlite"
const LocalTest = false
