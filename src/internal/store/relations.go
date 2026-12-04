package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Business relations are separate from typed fields and from the technical log.
// A merge never deletes an entity or its historical versions.
type CompanyRelation struct {
	ID      string `json:"id"`
	From    string `json:"from"`
	To      string `json:"to"`
	Type    string `json:"type"`
	Created string `json:"created"`
}
type Transmission struct {
	ID      string `json:"id"`
	App     string `json:"app"`
	Doc     string `json:"doc"`
	FileRev int64  `json:"fileRev"`
	Event   string `json:"event"`
	Date    string `json:"date"`
	Created string `json:"created"`
}
type MergeChange struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Before int64  `json:"before"`
	After  int64  `json:"after"`
}
type MergeRecord struct {
	ID              string            `json:"id"`
	Kind            string            `json:"kind"`
	Keep            string            `json:"keep"`
	Absorb          string            `json:"absorb"`
	At              string            `json:"at"`
	Undone          string            `json:"undone"`
	Changes         []MergeChange     `json:"changes"`
	BeforeRelations []CompanyRelation `json:"beforeRelations"`
	AfterRelations  []CompanyRelation `json:"afterRelations"`
	Incoming        []string          `json:"incoming"`
}
type RelationsData struct {
	Companies     []CompanyRelation `json:"companies"`
	Transmissions []Transmission    `json:"transmissions"`
	Merges        []MergeRecord     `json:"merges"`
}

var relationSchema = []string{
	`CREATE TABLE IF NOT EXISTS company_relations(id TEXT PRIMARY KEY,src TEXT NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,dst TEXT NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,type TEXT NOT NULL,created TEXT NOT NULL,CHECK(src<>dst),UNIQUE(src,dst,type))`,
	`CREATE INDEX IF NOT EXISTS company_relation_dst ON company_relations(dst)`,
	`CREATE TABLE IF NOT EXISTS transmissions(id TEXT PRIMARY KEY,app TEXT NOT NULL REFERENCES apps(id) ON DELETE RESTRICT,doc TEXT NOT NULL REFERENCES docs(id) ON DELETE RESTRICT,file_rev INTEGER NOT NULL,event TEXT NOT NULL UNIQUE REFERENCES events(id) ON DELETE RESTRICT,date TEXT NOT NULL,created TEXT NOT NULL,FOREIGN KEY(doc,file_rev) REFERENCES file_versions(id,rev) ON DELETE RESTRICT)`,
	`CREATE TABLE IF NOT EXISTS merges(id TEXT PRIMARY KEY,kind TEXT NOT NULL CHECK(kind IN ('companies','contacts')),keep_id TEXT NOT NULL REFERENCES entities(id) ON DELETE RESTRICT,absorb_id TEXT NOT NULL REFERENCES entities(id) ON DELETE RESTRICT,at TEXT NOT NULL,undone TEXT NOT NULL,body TEXT NOT NULL,CHECK(keep_id<>absorb_id))`,
	`CREATE UNIQUE INDEX IF NOT EXISTS merges_absorbed ON merges(absorb_id) WHERE undone=''`,
}

