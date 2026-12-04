package store

import (
	"database/sql"
	"errors"
	"net/url"
	"strings"
)

// A recruiter is an ordinary contact with an explicit optional rating.
// A source relation is separate from the hiring company and ordinary contacts.
func validOfferSource(o Obj) error {
	kind, site, r, c := Text(o, "sourceKind"), Text(o, "sourceSite"), Text(o, "sourceRecruiter"), Text(o, "sourceCompany")
	switch kind {
	case "":
		if site == "" && r == "" && c == "" {
			return nil
		}
	case "internet":
		if strings.TrimSpace(site) != "" && len(site) <= 4096 && r == "" && c == "" {
			return nil
		}
	case "recruiter":
		if site == "" && r != "" && c == "" {
			return nil
		}
	case "company":
		if site == "" && r == "" && c != "" {
			return nil
		}
	}
	return errors.New("source de l’annonce invalide ou incomplète")
}

func rpSource(tx *sql.Tx, in, p Obj) error {
	for _, k := range []string{"sourceKind", "sourceSite", "sourceRecruiter", "sourceCompany"} {
		p[k] = ""
	}
	kind := Text(in, "sourceKind")
	p["sourceKind"] = kind
	switch kind {
	case "":
	case "internet":
		p["sourceSite"] = rpName(Text(in, "sourceSite"))
	case "company":
		p["sourceCompany"] = Text(in, "sourceCompany")
	case "recruiter":
		id := Text(in, "sourceRecruiter")
		if id == "__new" {
			r, e := rpRecruiter(tx, in)
			if e != nil {
				return e
			}
			id = Text(r, "id")
		}
		p["sourceRecruiter"] = id
	default:
		return errors.New("type de source inconnu")
	}
	return validOfferSource(p)
}

func recruiterWebsite(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, e := url.Parse(raw)
	if e != nil || u.Hostname() == "" || u.User != nil || !oneOf(u.Scheme, "http", "https") || len(raw) > 4096 {
		return "", errors.New("site web HTTP ou HTTPS invalide")
	}
	return u.String(), nil
}

func rpRecruiter(tx *sql.Tx, in Obj) (Obj, error) {
	// In the offer operation the id and rev belong to the offer, never a contact.
	id := Text(in, "id")
	if _, ok := in["sourceKind"]; ok {
		id = ""
	}
	var old Obj
	var e error
	if id != "" {
		old, e = rpRead(tx, "contacts", id, in, "rev")
		if e != nil {
			return nil, e
		}
		if Text(old, "recruiterRating") == "" {
			return nil, errors.New("contact non recruteur")
		}
	}
	last, first := rpName(Text(in, "recruiterLast")), rpName(Text(in, "recruiterFirst"))
	if last == "" || len(last) > 4096 || len(first) > 4096 {
		return nil, errors.New("nom du contact requis")
	}
	rating := Text(in, "recruiterRating")
	if rating == "" {
		rating = "0"
	}
	if !oneOf(rating, "0", "1", "2", "3", "4", "5") {
		return nil, errors.New("note invalide")
	}
	site, e := recruiterWebsite(Text(in, "recruiterWebsite"))
	if e != nil {
		return nil, e
	}
	preferred := ""
	if ids := Strings(old["companies"]); len(ids) == 1 {
		preferred = ids[0]
	}
	c, e := rpCompany(tx, Text(in, "recruiterCompany"), preferred)
	if e != nil {
		return nil, e
	}
	cid := Text(c, "id")
	rows, e := list(tx, "contacts")
	if e != nil {
		return nil, e
	}
	for _, p := range rows {
		ids := Strings(p["companies"])
		if Text(p, "state") == "trash" || len(ids) != 1 || ids[0] != cid || !rpEqual(Text(p, "last"), last) || !rpEqual(Text(p, "first"), first) || Text(p, "id") == id {
			continue
		}
		return nil, errors.New("contact déjà présent dans ce cabinet : sélectionner la fiche existante")
	}
	// The website belongs to the company and is shared by its contacts.
	if (site != "" || old != nil && preferred == cid) && site != Text(c, "site") {
		if _, e = saveRecordTx(tx, "companies", cid, Obj{"rev": Rev(c), "site": site}, nil); e != nil {
			return nil, e
		}
	}
	phone, mail := strings.TrimSpace(Text(in, "recruiterPhone")), strings.TrimSpace(Text(in, "recruiterMail"))
	if len(phone) > 4096 || len(mail) > 4096 {
		return nil, errors.New("coordonnée trop longue")
	}
	firstCoordinate := func(key, value string) []string {
		xs := Strings(old[key])
		r := []string{}
		if value != "" {
			r = append(r, value)
		}
		if len(xs) > 1 {
			for _, v := range xs[1:] {
				if v != value {
					r = append(r, v)
				}
			}
		}
		return r
	}
	p := Obj{"last": last, "first": first, "companies": []string{cid}, "phones": firstCoordinate("phones", phone), "emails": firstCoordinate("emails", mail), "notes": Text(in, "recruiterNotes"), "recruiterRating": rating}
	if old != nil {
		p["rev"] = Rev(old)
	}
	return saveRecordTx(tx, "contacts", id, p, nil)
}
