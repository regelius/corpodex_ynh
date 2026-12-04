package store

import (
	"corpodex/internal/driver"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Obj map[string]any

var Kinds = []string{"companies", "contacts", "offers", "apps", "events", "tasks", "docs", "campaigns"}

type Spec struct {
	Fields, Required, Multi []string
	Ref                     map[string]string
}

func words(s string) []string { return strings.Fields(s) }

var Specs = map[string]Spec{
	"companies": {words("name country tradeName siren siret legalForm ape sector address postalCode city employees site pappers linkedin career phone email description notes tag"), words("name country"), words("tags campaigns"), nil},
	"contacts":  {words("first last linkedin notes tag recruiterRating"), words("last"), words("phones emails tags companies phoneLabels emailLabels"), nil},
	"offers":    {words("title date collected deadline ref source contract location salary salaryMin salaryMax currency salaryPeriod salaryNature remote workingTime url text publication interest notes tag sourceKind sourceSite"), words("title text"), words("tags campaigns"), map[string]string{"company": "companies", "contact": "contacts", "sourceRecruiter": "contacts", "sourceCompany": "companies"}},
	"apps":      {words("title type date status channel salary salaryMin salaryMax salaryCurrency salaryPeriod salaryNature notes tag closed reason feedback proposal proposalMin proposalMax proposalCurrency proposalPeriod proposalNature conditions offerVersion"), words("title type status"), words("tags"), map[string]string{"company": "companies", "offer": "offers", "contact": "contacts", "campaign": "campaigns"}},
	"events":    {words("title date time type direction place notes automatic milestone tag"), words("title date type"), words("contacts tags campaigns"), map[string]string{"company": "companies", "offer": "offers", "app": "apps", "task": "tasks"}},
	"tasks":     {words("title date time endTime type priority status reminder recurrence repeatEvery repeatMode repeatAnchor completedDate notes place video tag"), words("title type status"), words("contacts tags"), map[string]string{"company": "companies", "offer": "offers", "app": "apps", "campaign": "campaigns", "previousTask": "tasks"}},
	"docs":      {words("name date kind notes description content tag"), words("name kind"), words("contacts tags campaigns companies offers apps events tasks"), map[string]string{"company": "companies", "offer": "offers", "app": "apps", "event": "events", "task": "tasks"}},
	"campaigns": {words("title status date end color notes objectiveSent objectiveInterviews objectiveOffers"), words("title status"), nil, nil},
}
var ErrConflict = errors.New("conflit de révision")
var ErrMissing = errors.New("introuvable")

func Text(o Obj, k string) string { v, _ := o[k].(string); return v }
func Rev(o Obj) int64 {
	switch v := o["rev"].(type) {
	case float64:
		if v >= 0 && v <= 9007199254740991 && math.Trunc(v) == v {
			return int64(v)
		}
		return -1
	case int64:
		return v
	case json.Number:
		n, err := v.Int64()
		if err != nil || n < 0 || n > 9007199254740991 {
			return -1
		}
		return n
	}
	return 0
}
func Strings(v any) []string {
	r := []string{}
	switch a := v.(type) {
	case []any:
		for _, x := range a {
			if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
				r = append(r, strings.TrimSpace(s))
			}
		}
	case []string:
		r = append(r, a...)
	}
	return r
}
func Now() string { return time.Now().UTC().Format(time.RFC3339Nano) }
func UUID() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

type Store struct {
	DB  *sql.DB
	Dir string
}

