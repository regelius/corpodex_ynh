package store

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Optional per-coordinate metadata uses existing revisioned multivalue storage.
// A label is attached to the exact trimmed value, never to its list position.
// Empty metadata is omitted from snapshots for older archive compatibility.
func validateCoordinateLabels(o Obj) error {
	for _, pair := range [][2]string{{"phones", "phoneLabels"}, {"emails", "emailLabels"}} {
		exists := map[string]bool{}
		for _, v := range Strings(o[pair[0]]) {
			exists[v] = true
		}
		seen := map[string]bool{}
		for _, v := range Strings(o[pair[1]]) {
			value, label, ok := strings.Cut(v, "\t")
			if !ok || !exists[value] || seen[value] || label == "" || label != strings.TrimSpace(label) || utf8.RuneCountInString(label) > 80 || strings.ContainsAny(value, "\r\n\t\x00") || strings.ContainsAny(label, "\r\n\t\x00") {
				return errors.New("libellé de coordonnée invalide ou dupliqué")
			}
			seen[value] = true
		}
	}
	return nil
}

// Old clients can change a coordinate without sending metadata. Drop only
// its now-inapplicable label. On merge, keep the first label for each exact
// coordinate; the original two records remain in immutable history.
func pruneCoordinateLabels(o Obj, field, labels string) {
	exists := map[string]bool{}
	for _, v := range Strings(o[field]) {
		exists[v] = true
	}
	seen := map[string]bool{}
	out := []string{}
	for _, v := range Strings(o[labels]) {
		value, _, ok := strings.Cut(v, "\t")
		if ok && exists[value] && !seen[value] {
			seen[value] = true
			out = append(out, v)
		}
	}
	o[labels] = out
}
