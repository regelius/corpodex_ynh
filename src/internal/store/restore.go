package store

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Laboratory limits. Reject oversized input, never partially restore it.
const MaxArchive int64 = 128 << 20
const maxExpanded uint64 = 512 << 20

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type portableFile struct {
	ID       string `json:"id"`
	Rev      int64  `json:"rev"`
	Hash     string `json:"hash"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}
type portableData struct {
	Format      int              `json:"format"`
	Records     map[string][]Obj `json:"records"`
	Versions    map[string][]Obj `json:"versions"`
	Preferences Obj              `json:"preferences"`
	Files       []portableFile   `json:"files"`
	Reminders   []Obj            `json:"reminders,omitempty"`
	Relations   *RelationsData   `json:"relations,omitempty"`
}

// Reject ambiguous duplicate keys and excessive nesting before decoding.
func checkJSONStructure(d *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("JSON trop imbriqué")
	}
	v, e := d.Token()
	if e != nil {
		return e
	}
	delimiter, ok := v.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			key, e := d.Token()
			if e != nil {
				return e
			}
			k, ok := key.(string)
			if !ok || seen[k] {
				return errors.New("clé JSON dupliquée ou invalide")
			}
			seen[k] = true
			if e = checkJSONStructure(d, depth+1); e != nil {
				return e
			}
		}
		v, e = d.Token()
		if e != nil || v != json.Delim('}') {
			return errors.New("objet JSON invalide")
		}
	case '[':
		for d.More() {
			if e = checkJSONStructure(d, depth+1); e != nil {
				return e
			}
		}
		v, e = d.Token()
		if e != nil || v != json.Delim(']') {
			return errors.New("tableau JSON invalide")
		}
	default:
		return errors.New("JSON invalide")
	}
	return nil
}

// DecodeRequest rejects ambiguous keys and nested payloads, just as archive import does,
// while keeping ordinary float64 numbers for the existing API contract.
func DecodeRequest(b []byte) (Obj, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if e := checkJSONStructure(d, 0); e != nil {
		return nil, e
	}
	if _, e := d.Token(); e != io.EOF {
		return nil, errors.New("JSON excedentaire")
	}
	var o Obj
	if e := json.Unmarshal(b, &o); e != nil || o == nil {
		return nil, errors.New("objet JSON requis")
	}
	return o, nil
}

func strictJSON(b []byte, v any) error {
	scan := json.NewDecoder(bytes.NewReader(b))
	scan.UseNumber()
	if e := checkJSONStructure(scan, 0); e != nil {
		return e
	}
	if _, e := scan.Token(); e != io.EOF {
		return errors.New("JSON excédentaire")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	var x any
	if d.Decode(&x) != io.EOF {
		return errors.New("JSON excédentaire")
	}
	return nil
}
func readMember(f *zip.File, limit int64) ([]byte, error) {
	if f == nil || f.UncompressedSize64 > uint64(limit) {
		return nil, errors.New("membre absent ou trop volumineux")
	}
	r, e := f.Open()
	if e != nil {
		return nil, e
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, limit+1))
	if e != nil || int64(len(b)) > limit || uint64(len(b)) != f.UncompressedSize64 {
		return nil, errors.New("membre invalide")
	}
	return b, nil
}
func hashBytes(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validName(s string) bool {
	return s != "" && s != "." && s != ".." && len(s) <= 255 && !strings.ContainsAny(s, "/\\\x00\r\n")
}
func hasTime(s string) bool { _, e := time.Parse(time.RFC3339Nano, s); return e == nil }
func checkRecord(k string, o Obj) error {
	if !uuidPattern.MatchString(Text(o, "id")) || Rev(o) < 1 || !hasTime(Text(o, "created")) || !hasTime(Text(o, "updated")) {
		return errors.New("identité ou révision invalide")
	}
	switch Text(o, "state") {
	case "active", "archived", "trash":
	default:
		return errors.New("état invalide")
	}
	sp := Specs[k]
	for _, f := range sp.Fields {
		if v, ok := o[f]; ok {
			if x, ok := v.(string); !ok || len(x) > 1_000_000 {
				return errors.New("champ invalide")
			}
		}
	}
	for _, f := range sp.Required {
		if strings.TrimSpace(Text(o, f)) == "" {
			return errors.New("champ requis : " + f)
		}
	}
	if (k == "offers" || k == "apps") && Text(o, "company") == "" {
		return errors.New("entreprise obligatoire")
	}
	if k == "contacts" {
		if len(Strings(o["companies"])) > 1 {
			return errors.New("rattachement multiple")
		}
		if e := validateCoordinateLabels(o); e != nil {
			return e
		}
	}
	if k == "events" && Text(o, "company") == "" && Text(o, "offer") == "" && Text(o, "app") == "" && Text(o, "task") == "" && len(Strings(o["contacts"])) == 0 {
		return errors.New("événement sans relation")
	}
	for _, f := range []string{"date", "deadline", "end", "closed", "collected"} {
		if v := Text(o, f); v != "" {
			if _, e := time.Parse("2006-01-02", v); e != nil {
				return errors.New("date invalide")
			}
		}
	}
	if k == "offers" {
		if e := validOfferSource(o); e != nil {
			return e
		}
	}
	if k == "contacts" {
		if e := validBusiness(k, o); e != nil {
			return e
		}
	}
	if k == "events" {
		if e := validMilestone(o); e != nil {
			return e
		}
	}
	if k == "tasks" {
		if Text(o, "repeatMode") != "" {
			if e := validRecurrence(o); e != nil {
				return e
			}
		}
		if e := validTask(o); e != nil {
			return e
		}
	}
	if k == "apps" && !validApplicationStatus(Text(o, "status")) {
		return errors.New("statut invalide")
	}
	for f := range sp.Ref {
		if v, ok := o[f]; ok {
			if _, ok := v.(string); !ok {
				return errors.New("relation invalide")
			}
		}
	}
	for _, f := range sp.Multi {
		if v, ok := o[f]; ok {
			a, ok := v.([]any)
			if !ok || (f != "tags" && len(a) > 1000) {
				return errors.New("liste invalide")
			}
			seen := map[string]bool{}
			for _, v := range a {
				s, ok := v.(string)
				if !ok || s == "" || len(s) > 10000 || seen[s] {
					return errors.New("valeur multiple invalide")
				}
				seen[s] = true
			}
		}
	}
	return nil
}

// Compare authoritative fields, not display-only decorations or additive empty
// fields from a previous schema. Multi-relations are sets; ordered values remain ordered.
func SameCurrentRecord(kind string, a, b Obj) bool {
	if Rev(a) != Rev(b) {
		return false
	}
	fields := append([]string{"id", "created", "updated", "state"}, Specs[kind].Fields...)
	if kind == "docs" {
		fields = append(fields, "hash", "filename")
		if number(a["size"]) != number(b["size"]) || number(a["fileRev"]) != number(b["fileRev"]) {
			return false
		}
	}
	for _, f := range fields {
		if Text(a, f) != Text(b, f) {
			return false
		}
	}
	for f := range Specs[kind].Ref {
		if Text(a, f) != Text(b, f) {
			return false
		}
	}
	for _, f := range Specs[kind].Multi {
		x, y := Strings(a[f]), Strings(b[f])
		if _, ok := relMulti[f]; ok {
			sort.Strings(x)
			sort.Strings(y)
		}
		if len(x) != len(y) {
			return false
		}
		for i := range x {
			if x[i] != y[i] {
				return false
			}
		}
	}
	return true
}

func insertTyped(tx *sql.Tx, k, id string, o Obj) error {
	cols := []string{"id"}
	args := []any{id}
	q := []string{"?"}
	for _, f := range Specs[k].Fields {
		cols = append(cols, quote(f))
		args = append(args, Text(o, f))
		q = append(q, "?")
	}
	_, e := tx.Exec("INSERT INTO "+quote(k)+"("+strings.Join(cols, ",")+") VALUES("+strings.Join(q, ",")+")", args...)
	return e
}

// A historical reference can target an archived or trashed record, but its
// identity and entity type must remain valid. Format 5 makes this explicit.
func checkHistoricalRefs(k string, o Obj, kinds map[string]string) error {
	sp := Specs[k]
	for f, targetKind := range sp.Ref {
		if v := Text(o, f); v != "" && kinds[v] != targetKind {
			return errors.New("relation historique incompatible : " + f)
		}
	}
	for _, f := range sp.Multi {
		if targetKind, ok := relMulti[f]; ok {
			for _, v := range Strings(o[f]) {
				if kinds[v] != targetKind {
					return errors.New("relation historique incompatible : " + f)
				}
			}
		}
	}
	return nil
}

func insertRelations(tx *sql.Tx, k, id string, o Obj, all map[string]Obj, kinds map[string]string) error {
	sp := Specs[k]
	put := func(f, v, targetKind string) error {
		if kinds[v] != targetKind || Text(all[v], "state") == "trash" {
			return errors.New("relation incompatible : " + f)
		}
		_, e := tx.Exec("INSERT INTO links VALUES(?,?,?)", id, f, v)
		return e
	}
	for f, kind := range sp.Ref {
		if v := Text(o, f); v != "" {
			if e := put(f, v, kind); e != nil {
				return e
			}
			if (f == "offer" || f == "app") && Text(o, "company") != "" && Text(all[v], "company") != Text(o, "company") {
				return errors.New("entreprise incohérente")
			}
		}
	}
	for _, f := range sp.Multi {
		for i, v := range Strings(o[f]) {
			if kind, ok := relMulti[f]; ok {
				if e := put(f, v, kind); e != nil {
					return e
				}
			} else {
				if _, e := tx.Exec("INSERT INTO values_multi VALUES(?,?,?,?)", id, f, i, v); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

// Restore an exported archive into a database without business entities. The
// existing local owner, password, TOTP and recovery codes are NOT overwritten.
// A single SQL transaction publishes all records after verified blobs exist.
func (s *Store) RestoreArchive(filename string) (count int, err error) {
	st, e := os.Stat(filename)
	if e != nil || !st.Mode().IsRegular() || st.Size() > MaxArchive {
		return 0, errors.New("archive invalide ou trop volumineuse")
	}
	z, e := zip.OpenReader(filename)
	if e != nil {
		return 0, errors.New("ZIP invalide")
	}
	defer z.Close()
	if len(z.File) > 50000 {
		return 0, errors.New("trop de membres")
	}
	members := map[string]*zip.File{}
	var total uint64
	for _, f := range z.File {
		n := f.Name
		if n != "data.json" && n != "manifest.json" && !(strings.HasPrefix(n, "documents/") && ValidHash(strings.TrimPrefix(n, "documents/"))) {
			return 0, errors.New("chemin ou membre interdit")
		}
		if members[n] != nil || !f.Mode().IsRegular() || f.Flags&1 != 0 || (f.Method != zip.Store && f.Method != zip.Deflate) || f.UncompressedSize64 > maxExpanded-total {
			return 0, errors.New("membre ZIP invalide")
		}
		total += f.UncompressedSize64
		members[n] = f
	}
	manifestBytes, e := readMember(members["manifest.json"], 8<<20)
	if e != nil {
		return 0, e
	}
	manifest := map[string]string{}
	if e = strictJSON(manifestBytes, &manifest); e != nil || len(manifest) != len(members)-1 {
		return 0, errors.New("manifeste invalide")
	}
	for n, h := range manifest {
		if n == "manifest.json" || members[n] == nil || !ValidHash(h) {
			return 0, errors.New("manifeste incohérent")
		}
	}
	data, e := readMember(members["data.json"], 64<<20)
	if e != nil || hashBytes(data) != manifest["data.json"] {
		return 0, errors.New("empreinte des données invalide")
	}
	var d portableData
	if e = strictJSON(data, &d); e != nil || (d.Format != 1 && d.Format != 2 && d.Format != 3 && d.Format != 4 && d.Format != 5 && d.Format != 6) || len(d.Records) != len(Kinds) || d.Preferences == nil {
		return 0, errors.New("format de données incompatible")
	}
	all := map[string]Obj{}
	kinds := map[string]string{}
	for _, k := range Kinds {
		records, ok := d.Records[k]
		if !ok {
			return 0, errors.New("collection absente")
		}
		for _, o := range records {
			if e = checkRecord(k, o); e != nil {
				return 0, e
			}
			id := Text(o, "id")
			if all[id] != nil {
				return 0, errors.New("identifiant dupliqué")
			}
			all[id] = o
			kinds[id] = k
		}
	}
	if len(all) > 100000 {
		return 0, errors.New("trop d'entités")
	}
	if len(d.Versions) != len(all) {
		return 0, errors.New("historique incomplet")
	}
	for id, vs := range d.Versions {
		if all[id] == nil {
			return 0, errors.New("historique orphelin")
		}
		seen := map[int64]bool{}
		for _, o := range vs {
			if e = checkRecord(kinds[id], o); e != nil {
				return 0, errors.New("version historique invalide")
			}
			rv := Rev(o)
			if Text(o, "id") != id || rv < 1 || rv > Rev(all[id]) || seen[rv] || !hasTime(Text(o, "updated")) {
				return 0, errors.New("version invalide")
			}
			seen[rv] = true
			if d.Format >= 5 {
				if d.Format >= 6 && rv == Rev(all[id]) && !SameCurrentRecord(kinds[id], all[id], o) {
					return 0, errors.New("version courante divergente")
				}
				if e = checkHistoricalRefs(kinds[id], o, kinds); e != nil {
					return 0, e
				}
			}
		}
		if d.Format >= 6 && !seen[Rev(all[id])] {
			return 0, errors.New("version courante absente")
		}
	}
	hashes := map[string]int64{}
	byDoc := map[string][]portableFile{}
	seenFiles := map[string]bool{}
	for _, f := range d.Files {
		if kinds[f.ID] != "docs" || f.Rev < 1 || !ValidHash(f.Hash) || !validName(f.Filename) || f.Size < 1 || f.Size > 32<<20 {
			return 0, errors.New("version documentaire invalide")
		}
		key := fmt.Sprintf("%s/%d", f.ID, f.Rev)
		if seenFiles[key] {
			return 0, errors.New("version documentaire dupliquée")
		}
		seenFiles[key] = true
		if n, ok := hashes[f.Hash]; ok && n != f.Size {
			return 0, errors.New("taille documentaire incohérente")
		}
		hashes[f.Hash] = f.Size
		byDoc[f.ID] = append(byDoc[f.ID], f)
	}
	if len(hashes) != len(members)-2 {
		return 0, errors.New("fichiers non référencés ou absents")
	}
	for id, files := range byDoc {
		sort.Slice(files, func(i, j int) bool { return files[i].Rev < files[j].Rev })
		last := files[len(files)-1]
		o := all[id]
		if Text(o, "hash") != last.Hash || Text(o, "filename") != last.Filename || number(o["fileRev"]) != last.Rev || number(o["size"]) != last.Size {
			return 0, errors.New("version courante incohérente")
		}
	}
	for id, o := range all {
		if kinds[id] == "docs" && Text(o, "hash") != "" && len(byDoc[id]) == 0 {
			return 0, errors.New("fichier sans version")
		}
		if kinds[id] == "apps" && Text(o, "offer") != "" {
			offer := Text(o, "offer")
			found := false
			for _, v := range d.Versions[offer] {
				if fmt.Sprint(Rev(v)) == Text(o, "offerVersion") {
					found = true
					break
				}
			}
			if !found {
				return 0, errors.New("version d'annonce introuvable")
			}
		}
	}
	// Stage each member under a controlled generated name, never extract ZIP paths.
	stage, e := os.MkdirTemp(s.Dir, "restore-")
	if e != nil {
		return 0, e
	}
	defer os.RemoveAll(stage)
	for h, n := range hashes {
		member := "documents/" + h
		f := members[member]
		if f == nil || manifest[member] != h || f.UncompressedSize64 != uint64(n) {
			return 0, errors.New("document absent ou incohérent")
		}
		r, e := f.Open()
		if e != nil {
			return 0, e
		}
		out, e := os.OpenFile(filepath.Join(stage, h), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			r.Close()
			return 0, e
		}
		digest := sha256.New()
		size, e := io.Copy(io.MultiWriter(out, digest), io.LimitReader(r, n+1))
		r.Close()
		if e == nil {
			e = out.Sync()
		}
		ce := out.Close()
		if e != nil || ce != nil || size != n || hex.EncodeToString(digest.Sum(nil)) != h {
			return 0, errors.New("document altéré")
		}
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return 0, e
	}
	defer tx.Rollback()
	var existing int
	if e = tx.QueryRow("SELECT count(*) FROM entities").Scan(&existing); e != nil {
		return 0, e
	}
	if existing != 0 {
		return 0, errors.New("restauration réservée à une instance vide")
	}
	for _, k := range Kinds {
		for _, o := range d.Records[k] {
			id := Text(o, "id")
			if _, e = tx.Exec("INSERT INTO entities VALUES(?,?,?,?,?,?)", id, k, Rev(o), Text(o, "created"), Text(o, "updated"), Text(o, "state")); e != nil {
				return 0, e
			}
			if e = insertTyped(tx, k, id, o); e != nil {
				return 0, e
			}
		}
	}
	for _, k := range Kinds {
		for _, o := range d.Records[k] {
			id := Text(o, "id")
			if e = insertRelations(tx, k, id, o, all, kinds); e != nil {
				return 0, e
			}
			for _, v := range d.Versions[id] {
				b, e := json.Marshal(v)
				if e != nil {
					return 0, e
				}
				if _, e = tx.Exec("INSERT INTO versions VALUES(?,?,?,?)", id, Rev(v), Text(v, "updated"), string(b)); e != nil {
					return 0, e
				}
			}
		}
	}
	for id, files := range byDoc {
		for _, f := range files {
			if _, e = tx.Exec("INSERT INTO file_versions VALUES(?,?,?,?,?)", f.ID, f.Rev, f.Hash, f.Filename, f.Size); e != nil {
				return 0, e
			}
		}
		f := files[len(files)-1]
		if _, e = tx.Exec("INSERT INTO files VALUES(?,?,?,?,?)", id, f.Rev, f.Hash, f.Filename, f.Size); e != nil {
			return 0, e
		}
	}
	for id, k := range kinds {
		o, e := read(tx, k, id)
		if e != nil {
			return 0, e
		}
		b, e := json.Marshal(o)
		if e != nil {
			return 0, e
		}
		if _, e = tx.Exec("INSERT INTO search_index VALUES(?,?,?)", id, k, string(b)); e != nil {
			return 0, e
		}
		if _, e = tx.Exec("INSERT OR IGNORE INTO versions VALUES(?,?,?,?)", id, Rev(o), Text(o, "updated"), string(b)); e != nil {
			return 0, e
		}
	}
	if d.Format == 1 && len(d.Reminders) > 0 {
		return 0, errors.New("format de rappels incompatible")
	}
	if len(d.Reminders) > 100000 {
		return 0, errors.New("trop de rappels")
	}
	seenNotices := map[string]bool{}
	for _, n := range d.Reminders {
		id := Text(n, "id")
		task := Text(n, "task")
		key := Text(n, "schedule")
		due := Text(n, "due")
		deliver := Text(n, "deliver")
		createdAt := Text(n, "created")
		readAt := Text(n, "readAt")
		snooze := Text(n, "snoozeUntil")
		obsolete, ok := n["obsolete"].(bool)
		if !uuidPattern.MatchString(id) || seenNotices[id] || kinds[task] != "tasks" || key != due+"/"+deliver || !hasTime(due) || !hasTime(deliver) || !hasTime(createdAt) || readAt != "" && !hasTime(readAt) || snooze != "" && !hasTime(snooze) || !ok {
			return 0, errors.New("rappel invalide")
		}
		seenNotices[id] = true
		if _, e = tx.Exec("INSERT INTO reminder_notices VALUES(?,?,?,?,?,?,?,?,?)", id, task, key, due, deliver, createdAt, readAt, snooze, obsolete); e != nil {
			return 0, e
		}
	}
	if (d.Format >= 3) != (d.Relations != nil) {
		return 0, errors.New("format des relations incompatible")
	}
	if e = restoreRelations(tx, d.Relations); e != nil {
		return 0, e
	}
	if e = verifySemantics(tx); e != nil {
		return 0, e
	}
	if z := Text(d.Preferences, "timezone"); z != "" {
		if _, e = time.LoadLocation(z); e != nil {
			return 0, errors.New("fuseau horaire invalide")
		}
	}
	if e = validateProfile(d.Preferences); e != nil {
		return 0, e
	}
	if e = validateNoticePrefs(d.Preferences); e != nil {
		return 0, e
	}
	// Portable data cannot automatically authorize external mail from a new instance.
	if d.Preferences["mailEnabled"] == true {
		d.Preferences["mailEnabled"] = false
	}
	if _, e = tx.Exec("DELETE FROM meta WHERE key='mail_activation'"); e != nil {
		return 0, e
	}
	delete(d.Preferences, "rev")
	b, e := json.Marshal(d.Preferences)
	if e != nil || len(b) > 500000 {
		return 0, errors.New("préférences invalides")
	}
	if _, e = tx.Exec("UPDATE prefs SET rev=rev+1,body=? WHERE id=1", string(b)); e != nil {
		return 0, e
	}
	// Install verified immutable blobs without overwriting existing files.
	created := []string{}
	committed := false
	defer func() {
		if !committed {
			for _, p := range created {
				_ = os.Remove(p)
			}
		}
	}()
	for h, n := range hashes {
		p, _ := s.Blob(h)
		if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			return 0, e
		}
		e = os.Link(filepath.Join(stage, h), p)
		if e == nil {
			created = append(created, p)
		} else if errors.Is(e, os.ErrExist) {
			if e = VerifyBlob(p, h, n); e != nil {
				return 0, errors.New("fichier existant altéré")
			}
		} else {
			return 0, e
		}
		dir, e := os.Open(filepath.Dir(p))
		if e != nil {
			return 0, e
		}
		e = dir.Sync()
		dir.Close()
		if e != nil {
			return 0, e
		}
	}
	if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), "restore_portability", "", fmt.Sprint(len(all))); e != nil {
		return 0, e
	}
	if e = tx.Commit(); e != nil {
		return 0, e
	}
	committed = true
	return len(all), nil
}
func number(v any) int64 {
	switch x := v.(type) {
	case json.Number:
		n, _ := x.Int64()
		return n
	case int64:
		return x
	case float64:
		if x >= 0 && x < 9007199254740992 && float64(int64(x)) == x {
			return int64(x)
		}
	}
	return 0
}
