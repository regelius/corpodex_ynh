package store

import (
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var decimalMoney = regexp.MustCompile(`^[0-9]{1,12}([.,][0-9]{1,2})?$`)
var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func money(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if !decimalMoney.MatchString(s) {
		return 0, false
	}
	v, e := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	return v, e == nil && v > 0 && !math.IsInf(v, 0) && !math.IsNaN(v)
}

type StatFilter struct {
	From, To, Company, Campaign, Sector, Tag, Location, Status string
	Archived                                                   bool
}

func ParseStatFilter(v url.Values) (StatFilter, error) {
	f := StatFilter{v.Get("from"), v.Get("to"), v.Get("company"), v.Get("campaign"), v.Get("sector"), v.Get("tag"), v.Get("location"), v.Get("status"), v.Get("archived") == "true"}
	for _, d := range []string{f.From, f.To} {
		if d != "" {
			if _, e := time.Parse("2006-01-02", d); e != nil {
				return f, errors.New("période invalide")
			}
		}
	}
	if f.From != "" && f.To != "" && f.From > f.To {
		return f, errors.New("période inversée")
	}
	for _, id := range []string{f.Company, f.Campaign} {
		if id != "" && !uuidPattern.MatchString(id) {
			return f, errors.New("filtre invalide")
		}
	}
	return f, nil
}
func inPeriod(d string, f StatFilter) bool {
	return (f.From == "" && f.To == "") || (d != "" && (f.From == "" || d >= f.From) && (f.To == "" || d <= f.To))
}
func visible(o Obj, f StatFilter) bool {
	return Text(o, "state") == "active" || f.Archived && Text(o, "state") == "archived"
}
func dateValid(d, today string) bool {
	if d == "" || d > today {
		return false
	}
	_, e := time.Parse("2006-01-02", d)
	return e == nil
}
func dayDiff(from, to string) (int, bool) {
	a, e := time.Parse("2006-01-02", from)
	if e != nil {
		return 0, false
	}
	b, e := time.Parse("2006-01-02", to)
	if e != nil || b.Before(a) {
		return 0, false
	}
	return int(b.Sub(a).Hours() / 24), true
}
func containsString(a []string, b string) bool {
	for _, x := range a {
		if x == b {
			return true
		}
	}
	return false
}
func label(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Non renseigné"
	}
	return s
}
func datePart(s string) string {
	if len(s) < 10 {
		return ""
	}
	return s[:10]
}

type cohort struct {
	ID         string
	App        Obj
	Sent       string
	Stage      map[string]bool
	Milestones map[string]string
}