func Open(dir string) (*Store, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	db, e := sql.Open(driver.Name, driver.DSN(filepath.Join(dir, "corpodex.sqlite")))
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	s := &Store{db, dir}
	e = s.init()
	if e != nil {
		db.Close()
		return nil, e
	}
	return s, nil
}
func (s *Store) init() error {
	if e := s.selectJournal(driver.LocalTest); e != nil {
		return e
	}
	for _, q := range []string{"PRAGMA foreign_keys=ON", "PRAGMA synchronous=FULL", "PRAGMA busy_timeout=5000", "CREATE TABLE IF NOT EXISTS meta(key TEXT PRIMARY KEY,value TEXT NOT NULL)"} {
		if _, e := s.DB.Exec(q); e != nil {
			return e
		}
	}
	var schema string
	e := s.DB.QueryRow("SELECT value FROM meta WHERE key='schema'").Scan(&schema)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return e
	}
	if schema != "" && schema != "1" && schema != "2" && schema != "3" && schema != "4" && schema != "5" {
		return errors.New("version de schéma non prise en charge")
	}
	q := []string{`CREATE TABLE IF NOT EXISTS recovery_codes(digest TEXT PRIMARY KEY)`, `CREATE TABLE IF NOT EXISTS entities(id TEXT PRIMARY KEY,kind TEXT NOT NULL,rev INTEGER NOT NULL,created TEXT NOT NULL,updated TEXT NOT NULL,state TEXT NOT NULL CHECK(state IN ('active','archived','trash')))`, `CREATE TABLE IF NOT EXISTS values_multi(id TEXT REFERENCES entities(id) ON DELETE CASCADE,field TEXT NOT NULL,ord INTEGER NOT NULL,value TEXT NOT NULL,PRIMARY KEY(id,field,ord))`, `CREATE TABLE IF NOT EXISTS links(id TEXT REFERENCES entities(id) ON DELETE CASCADE,field TEXT NOT NULL,target TEXT NOT NULL REFERENCES entities(id) ON DELETE RESTRICT,PRIMARY KEY(id,field,target))`, `CREATE TABLE IF NOT EXISTS versions(id TEXT REFERENCES entities(id) ON DELETE CASCADE,rev INTEGER NOT NULL,at TEXT NOT NULL,snapshot TEXT NOT NULL,PRIMARY KEY(id,rev))`, `CREATE TABLE IF NOT EXISTS journal(seq INTEGER PRIMARY KEY,at TEXT NOT NULL,action TEXT NOT NULL,entity TEXT NOT NULL,detail TEXT NOT NULL)`, `CREATE TABLE IF NOT EXISTS prefs(id INTEGER PRIMARY KEY CHECK(id=1),rev INTEGER NOT NULL,body TEXT NOT NULL)`, `INSERT OR IGNORE INTO prefs VALUES(1,1,'{}')`, `CREATE TABLE IF NOT EXISTS files(id TEXT PRIMARY KEY REFERENCES entities(id) ON DELETE CASCADE,rev INTEGER NOT NULL,hash TEXT NOT NULL,filename TEXT NOT NULL,size INTEGER NOT NULL)`, `CREATE TABLE IF NOT EXISTS file_versions(id TEXT REFERENCES entities(id) ON DELETE CASCADE,rev INTEGER NOT NULL,hash TEXT NOT NULL,filename TEXT NOT NULL,size INTEGER NOT NULL,PRIMARY KEY(id,rev))`, `CREATE TABLE IF NOT EXISTS reminders(id TEXT REFERENCES entities(id) ON DELETE CASCADE,due TEXT NOT NULL,read INTEGER NOT NULL DEFAULT 0,PRIMARY KEY(id,due))`, `CREATE TABLE IF NOT EXISTS reminder_notices(id TEXT PRIMARY KEY,task TEXT NOT NULL REFERENCES entities(id) ON DELETE CASCADE,schedule TEXT NOT NULL,due TEXT NOT NULL,deliver TEXT NOT NULL,created TEXT NOT NULL,read_at TEXT NOT NULL,snooze_until TEXT NOT NULL,obsolete INTEGER NOT NULL CHECK(obsolete IN (0,1)),UNIQUE(task,schedule))`, `CREATE VIRTUAL TABLE IF NOT EXISTS search_index USING fts5(id UNINDEXED,kind UNINDEXED,body,tokenize='unicode61 remove_diacritics 2')`, `CREATE INDEX IF NOT EXISTS entities_kind ON entities(kind,state)`, `CREATE INDEX IF NOT EXISTS link_target ON links(target)`}
	for _, k := range Kinds {
		sp := Specs[k]
		a := []string{"id TEXT PRIMARY KEY REFERENCES entities(id) ON DELETE CASCADE"}
		for _, f := range sp.Fields {
			a = append(a, quote(f)+" TEXT NOT NULL DEFAULT ''")
		}
		q = append(q, "CREATE TABLE IF NOT EXISTS "+quote(k)+"("+strings.Join(a, ",")+")")
	}
	q = append(q, relationSchema...)
	q = append(q, mailSchema)
	q = append(q, documentSchema...)
	tx, e := s.DB.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	for _, a := range q {
		if _, e = tx.Exec(a); e != nil {
			return e
		}
	}
	if e = initAdvancedSearch(tx); e != nil {
		return e
	}
	if e = migrateBusiness(tx); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO meta VALUES('schema','5') ON CONFLICT(key) DO UPDATE SET value='5'"); e != nil {
		return e
	}
	return tx.Commit()
}
func quote(s string) string { return `"` + s + `"` }

type querier interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

