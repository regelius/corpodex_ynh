package server

import (
	"corpodex/internal/store"
	"net/http"
)

func (s *Server) relationRoutes(w http.ResponseWriter, r *http.Request, p string) bool {
	if p == "relations" && r.Method == "GET" {
		s.writeMu.Lock()
		defer s.writeMu.Unlock()
		o, e := s.S.Relations()
		if e != nil {
			errout(w, e)
		} else {
			js(w, 200, o)
		}
		return true
	}
	if p == "duplicates" && r.Method == "GET" {
		s.writeMu.Lock()
		defer s.writeMu.Unlock()
		o, e := s.S.Duplicates(r.URL.Query().Get("kind"))
		if e != nil {
			errout(w, e)
		} else {
			js(w, 200, o)
		}
		return true
	}
	if r.Method != "POST" {
		return false
	}
	switch p {
	case "relations/company", "relations/remove", "relations/transmit", "relations/merge", "relations/undo":
	default:
		return false
	}
	o, e := readJSON(w, r)
	if e != nil {
		errout(w, e)
		return true
	}
	var result any = store.Obj{"ok": true}
	switch p {
	case "relations/company":
		result, e = s.S.AddCompanyRelation(o)
	case "relations/remove":
		e = s.S.RemoveCompanyRelation(store.Text(o, "id"))
	case "relations/transmit":
		result, e = s.S.Transmit(o)
	case "relations/merge":
		c, _ := o["choices"].(map[string]any)
		kr := store.Rev(store.Obj{"rev": o["keepRev"]})
		ar := store.Rev(store.Obj{"rev": o["absorbRev"]})
		if kr <= 0 || ar <= 0 {
			fail(w, 400, "revisions entieres positives requises")
			return true
		}
		result, e = s.S.Merge(store.Text(o, "kind"), store.Text(o, "keep"), store.Text(o, "absorb"), kr, ar, store.Obj(c))
	case "relations/undo":
		e = s.S.UndoMerge(store.Text(o, "id"))
	}
	if e != nil {
		errout(w, e)
	} else {
		s.Notify()
		js(w, 200, result)
	}
	return true
}
