package store

import (
	"database/sql"
	"errors"
	"strings"
)

// Foreign keys do not by themselves prove that a polymorphic link has the
// expected kind or that an offer and application refer to the same company.
func linkSemantics(q querier) (int, error) {
	allowed := []string{}
	args := []any{}
	for _, k := range Kinds {
		sp := Specs[k]
		for f, t := range sp.Ref {
			allowed = append(allowed, "(a.kind=? AND l.field=? AND b.kind=?)")
			args = append(args, k, f, t)
		}
		for _, f := range sp.Multi {
			if t, ok := relMulti[f]; ok {
				allowed = append(allowed, "(a.kind=? AND l.field=? AND b.kind=?)")
				args = append(args, k, f, t)
			}
		}
	}
	var n, total int
	query := "SELECT count(*) FROM links l JOIN entities a ON a.id=l.id JOIN entities b ON b.id=l.target WHERE b.state='trash' OR NOT (" + strings.Join(allowed, " OR ") + ")"
	if e := q.QueryRow(query, args...).Scan(&n); e != nil {
		return 0, e
	}
	total += n
	for _, sql := range []string{
		`SELECT count(*) FROM (SELECT l.id,l.field FROM links l JOIN entities e ON e.id=l.id WHERE l.field IN ('company','contact','offer','app','campaign','event','task','previousTask','sourceRecruiter','sourceCompany') OR (l.field='companies' AND e.kind='contacts') GROUP BY l.id,l.field HAVING count(*)>1)`,
		`SELECT count(*) FROM links r JOIN links a ON a.id=r.id AND a.field='company' LEFT JOIN links b ON b.id=r.target AND b.field='company' WHERE r.field IN ('offer','app') AND (b.target IS NULL OR a.target<>b.target)`,
		`SELECT count(*) FROM links l JOIN contacts c ON c.id=l.target WHERE l.field='sourceRecruiter' AND c.recruiterRating=''`,
		`SELECT count(*) FROM entities e WHERE e.kind IN ('offers','apps') AND NOT EXISTS (SELECT 1 FROM links l WHERE l.id=e.id AND l.field='company')`,
		`SELECT count(*) FROM links l JOIN merges m ON l.target=m.absorb_id WHERE m.undone=''`,
		`SELECT count(*) FROM company_relations r JOIN merges m ON (r.src=m.absorb_id OR r.dst=m.absorb_id) WHERE m.undone=''`,

		`SELECT count(*) FROM transmissions t JOIN events e ON e.id=t.event WHERE e.type<>'Document transmis' OR e.date<>t.date OR e.automatic<>'true' OR NOT EXISTS(SELECT 1 FROM links l WHERE l.id=t.event AND l.field='app' AND l.target=t.app)`,
	} {
		if e := q.QueryRow(sql).Scan(&n); e != nil {
			return 0, e
		}
		total += n
	}
	n, e := recurrenceIssues(q)
	if e != nil {
		return 0, e
	}
	return total + n, nil
}
func verifySemantics(tx *sql.Tx) error {
	n, e := linkSemantics(tx)
	if e != nil {
		return e
	}
	if n != 0 {
		return errors.New("relations métier incohérentes : opération annulée")
	}
	return nil
}

// Each task has at most one predecessor and one successor. Walk the chains
// without recursion or reliance on timestamp ordering (restored archives).
func recurrenceIssues(q querier) (int, error) {
	r, e := q.Query("SELECT id,target FROM links WHERE field='previousTask'")
	if e != nil {
		return 0, e
	}
	defer r.Close()
	prev := map[string]string{}
	for r.Next() {
		var a, b string
		if e = r.Scan(&a, &b); e != nil {
			return 0, e
		}
		prev[a] = b
	}
	if e = r.Err(); e != nil {
		return 0, e
	}
	visited := map[string]bool{}
	issues := 0
	for start := range prev {
		path := map[string]bool{}
		for a := start; a != "" && !visited[a]; a = prev[a] {
			if path[a] {
				issues++
				break
			}
			path[a] = true
		}
		for a := range path {
			visited[a] = true
		}
	}
	return issues, nil
}
