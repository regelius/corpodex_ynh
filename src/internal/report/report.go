// Package report generates self-contained, offline documents from validated data.
// Spreadsheet cells are strings, never executable formulas.
package report

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const MaxOutput = 24 << 20

// PDF uses a standard PDF font with WinAnsiEncoding. Unsupported glyphs are
// explicitly escaped as U+ codes, not silently discarded. XLSX and JSON retain
// the Unicode text. Every input line can wrap and flow onto additional pages.
func PDF(title string, lines []string) ([]byte, error) {
	var pages [][]string
	page := []string{}
	// A4, 10 pt Courier; 82 characters fit between margins.
	add := func(s string) {
		if len(page) == 51 {
			pages = append(pages, page)
			page = nil
		}
		page = append(page, s)
	}
	for _, line := range append([]string{title, "Corpodex - export local", ""}, lines...) {
		for _, part := range strings.Split(strings.ReplaceAll(line, "\r\n", "\n"), "\n") {
			p := ansi(part)
			if len(p) == 0 {
				add("")
				continue
			}
			for len(p) > 82 {
				n := 82
				if i := strings.LastIndexByte(p[:82], ' '); i >= 50 {
					n = i + 1
				}
				add(p[:n])
				p = p[n:]
			}
			add(p)
			if len(pages) > 1500 {
				return nil, errors.New("rapport PDF trop volumineux")
			}
		}
	}
	if len(page) > 0 {
		pages = append(pages, page)
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := []int{0}
	obj := func(s string) {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offsets)-1, s)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	var kids strings.Builder
	for i := range pages {
		fmt.Fprintf(&kids, "%d 0 R ", 4+2*i)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(pages), kids.String()))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>")
	for i, p := range pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", 5+2*i))
		var content strings.Builder
		content.WriteString("BT /F1 10 Tf 14 TL 44 790 Td\n")
		for _, s := range p {
			fmt.Fprintf(&content, "(%s) Tj T*\n", pdfString(s))
		}
		fmt.Fprintf(&content, "ET\nBT /F1 9 Tf 44 30 Td (Corpodex | Page %d / %d) Tj ET\n", i+1, len(pages))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", content.Len(), content.String()))
		if b.Len() > MaxOutput {
			return nil, errors.New("rapport PDF trop volumineux")
		}
	}
	start := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, n := range offsets[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", n)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), start)
	return b.Bytes(), nil
}
func ansi(s string) string {
	var b strings.Builder
	extended := map[rune]byte{'€': 128, '’': 146, '‘': 145, '“': 147, '”': 148, '…': 133, '–': 150, '—': 151, 'œ': 156, 'Œ': 140, 'Ÿ': 159, '•': 149}
	for _, r := range s {
		switch {
		case r == '\t':
			b.WriteString("    ")
		case r >= 32 && r <= 126 || r >= 160 && r <= 255:
			b.WriteByte(byte(r))
		default:
			if c, ok := extended[r]; ok {
				b.WriteByte(c)
			} else {
				fmt.Fprintf(&b, "[U+%04X]", r)
			}
		}
	}
	return b.String()
}
func pdfString(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c == '(' || c == ')' || c == '\\' {
			b.WriteByte('\\')
			b.WriteByte(c)
		} else if c >= 127 {
			fmt.Fprintf(&b, "\\%03o", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}
func xmlText(s string) (string, error) {
	// Reject unsupported XML control characters rather than changing data.
	for _, r := range s {
		if r != 9 && r != 10 && r != 13 && (r < 32 || r == 0xfffe || r == 0xffff) {
			return "", errors.New("caractere non representable dans Excel")
		}
	}
	var b bytes.Buffer
	if e := xml.EscapeText(&b, []byte(s)); e != nil {
		return "", e
	}
	return b.String(), nil
}
func col(n int) string {
	s := ""
	for n++; n > 0; n = (n - 1) / 26 {
		s = string(rune('A'+(n-1)%26)) + s
	}
	return s
}

// Rows can have long values: split into continuation rows, rather than silently
// truncating them to Excel's 32767 UTF-16 code-unit cell limit.
func parts(s string) []string {
	if s == "" {
		return []string{""}
	}
	a := []string{}
	start, n := 0, 0
	for i, r := range s {
		m := 1
		if r > 0xffff {
			m = 2
		}
		if n+m > 30000 {
			a = append(a, s[start:i])
			start = i
			n = 0
		}
		n += m
	}
	return append(a, s[start:])
}
func Sheet(headers []string, rows [][]string) (string, error) {
	if len(headers) == 0 || len(headers) > 100 {
		return "", errors.New("colonnes invalides")
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="1" width="10" customWidth="1"/><col min="2" max="` + fmt.Sprint(len(headers)+1) + `" width="32" customWidth="1"/></cols><sheetData>`)
	nr := 0
	add := func(values []string, style int) error {
		nr++
		if nr > 100000 {
			return errors.New("limite de lignes Excel")
		}
		fmt.Fprintf(&b, `<row r="%d">`, nr)
		for j, s := range values {
			if !utf8.ValidString(s) {
				return errors.New("texte UTF-8 invalide")
			}
			t, e := xmlText(s)
			if e != nil {
				return e
			}
			fmt.Fprintf(&b, `<c r="%s%d" t="inlineStr" s="%d"><is><t xml:space="preserve">%s</t></is></c>`, col(j), nr, style, t)
		}
		b.WriteString(`</row>`)
		if b.Len() > MaxOutput {
			return errors.New("tableau trop volumineux")
		}
		return nil
	}
	if e := add(append([]string{"Partie"}, headers...), 1); e != nil {
		return "", e
	}
	for _, row := range rows {
		if len(row) != len(headers) {
			return "", errors.New("colonnes incoherentes")
		}
		p := make([][]string, len(row))
		n := 1
		for i, s := range row {
			p[i] = parts(s)
			if len(p[i]) > n {
				n = len(p[i])
			}
		}
		for j := 0; j < n; j++ {
			v := []string{fmt.Sprintf("%d/%d", j+1, n)}
			for i := range p {
				if j < len(p[i]) {
					v = append(v, p[i][j])
				} else {
					v = append(v, "")
				}
			}
			if e := add(v, 0); e != nil {
				return "", e
			}
		}
	}
	b.WriteString(`</sheetData></worksheet>`)
	return b.String(), nil
}
func XLSX(headers []string, rows [][]string, metadata [][]string) ([]byte, error) {
	data, e := Sheet(headers, rows)
	if e != nil {
		return nil, e
	}
	meta, e := Sheet([]string{"Parametre", "Valeur"}, metadata)
	if e != nil {
		return nil, e
	}
	files := [][2]string{
		{"[Content_Types].xml", `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/worksheets/sheet2.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Chronos" sheetId="1" r:id="rId1"/><sheet name="Contexte" sheetId="2" r:id="rId2"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet2.xml"/><Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`},
		{"xl/styles.xml", `<?xml version="1.0"?><styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><color rgb="FFFFFFFF"/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FF286F66"/><bgColor indexed="64"/></patternFill></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0" applyAlignment="1"><alignment vertical="top" wrapText="1"/></xf><xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`},
		{"xl/worksheets/sheet1.xml", data}, {"xl/worksheets/sheet2.xml", meta},
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, f := range files {
		w, e := z.Create(f[0])
		if e != nil {
			return nil, e
		}
		if _, e = w.Write([]byte(f[1])); e != nil {
			return nil, e
		}
	}
	if e = z.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
