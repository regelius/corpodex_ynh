package store

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/jpeg"
	"math"
	"strings"
	"time"
)

var dashboardKinds = map[string]bool{"companies": true, "contacts": true, "offers": true, "apps": true, "events": true, "tasks": true, "docs": true, "campaigns": true, "recruitment": true, "interactions": true}
var extraModuleOptions = map[string]map[string][]string{
	"timeline":   {"chrono": {"vertical", "horizontal", "lanes"}, "chronoScale": {"all", "day", "week", "month", "quarter", "year"}, "chronoOrigin": {"all", "manual", "automatic"}, "chronoArchived": {"no", "yes"}, "chronoMini": {"no", "yes"}, "chronoIdle": {"no", "yes"}},
	"relations":  {"graphLayout": {"radial", "organic", "structured"}, "graphLayer": {"all", "current", "history", "companies"}, "graphDepth": {"1", "2", "3", "all"}, "graphArchived": {"no", "yes"}, "graphCollapse": {"no", "yes"}},
	"agenda":     {"agendaMode": {"day", "week", "month", "list"}},
	"statistics": {"statTab": {"summary", "companies", "contacts", "events", "recruitment", "campaigns"}, "statTrendKind": {"companies", "contacts", "offers", "apps", "events", "tasks", "docs", "campaigns"}},
}
var directoryKinds = map[string]bool{"companies": true, "contacts": true, "offers": true, "apps": true, "events": true, "docs": true, "campaigns": true}