func metric(ids []string, denom []string) Obj {
	if ids == nil {
		ids = []string{}
	}
	if denom == nil {
		denom = []string{}
	}
	var rate any = nil
	if len(denom) > 0 {
		rate = math.Round(float64(len(ids))*10000/float64(len(denom))) / 100
	}
	return Obj{"count": len(ids), "denominator": len(denom), "rate": rate, "ids": ids, "denominatorIds": denom}
}
func samples(values []int, ids []string) Obj {
	if len(values) == 0 {
		return Obj{"count": 0, "median": nil, "mean": nil, "min": nil, "max": nil, "ids": []string{}}
	}
	sort.Ints(values)
	n := len(values)
	median := float64(values[n/2])
	if n%2 == 0 {
		median = float64(values[n/2-1]+values[n/2]) / 2
	}
	sum := 0
	for _, v := range values {
		sum += v
	}
	return Obj{"count": n, "median": median, "mean": math.Round(float64(sum)*100/float64(n)) / 100, "min": values[0], "max": values[n-1], "ids": ids}
}
func recruitment(rows []cohort, today string, detail bool) Obj {
	sent, unknown, drafts, replies, interviews, proposals, accepted, refused, noReply, acceptedUnknown := []string{}, []string{}, []string{}, []string{}, []string{}, []string{}, []string{}, []string{}, []string{}, []string{}
	delays := map[string][]int{}
	delayIDs := map[string][]string{}
	stageIDs := map[string][]string{}
	for _, r := range rows {
		if !r.Stage["nonDraft"] {
			drafts = append(drafts, r.ID)
			continue
		}
		if r.Sent == "" {
			unknown = append(unknown, r.ID)
			continue
		}
		sent = append(sent, r.ID)
		for _, st := range []string{"Envoyée", "En cours d'étude", "Entretiens", "Proposition reçue", "Acceptée", "Refusée par entreprise", "Refusée par candidat", "Retirée", "Sans réponse"} {
			if r.Stage[st] {
				stageIDs[st] = append(stageIDs[st], r.ID)
			}
		}
		if r.Milestones["reply"] != "" {
			replies = append(replies, r.ID)
		}
		if r.Milestones["interview"] != "" {
			interviews = append(interviews, r.ID)
		}
		proposed := r.Milestones["proposal"] != "" || r.Stage["Proposition reçue"]
		if proposed {
			proposals = append(proposals, r.ID)
			if r.Stage["Acceptée"] {
				accepted = append(accepted, r.ID)
			}
		} else if r.Stage["Acceptée"] {
			acceptedUnknown = append(acceptedUnknown, r.ID)
		}
		if r.Stage["Refusée par entreprise"] {
			refused = append(refused, r.ID)
		}
		if Text(r.App, "status") == "Sans réponse" && r.Milestones["reply"] == "" {
			noReply = append(noReply, r.ID)
		}
		for _, m := range []string{"reply", "interview", "proposal"} {
			if v, ok := dayDiff(r.Sent, r.Milestones[m]); ok {
				delays[m] = append(delays[m], v)
				delayIDs[m] = append(delayIDs[m], r.ID)
			}
		}
		if closedStatus(Text(r.App, "status")) {
			if dateValid(Text(r.App, "closed"), today) {
				if v, ok := dayDiff(r.Sent, Text(r.App, "closed")); ok {
					delays["closure"] = append(delays["closure"], v)
					delayIDs["closure"] = append(delayIDs["closure"], r.ID)
				}
			}
		} else {
			if v, ok := dayDiff(r.Sent, today); ok {
				delays["openAge"] = append(delays["openAge"], v)
				delayIDs["openAge"] = append(delayIDs["openAge"], r.ID)
			}
		}
	}
	result := Obj{"sent": len(sent), "sentIds": sent, "unknownSent": len(unknown), "unknownSentIds": unknown, "drafts": len(drafts), "draftIds": drafts, "reply": metric(replies, sent), "interview": metric(interviews, sent), "proposal": metric(proposals, sent), "acceptance": metric(accepted, proposals), "refused": metric(refused, sent), "noReply": metric(noReply, sent), "acceptancesWithoutProposal": acceptedUnknown}
	if detail {
		m := Obj{}
		for _, k := range []string{"reply", "interview", "proposal", "closure", "openAge"} {
			m[k] = samples(delays[k], delayIDs[k])
		}
		result["delays"] = m
		result["stages"] = stageIDs
	}
	return result
}

type statContext struct {
	data             map[string][]Obj
	byID             map[string]Obj
	kind             map[string]string
	companyCampaigns map[string]map[string]bool
}

