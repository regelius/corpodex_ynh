package server

import (
	"archive/zip"
	"bytes"
	"corpodex/internal/portablecrypt"
	"corpodex/internal/report"
	"corpodex/internal/store"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func titleOf(kind string, o store.Obj) string {
	if kind == "contacts" {
		return strings.TrimSpace(store.Text(o, "first") + " " + store.Text(o, "last"))
	}
	if t := store.Text(o, "name"); t != "" {
		return t
	}
	return store.Text(o, "title")
}

var chronoHeaders = []string{"Identifiant", "Date", "Heure", "Type", "Origine", "Intitule", "Entreprise", "Contacts", "Lieu", "Direction", "Compte rendu", "Etat", "Revision"}

func chronoRows(events []store.Obj, labels map[string]string) [][]string {
	rows := make([][]string, 0, len(events))
	for _, o := range events {
		origin := "Saisi"
		if store.Text(o, "automatic") == "true" {
			origin = "Automatique"
		}
		cs := []string{}
		for _, id := range store.Strings(o["contacts"]) {
			v := labels[id]
			if v == "" {
				v = id
			}
			cs = append(cs, v)
		}
		company := store.Text(o, "company")
		if labels[company] != "" {
			company = labels[company]
		}
		rows = append(rows, []string{store.Text(o, "id"), store.Text(o, "date"), store.Text(o, "time"), store.Text(o, "type"), origin, store.Text(o, "title"), company, strings.Join(cs, "; "), store.Text(o, "place"), store.Text(o, "direction"), store.Text(o, "notes"), store.Text(o, "state"), fmt.Sprint(store.Rev(o))})
	}
	return rows
}
func chronoPDF(rows, meta [][]string) ([]byte, error) {
	lines := []string{}
	for _, p := range meta {
		lines = append(lines, p[0]+" : "+p[1])
	}
	for _, r := range rows {
		lines = append(lines, "", r[1]+" "+r[2]+" | "+r[3]+" | "+r[4]+" | "+r[5])
		for _, i := range []int{6, 7, 8, 9, 10, 11, 0, 12} {
			if r[i] != "" {
				lines = append(lines, chronoHeaders[i]+" : "+r[i])
			}
		}
	}
	return report.PDF("Chronos - historique selectionne", lines)
}
func (s *Server) reportRoutes(w http.ResponseWriter, r *http.Request, p string) bool {
	if r.Method != "POST" || p != "reports/chronos" && p != "reports/record" {
		return false
	}
	o, e := readJSON(w, r)
	if e != nil {
		errout(w, e)
		return true
	}
	if p == "reports/record" {
		s.recordArchive(w, o)
		return true
	}
	format := store.Text(o, "format")
	if format != "pdf" && format != "xlsx" {
		fail(w, 400, "format Chronos invalide")
		return true
	}
	raw, ok := o["events"].([]any)
	if !ok || len(raw) > 5000 {
		fail(w, 400, "selection Chronos invalide ou trop grande")
		return true
	}
	events := []store.Obj{}
	seen := map[string]bool{}
	labels := map[string]string{}
	size := 0
	for _, v := range raw {
		m, ok := v.(map[string]any)
		if !ok {
			fail(w, 400, "selection invalide")
			return true
		}
		id := store.Text(m, "id")
		rev := store.Rev(m)
		if seen[id] || rev <= 0 {
			fail(w, 400, "selection invalide")
			return true
		}
		seen[id] = true
		ev, e := s.S.Get("events", id)
		if e != nil {
			errout(w, e)
			return true
		}
		if store.Rev(ev) != rev || store.Text(ev, "state") == "trash" {
			fail(w, 409, "historique modifie : actualiser la vue")
			return true
		}
		size += len(store.Text(ev, "notes"))
		if size > 8<<20 {
			fail(w, 413, "rapport trop volumineux")
			return true
		}
		events = append(events, ev)
		co := store.Text(ev, "company")
		if co != "" && labels[co] == "" {
			x, e := s.S.Get("companies", co)
			if e != nil {
				errout(w, e)
				return true
			}
			labels[co] = titleOf("companies", x)
		}
		for _, ct := range store.Strings(ev["contacts"]) {
			if labels[ct] == "" {
				x, e := s.S.Get("contacts", ct)
				if e != nil {
					errout(w, e)
					return true
				}
				labels[ct] = titleOf("contacts", x)
			}
		}
	}
	context := store.Text(o, "context")
	if len(context) > 8192 {
		fail(w, 400, "contexte trop long")
		return true
	}
	meta := [][]string{{"Genere le (UTC)", store.Now()}, {"Selection", context}, {"Nombre d'evenements", fmt.Sprint(len(events))}, {"Portee", "Evenements selectionnes dans la vue, revisions verifiees"}, {"Note PDF", "Les caracteres hors WinAnsi sont affiches sous forme U+XXXX ; XLSX conserve Unicode."}}
	rows := chronoRows(events, labels)
	var data []byte
	if format == "pdf" {
		data, e = chronoPDF(rows, meta)
	} else {
		data, e = report.XLSX(chronoHeaders, rows, meta)
	}
	if e != nil {
		errout(w, e)
		return true
	}
	contentType := "application/pdf"
	if format == "xlsx" {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	s.audit("chronos_export_" + format)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="Corpodex_Chronos.`+format+`"`)
	w.Write(data)
	return true
}
func safeLeaf(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	var b strings.Builder
	for _, r := range name {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
		if b.Len() >= 100 {
			break
		}
	}
	n := strings.Trim(b.String(), ". ")
	if n == "" {
		n = "document"
	}
	return n
}
func fieldsText(o store.Obj) []string {
	keys := []string{}
	for k := range o {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	a := []string{}
	for _, k := range keys {
		v := o[k]
		var str string
		switch t := v.(type) {
		case string:
			str = t
		default:
			b, _ := json.Marshal(t)
			str = string(b)
		}
		if str != "" && str != "[]" && str != "null" {
			a = append(a, k+" : "+str)
		}
	}
	return a
}
func (s *Server) recordArchive(w http.ResponseWriter, o store.Obj) {
	kind, id := store.Text(o, "kind"), store.Text(o, "id")
	if kind != "companies" && kind != "contacts" {
		fail(w, 400, "export reserve aux fiches entreprise et contact")
		return
	}
	root, e := s.S.Get(kind, id)
	if e != nil {
		errout(w, e)
		return
	}
	if store.Rev(root) != store.Rev(o) || store.Text(root, "state") == "trash" {
		fail(w, 409, "fiche modifiee ou en corbeille")
		return
	}
	password := store.Text(o, "password")
	if password != "" && (len(password) < 12 || len(password) > 256) {
		fail(w, 400, "mot de passe archive : 12 a 256 octets")
		return
	}
	snap, e := s.S.Snapshot()
	if e != nil {
		errout(w, e)
		return
	}
	rel, e := s.S.Relations()
	if e != nil {
		errout(w, e)
		return
	}
	// Deliberately non-recursive across the social graph. Contacts may have other
	// company histories; only links explicitly belonging to this root and the
	// selected offers/applications/actions/events/docs are expanded.
	selected := map[string]bool{id: true}
	all := map[string]store.Obj{}
	labels := map[string]string{}
	kinds := map[string]string{}
	for k, a := range snap {
		for _, v := range a {
			vID := store.Text(v, "id")
			all[vID] = v
			labels[vID] = titleOf(k, v)
			kinds[vID] = k
		}
	}
	contains := func(a []string, v string) bool {
		for _, x := range a {
			if x == v {
				return true
			}
		}
		return false
	}
	linked := func(v store.Obj, fields ...string) bool {
		for _, f := range fields {
			if selected[store.Text(v, f)] {
				return true
			}
			for _, target := range store.Strings(v[f+"s"]) {
				if selected[target] {
					return true
				}
			}
		}
		return false
	}
	for _, k := range []string{"contacts", "offers", "apps", "tasks", "events", "docs"} {
		for _, v := range snap[k] {
			vID := store.Text(v, "id")
			if store.Text(v, "state") == "trash" {
				continue
			}
			yes := false
			if kind == "companies" {
				yes = store.Text(v, "company") == id || contains(store.Strings(v["companies"]), id)
			} else {
				yes = store.Text(v, "contact") == id || contains(store.Strings(v["contacts"]), id)
			}
			if k != "contacts" {
				yes = yes || linked(v, "offer", "app", "event", "task")
			}
			if yes {
				selected[vID] = true
			}
		}
	}
	// A transmitted version is part of the selected application history even
	// if the document has since been associated with a different context.
	transmissions := []store.Transmission{}
	required := map[string]map[int64]bool{}
	for _, t := range rel.Transmissions {
		if selected[t.App] || selected[t.Event] {
			transmissions = append(transmissions, t)
			selected[t.Doc] = true
			selected[t.Event] = true
			if required[t.Doc] == nil {
				required[t.Doc] = map[int64]bool{}
			}
			required[t.Doc][t.FileRev] = true
		}
	}
	if len(selected) > 5000 {
		fail(w, 413, "fiche trop volumineuse")
		return
	}
	records := map[string][]store.Obj{}
	versions := map[string][]store.Obj{}
	context := map[string]store.Obj{}
	edges := []store.CompanyRelation{}
	addContext := func(v string) {
		if !selected[v] && all[v] != nil {
			context[v] = store.Obj{"id": v, "kind": kinds[v], "title": labels[v]}
		}
	}
	for _, k := range store.Kinds {
		records[k] = []store.Obj{}
		for _, v := range snap[k] {
			vID := store.Text(v, "id")
			if !selected[vID] {
				continue
			}
			records[k] = append(records[k], v)
			versions[vID], e = s.S.Versions(vID)
			if e != nil {
				errout(w, e)
				return
			}
			for _, v2 := range append([]store.Obj{v}, versions[vID]...) {
				for f := range store.Specs[k].Ref {
					addContext(store.Text(v2, f))
				}
				for _, f := range store.Specs[k].Multi {
					for _, x := range store.Strings(v2[f]) {
						addContext(x)
					}
				}
			}
		}
	}
	for _, t := range rel.Companies {
		if t.From == id || t.To == id {
			edges = append(edges, t)
			addContext(t.From)
			addContext(t.To)
		}
	}
	// Historical merged entity records are not expanded to unrelated entities.
	f, e := os.CreateTemp(s.S.Dir, "report-")
	if e != nil {
		errout(w, e)
		return
	}
	defer os.Remove(f.Name())
	defer f.Close()
	z := zip.NewWriter(f)
	manifest := map[string]string{}
	total := int64(0)
	write := func(name string, rd io.Reader, max int64) error {
		p, e := z.Create(name)
		if e != nil {
			return e
		}
		h := sha256.New()
		n, e := io.Copy(io.MultiWriter(p, h), io.LimitReader(rd, max+1))
		if e != nil {
			return e
		}
		total += n
		if n > max || total > int64(store.MaxArchive)*4-(2<<20) {
			return errors.New("limite archive depassee")
		}
		manifest[name] = hex.EncodeToString(h.Sum(nil))
		return nil
	}
	put := func(name string, b []byte) error { return write(name, bytes.NewReader(b), int64(len(b))) }
	fileIndex := []store.Obj{}
	var page strings.Builder
	page.WriteString(`<!doctype html><html lang="fr"><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'"><title>Corpodex - fiche</title><style>body{font:15px system-ui;max-width:1000px;margin:2em auto;padding:1em;color:#18323a}h1,h2{color:#286f66}section{border-bottom:1px solid #ccc;padding:1em 0}pre{white-space:pre-wrap;overflow-wrap:anywhere}</style><h1>` + html.EscapeString(titleOf(kind, root)) + `</h1><p>Archive de consultation locale, non reimportable. Relations directes et historiques des elements selectionnes, sans expansion des autres fiches.</p><p><a href="Fiche.pdf">Fiche PDF</a> | <a href="Chronos.pdf">Chronos PDF</a> | <a href="Chronos.xlsx">Chronos Excel</a> | <a href="Donnees.json">Donnees et versions JSON</a></p>`)
	for _, k := range store.Kinds {
		if len(records[k]) == 0 {
			continue
		}
		page.WriteString("<h2>" + html.EscapeString(k) + "</h2>")
		for _, v := range records[k] {
			page.WriteString("<section><h3>" + html.EscapeString(titleOf(k, v)) + "</h3><pre>" + html.EscapeString(strings.Join(fieldsText(v), "\n")) + "</pre></section>")
		}
	}
	page.WriteString("<h2>Documents originaux</h2><ul>")
	for _, v := range records["docs"] {
		did := store.Text(v, "id")
		rr, e := s.S.DB.Query("SELECT rev,hash,filename,size FROM file_versions WHERE id=? ORDER BY rev", did)
		if e != nil {
			errout(w, e)
			return
		}
		type fv struct {
			rv, n   int64
			h, name string
		}
		files := []fv{}
		for rr.Next() {
			var x fv
			if e = rr.Scan(&x.rv, &x.h, &x.name, &x.n); e != nil {
				break
			}
			files = append(files, x)
		}
		if e == nil {
			e = rr.Err()
		}
		rr.Close()
		if e != nil {
			errout(w, e)
			return
		}
		for _, x := range files {
			if store.Text(v, "state") == "trash" && !required[did][x.rv] {
				continue
			}
			if !validHash(x.h) || x.n < 0 || x.n > 32<<20 {
				fail(w, 409, "document invalide")
				return
			}
			p := s.blob(x.h)
			st, e := os.Lstat(p)
			if e != nil || !st.Mode().IsRegular() || st.Size() != x.n {
				fail(w, 409, "document manquant ou altere")
				return
			}
			name := "Documents/" + did + "/" + fmt.Sprint(x.rv) + "-" + safeLeaf(x.name)
			rd, e := os.Open(p)
			if e != nil {
				errout(w, e)
				return
			}
			e = write(name, rd, x.n)
			rd.Close()
			if e != nil {
				errout(w, e)
				return
			}
			if manifest[name] != x.h {
				fail(w, 409, "integrite documentaire invalide")
				return
			}
			fileIndex = append(fileIndex, store.Obj{"id": did, "rev": x.rv, "name": x.name, "sha256": x.h, "size": x.n, "path": name})
			page.WriteString(`<li><a href="` + html.EscapeString(name) + `">` + html.EscapeString(x.name) + `</a> - ` + html.EscapeString(titleOf("docs", v)) + ` - version ` + fmt.Sprint(x.rv) + `</li>`)
		}
	}
	page.WriteString("</ul></html>")
	payload := store.Obj{"format": "corpodex-fiche-1", "generated": store.Now(), "root": id, "kind": kind, "records": records, "versions": versions, "context": context, "companyRelations": edges, "transmissions": transmissions, "files": fileIndex}
	b, e := json.MarshalIndent(payload, "", "  ")
	if e != nil || len(b) > 32<<20 {
		fail(w, 413, "donnees fiche trop volumineuses")
		return
	}
	pdf, e := report.PDF("Fiche - "+titleOf(kind, root), append([]string{"Genere le (UTC) : " + store.Now(), "Les autres fiches ne sont pas incluses integralement.", "Unicode hors WinAnsi : voir Donnees.json ou Index.html.", ""}, fieldsText(root)...))
	if e != nil {
		errout(w, e)
		return
	}
	rows := chronoRows(records["events"], labels)
	meta := [][]string{{"Fiche", titleOf(kind, root)}, {"Genere le (UTC)", store.Now()}, {"Nombre d'evenements", fmt.Sprint(len(rows))}}
	chrono, e := chronoPDF(rows, meta)
	if e != nil {
		errout(w, e)
		return
	}
	xl, e := report.XLSX(chronoHeaders, rows, meta)
	if e != nil {
		errout(w, e)
		return
	}
	for _, a := range []struct {
		name string
		data []byte
	}{{"Index.html", []byte(page.String())}, {"Fiche.pdf", pdf}, {"Chronos.pdf", chrono}, {"Chronos.xlsx", xl}, {"Donnees.json", b}} {
		if e = put(a.name, a.data); e != nil {
			errout(w, e)
			return
		}
	}
	b, e = json.MarshalIndent(manifest, "", "  ")
	if e != nil {
		errout(w, e)
		return
	}
	if e = put("Manifest.json", b); e == nil {
		e = z.Close()
	}
	if e != nil {
		errout(w, e)
		return
	}
	st, e := f.Stat()
	if e != nil || st.Size() > store.MaxArchive {
		fail(w, 413, "archive fiche trop volumineuse")
		return
	}
	if _, e = f.Seek(0, 0); e != nil {
		errout(w, e)
		return
	}
	ext := "zip"
	typ := "application/zip"
	var rd io.Reader = f
	if password != "" {
		enc, e := os.CreateTemp(s.S.Dir, "encrypted-")
		if e != nil {
			errout(w, e)
			return
		}
		defer os.Remove(enc.Name())
		defer enc.Close()
		if e = portablecrypt.Encrypt(f, enc, password); e != nil {
			errout(w, e)
			return
		}
		if _, e = enc.Seek(0, 0); e != nil {
			errout(w, e)
			return
		}
		rd = enc
		ext = "cdx"
		typ = "application/octet-stream"
	}
	s.audit("record_export")
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Content-Disposition", `attachment; filename="Corpodex_Fiche.`+ext+`"`)
	io.Copy(w, rd)
}
