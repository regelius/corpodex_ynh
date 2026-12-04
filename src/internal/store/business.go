package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Schema 4 adds explicit recruitment facts, structured remuneration and
// recurrence metadata. Defaults do not invent facts for legacy records.
var schema4Fields = map[string][]string{
	"companies": {"pappers"},
	"offers":    {"salaryNature", "sourceKind", "sourceSite"},
	"contacts":  {"recruiterRating"},
	"apps":      {"salaryMin", "salaryMax", "salaryCurrency", "salaryPeriod", "salaryNature", "proposalMin", "proposalMax", "proposalCurrency", "proposalPeriod", "proposalNature"},
	"events":    {"milestone"},
	"tasks":     {"repeatEvery", "repeatMode", "repeatAnchor", "completedDate"},
	"campaigns": {"objectiveSent", "objectiveInterviews", "objectiveOffers"},
}

func migrateBusiness(tx *sql.Tx) error {
	for k, fields := range schema4Fields {
		rows, e := tx.Query("PRAGMA table_info(" + quote(k) + ")")
		if e != nil {
			return e
		}
		present := map[string]bool{}
		for rows.Next() {
			var cid, notnull, pk int
			var name, typ string
			var def any
			if e = rows.Scan(&cid, &name, &typ, &notnull, &def, &pk); e != nil {
				rows.Close()
				return e
			}
			present[name] = true
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return e
		}
		for _, f := range fields {
			if !present[f] {
				if _, e = tx.Exec("ALTER TABLE " + quote(k) + " ADD COLUMN " + quote(f) + " TEXT NOT NULL DEFAULT ''"); e != nil {
					return e
				}
			}
		}
	}
	_, e := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS task_successor ON links(target) WHERE field='previousTask'")
	return e
}
func profileToday(q querier) (time.Time, error) {
	var body string
	if e := q.QueryRow("SELECT body FROM prefs WHERE id=1").Scan(&body); e != nil {
		return time.Time{}, e
	}
	p, e := decodeObj(body)
	if e != nil {
		return time.Time{}, e
	}
	z := time.Local
	if name := Text(p, "timezone"); name != "" {
		z, e = time.LoadLocation(name)
		if e != nil {
			return time.Time{}, e
		}
	}
	n := time.Now().In(z)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC), nil
}
func oneOf(s string, values ...string) bool {
	for _, v := range values {
		if s == v {
			return true
		}
	}
	return false
}
func closedStatus(s string) bool {
	return oneOf(s, "Acceptée", "Refusée par entreprise", "Refusée par candidat", "Retirée", "Sans réponse")
}
func validMilestone(o Obj) error {
	m := Text(o, "milestone")
	if m == "" {
		return nil
	}
	if !oneOf(m, "reply", "interview", "proposal") || Text(o, "app") == "" || Text(o, "automatic") == "true" {
		return errors.New("jalon réel invalide : candidature et événement manuel requis")
	}
	return nil
}
func validMoney(o Obj, prefix string) error {
	min, max := Text(o, prefix+"Min"), Text(o, prefix+"Max")
	if min == "" && max == "" {
		return nil
	}
	lo, ok1 := money(min)
	hi, ok2 := money(max)
	if min != "" && !ok1 || max != "" && !ok2 || ok1 && ok2 && lo > hi {
		return errors.New("montants invalides : nombres positifs, minimum inférieur ou égal au maximum")
	}
	return nil // Missing currency/period/nature is retained but excluded from comparisons.
}
func validBusiness(k string, o Obj) error {
	switch k {
	case "events":
		return validMilestone(o)
	case "offers":
		if e := validOfferSource(o); e != nil {
			return e
		}
		return validMoney(o, "salary")
	case "contacts":
		if r := Text(o, "recruiterRating"); r != "" && !oneOf(r, "0", "1", "2", "3", "4", "5") {
			return errors.New("note du recruteur invalide")
		}
	case "apps":
		if e := validMoney(o, "salary"); e != nil {
			return e
		}
		return validMoney(o, "proposal")
	case "campaigns":
		for _, f := range []string{"objectiveSent", "objectiveInterviews", "objectiveOffers"} {
			if v := Text(o, f); v != "" {
				n, e := strconv.Atoi(v)
				if e != nil || n < 1 || n > 100000 {
					return errors.New("objectif numérique invalide")
				}
			}
		}
	}
	return nil
}

