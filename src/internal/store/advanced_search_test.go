package store

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestAdvancedSearch(t *testing.T) {
	s, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.DB.Close()
	// Build fixture through the real store API via versions and entity rows;
	// no application or user data involved. The derived index must update via triggers.
	put := func(id, k string, rev int, st, snapshot string) {
		t.Helper()
		_, e := s.DB.Exec(`INSERT INTO entities(id,kind,rev,created,updated,state) VALUES(?,?,?,'2026-01-01','2026-02-01',?) ON CONFLICT(id) DO UPDATE SET rev=excluded.rev,state=excluded.state`, id, k, rev, st)
		if e != nil {
			t.Fatal(e)
		}
		_, e = s.DB.Exec(`INSERT INTO versions VALUES(?,?,?,?)`, id, rev, "2026-02-01", snapshot)
		if e != nil {
			t.Fatal(e)
		}
	}
	put("c", "companies", 1, "active", `{"name":"Étoile ingénierie","notes":"Projet solaire","tags":["tech"]}`)
	put("p", "contacts", 1, "active", `{"first":"Émilie","last":"Dupont","phones":["06 12 34 56 78"],"companies":["c"],"notes":"ancienne information"}`)
	put("p", "contacts", 2, "active", `{"first":"Émilie","last":"Dupont","phones":["06 12 34 56 78"],"companies":["c"],"notes":"nouvelle information"}`)
	put("a", "offers", 1, "archived", `{"title":"Projet solaire archivé","company":"c","tags":["tech"],"publication":"Active"}`)
	put("x", "companies", 1, "trash", `{"name":"Étoile secrète"}`)
	_, e = s.DB.Exec(`INSERT INTO links VALUES('p','companies','c')`)
	if e != nil {
		t.Fatal(e)
	}
	search := func(q string) []Obj {
		t.Helper()
		v, e := url.ParseQuery(q)
		if e != nil {
			t.Fatal(e)
		}
		f, e := ParseSearchCriteria(v)
		if e != nil {
			t.Fatal(e)
		}
		o, e := s.AdvancedSearch(context.Background(), f)
		if e != nil {
			t.Fatal(e)
		}
		return o["results"].([]Obj)
	}
	r := search("q=etoile&related=1")
	if len(r) != 2 || Text(r[0], "id") != "c" {
		t.Fatalf("direct+related: %+v", r)
	}
	r = search("q=%22projet+solaire%22&related=0&archived=1&tag=tech&kind=companies&kind=offers")
	if len(r) != 2 {
		t.Fatalf("phrase facets: %+v", r)
	}
	r = search("q=ancienne&history=1&company=c&related=0")
	if len(r) != 1 || Text(r[0]["matches"].([]Obj)[0], "source") != "history" {
		t.Fatalf("historical: %+v", r)
	}
	if len(search("q=ancienne&related=0")) != 0 {
		t.Fatal("historic leaked")
	}
	if len(search("q=0612345678&related=0")) != 1 {
		t.Fatal("phone")
	}
	if len(search("q=%22solaire+projet%22&related=0&archived=1")) != 0 {
		t.Fatal("phrase ordering")
	}
	if len(search("kind=contacts&company=c&sort=name")) != 1 {
		t.Fatal("empty query facets")
	}
	if len(search("q=etoile&kind=contacts&related=0")) != 0 {
		t.Fatal("filter")
	}
	if got := search("q=etolie+ingeneirie&related=0"); len(got) != 1 || Text(got[0], "id") != "c" {
		t.Fatalf("multiword tolerance: %+v", got)
	}
	if got := search("q=ingenxxrie&related=0"); len(got) != 1 || Text(got[0], "id") != "c" {
		t.Fatalf("two edits: %+v", got)
	}
	if len(search("q=%22etolie+ingenierie%22&related=0")) != 0 {
		t.Fatal("quoted phrase relaxed")
	}
	if len(search("q=etolie+ingeneirie&related=0&kind=contacts")) != 0 {
		t.Fatal("approximate result leaked across facet")
	}
	if _, e = literalSearch(`"unclosed`); e == nil {
		t.Fatal("unterminated quote")
	}
	if _, e = literalSearch(strings.Repeat("x", 513)); e == nil {
		t.Fatal("length")
	}
	tx, e := s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	if e = rebuildAdvancedSearch(tx); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if len(search("q=ancienne&history=1&company=c&related=0")) != 1 {
		t.Fatal("rebuild")
	}
}