func numeric(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, !math.IsNaN(x) && !math.IsInf(x, 0)
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case json.Number:
		n, e := x.Float64()
		return n, e == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
	}
	return 0, false
}
func choice(v any, choices ...string) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	for _, c := range choices {
		if s == c {
			return true
		}
	}
	return false
}
func intRange(v any, lo, hi int) bool {
	n, ok := numeric(v)
	return ok && math.Trunc(n) == n && n >= float64(lo) && n <= float64(hi)
}
func validateWorkspacePrefs(o Obj) error {
	invalid := errors.New("preference de presentation invalide")
	if v, ok := o["activeCampaign"]; ok {
		s, ok := v.(string)
		if !ok || s != "" && !uuidPattern.MatchString(s) {
			return invalid
		}
	}
	if v, ok := o["documentLimitMiB"]; ok {
		if !intRange(v, 1, 32) {
			return errors.New("limite documentaire: 1 a 32 Mio")
		}
	}
	for k, options := range map[string][]string{"themeMode": {"light", "dark", "auto"}, "density": {"compact", "normal", "comfortable"}, "backgroundMode": {"default", "solid", "gradient", "image"}, "dateFormat": {"locale", "iso"}, "weekStart": {"1", "0"}, "integrityFrequency": {"daily", "weekly", "monthly"}, "journalRetentionDays": {"0", "30", "90", "365", "730"}} {
		if v, ok := o[k]; ok && !choice(v, options...) {
			return invalid
		}
	}
	for k, bounds := range map[string][2]int{"opacity": {40, 100}, "blur": {0, 20}, "textScale": {85, 125}, "animationMs": {100, 600}} {
		if v, ok := o[k]; ok && !intRange(v, bounds[0], bounds[1]) {
			return invalid
		}
	}
	for _, k := range []string{"accent", "backgroundColor", "backgroundColor2"} {
		if v, ok := o[k]; ok {
			s, ok := v.(string)
			if !ok || s != "" && !hexColor.MatchString(s) {
				return invalid
			}
		}
	}
	// Only bounded, decoded JPEG data. Never load a third-party background URL.
	if v, ok := o["backgroundImage"]; ok {
		data, ok := v.(string)
		if !ok || !validWallpaper(data) {
			return errors.New("image de fond invalide")
		}
	}
	if o["backgroundMode"] == "image" && Text(o, "backgroundImage") == "" {
		return invalid
	}
	if v, ok := o["defaultCurrency"]; ok {
		s, ok := v.(string)
		if !ok || !currencyCode.MatchString(s) {
			return invalid
		}
	}
	if v, ok := o["dashboard"]; ok {
		a, ok := v.([]any)
		if !ok || len(a) > len(dashboardKinds) {
			return invalid
		}
		seen := map[string]bool{}
		for _, raw := range a {
			m, ok := raw.(map[string]any)
			if !ok || len(m) != 3 {
				return invalid
			}
			k, ok := m["kind"].(string)
			if !ok || !dashboardKinds[k] || seen[k] || !intRange(m["width"], 1, 2) || !intRange(m["height"], 1, 2) {
				return invalid
			}
			seen[k] = true
		}
	}
	if v, ok := o["moduleDefaults"]; ok {
		m, ok := v.(map[string]any)
		if !ok || len(m) > len(directoryKinds)+len(extraModuleOptions) {
			return invalid
		}
		for k, raw := range m {
			if opts, ok := extraModuleOptions[k]; ok {
				r, ok := raw.(map[string]any)
				if !ok || len(r) > len(opts) {
					return invalid
				}
				for f, val := range r {
					values, ok := opts[f]
					if !ok || !choice(val, values...) {
						return invalid
					}
				}
				continue
			}
			if !directoryKinds[k] {
				return invalid
			}
			r, ok := raw.(map[string]any)
			if !ok || len(r) > 3 {
				return invalid
			}
			for f, val := range r {
				switch f {
				case "view":
					if !choice(val, "list", "cards", "table") && !(k == "apps" && choice(val, "kanban")) && !(k == "docs" && choice(val, "tree")) {
						return invalid
					}
				case "dirSort":
					if !choice(val, "name", "recent", "date") && !((k == "companies" || k == "contacts") && choice(val, "interactions")) {
						return invalid
					}
				case "dirSize":
					if !choice(val, "25", "50", "100") {
						return invalid
					}
				default:
					return invalid
				}
			}
		}
	}
	return nil
}
func (s *Store) DocumentLimit() (int64, error) {
	p, e := s.Prefs()
	if e != nil {
		return 0, e
	}
	if n, ok := numeric(p["documentLimitMiB"]); ok && n >= 1 && n <= 32 && math.Trunc(n) == n {
		return int64(n) << 20, nil
	}
	return 32 << 20, nil
}
func (s *Store) StorageSummary() (Obj, error) {
	o := Obj{}
	for k, q := range map[string]string{"pageCount": "PRAGMA page_count", "pageSize": "PRAGMA page_size", "documents": "SELECT COALESCE(sum(size),0) FROM (SELECT hash,max(size) AS size FROM file_versions GROUP BY hash)", "versions": "SELECT count(*) FROM file_versions", "journalRows": "SELECT count(*) FROM journal", "indexedVersions": "SELECT count(*) FROM document_text"} {
		var n int64
		if e := s.DB.QueryRow(q).Scan(&n); e != nil {
			return nil, e
		}
		o[k] = n
	}
	o["logicalDatabaseBytes"] = o["pageCount"].(int64) * o["pageSize"].(int64)
	// dbstat is optional in SQLite builds. Count allocated pages only (not
	// payload bytes), classify each object once, and never guess on failure.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var idx, journal, used int64
	err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(sum(CASE WHEN name='document_text' OR name LIKE 'search_index_%' OR name LIKE 'search_versions_%' OR name LIKE 'document_search_%' OR name IN (SELECT name FROM sqlite_schema WHERE tbl_name='document_text' AND type='index') THEN pgsize ELSE 0 END),0), COALESCE(sum(CASE WHEN name='journal' OR name IN (SELECT name FROM sqlite_schema WHERE tbl_name='journal' AND type='index') THEN pgsize ELSE 0 END),0), COALESCE(sum(pgsize),0) FROM dbstat`).Scan(&idx, &journal, &used)
	if err == nil && idx >= 0 && journal >= 0 && used >= idx+journal && used <= o["logicalDatabaseBytes"].(int64) {
		o["indexBytes"] = idx
		o["journalBytes"] = journal
		o["otherDatabaseBytes"] = used - idx - journal
		o["unallocatedDatabaseBytes"] = o["logicalDatabaseBytes"].(int64) - used
		o["databaseBreakdownAvailable"] = true
	} else {
		o["databaseBreakdownAvailable"] = false
	}
	o["documentLimitMiB"] = 32
	if n, e := s.DocumentLimit(); e == nil {
		o["documentLimitMiB"] = n >> 20
	}
	return o, nil
}

const wallpaperPrefix = "data:image/jpeg;base64,"
const wallpaperLimit = 96 << 10

func validWallpaper(data string) bool {
	if data == "" {
		return true
	}
	if !strings.HasPrefix(data, wallpaperPrefix) || len(data) > len(wallpaperPrefix)+base64.StdEncoding.EncodedLen(wallpaperLimit) {
		return false
	}
	b, err := base64.StdEncoding.Strict().DecodeString(strings.TrimPrefix(data, wallpaperPrefix))
	if err != nil || len(b) > wallpaperLimit || len(b) < 4 || !bytes.Equal(b[len(b)-2:], []byte{0xff, 0xd9}) {
		return false
	}
	if wallpaperPrefix+base64.StdEncoding.EncodeToString(b) != data {
		return false
	}
	c, err := jpeg.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width < 1 || c.Height < 1 || c.Width > 1600 || c.Height > 1600 || c.Width*c.Height > 2560000 {
		return false
	}
	_, err = jpeg.Decode(bytes.NewReader(b))
	return err == nil
}