func companyRelations(q querier) ([]CompanyRelation, error) {
	r, e := q.Query("SELECT id,src,dst,type,created FROM company_relations ORDER BY id")
	if e != nil {
		return nil, e
	}
	defer r.Close()
	out := []CompanyRelation{}
	for r.Next() {
		var v CompanyRelation
		if e = r.Scan(&v.ID, &v.From, &v.To, &v.Type, &v.Created); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, r.Err()
}
func transmissions(q querier) ([]Transmission, error) {
	r, e := q.Query("SELECT id,app,doc,file_rev,event,date,created FROM transmissions ORDER BY id")
	if e != nil {
		return nil, e
	}
	defer r.Close()
	out := []Transmission{}
	for r.Next() {
		var v Transmission
		if e = r.Scan(&v.ID, &v.App, &v.Doc, &v.FileRev, &v.Event, &v.Date, &v.Created); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, r.Err()
}
func merges(q querier) ([]MergeRecord, error) {
	r, e := q.Query("SELECT body FROM merges ORDER BY at,id")
	if e != nil {
		return nil, e
	}
	defer r.Close()
	out := []MergeRecord{}
	for r.Next() {
		var b string
		var m MergeRecord
		if e = r.Scan(&b); e != nil {
			return nil, e
		}
		if e = json.Unmarshal([]byte(b), &m); e != nil {
			return nil, e
		}
		out = append(out, m)
	}
	return out, r.Err()
}
func relationsData(q querier) (RelationsData, error) {
	a, e := companyRelations(q)
	if e != nil {
		return RelationsData{}, e
	}
	b, e := transmissions(q)
	if e != nil {
		return RelationsData{}, e
	}
	c, e := merges(q)
	return RelationsData{a, b, c}, e
}
func (s *Store) Relations() (RelationsData, error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return RelationsData{}, e
	}
	defer tx.Rollback()
	v, e := relationsData(tx)
	return v, e
}
func absorbed(q querier, id string) (bool, error) {
	var n int
	e := q.QueryRow("SELECT count(*) FROM merges WHERE absorb_id=? AND undone=''", id).Scan(&n)
	return n > 0, e
}
func checkMutable(tx *sql.Tx, id string) error {
	v, e := absorbed(tx, id)
	if e != nil {
		return e
	}
	if v {
		return errors.New("fiche absorbée : utiliser la fiche conservée ou annuler la fusion")
	}
	return nil
}
func addRelation(tx *sql.Tx, v CompanyRelation) error {
	if !uuidPattern.MatchString(v.ID) || v.From == v.To || strings.TrimSpace(v.Type) == "" || len(v.Type) > 200 || !hasTime(v.Created) {
		return errors.New("relation invalide")
	}
	if e := validRef(tx, v.From, "companies"); e != nil {
		return e
	}
	if e := validRef(tx, v.To, "companies"); e != nil {
		return e
	}
	_, e := tx.Exec("INSERT INTO company_relations VALUES(?,?,?,?,?)", v.ID, v.From, v.To, v.Type, v.Created)
	return e
}
func (s *Store) AddCompanyRelation(o Obj) (CompanyRelation, error) {
	v := CompanyRelation{UUID(), Text(o, "from"), Text(o, "to"), strings.TrimSpace(Text(o, "type")), Now()}
	tx, e := s.DB.Begin()
	if e != nil {
		return v, e
	}
	defer tx.Rollback()
	if e = addRelation(tx, v); e != nil {
		return v, e
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), "company_relation", v.ID, ""); e != nil {
		return v, e
	}
	return v, tx.Commit()
}
func (s *Store) RemoveCompanyRelation(id string) error {
	tx, e := s.DB.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	r, e := tx.Exec("DELETE FROM company_relations WHERE id=?", id)
	if e != nil {
		return e
	}
	n, e := r.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return ErrMissing
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), "company_relation_removed", id, ""); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) Transmit(o Obj) (Transmission, error) {
	v := Transmission{UUID(), Text(o, "app"), Text(o, "doc"), number(o["fileRev"]), UUID(), Text(o, "date"), Now()}
	tx, e := s.DB.Begin()
	if e != nil {
		return v, e
	}
	defer tx.Rollback()
	if _, e = time.Parse("2006-01-02", v.Date); e != nil {
		return v, errors.New("date de transmission requise")
	}
	if e = validRef(tx, v.App, "apps"); e != nil {
		return v, e
	}
	if e = validRef(tx, v.Doc, "docs"); e != nil {
		return v, e
	}
	var name string
	if e = tx.QueryRow("SELECT filename FROM file_versions WHERE id=? AND rev=?", v.Doc, v.FileRev).Scan(&name); e != nil {
		return v, errors.New("version documentaire introuvable")
	}
	app, e := read(tx, "apps", v.App)
	if e != nil {
		return v, e
	}
	event := Obj{"id": v.Event, "rev": int64(1), "created": v.Created, "updated": v.Created, "state": "active", "title": "Document transmis : " + name, "date": v.Date, "type": "Document transmis", "automatic": "true", "company": Text(app, "company"), "app": v.App, "notes": fmt.Sprintf("Version documentaire %d — transmission déclarée, aucun envoi effectué.", v.FileRev)}
	if _, e = tx.Exec("INSERT INTO entities VALUES(?,?,?,?,?,?)", v.Event, "events", 1, v.Created, v.Created, "active"); e != nil {
		return v, e
	}
	if e = insertTyped(tx, "events", v.Event, event); e != nil {
		return v, e
	}
	for _, f := range []string{"company", "app"} {
		if t := Text(event, f); t != "" {
			if _, e = tx.Exec("INSERT INTO links VALUES(?,?,?)", v.Event, f, t); e != nil {
				return v, e
			}
		}
	}
	if e = RecordVersionTx(tx, "events", v.Event); e != nil {
		return v, e
	}
	if _, e = tx.Exec("INSERT INTO transmissions VALUES(?,?,?,?,?,?,?)", v.ID, v.App, v.Doc, v.FileRev, v.Event, v.Date, v.Created); e != nil {
		return v, e
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), "document_transmitted", v.App, v.ID); e != nil {
		return v, e
	}
	return v, tx.Commit()
}
func dependent(q querier, id string) (bool, error) {
	var n int
	e := q.QueryRow("SELECT (SELECT count(*) FROM transmissions WHERE app=? OR doc=? OR event=?)+(SELECT count(*) FROM company_relations WHERE src=? OR dst=?)+(SELECT count(*) FROM merges WHERE keep_id=? OR absorb_id=?)", id, id, id, id, id, id, id).Scan(&n)
	return n > 0, e
}
func mergeParticipant(q querier, id string) (bool, error) {
	var n int
	e := q.QueryRow("SELECT count(*) FROM merges WHERE undone='' AND (keep_id=? OR absorb_id=?)", id, id).Scan(&n)
	return n > 0, e
}
func version(q querier, id string, rev int64) (Obj, error) {
	var b string
	e := q.QueryRow("SELECT snapshot FROM versions WHERE id=? AND rev=?", id, rev).Scan(&b)
	if e != nil {
		return nil, e
	}
	var o Obj
	e = json.Unmarshal([]byte(b), &o)
	return o, e
}
func incoming(q querier, a, b string) ([]string, error) {
	r, e := q.Query("SELECT DISTINCT id FROM links WHERE target IN (?,?) ORDER BY id", a, b)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	out := []string{}
	for r.Next() {
		var id string
		if e = r.Scan(&id); e != nil {
			return nil, e
		}
		out = append(out, id)
	}
	return out, r.Err()
}
func incident(q querier, a, b string) ([]CompanyRelation, error) {
	rs, e := companyRelations(q)
	out := []CompanyRelation{}
	for _, r := range rs {
		if r.From == a || r.From == b || r.To == a || r.To == b {
			out = append(out, r)
		}
	}
	return out, e
}
func equalJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
func updateRecord(tx *sql.Tx, k, id string, o Obj) error { // trusted existing snapshot/merge result, revision always increments
	for _, f := range Specs[k].Fields {
		if _, e := tx.Exec("UPDATE "+quote(k)+" SET "+quote(f)+"=? WHERE id=?", Text(o, f), id); e != nil {
			return e
		}
	}
	for _, t := range []string{"links", "values_multi"} {
		if _, e := tx.Exec("DELETE FROM "+t+" WHERE id=?", id); e != nil {
			return e
		}
	}
	for f, kind := range Specs[k].Ref {
		if v := Text(o, f); v != "" {
			if e := validRef(tx, v, kind); e != nil {
				return e
			}
			if _, e := tx.Exec("INSERT INTO links VALUES(?,?,?)", id, f, v); e != nil {
				return e
			}
		}
	}
	for _, f := range Specs[k].Multi {
		for i, v := range Strings(o[f]) {
			if kind, ok := relMulti[f]; ok {
				if e := validRef(tx, v, kind); e != nil {
					return e
				}
				if _, e := tx.Exec("INSERT INTO links VALUES(?,?,?)", id, f, v); e != nil {
					return e
				}
			} else {
				if _, e := tx.Exec("INSERT INTO values_multi VALUES(?,?,?,?)", id, f, i, v); e != nil {
					return e
				}
			}
		}
	}
	if _, e := tx.Exec("UPDATE entities SET state=?,rev=rev+1,updated=? WHERE id=?", Text(o, "state"), Now(), id); e != nil {
		return e
	}
	return RecordVersionTx(tx, k, id)
}
func unique(a, b []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range append(append([]string{}, a...), b...) {
		if !seen[v] {
			out = append(out, v)
			seen[v] = true
		}
	}
	return out
}
func replaceRefs(k string, o Obj, from, to string) {
	for f := range Specs[k].Ref {
		if Text(o, f) == from {
			o[f] = to
		}
	}
	for _, f := range Specs[k].Multi {
		if _, ok := relMulti[f]; ok {
			a := Strings(o[f])
			for i, v := range a {
				if v == from {
					a[i] = to
				}
			}
			o[f] = unique(a, nil)
		}
	}
}
func saveMerge(tx *sql.Tx, m MergeRecord) error {
	b, e := json.Marshal(m)
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO merges VALUES(?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET undone=excluded.undone,body=excluded.body", m.ID, m.Kind, m.Keep, m.Absorb, m.At, m.Undone, string(b))
	return e
}
func (s *Store) Merge(k, keep, absorb string, keepRev, absorbRev int64, choices Obj) (MergeRecord, error) {
	m := MergeRecord{ID: UUID(), Kind: k, Keep: keep, Absorb: absorb, At: Now(), Changes: []MergeChange{}, BeforeRelations: []CompanyRelation{}, AfterRelations: []CompanyRelation{}, Incoming: []string{}}
	if (k != "companies" && k != "contacts") || keep == absorb {
		return m, errors.New("fusion non prise en charge")
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return m, e
	}
	defer tx.Rollback()
	a, e := read(tx, k, keep)
	if e != nil {
		return m, e
	}
	b, e := read(tx, k, absorb)
	if e != nil {
		return m, e
	}
	if Rev(a) != keepRev || Rev(b) != absorbRev {
		return m, ErrConflict
	}
	if Text(a, "state") != "active" || Text(b, "state") != "active" {
		return m, errors.New("deux fiches actives requises")
	}
	for _, id := range []string{keep, absorb} {
		p, e := mergeParticipant(tx, id)
		if e != nil {
			return m, e
		}
		if p {
			return m, errors.New("fusion en chaîne non prise en charge ; annuler la fusion précédente")
		}
	}
	for _, f := range Specs[k].Fields {
		av, bv := Text(a, f), Text(b, f)
		c := Text(choices, f)
		if f == "notes" && av != "" && bv != "" && av != bv {
			a[f] = av + "\n\n--- Note de la fiche absorbée ---\n" + bv
			continue
		}
		if av == bv {
			continue
		}
		if c == "absorb" || av == "" && c != "keep" {
			a[f] = bv
		} else if bv != "" && c != "keep" && c != "absorb" {
			return m, fmt.Errorf("choix requis pour %s", f)
		}
	}
	for _, f := range Specs[k].Multi {
		av, bv := Strings(a[f]), Strings(b[f])
		if f == "companies" {
			if len(av) > 0 && len(bv) > 0 && av[0] != bv[0] {
				switch Text(choices, f) {
				case "keep":
				case "absorb":
					a[f] = bv
				default:
					return m, errors.New("choisir le rattachement actuel")
				}
			} else {
				a[f] = unique(av, bv)
			}
		} else {
			a[f] = unique(av, bv)
		}
	}
	if k == "contacts" {
		pruneCoordinateLabels(a, "phones", "phoneLabels")
		pruneCoordinateLabels(a, "emails", "emailLabels")
		if e = validateCoordinateLabels(a); e != nil {
			return m, e
		}
	}
	if len(Text(a, "notes")) > 1_000_000 {
		return m, errors.New("notes fusionnées trop volumineuses")
	}
	for _, f := range Specs[k].Required {
		if strings.TrimSpace(Text(a, f)) == "" {
			return m, errors.New("champ obligatoire vide")
		}
	}
	ids, e := incoming(tx, keep, absorb)
	if e != nil {
		return m, e
	}
	if len(ids) > 10000 {
		return m, errors.New("trop de dépendances pour cette fusion de laboratoire")
	}
	change := func(kind, id string, o Obj) error {
		r := Rev(o)
		if e := updateRecord(tx, kind, id, o); e != nil {
			return e
		}
		m.Changes = append(m.Changes, MergeChange{id, kind, r, r + 1})
		return nil
	}
	if e = change(k, keep, a); e != nil {
		return m, e
	}
	for _, id := range ids {
		if id == keep || id == absorb {
			continue
		}
		var n int
		if e = tx.QueryRow("SELECT count(*) FROM links WHERE id=? AND target=?", id, absorb).Scan(&n); e != nil {
			return m, e
		}
		if n == 0 {
			continue
		}
		if e = checkMutable(tx, id); e != nil {
			return m, e
		}
		var kind string
		if e = tx.QueryRow("SELECT kind FROM entities WHERE id=?", id).Scan(&kind); e != nil {
			return m, e
		}
		o, e := read(tx, kind, id)
		if e != nil {
			return m, e
		}
		replaceRefs(kind, o, absorb, keep)
		if e = change(kind, id, o); e != nil {
			return m, e
		}
	}
	b["state"] = "archived"
	if e = change(k, absorb, b); e != nil {
		return m, e
	}
	if k == "companies" {
		m.BeforeRelations, e = incident(tx, keep, absorb)
		if e != nil {
			return m, e
		}
		if _, e = tx.Exec("DELETE FROM company_relations WHERE src IN (?,?) OR dst IN (?,?)", keep, absorb, keep, absorb); e != nil {
			return m, e
		}
		seen := map[string]bool{}
		for _, r := range m.BeforeRelations {
			if r.From == absorb {
				r.From = keep
			}
			if r.To == absorb {
				r.To = keep
			}
			key := r.From + "/" + r.To + "/" + r.Type
			if r.From == r.To || seen[key] {
				continue
			}
			seen[key] = true
			if e = addRelation(tx, r); e != nil {
				return m, e
			}
			m.AfterRelations = append(m.AfterRelations, r)
		}
	}
	m.Incoming, e = incoming(tx, keep, absorb)
	if e != nil {
		return m, e
	}
	if e = saveMerge(tx, m); e != nil {
		return m, e
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), "merge", keep, m.ID); e != nil {
		return m, e
	}
	if e = verifySemantics(tx); e != nil {
		return m, e
	}
	return m, tx.Commit()
}
func (s *Store) UndoMerge(id string) error {
	tx, e := s.DB.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var body string
	if e = tx.QueryRow("SELECT body FROM merges WHERE id=? AND undone=''", id).Scan(&body); e != nil {
		return e
	}
	var m MergeRecord
	if e = json.Unmarshal([]byte(body), &m); e != nil {
		return e
	}
	for _, c := range m.Changes {
		var r int64
		if e = tx.QueryRow("SELECT rev FROM entities WHERE id=? AND kind=?", c.ID, c.Kind).Scan(&r); e != nil || r != c.After {
			return errors.New("annulation bloquée : une fiche concernée a changé")
		}
	}
	ids, e := incoming(tx, m.Keep, m.Absorb)
	if e != nil {
		return e
	}
	if !equalJSON(ids, m.Incoming) {
		return errors.New("annulation bloquée : nouvelles dépendances")
	}
	if m.Kind == "companies" {
		rs, e := incident(tx, m.Keep, m.Absorb)
		if e != nil {
			return e
		}
		if !equalJSON(rs, m.AfterRelations) {
			return errors.New("annulation bloquée : relations interentreprises modifiées")
		}
	}
	// Lift the redirect within this transaction before reinstating references.
	m.Undone = Now()
	if e = saveMerge(tx, m); e != nil {
		return e
	}
	for _, c := range m.Changes {
		o, e := version(tx, c.ID, c.Before)
		if e != nil {
			return e
		}
		if e = updateRecord(tx, c.Kind, c.ID, o); e != nil {
			return e
		}
	}
	if m.Kind == "companies" {
		if _, e = tx.Exec("DELETE FROM company_relations WHERE src IN (?,?) OR dst IN (?,?)", m.Keep, m.Absorb, m.Keep, m.Absorb); e != nil {
			return e
		}
		for _, r := range m.BeforeRelations {
			if e = addRelation(tx, r); e != nil {
				return e
			}
		}
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), "merge_undone", m.Keep, id); e != nil {
		return e
	}
	if e = verifySemantics(tx); e != nil {
		return e
	}
	return tx.Commit()
}
func normalized(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
func (s *Store) Duplicates(k string) ([]Obj, error) {
	if k != "companies" && k != "contacts" {
		return nil, errors.New("rapprochement réservé aux entreprises et contacts")
	}
	rows, e := s.List(k)
	if e != nil {
		return nil, e
	}
	index := map[string][]string{}
	for _, o := range rows {
		if Text(o, "state") != "active" {
			continue
		}
		keys := []string{}
		if k == "companies" {
			for _, f := range []string{"name", "siren", "site"} {
				if v := normalized(Text(o, f)); v != "" {
					keys = append(keys, f+":"+v)
				}
			}
		} else {
			if v := normalized(Text(o, "first") + Text(o, "last")); v != "" {
				keys = append(keys, "name:"+v)
			}
			for _, f := range []string{"emails", "phones"} {
				for _, v := range Strings(o[f]) {
					if x := normalized(v); x != "" {
						keys = append(keys, f+":"+x)
					}
				}
			}
		}
		for _, key := range unique(keys, nil) {
			index[key] = append(index[key], Text(o, "id"))
		}
	}
	pairs := map[string]Obj{}
	for key, ids := range index {
		sort.Strings(ids)
		for i, a := range ids {
			if len(pairs) >= 5000 {
				break
			}
			for _, b := range ids[i+1:] {
				if len(pairs) >= 5000 {
					break
				}
				p := a + "/" + b
				if pairs[p] == nil {
					if len(pairs) >= 5000 {
						continue
					}
					pairs[p] = Obj{"a": a, "b": b, "reasons": []string{}}
				}
				pairs[p]["reasons"] = unique(Strings(pairs[p]["reasons"]), []string{strings.SplitN(key, ":", 2)[0]})
			}
		}
	}
	out := []Obj{}
	keys := []string{}
	for k := range pairs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		out = append(out, pairs[key])
	}
	return out, nil
}