// Generated records use the same normalized tables, revisions and index as
// manually created records. All are inserted inside the originating transaction.
func insertGenerated(tx *sql.Tx, k string, o Obj) (Obj, error) {
	for _, f := range Specs[k].Fields {
		if len(Text(o, f)) > 1000000 {
			return nil, errors.New("champ généré trop long")
		}
	}
	id, at := UUID(), Now()
	o["id"] = id
	o["rev"] = int64(1)
	o["created"] = at
	o["updated"] = at
	o["state"] = "active"
	if _, e := tx.Exec("INSERT INTO entities VALUES(?,?,?,?,?,?)", id, k, 1, at, at, "active"); e != nil {
		return nil, e
	}
	if e := insertTyped(tx, k, id, o); e != nil {
		return nil, e
	}
	for f, kind := range Specs[k].Ref {
		if t := Text(o, f); t != "" {
			if e := validRef(tx, t, kind); e != nil {
				return nil, e
			}
			if _, e := tx.Exec("INSERT INTO links VALUES(?,?,?)", id, f, t); e != nil {
				return nil, e
			}
		}
	}
	for _, f := range Specs[k].Multi {
		for i, v := range Strings(o[f]) {
			if t, ok := relMulti[f]; ok {
				if e := validRef(tx, v, t); e != nil {
					return nil, e
				}
				if _, e := tx.Exec("INSERT INTO links VALUES(?,?,?)", id, f, v); e != nil {
					return nil, e
				}
			} else {
				if _, e := tx.Exec("INSERT INTO values_multi VALUES(?,?,?,?)", id, f, i, v); e != nil {
					return nil, e
				}
			}
		}
	}
	if e := RecordVersionTx(tx, k, id); e != nil {
		return nil, e
	}
	return read(tx, k, id)
}
func autoEvent(tx *sql.Tx, source Obj, kind, title, day, notes string) error {
	o := Obj{"title": title, "type": kind, "date": day, "notes": notes, "automatic": "true", "company": Text(source, "company"), "offer": Text(source, "offer")}
	if kind == "Candidature créée" || kind == "Statut de candidature" {
		o["app"] = Text(source, "id")
	} else {
		o["app"] = Text(source, "app")
		o["contacts"] = Strings(source["contacts"])
		if kind == "Action terminée" {
			o["task"] = Text(source, "id")
		}
	}
	// Standalone agenda tasks have no relation eligible for Chronos. Their
	// completion is journaled without manufacturing a professional interaction.
	if Text(o, "company") == "" && Text(o, "offer") == "" && Text(o, "app") == "" && Text(o, "task") == "" && len(Strings(o["contacts"])) == 0 {
		return nil
	}
	_, e := insertGenerated(tx, "events", o)
	return e
}
func validRecurrence(o Obj) error {
	r := Text(o, "recurrence")
	if r == "" {
		if Text(o, "repeatEvery") != "" || Text(o, "repeatMode") != "" {
			return errors.New("récurrence absente")
		}
		return nil
	}
	if !oneOf(r, "daily", "weekly", "monthly", "quarterly", "yearly") {
		return errors.New("unité de récurrence inconnue")
	}
	n, e := strconv.Atoi(Text(o, "repeatEvery"))
	if e != nil || n < 1 || n > 365 || !oneOf(Text(o, "repeatMode"), "fixed", "after") || Text(o, "date") == "" {
		return errors.New("récurrence : date, intervalle 1–365 et mode requis")
	}
	if a := Text(o, "repeatAnchor"); a != "" {
		if _, e = time.Parse("2006-01-02", a); e != nil {
			return errors.New("ancre de récurrence invalide")
		}
	}
	return nil
}
func nextDate(base, anchor time.Time, unit string, every int) time.Time {
	if unit == "daily" {
		return base.AddDate(0, 0, every)
	}
	if unit == "weekly" {
		return base.AddDate(0, 0, 7*every)
	}
	months := every
	if unit == "quarterly" {
		months *= 3
	} else if unit == "yearly" {
		months *= 12
	}
	start := time.Date(base.Year(), base.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, months, 0)
	last := start.AddDate(0, 1, -1).Day()
	d := anchor.Day()
	if d > last {
		d = last
	}
	return start.AddDate(0, 0, d-1)
}
func prepareBusiness(tx *sql.Tx, k string, old, o Obj, fresh bool) error {
	if e := validBusiness(k, o); e != nil {
		return e
	}
	if k == "offers" && Text(o, "sourceRecruiter") != "" {
		p, e := read(tx, "contacts", Text(o, "sourceRecruiter"))
		if e != nil || Text(p, "recruiterRating") == "" {
			return errors.New("recruteur inconnu")
		}
	}
	if k == "contacts" && Text(old, "recruiterRating") != "" && Text(o, "recruiterRating") == "" {
		var n int
		if e := tx.QueryRow("SELECT count(*) FROM links WHERE field='sourceRecruiter' AND target=?", Text(old, "id")).Scan(&n); e != nil {
			return e
		}
		if n != 0 {
			return errors.New("recruteur encore référencé")
		}
	}
	if k == "events" {
		if Text(o, "automatic") == "true" || oneOf(Text(o, "type"), "Candidature créée", "Statut de candidature", "Action terminée", "Version d’annonce") {
			return errors.New("événement automatique réservé au serveur")
		}
		o["automatic"] = ""
	}
	if k == "tasks" {
		// Neither lineage nor anchor can be forged through ordinary entity saves.
		o["previousTask"] = Text(old, "previousTask")
		o["repeatAnchor"] = Text(old, "repeatAnchor")
		if Text(o, "recurrence") == "" {
			o["repeatEvery"] = ""
			o["repeatMode"] = ""
			o["repeatAnchor"] = ""
		} else if fresh || Text(old, "date") != Text(o, "date") || Text(old, "recurrence") != Text(o, "recurrence") || Text(old, "repeatMode") != Text(o, "repeatMode") {
			o["repeatAnchor"] = Text(o, "date")
		}
		if e := validRecurrence(o); e != nil {
			return e
		}
		if Text(o, "status") == "Terminée" {
			if Text(old, "status") == "Terminée" {
				o["completedDate"] = Text(old, "completedDate")
			} else {
				today, e := profileToday(tx)
				if e != nil {
					return e
				}
				d := Text(o, "completedDate")
				if d == "" {
					d = today.Format("2006-01-02")
				}
				t, e := time.Parse("2006-01-02", d)
				if e != nil || t.After(today) {
					return errors.New("date réelle d'achèvement invalide")
				}
				o["completedDate"] = d
			}
		} else {
			o["completedDate"] = ""
		}
	}
	return nil
}
func afterBusiness(tx *sql.Tx, k string, old, out, input Obj, fresh bool) error {
	today, e := profileToday(tx)
	if e != nil {
		return e
	}
	day := today.Format("2006-01-02")
	if k == "apps" {
		if fresh {
			if e = autoEvent(tx, out, "Candidature créée", "Candidature créée : "+Text(out, "title"), day, "Statut initial : "+Text(out, "status")+". Événement de gestion, pas une interaction."); e != nil {
				return e
			}
		} else if Text(old, "status") != Text(out, "status") {
			if e = autoEvent(tx, out, "Statut de candidature", "Statut : "+Text(out, "status"), day, Text(old, "status")+" → "+Text(out, "status")+". Changement enregistré ; ne constitue pas un entretien ou une réponse réelle."); e != nil {
				return e
			}
		}
	}
	if k == "tasks" && Text(out, "status") == "Terminée" && Text(old, "status") != "Terminée" {
		day = Text(out, "completedDate")
		if e = autoEvent(tx, out, "Action terminée", "Action terminée : "+Text(out, "title"), day, "Achèvement déclaré ; aucune interaction réelle déduite."); e != nil {
			return e
		}
		if raw, ok := input["completionEvent"].(map[string]any); ok {
			v := Obj(raw)
			o := Obj{"title": Text(v, "title"), "type": Text(v, "type"), "date": day, "notes": Text(v, "notes"), "company": Text(out, "company"), "offer": Text(out, "offer"), "app": Text(out, "app"), "contacts": Strings(out["contacts"]), "task": Text(out, "id")}
			if strings.TrimSpace(Text(o, "title")) == "" || strings.TrimSpace(Text(o, "type")) == "" || oneOf(Text(o, "type"), "Candidature créée", "Statut de candidature", "Action terminée", "Version d’annonce") || strings.TrimSpace(Text(o, "notes")) == "" || len(Text(o, "notes")) > 1000000 || len(Text(o, "title")) > 10000 || len(Text(o, "type")) > 1000 {
				return errors.New("interaction réelle : titre, nature et compte rendu requis")
			}
			if Text(o, "company") == "" && Text(o, "offer") == "" && Text(o, "app") == "" && len(Strings(o["contacts"])) == 0 {
				return errors.New("interaction réelle : rattachement requis")
			}
			if _, e = insertGenerated(tx, "events", o); e != nil {
				return e
			}
		}
		if r := Text(out, "recurrence"); r != "" {
			var n int
			if e = tx.QueryRow("SELECT count(*) FROM links WHERE field='previousTask' AND target=?", Text(out, "id")).Scan(&n); e != nil {
				return e
			}
			if n != 0 {
				return nil
			}
			base, e := time.Parse("2006-01-02", Text(out, "date"))
			if e != nil {
				return e
			}
			anchor := base
			if a, e := time.Parse("2006-01-02", Text(out, "repeatAnchor")); e == nil {
				anchor = a
			}
			if Text(out, "repeatMode") == "after" {
				base, e = time.Parse("2006-01-02", day)
				if e != nil {
					return e
				}
				anchor = base
			}
			every, _ := strconv.Atoi(Text(out, "repeatEvery"))
			next := nextDate(base, anchor, r, every)
			if next.Year() > 9999 {
				return errors.New("échéance hors plage")
			}
			child := Obj{}
			for _, f := range Specs["tasks"].Fields {
				child[f] = Text(out, f)
			}
			for f := range Specs["tasks"].Ref {
				child[f] = Text(out, f)
			}
			for _, f := range Specs["tasks"].Multi {
				child[f] = Strings(out[f])
			}
			child["previousTask"] = Text(out, "id")
			child["repeatAnchor"] = anchor.Format("2006-01-02")
			child["date"] = next.Format("2006-01-02")
			child["status"] = "À faire"
			child["completedDate"] = ""
			newTask, e := insertGenerated(tx, "tasks", child)
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)", Now(), "recurrence_created", Text(out, "id"), Text(newTask, "id")); e != nil {
				return e
			}
		}
	}
	if k == "offers" && !fresh && offerChanged(old, out) {
		if e = autoEvent(tx, Obj{"company": Text(out, "company"), "offer": Text(out, "id")}, "Version d’annonce", "Annonce actualisée : "+Text(out, "title"), day, fmt.Sprintf("Révision %d enregistrée.", Rev(out))); e != nil {
			return e
		}
	}
	return nil
}

func offerChanged(a, b Obj) bool {
	for _, f := range Specs["offers"].Fields {
		if oneOf(f, "notes", "tag", "interest") {
			continue
		}
		if Text(a, f) != Text(b, f) {
			return true
		}
	}
	return false
}
