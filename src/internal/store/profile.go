package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Catalogs are owner-defined presentation metadata. Historical snapshots keep
// the literal values that were in use when they were recorded.
var catalogKinds = map[string]bool{"tags": true, "eventTypes": true, "taskTypes": true, "documentKinds": true, "relationTypes": true, "contracts": true, "channels": true, "sectors": true, "sources": true}
var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
var draftKeyPattern = regexp.MustCompile(`^[a-z]{3,16}:(new|[0-9a-f-]{36})$`)
var catalogIcons = map[string]bool{"": true, "note": true, "mail": true, "phone": true, "people": true, "time": true, "calendar": true, "brief": true, "folder": true, "building": true, "graph": true, "check": true, "star": true}

func validateProfile(o Obj) error {
	if e := validateWorkspacePrefs(o); e != nil {
		return e
	}
	if e := validateActivityHistory(o); e != nil {
		return e
	}
	if v, ok := o["chronoIdleDays"]; ok {
		s, ok := v.(string)
		if !ok || (s != "" && s != "30" && s != "90" && s != "180" && s != "365") {
			return errors.New("seuil historique invalide")
		}
	}
	if v, ok := o["savedViews"]; ok {
		if e := validateSavedViews(v); e != nil {
			return e
		}
	}
	if v, ok := o["language"]; ok && v != "fr" && v != "en" {
		return errors.New("langue invalide")
	}
	if v, ok := o["catalogs"]; ok {
		m, ok := v.(map[string]any)
		if !ok {
			return errors.New("référentiels invalides")
		}
		for k, v := range m {
			if !catalogKinds[k] {
				return errors.New("référentiel inconnu")
			}
			a, ok := v.([]any)
			if !ok || len(a) > 500 {
				return errors.New("référentiel trop volumineux ou invalide")
			}
			seen := map[string]bool{}
			for _, x := range a {
				item, ok := x.(map[string]any)
				if !ok {
					return errors.New("entrée de référentiel invalide")
				}
				n, ok := item["name"].(string)
				if !ok || n == "" || n != strings.TrimSpace(n) || len(n) > 160 || !utf8.ValidString(n) || strings.ContainsAny(n, "\x00\r\n") || seen[strings.ToLower(n)] {
					return errors.New("libellé de référentiel invalide ou dupliqué")
				}
				seen[strings.ToLower(n)] = true
				for f, val := range item {
					switch f {
					case "name":
					case "color":
						c, ok := val.(string)
						if !ok || c != "" && !hexColor.MatchString(c) {
							return errors.New("couleur invalide")
						}
					case "icon":
						i, ok := val.(string)
						if !ok || !catalogIcons[i] {
							return errors.New("icône invalide")
						}
					default:
						return errors.New("champ de référentiel inconnu")
					}
				}
			}
		}
	}
	return nil
}

func profileTx(tx *sql.Tx) (Obj, int64, error) {
	var r int64
	var b string
	if e := tx.QueryRow(`SELECT rev,body FROM prefs WHERE id=1`).Scan(&r, &b); e != nil {
		return nil, 0, e
	}
	o, e := decodeObj(b)
	return o, r, e
}
func writeProfileTx(tx *sql.Tx, o Obj, r int64) error {
	b, e := json.Marshal(o)
	if e != nil || len(b) > 500000 {
		return errors.New("préférences trop volumineuses")
	}
	res, e := tx.Exec(`UPDATE prefs SET rev=rev+1,body=? WHERE id=1 AND rev=?`, string(b), r)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return ErrConflict
	}
	return nil
}