func read(q querier, k, id string) (Obj, error) {
	sp, ok := Specs[k]
	if !ok {
		return nil, ErrMissing
	}
	cols := []string{"e.id", "e.rev", "e.created", "e.updated", "e.state"}
	for _, f := range sp.Fields {
		cols = append(cols, "t."+quote(f))
	}
	r := q.QueryRow("SELECT "+strings.Join(cols, ",")+" FROM entities e JOIN "+quote(k)+" t ON e.id=t.id WHERE e.id=? AND e.kind=?", id, k)
	o := Obj{}
	names := append([]string{"id", "rev", "created", "updated", "state"}, sp.Fields...)
	v := make([]any, len(names))
	ptr := make([]any, len(names))
	for i := range v {
		ptr[i] = &v[i]
	}
	if e := r.Scan(ptr...); e != nil {
		if e == sql.ErrNoRows {
			return nil, ErrMissing
		}
		return nil, e
	}
	for i, f := range names {
		o[f] = v[i]
	}
	for _, f := range sp.Multi {
		o[f] = []string{}
	}
	for f := range sp.Ref {
		o[f] = ""
	}
	rr, e := q.Query("SELECT field,value FROM values_multi WHERE id=? ORDER BY ord", id)
	if e != nil {
		return nil, e
	}
	for rr.Next() {
		var f, v string
		if e = rr.Scan(&f, &v); e != nil {
			rr.Close()
			return nil, e
		}
		o[f] = append(Strings(o[f]), v)
	}
	e = rr.Err()
	rr.Close()
	if e != nil {
		return nil, e
	}
	rr, e = q.Query("SELECT field,target FROM links WHERE id=? ORDER BY target", id)
	if e != nil {
		return nil, e
	}
	for rr.Next() {
		var f, v string
		if e = rr.Scan(&f, &v); e != nil {
			rr.Close()
			return nil, e
		}
		if _, ok := sp.Ref[f]; ok {
			o[f] = v
		} else {
			o[f] = append(Strings(o[f]), v)
		}
	}
	e = rr.Err()
	rr.Close()
	if e != nil {
		return nil, e
	}
	decorate(k, o)
	if k == "docs" {
		var h, f string
		var sz, rv int64
		if q.QueryRow("SELECT hash,filename,size,rev FROM files WHERE id=?", id).Scan(&h, &f, &sz, &rv) == nil {
			o["hash"] = h
			o["filename"] = f
			o["size"] = sz
			o["fileRev"] = rv
		}
	}
	return o, nil
}
func decorate(k string, o Obj) {
	// Additive optional fields preserve the exact legacy representation.
	if k == "offers" || k == "contacts" {
		for _, f := range []string{"recruiterRating", "sourceKind", "sourceSite", "sourceRecruiter", "sourceCompany"} {
			if Text(o, f) == "" {
				delete(o, f)
			}
		}
	}
	if k == "docs" {
		for _, f := range []string{"companies", "offers", "apps", "events", "tasks"} {
			if len(Strings(o[f])) == 0 {
				delete(o, f)
			}
		}
	}
	if k == "contacts" {
		o["companies"] = Strings(o["companies"])
		for _, key := range []string{"phoneLabels", "emailLabels"} {
			if len(Strings(o[key])) == 0 {
				delete(o, key)
			}
		}
	}
	if k == "tasks" {
		o["done"] = Text(o, "status") == "Terminée"
	}
	if k == "companies" {
		if Text(o, "pappers") == "" {
			delete(o, "pappers")
		}
		n := strings.Fields(Text(o, "name"))
		lg := ""
		for i, x := range n {
			if i > 1 {
				break
			}
			lg += string([]rune(x)[0])
		}
		o["logo"] = strings.ToUpper(lg)
		o["colors"] = []string{"#dcebe3", "#32654e"}
	}
}
func (s *Store) Get(k, id string) (Obj, error) { return read(s.DB, k, id) }