// Validate and restore the extended portable records after their referenced
// business entities and immutable file revisions have been inserted.
func restoreRelations(tx *sql.Tx, d *RelationsData) error {
	if d == nil {
		return nil
	}
	if len(d.Companies) > 100000 || len(d.Transmissions) > 100000 || len(d.Merges) > 10000 {
		return errors.New("relations trop nombreuses")
	}
	for _, r := range d.Companies {
		if e := addRelation(tx, r); e != nil {
			return e
		}
	}
	for _, v := range d.Transmissions {
		if !uuidPattern.MatchString(v.ID) || !hasTime(v.Created) || v.FileRev < 1 {
			return errors.New("transmission invalide")
		}
		if _, e := time.Parse("2006-01-02", v.Date); e != nil {
			return e
		}
		for _, p := range [][2]string{{v.App, "apps"}, {v.Doc, "docs"}, {v.Event, "events"}} {
			if e := validRef(tx, p[0], p[1]); e != nil {
				return e
			}
		}
		o, e := read(tx, "events", v.Event)
		if e != nil || Text(o, "app") != v.App || Text(o, "date") != v.Date || Text(o, "type") != "Document transmis" || Text(o, "automatic") != "true" {
			return errors.New("événement de transmission incohérent")
		}
		if _, e = tx.Exec("INSERT INTO transmissions VALUES(?,?,?,?,?,?,?)", v.ID, v.App, v.Doc, v.FileRev, v.Event, v.Date, v.Created); e != nil {
			return e
		}
	}
	activeParticipants := map[string]bool{}
	for _, m := range d.Merges {
		if m.Undone == "" {
			if activeParticipants[m.Keep] || activeParticipants[m.Absorb] {
				return errors.New("fusions actives en chaîne incompatibles")
			}
			activeParticipants[m.Keep] = true
			activeParticipants[m.Absorb] = true
		}
		if !uuidPattern.MatchString(m.ID) || !hasTime(m.At) || m.Undone != "" && !hasTime(m.Undone) || m.Keep == m.Absorb || (m.Kind != "companies" && m.Kind != "contacts") || len(m.Changes) < 2 || len(m.Changes) > 10002 {
			return errors.New("historique de fusion invalide")
		}
		seen := map[string]bool{}
		for _, c := range m.Changes {
			var k string
			if e := tx.QueryRow("SELECT kind FROM entities WHERE id=?", c.ID).Scan(&k); e != nil || k != c.Kind || seen[c.ID] || c.Before < 1 || c.After != c.Before+1 {
				return errors.New("révision de fusion invalide")
			}
			seen[c.ID] = true
			for _, rv := range []int64{c.Before, c.After} {
				o, e := version(tx, c.ID, rv)
				if e != nil || Text(o, "id") != c.ID || Rev(o) != rv {
					return errors.New("version de fusion absente")
				}
			}
		}
		if !seen[m.Keep] || !seen[m.Absorb] {
			return errors.New("fusion incomplète")
		}
		a, e := read(tx, m.Kind, m.Keep)
		if e != nil {
			return e
		}
		b, e := read(tx, m.Kind, m.Absorb)
		if e != nil {
			return e
		}
		if m.Undone == "" && (Text(b, "state") != "archived" || Text(a, "state") == "trash") {
			return errors.New("fusion active incohérente")
		}
		for _, rs := range [][]CompanyRelation{m.BeforeRelations, m.AfterRelations} {
			if m.Kind != "companies" && len(rs) > 0 {
				return errors.New("relation de fusion invalide")
			}
			for _, r := range rs {
				if !uuidPattern.MatchString(r.ID) || r.From == r.To || !hasTime(r.Created) || len(r.Type) > 200 || strings.TrimSpace(r.Type) == "" || (r.From != m.Keep && r.From != m.Absorb && r.To != m.Keep && r.To != m.Absorb) {
					return errors.New("relation de fusion invalide")
				}
				for _, id := range []string{r.From, r.To} {
					if _, e := read(tx, "companies", id); e != nil {
						return e
					}
				}
			}
		}
		if e = saveMerge(tx, m); e != nil {
			return e
		}
	}
	// New links may never point to a redirected (absorbed) record.
	var n int
	if e := tx.QueryRow("SELECT count(*) FROM links l JOIN merges m ON l.target=m.absorb_id WHERE m.undone=''").Scan(&n); e != nil || n > 0 {
		return errors.New("référence vers une fiche absorbée")
	}
	if e := tx.QueryRow("SELECT count(*) FROM company_relations r JOIN merges m ON (r.src=m.absorb_id OR r.dst=m.absorb_id) WHERE m.undone=''").Scan(&n); e != nil || n > 0 {
		return errors.New("relation vers une fiche absorbée")
	}
	return nil
}