func (c statContext) companies(k string, o Obj) []string {
	if k == "companies" {
		return []string{Text(o, "id")}
	}
	if k == "contacts" {
		return Strings(o["companies"])
	}
	if x := Text(o, "company"); x != "" {
		return []string{x}
	}
	for _, key := range []string{"app", "offer"} {
		if x := Text(c.byID[Text(o, key)], "company"); x != "" {
			return []string{x}
		}
	}
	return []string{}
}
func (c statContext) campaigns(k string, o Obj) []string {
	if k == "campaigns" {
		return []string{Text(o, "id")}
	}
	a := Strings(o["campaigns"])
	if v := Text(o, "campaign"); v != "" {
		a = append(a, v)
	}
	for _, key := range []string{"app", "offer"} {
		if v := Text(o, key); v != "" {
			a = append(a, Strings(c.byID[v]["campaigns"])...)
			if id := Text(c.byID[v], "campaign"); id != "" {
				a = append(a, id)
			}
		}
	}
	if k == "companies" || k == "contacts" {
		for _, id := range c.companies(k, o) {
			for campaign := range c.companyCampaigns[id] {
				a = append(a, campaign)
			}
		}
	}
	return a
}
func (c statContext) match(k string, o Obj, f StatFilter) bool {
	if !visible(o, f) {
		return false
	}
	cs := c.companies(k, o)
	if f.Company != "" && !containsString(cs, f.Company) {
		return false
	}
	if f.Campaign != "" && !containsString(c.campaigns(k, o), f.Campaign) {
		return false
	}
	if f.Sector != "" {
		ok := false
		for _, id := range cs {
			ok = ok || Text(c.byID[id], "sector") == f.Sector
		}
		if !ok {
			return false
		}
	}
	if f.Tag != "" && Text(o, "tag") != f.Tag && !containsString(Strings(o["tags"]), f.Tag) {
		return false
	}
	if f.Location != "" {
		v := Text(o, "location")
		if v == "" {
			v = Text(c.byID[Text(o, "offer")], "location")
		}
		if v == "" && len(cs) > 0 {
			v = Text(c.byID[cs[0]], "city")
		}
		if v != f.Location {
			return false
		}
	}
	if f.Status != "" {
		a := o
		if k != "apps" {
			a = c.byID[Text(o, "app")]
		}
		if Text(a, "status") != f.Status {
			return false
		}
	}
	return true
}
func statDate(k string, o Obj) string {
	if k == "offers" {
		if d := Text(o, "date"); d != "" {
			return d
		}
		return Text(o, "collected")
	}
	if d := Text(o, "date"); d != "" {
		return d
	}
	return datePart(Text(o, "created"))
}
func distribution(rows []Obj, fn func(Obj) string) []Obj {
	groups := map[string][]string{}
	for _, r := range rows {
		k := label(fn(r))
		groups[k] = append(groups[k], Text(r, "id"))
	}
	keys := []string{}
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	a := []Obj{}
	for _, k := range keys {
		a = append(a, Obj{"label": k, "count": len(groups[k]), "ids": groups[k]})
	}
	return a
}

// A record with multiple tags contributes once to each distinct tag. Empty
// tags form a distinct group; totals across groups need not be additive.
func multiDistribution(rows []Obj, fn func(Obj) []string) []Obj {
	groups := map[string][]string{}
	for _, r := range rows {
		seen := map[string]bool{}
		a := fn(r)
		for _, v := range a {
			if strings.TrimSpace(v) != "" {
				seen[v] = true
			}
		}
		if len(seen) == 0 {
			seen[""] = true
		}
		for v := range seen {
			groups[v] = append(groups[v], Text(r, "id"))
		}
	}
	keys := []string{}
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []Obj{}
	for _, k := range keys {
		out = append(out, Obj{"label": label(k), "count": len(groups[k]), "ids": groups[k]})
	}
	return out
}