// Bulk read the current normalized rows in a single consistent transaction.
// This avoids the previous four queries per entity in large directories.
func list(q querier, k string) ([]Obj, error) {
	sp, ok := Specs[k]
	if !ok {
		return nil, ErrMissing
	}
	cols := []string{"e.id", "e.rev", "e.created", "e.updated", "e.state"}
	names := append([]string{"id", "rev", "created", "updated", "state"}, sp.Fields...)
	for _, f := range sp.Fields {
		cols = append(cols, "t."+quote(f))
	}
	rows, e := q.Query("SELECT "+strings.Join(cols, ",")+" FROM entities e JOIN "+quote(k)+" t ON e.id=t.id WHERE e.kind=? ORDER BY e.updated DESC,e.id", k)
	if e != nil {
		return nil, e
	}
	out := []Obj{}
	index := map[string]Obj{}
	for rows.Next() {
		v := make([]any, len(names))
		ptr := make([]any, len(names))
		for i := range v {
			ptr[i] = &v[i]
		}
		if e = rows.Scan(ptr...); e != nil {
			rows.Close()
			return nil, e
		}
		o := Obj{}
		for i, f := range names {
			o[f] = v[i]
		}
		for _, f := range sp.Multi {
			o[f] = []string{}
		}
		for f := range sp.Ref {
			o[f] = ""
		}
		index[Text(o, "id")] = o
		out = append(out, o)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	for _, table := range []string{"values_multi", "links"} {
		value, order := "value", "v.ord"
		if table == "links" {
			value, order = "target", "v.target"
		}
		rows, e = q.Query("SELECT v.id,v.field,v."+value+" FROM "+table+" v JOIN entities e ON e.id=v.id WHERE e.kind=? ORDER BY v.id,"+order, k)
		if e != nil {
			return nil, e
		}
		for rows.Next() {
			var id, f, v string
			if e = rows.Scan(&id, &f, &v); e != nil {
				rows.Close()
				return nil, e
			}
			o := index[id]
			if o == nil {
				rows.Close()
				return nil, errors.New("entité manquante")
			}
			if _, ok := sp.Ref[f]; ok {
				o[f] = v
			} else {
				o[f] = append(Strings(o[f]), v)
			}
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return nil, e
		}
	}
	if k == "docs" {
		rows, e = q.Query("SELECT id,hash,filename,size,rev FROM files")
		if e != nil {
			return nil, e
		}
		for rows.Next() {
			var id, h, f string
			var sz, rv int64
			if e = rows.Scan(&id, &h, &f, &sz, &rv); e != nil {
				rows.Close()
				return nil, e
			}
			if o := index[id]; o != nil {
				o["hash"] = h
				o["filename"] = f
				o["size"] = sz
				o["fileRev"] = rv
			}
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return nil, e
		}
	}
	for _, o := range out {
		decorate(k, o)
	}
	return out, nil
}
func (s *Store) List(k string) ([]Obj, error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	return list(tx, k)
}
func (s *Store) Snapshot() (map[string][]Obj, error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	out := map[string][]Obj{}
	for _, k := range Kinds {
		a, e := list(tx, k)
		if e != nil {
			return nil, e
		}
		out[k] = a
	}
	return out, nil
}

var relMulti = map[string]string{"companies": "companies", "contacts": "contacts", "campaigns": "campaigns", "offers": "offers", "apps": "apps", "events": "events", "tasks": "tasks"}

func validRef(tx *sql.Tx, id, k string) error {
	if e := checkMutable(tx, id); e != nil {
		return e
	}
	var actual, st string
	if e := tx.QueryRow("SELECT kind,state FROM entities WHERE id=?", id).Scan(&actual, &st); e != nil || actual != k || st == "trash" {
		return errors.New("relation invalide : " + k)
	}
	return nil
}
func validApplicationStatus(v string) bool {
	switch v {
	case "Brouillon", "Envoyée", "En cours d'étude", "Entretiens", "Proposition reçue", "Acceptée", "Refusée par entreprise", "Refusée par candidat", "Retirée", "Sans réponse":
		return true
	}
	return false
}

// Do not turn malformed values into empty fields via Text/Strings.
func validateBusinessInput(sp Spec, o Obj) error {
	for _, f := range sp.Fields {
		if v, ok := o[f]; ok {
			if x, ok := v.(string); !ok || len(x) > 1000000 || strings.ContainsRune(x, 0) {
				return fmt.Errorf("champ invalide : %s", f)
			}
		}
	}
	for f := range sp.Ref {
		if v, ok := o[f]; ok {
			if _, ok := v.(string); !ok {
				return fmt.Errorf("relation invalide : %s", f)
			}
		}
	}
	for _, f := range sp.Multi {
		if v, ok := o[f]; ok {
			switch a := v.(type) {
			case []string:
				if f != "tags" && len(a) > 1000 {
					return errors.New("liste trop longue")
				}
				for _, x := range a {
					if len(x) > 10000 || strings.ContainsRune(x, 0) {
						return errors.New("valeur multiple invalide")
					}
				}
			case []any:
				if f != "tags" && len(a) > 1000 {
					return errors.New("liste trop longue")
				}
				for _, v := range a {
					if x, ok := v.(string); !ok || len(x) > 10000 || strings.ContainsRune(x, 0) {
						return errors.New("valeur multiple invalide")
					}
				}
			default:
				return fmt.Errorf("liste invalide : %s", f)
			}
		}
	}
	return nil
}

// SaveDocument attaches an already validated immutable blob in the same SQL
// transaction as its record. A failed metadata validation publishes neither.
type DocumentFile struct {
	Hash, Filename string
	Size           int64
}

func (s *Store) SaveDocument(id string, o Obj, file DocumentFile) (Obj, error) {
	if !ValidHash(file.Hash) || file.Size <= 0 || file.Size > 32<<20 || file.Filename == "" {
		return nil, errors.New("fichier invalide")
	}
	path, e := s.Blob(file.Hash)
	if e != nil {
		return nil, e
	}
	if e = VerifyBlob(path, file.Hash, file.Size); e != nil {
		return nil, e
	}
	return s.saveRecord("docs", id, o, &file)
}
func (s *Store) Save(k, id string, o Obj) (Obj, error) { return s.saveRecord(k, id, o, nil) }
func (s *Store) saveRecord(k, id string, o Obj, file *DocumentFile) (Obj, error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	out, e := saveRecordTx(tx, k, id, o, file)
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return out, nil
}

// All compound writes share original validation and versioning.
func saveRecordTx(tx *sql.Tx, k, id string, o Obj, file *DocumentFile) (Obj, error) {
	sp, ok := Specs[k]
	if !ok {
		return nil, ErrMissing
	}
	if e := validateBusinessInput(sp, o); e != nil {
		return nil, e
	}
	var e error
	fresh := id == ""
	_, offerVersionExplicit := o["offerVersion"]
	_, phoneLabelsExplicit := o["phoneLabels"]
	_, emailLabelsExplicit := o["emailLabels"]
	rev := int64(1)
	at := Now()
	old := Obj{}
	if fresh {
		id = UUID()
		if _, e = tx.Exec("INSERT INTO entities VALUES(?,?,?,?,?,?)", id, k, rev, at, at, "active"); e != nil {
			return nil, e
		}
	} else {
		if e = checkMutable(tx, id); e != nil {
			return nil, e
		}
		old, e = read(tx, k, id)
		if e != nil {
			return nil, e
		}
		if k == "events" {
			if Text(old, "automatic") == "true" {
				return nil, errors.New("événement automatique immuable")
			}
			var n int
			if e = tx.QueryRow("SELECT count(*) FROM transmissions WHERE event=?", id).Scan(&n); e != nil {
				return nil, e
			}
			if n > 0 {
				return nil, errors.New("événement de transmission immuable")
			}
		}
		if Rev(o) != Rev(old) {
			return nil, ErrConflict
		}
		if Text(old, "state") == "trash" {
			return nil, errors.New("restaurer avant modification")
		}
		rev = Rev(old) + 1
		for key, val := range old {
			if _, ok := o[key]; !ok {
				o[key] = val
			}
		}
		if _, e = tx.Exec("UPDATE entities SET rev=?,updated=? WHERE id=?", rev, at, id); e != nil {
			return nil, e
		}
	}
	if k == "companies" && Text(o, "country") == "" {
		o["country"] = "France"
	}
	if k == "offers" && Text(o, "collected") == "" {
		o["collected"] = time.Now().Format("2006-01-02")
	}
	for _, f := range sp.Required {
		if strings.TrimSpace(Text(o, f)) == "" {
			return nil, fmt.Errorf("champ requis : %s", f)
		}
	}
	if k == "offers" || k == "apps" {
		if !fresh && Text(old, "company") != Text(o, "company") {
			var n int
			if e = tx.QueryRow("SELECT count(*) FROM links r JOIN links c ON c.id=r.id AND c.field='company' WHERE r.target=? AND r.field IN ('offer','app') AND c.target<>?", id, Text(o, "company")).Scan(&n); e != nil {
				return nil, e
			}
			if n > 0 {
				return nil, errors.New("changement d’entreprise incompatible avec les relations existantes")
			}
		}
		if Text(o, "company") == "" {
			return nil, errors.New("entreprise obligatoire")
		}
	}
	if k == "contacts" {
		if len(Strings(o["companies"])) > 1 {
			return nil, errors.New("un seul rattachement actuel")
		}
		if !phoneLabelsExplicit {
			pruneCoordinateLabels(o, "phones", "phoneLabels")
		}
		if !emailLabelsExplicit {
			pruneCoordinateLabels(o, "emails", "emailLabels")
		}
		if e = validateCoordinateLabels(o); e != nil {
			return nil, e
		}
	}
	if k == "events" && Text(o, "company") == "" && Text(o, "offer") == "" && Text(o, "app") == "" && Text(o, "task") == "" && len(Strings(o["contacts"])) == 0 {
		return nil, errors.New("au moins une relation requise")
	}
	for _, f := range []string{"date", "deadline", "end", "closed", "collected"} {
		if v := Text(o, f); v != "" {
			if _, e = time.Parse("2006-01-02", v); e != nil {
				return nil, fmt.Errorf("date invalide : %s", f)
			}
		}
	}
	if k == "tasks" {
		if e = validTask(o); e != nil {
			return nil, e
		}
	}
	if k == "apps" {
		if !validApplicationStatus(Text(o, "status")) {
			return nil, errors.New("statut invalide")
		}
	}
	if e = prepareBusiness(tx, k, old, o, fresh); e != nil {
		return nil, e
	}
	for f, kind := range sp.Ref {
		v := Text(o, f)
		if v != "" {
			if e = validRef(tx, v, kind); e != nil {
				return nil, e
			}
			if (f == "offer" || f == "app") && Text(o, "company") != "" {
				rel, e := read(tx, kind, v)
				if e != nil || Text(rel, "company") != Text(o, "company") {
					return nil, errors.New("entreprise incohérente")
				}
			}
		}
	}
	if k == "apps" && Text(o, "offer") != "" {
		r, e := read(tx, "offers", Text(o, "offer"))
		if e != nil {
			return nil, e
		}
		if fresh || Text(old, "offer") != Text(o, "offer") || Text(old, "status") == "Brouillon" {
			v := Text(o, "offerVersion")
			// Legacy forms and callers default to the current immutable revision.
			if v == "" || (!fresh && Text(old, "offer") != Text(o, "offer") && !offerVersionExplicit) {
				v = fmt.Sprint(Rev(r))
			}
			var n int
			if e = tx.QueryRow("SELECT count(*) FROM versions WHERE id=? AND CAST(rev AS TEXT)=?", Text(o, "offer"), v).Scan(&n); e != nil {
				return nil, e
			}
			if n != 1 {
				return nil, errors.New("version d'annonce introuvable")
			}
			o["offerVersion"] = v
		} else {
			o["offerVersion"] = Text(old, "offerVersion")
		}
	} else if k == "apps" {
		o["offerVersion"] = ""
	}
	col := []string{"id"}
	args := []any{id}
	marks := []string{"?"}
	updates := []string{}
	for _, f := range sp.Fields {
		v := Text(o, f)
		if len(v) > 1_000_000 {
			return nil, errors.New("champ trop volumineux")
		}
		col = append(col, quote(f))
		args = append(args, v)
		marks = append(marks, "?")
		updates = append(updates, quote(f)+"=excluded."+quote(f))
	}
	if _, e = tx.Exec("INSERT INTO "+quote(k)+"("+strings.Join(col, ",")+") VALUES("+strings.Join(marks, ",")+") ON CONFLICT(id) DO UPDATE SET "+strings.Join(updates, ","), args...); e != nil {
		return nil, e
	}
	for _, table := range []string{"links", "values_multi"} {
		if _, e = tx.Exec("DELETE FROM "+table+" WHERE id=?", id); e != nil {
			return nil, e
		}
	}
	for f := range sp.Ref {
		if v := Text(o, f); v != "" {
			if _, e = tx.Exec("INSERT INTO links VALUES(?,?,?)", id, f, v); e != nil {
				return nil, e
			}
		}
	}
	for _, f := range sp.Multi {
		vals := Strings(o[f])
		if f != "tags" && len(vals) > 1000 {
			return nil, errors.New("liste trop longue")
		}
		seen := map[string]bool{}
		for i, v := range vals {
			if seen[v] {
				continue
			}
			seen[v] = true
			if kind, ok := relMulti[f]; ok {
				if e = validRef(tx, v, kind); e != nil {
					return nil, e
				}
				_, e = tx.Exec("INSERT INTO links VALUES(?,?,?)", id, f, v)
			} else {
				_, e = tx.Exec("INSERT INTO values_multi VALUES(?,?,?,?)", id, f, i, v)
			}
			if e != nil {
				return nil, e
			}
		}
	}
	if file != nil {
		var fr int64
		if e = tx.QueryRow("SELECT COALESCE(max(rev),0)+1 FROM file_versions WHERE id=?", id).Scan(&fr); e != nil {
			return nil, e
		}
		if _, e = tx.Exec("INSERT INTO file_versions VALUES(?,?,?,?,?)", id, fr, file.Hash, file.Filename, file.Size); e != nil {
			return nil, e
		}
		if _, e = tx.Exec("INSERT INTO files VALUES(?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET rev=excluded.rev,hash=excluded.hash,filename=excluded.filename,size=excluded.size", id, fr, file.Hash, file.Filename, file.Size); e != nil {
			return nil, e
		}
		if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", at, "file_version", id, ""); e != nil {
			return nil, e
		}
	}
	out, e := read(tx, k, id)
	if e != nil {
		return nil, e
	}
	b, _ := json.Marshal(out)
	if _, e = tx.Exec("INSERT INTO versions VALUES(?,?,?,?)", id, rev, at, string(b)); e != nil {
		return nil, e
	}
	if _, e = tx.Exec("DELETE FROM search_index WHERE id=?", id); e != nil {
		return nil, e
	}
	if _, e = tx.Exec("INSERT INTO search_index VALUES(?,?,?)", id, k, string(b)); e != nil {
		return nil, e
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", at, "save", id, k); e != nil {
		return nil, e
	}
	if e = afterBusiness(tx, k, old, out, o, fresh); e != nil {
		return nil, e
	}
	return out, nil
}
func (s *Store) State(k, id, state string, rev int64) error {
	tx, e := s.DB.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = stateTx(tx, k, id, state, rev); e != nil {
		return e
	}
	return tx.Commit()
}
func stateTx(tx *sql.Tx, k, id, state string, rev int64) error {
	if state != "active" && state != "archived" && state != "trash" {
		return errors.New("état invalide")
	}
	o, e := read(tx, k, id)
	if e != nil {
		return e
	}
	if Rev(o) != rev {
		return ErrConflict
	}
	if e = checkMutable(tx, id); e != nil {
		return e
	}
	if state == "trash" {
		if k == "events" && Text(o, "automatic") == "true" {
			return errors.New("événement automatique protégé")
		}
		if locked, e := dependent(tx, id); e != nil {
			return e
		} else if locked {
			return errors.New("entité liée à une relation, transmission ou fusion historique")
		}
		var n int
		if e = tx.QueryRow("SELECT count(*) FROM links WHERE target=?", id).Scan(&n); e != nil {
			return e
		}
		if n > 0 {
			return errors.New("entité encore référencée")
		}
	}
	if _, e = tx.Exec("UPDATE entities SET state=?,rev=rev+1,updated=? WHERE id=?", state, Now(), id); e != nil {
		return e
	}
	if e = RecordVersionTx(tx, k, id); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), state, id, k); e != nil {
		return e
	}
	return nil
}

