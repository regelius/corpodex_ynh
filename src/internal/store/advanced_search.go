package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
)

// The index is derived solely from immutable revisions. Triggers cover CRUD,
// automatic events, merges, and imports in the same transaction. No schema or
// portable archive version is changed by this reconstructible addition.
const titleSQL = `trim(coalesce(json_extract(v.snapshot,'$.name'),json_extract(v.snapshot,'$.title'),coalesce(json_extract(v.snapshot,'$.first'),'')||' '||coalesce(json_extract(v.snapshot,'$.last'),'')))`

func searchProjection(alias string) string {
	s := alias + ".snapshot"
	title := strings.ReplaceAll(titleSQL, "v.snapshot", s)
	body := `coalesce((SELECT group_concat(atom,' ') FROM json_tree(` + s + `) WHERE type='text' AND coalesce(key,'') NOT IN ('id','state','created','updated','company','contact','offer','app','campaign','event','task','previousTask','entityKind','hash') AND coalesce(path,'') NOT IN ('$.companies','$.contacts','$.campaigns','$.offers','$.apps','$.events','$.tasks','$.files')),'')`
	// International prefixes are preserved; common punctuation is removed from each phone separately.
	phones := `coalesce((SELECT group_concat(replace(replace(replace(replace(replace(replace(replace(value,' ',''),'+',''),'-',''),'.',''),'(',''),')',''),char(160),''),' ') FROM (SELECT value FROM json_each(` + s + `,'$.phones') UNION ALL SELECT json_extract(` + s + `,'$.phone'))),'')`
	return alias + `.id,` + alias + `.rev,` + title + `,` + body + `,` + phones
}
func initAdvancedSearch(tx *sql.Tx) error {
	for _, q := range []string{
		`CREATE VIRTUAL TABLE IF NOT EXISTS search_versions USING fts5(id UNINDEXED,rev UNINDEXED,title,body,phones,tokenize='unicode61 remove_diacritics 2')`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS search_vocabulary USING fts5vocab(search_versions, 'row')`,
		`CREATE TRIGGER IF NOT EXISTS search_versions_insert AFTER INSERT ON versions BEGIN INSERT INTO search_versions SELECT ` + searchProjection("new") + `; END`,
		`CREATE TRIGGER IF NOT EXISTS search_versions_delete AFTER DELETE ON versions BEGIN DELETE FROM search_versions WHERE id=old.id AND rev=old.rev; END`,
	} {
		if _, e := tx.Exec(q); e != nil {
			return e
		}
	}
	var marker string
	e := tx.QueryRow(`SELECT value FROM meta WHERE key='advanced_search_v1'`).Scan(&marker)
	if e == nil && marker == "ready" {
		return nil
	}
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return e
	}
	return rebuildAdvancedSearch(tx)
}
func rebuildAdvancedSearch(tx *sql.Tx) error {
	if _, e := tx.Exec(`DELETE FROM search_versions`); e != nil {
		return e
	}
	if _, e := tx.Exec(`INSERT INTO search_versions SELECT ` + searchProjection("v") + ` FROM versions v`); e != nil {
		return e
	}
	_, e := tx.Exec(`INSERT INTO meta VALUES('advanced_search_v1','ready') ON CONFLICT(key) DO UPDATE SET value='ready'`)
	return e
}

// User input is parsed into literal FTS tokens. No raw MATCH syntax, no SQL
// fragments or column names from the caller. Quoted phrases are not prefix queries.
func literalSearch(raw string) (string, error) {
	if len(raw) > 512 {
		return "", errors.New("recherche trop longue")
	}
	words := []string{}
	phrase := []string{}
	var token strings.Builder
	quoted := false
	flush := func() {
		if token.Len() == 0 {
			return
		}
		v := token.String()
		token.Reset()
		if quoted {
			phrase = append(phrase, v)
		} else {
			words = append(words, `"`+v+`"*`)
		}
	}
	for _, r := range raw {
		switch {
		case r == '"':
			flush()
			if quoted {
				if len(phrase) == 0 {
					return "", errors.New("phrase vide")
				}
				words = append(words, `"`+strings.Join(phrase, " ")+`"`)
				phrase = nil
			}
			quoted = !quoted
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r):
			token.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	if quoted {
		return "", errors.New("guillemet non fermé")
	}
	if len(words) > 16 {
		return "", errors.New("trop de termes")
	}
	// A formatted phone is also queried as a contiguous numeric token.
	var digits strings.Builder
	phone := true
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		} else if !strings.ContainsRune(" +-.()\u00a0", r) {
			phone = false
		}
	}
	match := strings.Join(words, " AND ")
	if phone && digits.Len() >= 4 && digits.Len() <= 20 {
		match = `(` + match + `) OR phones:"` + digits.String() + `"*`
	}
	return match, nil
}

type SearchCriteria struct {
	Query, Sort, From, To                                 string
	Kinds, Companies, Contacts, Campaigns, Tags, Statuses []string
	Archived, History, Documents, Related                 bool
}

func ParseSearchCriteria(q url.Values) (SearchCriteria, error) {
	f := SearchCriteria{Query: strings.TrimSpace(q.Get("q")), Sort: q.Get("sort"), From: q.Get("from"), To: q.Get("to"), Kinds: q["kind"], Companies: q["company"], Contacts: q["contact"], Campaigns: q["campaign"], Tags: q["tag"], Statuses: q["status"], Archived: q.Get("archived") == "1", History: q.Get("history") == "1", Documents: q.Get("documents") != "0", Related: q.Get("related") != "0"}
	if f.Sort == "" {
		f.Sort = "relevance"
	}
	switch f.Sort {
	case "relevance", "name", "date", "updated", "kind":
	default:
		return f, errors.New("tri invalide")
	}
	for _, k := range f.Kinds {
		if _, ok := Specs[k]; !ok {
			return f, errors.New("type inconnu")
		}
	}
	for _, a := range [][]string{f.Kinds, f.Companies, f.Contacts, f.Campaigns, f.Tags, f.Statuses} {
		if len(a) > 32 {
			return f, errors.New("trop de filtres")
		}
		for _, x := range a {
			if len(x) > 200 || strings.TrimSpace(x) == "" {
				return f, errors.New("filtre invalide")
			}
		}
	}
	for _, d := range []string{f.From, f.To} {
		if d != "" {
			if _, e := time.Parse("2006-01-02", d); e != nil {
				return f, errors.New("date invalide")
			}
		}
	}
	if f.From != "" && f.To != "" && f.From > f.To {
		return f, errors.New("période inversée")
	}
	return f, nil
}
func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

// Filter the revision actually matched, rather than applying current tags or
// current company retroactively to historical data. Related hits are limited to
// explicit current one-hop links. The current entity state always gates visibility.
func (s *Store) AdvancedSearch(ctx context.Context, f SearchCriteria) (Obj, error) {
	match, e := literalSearch(f.Query)
	if e != nil {
		return nil, e
	}
	if f.Query != "" && match == "" {
		return Obj{"results": []Obj{}, "truncated": false}, nil
	}
	out, e := s.advancedSearch(ctx, f, match)
	if e != nil {
		return nil, e
	}
	if len(out["results"].([]Obj)) != 0 || strings.Contains(f.Query, `"`) {
		return out, nil
	}
	// Relax only simple, unquoted queries. Preserve AND between words, and
	// always retain their literal prefix alternatives. No broadening of an
	// exact phrase, phone number, filter or authorization boundary.
	words := strings.Fields(f.Query)
	if len(words) == 0 || len(words) > 4 {
		return out, nil
	}
	for _, word := range words {
		if !fuzzyEligible(word) {
			return out, nil
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	groups := []string{}
	suggestions := []string{}
	seen := map[string]bool{}
	for _, word := range words {
		terms, err := s.fuzzyTerms(ctx, word)
		if err != nil {
			if ctx.Err() != nil {
				return out, nil
			}
			return nil, err
		}
		alt := []string{`"` + word + `"*`}
		for _, term := range terms {
			alt = append(alt, `"`+term+`"`)
			if !seen[term] {
				seen[term] = true
				suggestions = append(suggestions, term)
			}
		}
		groups = append(groups, "("+strings.Join(alt, " OR ")+")")
	}
	if len(suggestions) == 0 {
		return out, nil
	}
	approx, err := s.advancedSearch(ctx, f, strings.Join(groups, " AND "))
	if err != nil && ctx.Err() != nil {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if len(approx["results"].([]Obj)) > 0 {
		approx["approximate"] = true
		approx["suggestedTerms"] = suggestions
	}
	return approx, nil
}

func fuzzyEligible(q string) bool {
	a := []rune(q)
	if len(a) < 4 || len(a) > 32 {
		return false
	}
	for _, r := range a {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}
func foldLatin(s string) string {
	const accents = "àáâäãåçèéêëìíîïñòóôöõùúûüýÿ"
	const ascii = "aaaaaaceeeeiiiinooooouuuuyy"
	return strings.Map(func(r rune) rune {
		r = unicode.ToLower(r)
		i := strings.IndexRune(accents, r)
		if i >= 0 {
			j := len([]rune(accents[:i]))
			return rune(ascii[j])
		}
		return r
	}, s)
}

// One insertion, deletion, substitution or adjacent transposition.
func oneEdit(a, b string) bool {
	x, y := []rune(a), []rune(b)
	if a == b || len(x)-len(y) > 1 || len(y)-len(x) > 1 {
		return false
	}
	if len(x) > len(y) {
		x, y = y, x
	}
	i := 0
	for i < len(x) && x[i] == y[i] {
		i++
	}
	if len(x) < len(y) {
		return string(x[i:]) == string(y[i+1:])
	}
	if i == len(x) {
		return false
	}
	if string(x[i+1:]) == string(y[i+1:]) {
		return true
	}
	return i+1 < len(x) && x[i] == y[i+1] && x[i+1] == y[i] && string(x[i+2:]) == string(y[i+2:])
}

// Restricted adjacent-transposition edit distance, for long words only.
// A fixed-size matrix bounds allocation and avoids recursion on hostile input.
func atMostTwoEdits(a, b string) bool {
	x, y := []rune(a), []rune(b)
	n, m := len(x), len(y)
	if n > 32 || m > 32 || n-m > 2 || m-n > 2 {
		return false
	}
	var d [33][33]uint8
	for i := 0; i <= n; i++ {
		d[i][0] = uint8(i)
	}
	for j := 0; j <= m; j++ {
		d[0][j] = uint8(j)
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			cost := uint8(0)
			if x[i-1] != y[j-1] {
				cost = 1
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[n][m] > 0 && d[n][m] <= 2
}
func (s *Store) fuzzyTerms(ctx context.Context, query string) ([]string, error) {
	q := foldLatin(query)
	n := len([]rune(q))
	delta := 1
	if n >= 8 {
		delta = 2
	}
	rows, e := s.DB.QueryContext(ctx, `SELECT term FROM search_vocabulary WHERE length(term) BETWEEN ? AND ? LIMIT 50000`, n-delta, n+delta)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	near, far := []string{}, []string{}
	for rows.Next() {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var t string
		if e = rows.Scan(&t); e != nil {
			return nil, e
		}
		if !fuzzyEligible(t) {
			continue
		}
		if oneEdit(q, t) {
			if len(near) < 8 {
				near = append(near, t)
			}
			if len(near) == 8 {
				break
			}
		} else if delta == 2 && len(far) < 8 && atMostTwoEdits(q, t) {
			far = append(far, t)
		}
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	return append(near, far[:min(len(far), 8-len(near))]...), nil
}
func (s *Store) advancedSearch(ctx context.Context, f SearchCriteria, match string) (Obj, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	date := `substr(coalesce(nullif(json_extract(v.snapshot,'$.date'),''),nullif(json_extract(v.snapshot,'$.collected'),''),nullif(json_extract(v.snapshot,'$.created'),''),e.created),1,10)`
	filters := []string{"e.state<>'trash'"}
	args := []any{}
	if !f.Archived {
		filters = append(filters, "e.state='active'")
	}
	if !f.History || match == "" {
		filters = append(filters, "v.rev=e.rev")
	}
	bind := func(a []string) {
		for _, x := range a {
			args = append(args, x)
		}
	}
	if len(f.Kinds) > 0 {
		filters = append(filters, "e.kind IN ("+placeholders(len(f.Kinds))+")")
		bind(f.Kinds)
	}
	facet := func(values []string, kind string, fields ...string) {
		if len(values) == 0 {
			return
		}
		or := []string{}
		if kind != "" {
			or = append(or, "(e.kind='"+kind+"' AND e.id IN ("+placeholders(len(values))+"))")
			bind(values)
		}
		for _, k := range fields {
			or = append(or, `EXISTS(SELECT 1 FROM json_each(v.snapshot,'$.`+k+`') j WHERE j.value IN (`+placeholders(len(values))+`))`)
			bind(values)
		}
		filters = append(filters, "("+strings.Join(or, " OR ")+")")
	}
	facet(f.Companies, "companies", "company", "companies")
	facet(f.Contacts, "contacts", "contact", "contacts")
	facet(f.Campaigns, "campaigns", "campaign", "campaigns")
	facet(f.Tags, "", "tag", "tags")
	facet(f.Statuses, "", "status", "publication", "interest")
	if f.From != "" {
		filters = append(filters, date+">=?")
		args = append(args, f.From)
	}
	if f.To != "" {
		filters = append(filters, date+"<=?")
		args = append(args, f.To)
	}
	// Eligibility and hit generation are separate: SQL applies facets before the
	// bounded result selection, not after truncating an unfiltered top 100.
	sqlText := `WITH eligible AS (SELECT e.id,e.kind,e.state,e.rev AS currentRev,v.rev,` + titleSQL + ` AS title,` + date + ` AS dt,e.updated FROM entities e JOIN versions v ON v.id=e.id WHERE ` + strings.Join(filters, " AND ") + `)`
	if match == "" {
		sqlText += `,hits AS (SELECT id,rev,0 AS priority,'current' AS source,'' AS snippet,0 AS fileRev FROM eligible)`
	} else {
		sqlText += `,text_hits AS MATERIALIZED (SELECT s.id,cast(s.rev AS INTEGER) AS rev,CASE WHEN lower(s.title)=lower(?) THEN 0 ELSE 1 END AS priority,snippet(search_versions,3,'[',']',' … ',22) AS snippet FROM search_versions s JOIN entities e ON e.id=s.id WHERE search_versions MATCH ? AND e.state<>'trash'`
		args = append(args, f.Query, match)
		if !f.Archived {
			sqlText += ` AND e.state='active'`
		}
		sqlText += `), hits AS (SELECT h.id,h.rev,CASE WHEN a.currentRev=h.rev THEN h.priority ELSE 3 END AS priority,CASE WHEN a.currentRev=h.rev THEN 'current' ELSE 'history' END AS source,h.snippet,0 AS fileRev FROM text_hits h JOIN eligible a ON a.id=h.id AND a.rev=h.rev`
		if f.Related {
			sqlText += ` UNION ALL SELECT DISTINCT a.id,a.rev,2,'related',h.snippet,0 FROM eligible a JOIN (SELECT id AS a,target AS b FROM links UNION SELECT target,id FROM links UNION SELECT src,dst FROM company_relations UNION SELECT dst,src FROM company_relations) l ON l.a=a.id JOIN text_hits h ON h.id=l.b JOIN entities b ON b.id=h.id AND b.rev=h.rev WHERE a.rev=a.currentRev`
		}
		if f.Documents {
			sqlText += ` UNION ALL SELECT a.id,a.rev,4,'document',snippet(document_search,2,'[',']',' … ',22),d.fileRev FROM document_search d JOIN eligible a ON a.id=d.id AND a.rev=a.currentRev JOIN file_versions v ON v.id=d.id AND v.rev=d.fileRev JOIN document_text t ON t.id=v.id AND t.rev=v.rev AND t.hash=v.hash WHERE document_search MATCH ?`
			docMatch := match
			if i := strings.Index(match, ") OR phones:"); i >= 0 {
				docMatch = match[1:i]
			}
			args = append(args, docMatch)
			if !f.History {
				sqlText += ` AND d.fileRev=(SELECT rev FROM files WHERE id=d.id)`
			}
		}
		sqlText += `)`
	}
	order := map[string]string{"relevance": "best,title COLLATE NOCASE,id", "name": "title COLLATE NOCASE,id", "date": "dt DESC,id", "updated": "updated DESC,id", "kind": "kind,title COLLATE NOCASE,id"}[f.Sort]
	if order == "" {
		return nil, errors.New("tri invalide")
	}
	sqlText += `,ranked AS (SELECT a.*,h.priority,h.source,h.snippet,h.fileRev,min(h.priority) OVER(PARTITION BY a.id) AS best,row_number() OVER(PARTITION BY a.id ORDER BY h.priority,h.rev DESC,h.fileRev DESC,h.snippet) AS seq FROM hits h JOIN eligible a ON a.id=h.id AND a.rev=h.rev), grouped AS (SELECT *,first_value(title) OVER(PARTITION BY id ORDER BY seq) AS sortTitle,first_value(dt) OVER(PARTITION BY id ORDER BY seq) AS sortDate FROM ranked WHERE seq<=6) SELECT id,kind,state,currentRev,rev,title,dt,updated,priority,source,snippet,fileRev FROM grouped ORDER BY ` + strings.ReplaceAll(strings.ReplaceAll(order, "title", "sortTitle"), "dt DESC", "sortDate DESC") + `,seq LIMIT 601`
	rows, e := s.DB.QueryContext(ctx, sqlText, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Obj{}
	seen := map[string]Obj{}
	truncated := false
	for rows.Next() {
		var id, k, st, title, dt, updated, src, snip string
		var current, rev, priority, fileRev int64
		if e = rows.Scan(&id, &k, &st, &current, &rev, &title, &dt, &updated, &priority, &src, &snip, &fileRev); e != nil {
			return nil, e
		}
		o := seen[id]
		if o == nil {
			if len(out) >= 100 {
				truncated = true
				break
			}
			o = Obj{"id": id, "kind": k, "state": st, "title": title, "date": dt, "updated": updated, "currentRev": current, "matches": []Obj{}}
			seen[id] = o
			out = append(out, o)
		}
		o["matches"] = append(o["matches"].([]Obj), Obj{"source": src, "rev": rev, "fileRev": fileRev, "snippet": snip})
	}
	if e = rows.Err(); e != nil {
		return nil, fmt.Errorf("recherche: %w", e)
	}
	return Obj{"results": out, "truncated": truncated, "maxMatchesPerRecord": 6}, nil
}
