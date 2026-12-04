package report

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestPDFMultiplePages(t *testing.T) {
	b, e := PDF("Titre", []string{strings.Repeat("mot ", 1500), "Été (a) \\ 中国"})
	if e != nil {
		t.Fatal(e)
	}
	s := string(b)
	for _, v := range []string{"%PDF-1.4", "/Count 2", "\\311t\\351 \\(a\\) \\\\ [U+4E2D][U+56FD]", "xref", "%%EOF"} {
		if !strings.Contains(s, v) {
			t.Fatalf("missing %q", v)
		}
	}
}
func TestXLSXLiteralAndContinuation(t *testing.T) {
	s := strings.Repeat("😀", 16000)
	b, e := XLSX([]string{"Text"}, [][]string{{"=1+1"}, {s}}, [][]string{{"Note", "A&B"}})
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range z.File {
		if f.Name != "xl/worksheets/sheet1.xml" {
			continue
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		raw, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		x := string(raw)
		if strings.Contains(x, "<f>") || !strings.Contains(x, "=1+1") || !strings.Contains(x, "1/2") || !strings.Contains(x, "2/2") || strings.Count(x, "😀") != 16000 {
			t.Fatal("literal or continuation not preserved")
		}
		return
	}
	t.Fatal("sheet missing")
}
func TestXLSXRejectsInvalidControl(t *testing.T) {
	if _, e := XLSX([]string{"Text"}, [][]string{{"a\x00b"}}, nil); e == nil {
		t.Fatal("invalid XML control accepted")
	}
}