// RestoreArchived applies the entire selection or none of it. Every record
// has an explicit revision; a merged historical identity cannot be revived.
func (s *Store) RestoreArchived(raw any) (int, error) {
	rows, ok := raw.([]any)
	if !ok || len(rows) == 0 || len(rows) > 100 {
		return 0, errors.New("sélection de restauration invalide")
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return 0, e
	}
	defer tx.Rollback()
	seen := map[string]bool{}
	for _, v := range rows {
		o, ok := v.(map[string]any)
		if !ok || len(o) != 3 {
			return 0, errors.New("sélection de restauration invalide")
		}
		k, id, rev := Text(o, "kind"), Text(o, "id"), Rev(o)
		if _, ok := Specs[k]; !ok || !uuidPattern.MatchString(id) || rev <= 0 || seen[id] {
			return 0, errors.New("sélection de restauration invalide")
		}
		seen[id] = true
		cur, e := read(tx, k, id)
		if e != nil {
			return 0, e
		}
		if Rev(cur) != rev {
			return 0, ErrConflict
		}
		if Text(cur, "state") != "archived" && Text(cur, "state") != "trash" {
			return 0, ErrConflict
		}
		if e = stateTx(tx, k, id, "active", rev); e != nil {
			return 0, e
		}
	}
	if e = verifySemantics(tx); e != nil {
		return 0, e
	}
	if e = tx.Commit(); e != nil {
		return 0, e
	}
	return len(rows), nil
}

