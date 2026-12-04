//go:build !localtest

package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// The three exact main-entity distributions in reference recipe p.4; tasks
// are additional objects, not counted here. The fourth corpus is adjusted to
// exactly 10,000 indexed records for D166. No private data is used.
func TestPerformanceCorpus(t *testing.T) {
	if os.Getenv("CORPODEX_PERF") != "1" {
		t.Skip("explicit large corpus test: CORPODEX_PERF=1")
	}
	for _, sizes := range [][]int{{10, 20, 15, 10, 50, 20, 2}, {500, 1500, 1000, 500, 5000, 1000, 10}, {500, 1500, 1000, 500, 5490, 1000, 10}, {5000, 15000, 10000, 5000, 50000, 10000, 50}} {
		count := 0
		for _, n := range sizes {
			count += n
		}
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			dir := t.TempDir()
			s, e := Open(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.DB.Close()
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			start := time.Now()
			kinds := []string{"companies", "contacts", "offers", "apps", "events", "docs", "campaigns"}
			ids := map[string][]string{}
			raw := []byte("Corpodex fictional document, no personal data.\n")
			hash := fmt.Sprintf("%x", sha256.Sum256(raw))
			blob, e := s.Blob(hash)
			check(e)
			check(os.MkdirAll(filepath.Dir(blob), 0700))
			check(os.WriteFile(blob, raw, 0600))
			tx, e := s.DB.Begin()
			check(e)
			defer tx.Rollback()
			now := "2026-01-01T10:00:00Z"
			for i, k := range kinds {
				for j := 0; j < sizes[i]; j++ {
					id := fmt.Sprintf("%08x-0000-4000-8000-%012x", i+1, j+1)
					ids[k] = append(ids[k], id)
					state := "active"
					if j%41 == 40 {
						state = "archived"
					}
					rev := 1
					if j%97 == 96 {
						rev = 2
					}
					_, e = tx.Exec("INSERT INTO entities VALUES(?,?,?,?,?,?)", id, k, rev, now, now, state)
					check(e)
				}
			}
			for i, k := range kinds {
				sp := Specs[k]
				cols := []string{"id"}
				marks := []string{"?"}
				for _, f := range sp.Fields {
					cols = append(cols, quote(f))
					marks = append(marks, "?")
				}
				st, e := tx.Prepare("INSERT INTO " + quote(k) + "(" + strings.Join(cols, ",") + ") VALUES(" + strings.Join(marks, ",") + ")")
				check(e)
				for j := 0; j < sizes[i]; j++ {
					id := ids[k][j]
					co := ids["companies"][j%len(ids["companies"])]
					name := fmt.Sprintf("Fiction %s %06d", k, j)
					if k == "companies" && j == 0 {
						name = "Fiction astro-singular"
					}
					if k == "companies" && j == 1 {
						name = "Fiction astro-singular"
					}
					data := map[string]string{"name": name, "last": name, "title": name, "country": "France", "notes": "Donnee fictive solaire", "date": "2026-01-01", "text": "Annonce fictive", "kind": "CV", "status": "Brouillon", "type": "Spontanée"}
					if k == "events" {
						data["type"] = "Courriel"
					}
					if k == "campaigns" {
						data["status"] = "En cours"
					}
					if j%3 == 0 {
						data["notes"] = ""
					}
					args := []any{id}
					for _, f := range sp.Fields {
						args = append(args, data[f])
					}
					_, e = st.Exec(args...)
					check(e)
					if k == "contacts" || k == "offers" || k == "apps" || k == "events" || k == "docs" {
						f := "company"
						if k == "contacts" {
							f = "companies"
						}
						_, e = tx.Exec("INSERT INTO links VALUES(?,?,?)", id, f, co)
						check(e)
					}
					if k == "docs" {
						_, e = tx.Exec("INSERT INTO file_versions VALUES(?,?,?,?,?)", id, 1, hash, "fiction.txt", len(raw))
						check(e)
						_, e = tx.Exec("INSERT INTO files VALUES(?,?,?,?,?)", id, 1, hash, "fiction.txt", len(raw))
						check(e)
					}
				}
				check(st.Close())
			}
			for _, k := range kinds {
				rows, e := list(tx, k)
				check(e)
				for _, o := range rows {
					id := Text(o, "id")
					rev := Rev(o)
					if rev == 2 {
						prev := Obj{}
						for k, v := range o {
							prev[k] = v
						}
						prev["rev"] = int64(1)
						prev["notes"] = "ancienne note fictive"
						b, e := json.Marshal(prev)
						check(e)
						_, e = tx.Exec("INSERT INTO versions VALUES(?,?,?,?)", id, 1, now, string(b))
						check(e)
					}
					b, e := json.Marshal(o)
					check(e)
					_, e = tx.Exec("INSERT INTO versions VALUES(?,?,?,?)", id, rev, now, string(b))
					check(e)
					_, e = tx.Exec("INSERT INTO search_index VALUES(?,?,?)", id, k, string(b))
					check(e)
				}
			}
			check(tx.Commit())
			var actual int
			check(s.DB.QueryRow("SELECT count(*) FROM entities").Scan(&actual))
			if actual != count {
				t.Fatal(actual, count)
			}
			var nver int
			check(s.DB.QueryRow("SELECT count(*) FROM versions").Scan(&nver))
			t.Logf("entities=%d versions=%d seed=%s", actual, nver, time.Since(start))
			var integrity string
			check(s.DB.QueryRow("PRAGMA quick_check").Scan(&integrity))
			if integrity != "ok" {
				t.Fatal(integrity)
			}
			var nf int
			check(s.DB.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&nf))
			if nf != 0 {
				t.Fatal(nf)
			}
			measure := func(label string, n int, fn func()) {
				times := []float64{}
				for j := 0; j < n; j++ {
					a := time.Now()
					fn()
					times = append(times, float64(time.Since(a).Microseconds())/1000)
				}
				raw := append([]float64{}, times...)
				sort.Float64s(times)
				t.Logf("%s ms samples=%v median=%.3f max=%.3f", label, raw, times[len(times)/2], times[len(times)-1])
			}
			measure("advanced exact", 9, func() {
				o, e := s.AdvancedSearch(context.Background(), SearchCriteria{Query: "astro-singular", Sort: "relevance"})
				check(e)
				if len(o["results"].([]Obj)) < 2 {
					t.Fatal("missing hits")
				}
			})
			measure("advanced common", 9, func() {
				_, e := s.AdvancedSearch(context.Background(), SearchCriteria{Query: "fiction", Sort: "relevance"})
				check(e)
			})
			measure("get one company", 9, func() { _, e := s.Get("companies", ids["companies"][0]); check(e) })
			measure("snapshot all", 3, func() {
				o, e := s.Snapshot()
				check(e)
				n := 0
				for _, v := range o {
					n += len(v)
				}
				if n != count {
					t.Fatal(n, count)
				}
			})
			measure("save company revision", 5, func() {
				id := ids["companies"][0]
				o, e := s.Get("companies", id)
				check(e)
				_, e = s.Save("companies", id, Obj{"rev": Rev(o), "notes": "test de performance fictif"})
				check(e)
			})
			var size int64
			for _, name := range []string{"corpodex.sqlite", "corpodex.sqlite-wal"} {
				if f, e := os.Stat(filepath.Join(dir, name)); e == nil {
					size += f.Size()
				}
			}
			t.Logf("sqlite+wal=%d bytes", size)
		})
	}
}
