//go:build localtest && cgo

// Development-only adapter for the offline test environment. Not a production driver.
package driver

/*
#cgo LDFLAGS: -lsqlite3
#include <sqlite3.h>
#include <stdlib.h>
static int bindtext(sqlite3_stmt *s,int i,const char *p,int n){return sqlite3_bind_text(s,i,p,n,SQLITE_TRANSIENT);}
static int bindblob(sqlite3_stmt *s,int i,const void *p,int n){return sqlite3_bind_blob(s,i,p,n,SQLITE_TRANSIENT);}
*/
import "C"
import (
	"context"
	"database/sql"
	d "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"unsafe"
)

const Name = "corpodex-local-sqlite"
const LocalTest = true

func init()                      { sql.Register(Name, drv{}) }
func DSN(filename string) string { return filename }

type drv struct{}
type conn struct{ db *C.sqlite3 }
type stmt struct {
	c *conn
	s *C.sqlite3_stmt
}
type rows struct {
	s    *stmt
	cols []string
	own  bool
}
type tx struct{ c *conn }

func (drv) Open(n string) (d.Conn, error) {
	p := C.CString(n)
	defer C.free(unsafe.Pointer(p))
	var db *C.sqlite3
	if C.sqlite3_open_v2(p, &db, C.SQLITE_OPEN_READWRITE|C.SQLITE_OPEN_CREATE|C.SQLITE_OPEN_FULLMUTEX, nil) != C.SQLITE_OK {
		C.sqlite3_close(db)
		return nil, errors.New("sqlite open failed")
	}
	C.sqlite3_busy_timeout(db, 5000)
	c := &conn{db}
	for _, q := range []string{"PRAGMA foreign_keys=ON", "PRAGMA synchronous=FULL"} {
		if _, e := c.ExecContext(context.Background(), q, nil); e != nil {
			c.Close()
			return nil, e
		}
	}
	return c, nil
}
func (c *conn) err() error { return fmt.Errorf("sqlite: %s", C.GoString(C.sqlite3_errmsg(c.db))) }
func (c *conn) Prepare(q string) (d.Stmt, error) {
	p := C.CString(q)
	defer C.free(unsafe.Pointer(p))
	var s *C.sqlite3_stmt
	if C.sqlite3_prepare_v2(c.db, p, -1, &s, nil) != C.SQLITE_OK {
		return nil, c.err()
	}
	return &stmt{c, s}, nil
}
func (c *conn) Close() error {
	if C.sqlite3_close(c.db) != C.SQLITE_OK {
		return c.err()
	}
	return nil
}
func (c *conn) Begin() (d.Tx, error) {
	_, e := c.ExecContext(context.Background(), "BEGIN IMMEDIATE", nil)
	return &tx{c}, e
}
func (t *tx) Commit() error { _, e := t.c.ExecContext(context.Background(), "COMMIT", nil); return e }
func (t *tx) Rollback() error {
	_, e := t.c.ExecContext(context.Background(), "ROLLBACK", nil)
	return e
}
func (s *stmt) Close() error  { C.sqlite3_finalize(s.s); return nil }
func (s *stmt) NumInput() int { return int(C.sqlite3_bind_parameter_count(s.s)) }
func (s *stmt) bind(v []d.Value) error {
	C.sqlite3_reset(s.s)
	C.sqlite3_clear_bindings(s.s)
	for j, x := range v {
		i := C.int(j + 1)
		var rc C.int
		switch a := x.(type) {
		case nil:
			rc = C.sqlite3_bind_null(s.s, i)
		case string:
			p := C.CString(a)
			rc = C.bindtext(s.s, i, p, C.int(len(a)))
			C.free(unsafe.Pointer(p))
		case []byte:
			p := C.CBytes(a)
			rc = C.bindblob(s.s, i, p, C.int(len(a)))
			C.free(p)
		case int64:
			rc = C.sqlite3_bind_int64(s.s, i, C.sqlite3_int64(a))
		case bool:
			if a {
				rc = C.sqlite3_bind_int(s.s, i, 1)
			} else {
				rc = C.sqlite3_bind_int(s.s, i, 0)
			}
		case float64:
			rc = C.sqlite3_bind_double(s.s, i, C.double(a))
		default:
			return fmt.Errorf("unsupported binding %T", x)
		}
		if rc != C.SQLITE_OK {
			return s.c.err()
		}
	}
	return nil
}
func (s *stmt) Exec(v []d.Value) (d.Result, error) {
	if e := s.bind(v); e != nil {
		return nil, e
	}
	rc := C.sqlite3_step(s.s)
	for rc == C.SQLITE_ROW {
		rc = C.sqlite3_step(s.s)
	}
	if rc != C.SQLITE_DONE {
		return nil, s.c.err()
	}
	return d.RowsAffected(C.sqlite3_changes(s.c.db)), nil
}
func (s *stmt) Query(v []d.Value) (d.Rows, error) {
	if e := s.bind(v); e != nil {
		return nil, e
	}
	r := &rows{s: s}
	for i := 0; i < int(C.sqlite3_column_count(s.s)); i++ {
		r.cols = append(r.cols, C.GoString(C.sqlite3_column_name(s.s, C.int(i))))
	}
	return r, nil
}
func (r *rows) Columns() []string { return r.cols }
func (r *rows) Close() error {
	if r.own {
		return r.s.Close()
	}
	C.sqlite3_reset(r.s.s)
	return nil
}
func (r *rows) Next(v []d.Value) error {
	s := r.s.s
	rc := C.sqlite3_step(s)
	if rc == C.SQLITE_DONE {
		return io.EOF
	}
	if rc != C.SQLITE_ROW {
		return r.s.c.err()
	}
	for j := range v {
		i := C.int(j)
		switch C.sqlite3_column_type(s, i) {
		case C.SQLITE_INTEGER:
			v[j] = int64(C.sqlite3_column_int64(s, i))
		case C.SQLITE_FLOAT:
			v[j] = float64(C.sqlite3_column_double(s, i))
		case C.SQLITE_NULL:
			v[j] = nil
		case C.SQLITE_BLOB:
			v[j] = C.GoBytes(C.sqlite3_column_blob(s, i), C.sqlite3_column_bytes(s, i))
		default:
			v[j] = C.GoStringN((*C.char)(unsafe.Pointer(C.sqlite3_column_text(s, i))), C.sqlite3_column_bytes(s, i))
		}
	}
	return nil
}
func values(v []d.NamedValue) []d.Value {
	a := make([]d.Value, len(v))
	for i, x := range v {
		a[i] = x.Value
	}
	return a
}
func (c *conn) ExecContext(ctx context.Context, q string, v []d.NamedValue) (d.Result, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	s, e := c.Prepare(q)
	if e != nil {
		return nil, e
	}
	defer s.Close()
	return s.Exec(values(v))
}
func (c *conn) QueryContext(ctx context.Context, q string, v []d.NamedValue) (d.Rows, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	s, e := c.Prepare(q)
	if e != nil {
		return nil, e
	}
	r, e := s.Query(values(v))
	if e != nil {
		s.Close()
		return nil, e
	}
	r.(*rows).own = true
	return r, nil
}
