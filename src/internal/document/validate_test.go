package document

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestTypes(t *testing.T) {
	p := filepath.Join(t.TempDir(), "upload")
	if e := os.WriteFile(p, []byte("test texte français"), 0600); e != nil {
		t.Fatal(e)
	}
	if Validate(p, "test.txt") != nil || Validate(p, "test.pdf") == nil || Validate(p, "test.exe") == nil {
		t.Fatal("type")
	}
	os.WriteFile(p, []byte("%PDF-1.7\n"), 0600)
	if Validate(p, "test.pdf") != nil {
		t.Fatal("pdf")
	}
}
func TestOfficePaths(t *testing.T) {
	p := filepath.Join(t.TempDir(), "doc")
	write := func(bad bool) {
		f, _ := os.Create(p)
		z := zip.NewWriter(f)
		for _, n := range []string{"[Content_Types].xml", "word/document.xml"} {
			w, _ := z.Create(n)
			w.Write([]byte("<xml/>"))
		}
		if bad {
			w, _ := z.Create("../evil")
			w.Write([]byte("x"))
		}
		z.Close()
		f.Close()
	}
	write(false)
	if Validate(p, "test.docx") != nil || Validate(p, "test.xlsx") == nil {
		t.Fatal("office type")
	}
	write(true)
	if Validate(p, "test.docx") == nil {
		t.Fatal("path traversal")
	}
}