func (s *Store) Prefs() (Obj, error) {
	var r int64
	var b string
	if e := s.DB.QueryRow("SELECT rev,body FROM prefs WHERE id=1").Scan(&r, &b); e != nil {
		return nil, e
	}
	o := Obj{}
	if e := json.Unmarshal([]byte(b), &o); e != nil {
		return nil, e
	}
	o["rev"] = r
	return o, nil
}
func (s *Store) SavePrefs(o Obj) (Obj, error) {
	r := Rev(o)
	delete(o, "drafts")
	delete(o, "activityHistory")
	if e := validateProfile(o); e != nil {
		return nil, e
	}
	if v, ok := o["timezone"]; ok {
		z, ok := v.(string)
		if !ok || len(z) > 128 {
			return nil, errors.New("fuseau horaire invalide")
		}
		if z != "" {
			if _, e := time.LoadLocation(z); e != nil {
				return nil, errors.New("fuseau horaire invalide")
			}
		}
	}
	if e := validateNoticePrefs(o); e != nil {
		return nil, e
	}
	delete(o, "rev")
	b, e := json.Marshal(o)
	if e != nil || len(b) > 500000 {
		return nil, errors.New("préférences invalides")
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	var oldRaw string
	if e = tx.QueryRow("SELECT body FROM prefs WHERE id=1").Scan(&oldRaw); e != nil {
		return nil, e
	}
	old, e := decodeObj(oldRaw)
	if e != nil {
		return nil, e
	}
	for _, k := range []string{"drafts", "activityHistory"} {
		if v, ok := old[k]; ok {
			o[k] = v
		}
	}
	b, e = json.Marshal(o)
	if e != nil || len(b) > 500000 {
		return nil, errors.New("préférences invalides")
	}
	res, e := tx.Exec("UPDATE prefs SET rev=rev+1,body=? WHERE id=1 AND rev=?", string(b), r)
	if e != nil {
		return nil, e
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return nil, ErrConflict
	}
	if o["mailEnabled"] != true {
		if _, e = tx.Exec("DELETE FROM meta WHERE key='mail_activation'"); e != nil {
			return nil, e
		}
	} else if old["mailEnabled"] != true || Text(old, "mailAddress") != Text(o, "mailAddress") {
		if _, e = tx.Exec("INSERT INTO meta(key,value) VALUES('mail_activation',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", time.Now().UTC().Format(time.RFC3339Nano)); e != nil {
			return nil, e
		}
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	o["rev"] = r + 1
	delete(o, "drafts")
	delete(o, "activityHistory")
	return o, nil
}
func (s *Store) Versions(id string) ([]Obj, error) {
	rr, e := s.DB.Query("SELECT snapshot FROM versions WHERE id=? ORDER BY rev DESC", id)
	if e != nil {
		return nil, e
	}
	defer rr.Close()
	a := []Obj{}
	for rr.Next() {
		var b string
		var o Obj
		if e = rr.Scan(&b); e != nil {
			return nil, e
		}
		if e = json.Unmarshal([]byte(b), &o); e != nil {
			return nil, e
		}
		a = append(a, o)
	}
	return a, rr.Err()
}
func (s *Store) Search(q string) ([]Obj, error) {
	t := strings.Fields(q)
	if len(t) == 0 {
		return []Obj{}, nil
	}
	for i, x := range t {
		t[i] = `"` + strings.ReplaceAll(x, `"`, `""`) + `"*`
	}
	match := strings.Join(t, " AND ")
	r, e := s.DB.Query("SELECT id,kind FROM search_index WHERE search_index MATCH ? ORDER BY rank LIMIT 100", match)
	if e != nil {
		return nil, e
	}
	pairs := [][2]string{}
	for r.Next() {
		var p [2]string
		if e = r.Scan(&p[0], &p[1]); e != nil {
			r.Close()
			return nil, e
		}
		pairs = append(pairs, p)
	}
	r.Close()
	out := []Obj{}
	seen := map[string]Obj{}
	for _, p := range pairs {
		o, e := s.Get(p[1], p[0])
		if e == nil && Text(o, "state") != "trash" {
			o["entityKind"] = p[1]
			seen[p[0]] = o
			out = append(out, o)
		}
	}
	hits, e := s.DocumentSearch(match)
	if e != nil {
		return nil, e
	}
	for _, h := range hits {
		id := Text(h, "id")
		o := seen[id]
		if o == nil {
			if len(out) >= 100 {
				continue
			}
			o, e = s.Get("docs", id)
			if e != nil || Text(o, "state") == "trash" {
				continue
			}
			o["entityKind"] = "docs"
			seen[id] = o
			out = append(out, o)
		}
		if o["matchFileRev"] == nil {
			o["matchFileRev"] = h["matchFileRev"]
			o["matchSnippet"] = h["matchSnippet"]
		}
		a, _ := o["matchedFileRevs"].([]any)
		o["matchedFileRevs"] = append(a, h["matchFileRev"])
	}
	return out, nil
}
func (s *Store) Integrity() (Obj, error) { return databaseIntegrity(s.DB) }
func databaseIntegrity(q querier) (Obj, error) {
	r, e := q.Query("PRAGMA integrity_check")
	if e != nil {
		return nil, e
	}
	result := "ok"
	var issues int
	for r.Next() {
		var v string
		if e = r.Scan(&v); e != nil {
			r.Close()
			return nil, e
		}
		if v != "ok" {
			issues++
			result = "anomalie"
		}
	}
	e = r.Err()
	r.Close()
	if e != nil {
		return nil, e
	}
	r, e = q.Query("PRAGMA foreign_key_check")
	if e != nil {
		return nil, e
	}
	n := 0
	for r.Next() {
		n++
	}
	e = r.Err()
	r.Close()
	if e != nil {
		return nil, e
	}
	return Obj{"sqlite": result, "sqliteIssues": issues, "foreignKeys": n}, nil
}
func (s *Store) Journal() ([]Obj, error) {
	r, e := s.DB.Query("SELECT at,action,entity,detail FROM journal ORDER BY seq DESC LIMIT 200")
	if e != nil {
		return nil, e
	}
	defer r.Close()
	a := []Obj{}
	for r.Next() {
		var at, ac, id, d string
		if e = r.Scan(&at, &ac, &id, &d); e != nil {
			return nil, e
		}
		a = append(a, Obj{"at": at, "action": ac, "id": id, "detail": d})
	}
	return a, r.Err()
}
func SortedKeys(o Obj) []string {
	a := []string{}
	for k := range o {
		a = append(a, k)
	}
	sort.Strings(a)
	return a
}