// Drafts are deliberately independent of the desktop save revision. Only
// editable business fields, never passwords, binary attachments or sessions.
// A stale browser cannot overwrite a newer draft or the underlying record.
func validateDraftKey(k string) (string, string, error) {
	if !draftKeyPattern.MatchString(k) {
		return "", "", errors.New("identifiant de brouillon invalide")
	}
	p := strings.SplitN(k, ":", 2)
	if _, ok := Specs[p[0]]; !ok || p[1] != "new" && !uuidPattern.MatchString(p[1]) {
		return "", "", errors.New("identifiant de brouillon invalide")
	}
	return p[0], p[1], nil
}
func draftMap(o Obj) map[string]any {
	if d, ok := o["drafts"].(map[string]any); ok {
		return d
	}
	return map[string]any{}
}
func (s *Store) Draft(key string) (Obj, error) {
	if _, _, e := validateDraftKey(key); e != nil {
		return nil, e
	}
	p, e := s.Prefs()
	if e != nil {
		return nil, e
	}
	if v, ok := draftMap(p)[key].(map[string]any); ok {
		return Obj(v), nil
	}
	return Obj{"rev": int64(0)}, nil
}
func (s *Store) SaveDraft(key string, data Obj, remove bool) (Obj, error) {
	k, id, e := validateDraftKey(key)
	if e != nil {
		return nil, e
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	p, r, e := profileTx(tx)
	if e != nil {
		return nil, e
	}
	d := draftMap(p)
	old, _ := d[key].(map[string]any)
	actual := Rev(Obj(old))
	if Rev(data) != actual {
		return nil, ErrConflict
	}
	if remove {
		delete(d, key)
	} else {
		base := Rev(Obj{"rev": data["baseRev"]})
		if id != "new" {
			v, e := read(tx, k, id)
			if e != nil {
				return nil, e
			}
			if base != Rev(v) || Text(v, "state") == "trash" {
				return nil, ErrConflict
			}
		} else if base != 0 {
			return nil, ErrConflict
		}
		vals, ok := data["fields"].(map[string]any)
		if !ok {
			return nil, errors.New("brouillon invalide")
		}
		sp := Specs[k]
		allowed := map[string]bool{}
		for _, f := range sp.Fields {
			allowed[f] = true
		}
		for _, f := range sp.Multi {
			allowed[f] = true
		}
		for f := range sp.Ref {
			allowed[f] = true
		}
		for f, v := range vals {
			if !allowed[f] {
				return nil, errors.New("champ de brouillon inconnu")
			}
			switch t := v.(type) {
			case string:
				if len(t) > 160000 {
					return nil, errors.New("brouillon trop volumineux")
				}
			case []any:
				if len(t) > 1000 {
					return nil, errors.New("brouillon trop volumineux")
				}
				for _, x := range t {
					if a, ok := x.(string); !ok || len(a) > 2000 {
						return nil, errors.New("brouillon invalide")
					}
				}
			default:
				return nil, errors.New("brouillon invalide")
			}
		}
		d[key] = map[string]any{"rev": actual + 1, "baseRev": base, "fields": vals, "updated": Now()}
		if len(d) > 20 {
			return nil, errors.New("20 brouillons maximum")
		}
		b, e := json.Marshal(d)
		if e != nil || len(b) > 300000 {
			return nil, errors.New("espace brouillons saturé")
		}
	}
	p["drafts"] = d
	// Do not change the desktop revision for a draft-only edit. SavePrefs
	// always merges the latest draft map from the transaction.
	b, e := json.Marshal(p)
	if e != nil || len(b) > 500000 {
		return nil, errors.New("préférences trop volumineuses")
	}
	if _, e = tx.Exec(`UPDATE prefs SET body=? WHERE id=1 AND rev=?`, string(b), r); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	if remove {
		return Obj{"rev": int64(0)}, nil
	}
	return Obj(d[key].(map[string]any)), nil
}

// Merge an exact tag spelling across current records; revisions are retained.
// Absorbed records are immutable and excluded (their original history remains).
func (s *Store) MergeTags(o Obj) (Obj, error) {
	from, to := strings.TrimSpace(Text(o, "from")), strings.TrimSpace(Text(o, "to"))
	if from == "" || to == "" || from == to || len(from) > 160 || len(to) > 160 || strings.ContainsAny(from+to, "\x00\n\r") {
		return nil, errors.New("étiquettes invalides")
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	p, r, e := profileTx(tx)
	if e != nil {
		return nil, e
	}
	if Rev(o) != r {
		return nil, ErrConflict
	}
	pairs := [][2]string{}
	for _, k := range Kinds {
		sp := Specs[k]
		if !containsField(sp.Fields, "tag") {
			continue
		}
		rs, e := tx.Query(`SELECT e.id FROM entities e JOIN `+quote(k)+` x ON x.id=e.id WHERE e.state<>'trash' AND NOT EXISTS(SELECT 1 FROM merges m WHERE m.absorb_id=e.id AND m.undone='') AND (x.tag=? OR EXISTS(SELECT 1 FROM values_multi v WHERE v.id=e.id AND v.field='tags' AND v.value=?))`, from, from)
		if e != nil {
			return nil, e
		}
		for rs.Next() {
			var id string
			if e = rs.Scan(&id); e != nil {
				rs.Close()
				return nil, e
			}
			pairs = append(pairs, [2]string{k, id})
		}
		e = rs.Err()
		rs.Close()
		if e != nil {
			return nil, e
		}
	}
	for _, a := range pairs {
		k, id := a[0], a[1]
		old, e := read(tx, k, id)
		if e != nil {
			return nil, e
		}
		if Text(old, "tag") == from {
			if _, e = tx.Exec(`UPDATE `+quote(k)+` SET tag=? WHERE id=?`, to, id); e != nil {
				return nil, e
			}
		}
		if _, e = tx.Exec(`DELETE FROM values_multi WHERE id=? AND field='tags'`, id); e != nil {
			return nil, e
		}
		seen := map[string]bool{}
		i := 0
		for _, v := range Strings(old["tags"]) {
			if v == from {
				v = to
			}
			if seen[v] {
				continue
			}
			seen[v] = true
			if _, e = tx.Exec(`INSERT INTO values_multi VALUES(?,?,?,?)`, id, "tags", i, v); e != nil {
				return nil, e
			}
			i++
		}
		if _, e = tx.Exec(`UPDATE entities SET rev=rev+1,updated=? WHERE id=?`, Now(), id); e != nil {
			return nil, e
		}
		if e = RecordVersionTx(tx, k, id); e != nil {
			return nil, e
		}
	}
	cat, _ := p["catalogs"].(map[string]any)
	if cat == nil {
		cat = map[string]any{}
	}
	tags, _ := cat["tags"].([]any)
	newTags := []any{}
	var oldItem map[string]any
	found := false
	for _, a := range tags {
		m, _ := a.(map[string]any)
		if Text(Obj(m), "name") == from {
			oldItem = m
			continue
		}
		if Text(Obj(m), "name") == to {
			found = true
		}
		newTags = append(newTags, a)
	}
	if !found {
		if oldItem == nil {
			oldItem = map[string]any{}
		}
		oldItem["name"] = to
		newTags = append(newTags, oldItem)
	}
	cat["tags"] = newTags
	p["catalogs"] = cat
	if e = validateProfile(p); e != nil {
		return nil, e
	}
	if e = writeProfileTx(tx, p, r); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(`INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)`, Now(), "merge_tags", "", fmt.Sprintf("%d fiches", len(pairs))); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return Obj{"changed": len(pairs), "rev": r + 1}, nil
}
func containsField(a []string, f string) bool {
	for _, v := range a {
		if v == f {
			return true
		}
	}
	return false
}

// Named views are descriptors, never materialized business data. The same
// schema is checked on preference updates and portable archive restoration.
func viewNumber(v any, min, max float64) bool {
	var n float64
	switch x := v.(type) {
	case float64:
		n = x
	case json.Number:
		var e error
		n, e = x.Float64()
		if e != nil {
			return false
		}
	default:
		return false
	}
	return !math.IsNaN(n) && !math.IsInf(n, 0) && n >= min && n <= max
}
func validateSavedViews(v any) error {
	invalid := errors.New("vue enregistree invalide")
	a, ok := v.([]any)
	if !ok || len(a) > 40 {
		return invalid
	}
	seen := map[string]bool{}
	for _, x := range a {
		m, ok := x.(map[string]any)
		if !ok || len(m) != 5 {
			return invalid
		}
		id, kind, target, name := Text(m, "id"), Text(m, "kind"), Text(m, "target"), Text(m, "name")
		if _, ok := m["target"].(string); !ok {
			return invalid
		}
		if !strings.HasPrefix(id, "view-") || !uuidPattern.MatchString(strings.TrimPrefix(id, "view-")) || seen[id] || name == "" || len([]rune(name)) > 80 || strings.TrimSpace(name) != name || strings.ContainsAny(name, "\x00\n\r") || kind != "timeline" && kind != "relations" || target != "" && !uuidPattern.MatchString(target) {
			return invalid
		}
		seen[id] = true
		options, ok := m["options"].(map[string]any)
		if !ok {
			return invalid
		}
		for k, val := range options {
			if kind == "relations" {
				switch k {
				case "graphNodes":
					nodes, ok := val.(map[string]any)
					if !ok || len(nodes) > 512 {
						return invalid
					}
					for id, xy := range nodes {
						p, ok := xy.([]any)
						if !uuidPattern.MatchString(id) || !ok || len(p) != 2 || !viewNumber(p[0], -10000, 10000) || !viewNumber(p[1], -10000, 10000) {
							return invalid
						}
					}
					continue
				case "panX", "panY":
					if !viewNumber(val, -100000, 100000) {
						return invalid
					}
					continue
				case "zoom":
					if !viewNumber(val, 0.05, 30) {
						return invalid
					}
					continue
				case "graphLayer", "graphDepth", "graphLayout", "graphQuery", "graphTags", "graphSector", "graphArchived", "graphCollapse", "graphExpanded", "graphPage", "graphLinkPage", "selected":
				default:
					return invalid
				}
			} else {
				switch k {
				case "chrono", "filter", "type", "scope", "chronoFrom", "chronoTo", "chronoOrigin", "chronoScale", "chronoAnchor", "chronoTag", "chronoCompanies", "chronoContacts", "chronoOffers", "chronoApps", "chronoArchived", "chronoMini", "chronoIdle":
				default:
					return invalid
				}
			}
			s, ok := val.(string)
			if !ok || len(s) > 2000 || strings.ContainsRune(s, 0) {
				return invalid
			}
			if s == "" {
				continue
			}
			switch k {
			case "chronoFrom", "chronoTo", "chronoAnchor":
				if _, e := time.Parse("2006-01-02", s); e != nil {
					return invalid
				}
			case "chronoCompanies", "chronoContacts", "chronoOffers", "chronoApps":
				ids := strings.Split(s, ",")
				if len(ids) > 40 {
					return invalid
				}
				seen := map[string]bool{}
				for _, id := range ids {
					if !uuidPattern.MatchString(id) || seen[id] {
						return invalid
					}
					seen[id] = true
				}
			case "scope", "selected", "graphExpanded":
				if !uuidPattern.MatchString(s) {
					return invalid
				}
			case "chrono":
				if !strings.Contains("|vertical|horizontal|lanes|", "|"+s+"|") || strings.Contains(s, "|") {
					return invalid
				}
			case "chronoScale":
				if !strings.Contains("|all|day|week|month|quarter|year|custom|", "|"+s+"|") || strings.Contains(s, "|") {
					return invalid
				}
			case "chronoOrigin":
				if s != "all" && s != "manual" && s != "automatic" {
					return invalid
				}
			case "chronoArchived", "chronoMini", "chronoIdle", "graphArchived", "graphCollapse":
				if s != "yes" && s != "no" {
					return invalid
				}
			case "graphLayer":
				if s != "all" && s != "current" && s != "history" && s != "companies" {
					return invalid
				}
			case "graphLayout":
				if s != "radial" && s != "organic" && s != "structured" {
					return invalid
				}
			case "graphPage", "graphLinkPage":
				n, e := strconv.Atoi(s)
				if e != nil || n < 1 || n > 1000000 || strconv.Itoa(n) != s {
					return invalid
				}
			case "graphDepth":
				if s != "1" && s != "2" && s != "3" && s != "all" {
					return invalid
				}
			}
		}
		if from, to := Text(options, "chronoFrom"), Text(options, "chronoTo"); from != "" && to != "" && from > to {
			return invalid
		}
	}
	return nil
}