// Monthly cumulative counts of the selected records by their current business
// date (or the existing creation-date fallback). This is not a reconstruction
// of how many records existed at an earlier time. IDs occur once, so the
// browser can resolve an exact cumulative drilldown without quadratic data.
func statTrend(k string, rows []Obj) Obj {
	groups := map[string][]string{}
	unknown := []string{}
	for _, r := range rows {
		d := statDate(k, r)
		if _, e := time.Parse("2006-01-02", d); e != nil {
			unknown = append(unknown, Text(r, "id"))
			continue
		}
		groups[d[:7]] = append(groups[d[:7]], Text(r, "id"))
	}
	keys := []string{}
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []Obj{}
	total := 0
	for _, k := range keys {
		total += len(groups[k])
		out = append(out, Obj{"label": k, "count": len(groups[k]), "cumulative": total, "ids": groups[k]})
	}
	return Obj{"months": out, "unknownIds": unknown, "dated": total}
}
func statIDs(rows []Obj) []string {
	out := []string{}
	for _, o := range rows {
		out = append(out, Text(o, "id"))
	}
	return out
}
func (s *Store) Statistics(f StatFilter) (Obj, error) {
	// The HTTP caller holds the write lock so the snapshot and historical
	// revisions form one coherent read. No statistics are persisted as facts.
	data, e := s.Snapshot()
	if e != nil {
		return nil, e
	}
	todayTime, e := profileToday(s.DB)
	if e != nil {
		return nil, e
	}
	today := todayTime.Format("2006-01-02")
	c := statContext{data, map[string]Obj{}, map[string]string{}, map[string]map[string]bool{}}
	for k, rows := range data {
		for _, o := range rows {
			id := Text(o, "id")
			c.byID[id] = o
			c.kind[id] = k
		}
	}
	for k, rows := range data {
		if k == "companies" || k == "contacts" || k == "campaigns" {
			continue
		}
		for _, o := range rows {
			if Text(o, "state") == "trash" {
				continue
			}
			for _, co := range c.companies(k, o) {
				if c.companyCampaigns[co] == nil {
					c.companyCampaigns[co] = map[string]bool{}
				}
				for _, cp := range c.campaigns(k, o) {
					c.companyCampaigns[co][cp] = true
				}
			}
		}
	}
	// Stages are explicit status values in immutable revisions, not inferred
	// preceding steps. Sent date is the currently declared actual send date.
	history := map[string]map[string]bool{}
	r, e := s.DB.Query("SELECT v.id,v.snapshot FROM versions v JOIN entities e ON e.id=v.id WHERE e.kind='apps' AND e.state<>'trash' ORDER BY v.id,v.rev")
	if e != nil {
		return nil, e
	}
	for r.Next() {
		var id, body string
		if e = r.Scan(&id, &body); e != nil {
			r.Close()
			return nil, e
		}
		var o Obj
		if e = json.Unmarshal([]byte(body), &o); e != nil {
			r.Close()
			return nil, e
		}
		if history[id] == nil {
			history[id] = map[string]bool{}
		}
		st := Text(o, "status")
		history[id][st] = true
		if st != "" && st != "Brouillon" {
			history[id]["nonDraft"] = true
		}
	}
	e = r.Err()
	r.Close()
	if e != nil {
		return nil, e
	}
	selected := map[string][]Obj{}
	counts := Obj{}
	for _, k := range Kinds {
		a := []Obj{}
		for _, o := range data[k] {
			if c.match(k, o, f) && inPeriod(statDate(k, o), f) {
				a = append(a, o)
			}
		}
		selected[k] = a
		counts[k] = Obj{"count": len(a), "ids": statIDs(a)}
	}
	// A historical archived event remains evidence for its active application.
	// Trashed events, future dates and unconfirmed/automatic events never do.
	milestoneRows := map[string][]Obj{}
	for _, v := range data["events"] {
		if Text(v, "state") == "trash" || Text(v, "automatic") == "true" || Text(v, "milestone") == "" {
			continue
		}
		a := Text(v, "app")
		milestoneRows[a] = append(milestoneRows[a], v)
	}
	cohorts := []cohort{}
	ignoredFacts := []string{}
	for _, a := range data["apps"] {
		if !c.match("apps", a, f) {
			continue
		}
		id := Text(a, "id")
		st := history[id]
		if st == nil {
			st = map[string]bool{}
		}
		cur := Text(a, "status")
		st[cur] = true
		if cur != "" && cur != "Brouillon" {
			st["nonDraft"] = true
		}
		sent := ""
		if st["nonDraft"] && dateValid(Text(a, "date"), today) {
			sent = Text(a, "date")
		}
		if sent != "" && !inPeriod(sent, f) {
			continue
		}
		if !st["nonDraft"] && !inPeriod(statDate("apps", a), f) {
			continue
		}
		m := map[string]string{}
		for _, v := range milestoneRows[id] {
			date, key := Text(v, "date"), Text(v, "milestone")
			if !oneOf(key, "reply", "interview", "proposal") || sent == "" || !dateValid(date, today) || date < sent {
				ignoredFacts = append(ignoredFacts, Text(v, "id"))
				continue
			}
			if m[key] == "" || date < m[key] {
				m[key] = date
			}
		}
		cohorts = append(cohorts, cohort{id, a, sent, st, m})
	}
	rec := recruitment(cohorts, today, true)
	rec["ignoredMilestoneIds"] = ignoredFacts
	comparisons := Obj{}
	for _, dim := range []string{"channel", "sector", "location", "contract", "type", "campaign"} {
		groups := map[string][]cohort{}
		for _, r := range cohorts {
			a := r.App
			key := Text(a, dim)
			switch dim {
			case "sector":
				key = Text(c.byID[Text(a, "company")], "sector")
			case "location", "contract":
				key = Text(c.byID[Text(a, "offer")], dim)
			case "campaign":
				key = Text(a, "campaign")
			}
			groups[key] = append(groups[key], r)
		}
		keys := []string{}
		for k := range groups {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		result := []Obj{}
		for _, k := range keys {
			x := recruitment(groups[k], today, false)
			x["key"] = k
			x["label"] = label(k)
			if dim == "campaign" && k != "" {
				cp := c.byID[k]
				x["label"] = label(Text(cp, "title"))
				x["status"] = Text(cp, "status")
				x["start"] = Text(cp, "date")
				x["end"] = Text(cp, "end")
				x["objectives"] = Obj{"sent": Text(cp, "objectiveSent"), "interview": Text(cp, "objectiveInterviews"), "proposal": Text(cp, "objectiveOffers")}
			}
			result = append(result, x)
		}
		comparisons[dim] = result
	}
	manual, automatic, exchanges := []Obj{}, []Obj{}, []Obj{}
	for _, o := range selected["events"] {
		if Text(o, "automatic") == "true" {
			automatic = append(automatic, o)
		} else {
			manual = append(manual, o)
			if oneOf(Text(o, "type"), "Courriel", "Appel", "Rencontre", "Visioconférence", "LinkedIn", "Autre message", "Entretien", "Événement professionnel") || Text(o, "milestone") != "" {
				exchanges = append(exchanges, o)
			}
		}
	}
	interactions := Obj{"manual": Obj{"count": len(manual), "ids": statIDs(manual)}, "automatic": Obj{"count": len(automatic), "ids": statIDs(automatic)}, "exchanges": Obj{"count": len(exchanges), "ids": statIDs(exchanges)}, "types": distribution(manual, func(o Obj) string { return Text(o, "type") }), "automaticTypes": distribution(automatic, func(o Obj) string { return Text(o, "type") })}
	for _, unit := range []string{"day", "week", "month", "quarter", "year"} {
		interactions[unit] = distribution(manual, func(o Obj) string {
			d, e := time.Parse("2006-01-02", Text(o, "date"))
			if e != nil {
				return ""
			}
			switch unit {
			case "day":
				return d.Format("2006-01-02")
			case "week":
				y, w := d.ISOWeek()
				return strconv.Itoa(y) + "-S" + strconv.Itoa(w + 100)[1:]
			case "month":
				return d.Format("2006-01")
			case "quarter":
				return strconv.Itoa(d.Year()) + "-T" + strconv.Itoa((int(d.Month())-1)/3+1)
			default:
				return strconv.Itoa(d.Year())
			}
		})
	}
	companyContacts := map[string]int{}
	companyInteractions := map[string]int{}
	contactInteractions := map[string]int{}
	companyFirst, companyLast := map[string]string{}, map[string]string{}
	for _, o := range data["contacts"] {
		if !visible(o, f) {
			continue
		}
		for _, id := range Strings(o["companies"]) {
			companyContacts[id]++
		}
	}
	for _, o := range exchanges {
		for _, id := range c.companies("events", o) {
			companyInteractions[id]++
			d := Text(o, "date")
			if _, e := time.Parse("2006-01-02", d); e == nil {
				if companyFirst[id] == "" || d < companyFirst[id] {
					companyFirst[id] = d
				}
				if d > companyLast[id] {
					companyLast[id] = d
				}
			}
		}
		for _, id := range Strings(o["contacts"]) {
			contactInteractions[id]++
		}
	}
	network := Obj{}
	for _, field := range []string{"sector", "country", "city", "legalForm"} {
		network[field] = distribution(selected["companies"], func(o Obj) string { return Text(o, field) })
	}
	network["companyContacts"] = distribution(selected["companies"], func(o Obj) string {
		if companyContacts[Text(o, "id")] > 0 {
			return "Avec contact"
		}
		return "Sans contact"
	})
	network["companyInteractions"] = distribution(selected["companies"], func(o Obj) string {
		if companyInteractions[Text(o, "id")] > 0 {
			return "Avec échange sur la période"
		}
		return "Sans échange sur la période"
	})
	network["contactCompanies"] = distribution(selected["contacts"], func(o Obj) string {
		if len(Strings(o["companies"])) > 0 {
			return "Avec entreprise"
		}
		return "Sans entreprise"
	})
	network["contactInteractions"] = distribution(selected["contacts"], func(o Obj) string {
		n := contactInteractions[Text(o, "id")]
		if n == 0 {
			return "0"
		}
		if n <= 5 {
			return "1–5"
		}
		if n <= 20 {
			return "6–20"
		}
		return "21+"
	})
	network["employees"] = distribution(selected["companies"], func(o Obj) string {
		v, e := strconv.Atoi(Text(o, "employees"))
		if e != nil || v < 0 {
			return ""
		}
		switch {
		case v < 10:
			return "0–9"
		case v < 50:
			return "10–49"
		case v < 250:
			return "50–249"
		case v < 1000:
			return "250–999"
		default:
			return "1000+"
		}
	})
	network["companyTags"] = multiDistribution(selected["companies"], func(o Obj) []string { return append([]string{Text(o, "tag")}, Strings(o["tags"])...) })
	network["companyFirstInteraction"] = distribution(selected["companies"], func(o Obj) string {
		d := companyFirst[Text(o, "id")]
		if len(d) >= 7 {
			return d[:7]
		}
		return ""
	})
	network["companyLastInteraction"] = distribution(selected["companies"], func(o Obj) string {
		d := companyLast[Text(o, "id")]
		if len(d) >= 7 {
			return d[:7]
		}
		return ""
	})
	relations, e := companyRelations(s.DB)
	if e != nil {
		return nil, e
	}
	relCount := map[string]int{}
	for _, r := range relations {
		if visible(c.byID[r.From], f) && visible(c.byID[r.To], f) {
			relCount[r.From]++
			relCount[r.To]++
		}
	}
	network["companyRelations"] = distribution(selected["companies"], func(o Obj) string {
		n := relCount[Text(o, "id")]
		switch {
		case n == 0:
			return "0"
		case n <= 5:
			return "1–5"
		case n <= 20:
			return "6–20"
		default:
			return "21+"
		}
	})
	trends := Obj{}
	for _, k := range Kinds {
		trends[k] = statTrend(k, selected[k])
	}
	type salaryGroup struct {
		Kind, Key string
		Min, Max  []float64
		IDs       []string
	}
	salaryGroups := map[string]*salaryGroup{}
	missingMoney := Obj{"offers": 0, "expectations": 0, "proposals": 0}
	addMoney := func(kind string, o Obj, prefix, currencyField, periodField, natureField string) {
		lo, l := money(Text(o, prefix+"Min"))
		hi, h := money(Text(o, prefix+"Max"))
		currency, period, nature := strings.ToUpper(Text(o, currencyField)), Text(o, periodField), Text(o, natureField)
		if (!l && !h) || (l && h && lo > hi) || !currencyCode.MatchString(currency) || !oneOf(period, "hour", "month", "year") || !oneOf(nature, "gross", "net") {
			missingMoney[kind] = missingMoney[kind].(int) + 1
			return
		}
		key := kind + "/" + currency + "/" + period + "/" + nature
		g := salaryGroups[key]
		if g == nil {
			g = &salaryGroup{Kind: kind, Key: currency + " / " + period + " / " + nature}
			salaryGroups[key] = g
		}
		if l {
			g.Min = append(g.Min, lo)
		}
		if h {
			g.Max = append(g.Max, hi)
		}
		g.IDs = append(g.IDs, Text(o, "id"))
	}
	for _, o := range selected["offers"] {
		addMoney("offers", o, "salary", "currency", "salaryPeriod", "salaryNature")
	}
	for _, o := range selected["apps"] {
		addMoney("expectations", o, "salary", "salaryCurrency", "salaryPeriod", "salaryNature")
		addMoney("proposals", o, "proposal", "proposalCurrency", "proposalPeriod", "proposalNature")
	}
	monetary := []Obj{}
	keys := []string{}
	for k := range salaryGroups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	summarize := func(a []float64) Obj {
		if len(a) == 0 {
			return Obj{"count": 0, "median": nil, "min": nil, "max": nil}
		}
		sort.Float64s(a)
		med := a[len(a)/2]
		if len(a)%2 == 0 {
			med = (a[len(a)/2-1] + med) / 2
		}
		return Obj{"count": len(a), "median": med, "min": a[0], "max": a[len(a)-1]}
	}
	for _, k := range keys {
		g := salaryGroups[k]
		monetary = append(monetary, Obj{"kind": g.Kind, "label": g.Key, "count": len(g.IDs), "lower": summarize(g.Min), "upper": summarize(g.Max), "ids": g.IDs})
	}
	return Obj{"generatedAt": Now(), "today": today, "counts": counts, "trends": trends, "network": network, "interactions": interactions, "recruitment": rec, "comparisons": comparisons, "remuneration": monetary, "missingRemuneration": missingMoney}, nil
}
