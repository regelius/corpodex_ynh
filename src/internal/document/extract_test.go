package document

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTextExtraction(t *testing.T) {
	p := filepath.Join(t.TempDir(), "file")
	if e := os.WriteFile(p, []byte(strings.Repeat("énergie ", TextLimit)), 0600); e != nil {
		t.Fatal(e)
	}
	v, limited, e := Extract(p, "file.txt")
	if e != nil || !limited || len(v) > TextLimit || !strings.Contains(v, "énergie") {
		t.Fatal(len(v), limited, e)
	}
}
func TestMailExtraction(t *testing.T) {
	p := filepath.Join(t.TempDir(), "file")
	v := "From: owner@example.test\r\nSubject: =?UTF-8?Q?R=C3=A9ponse?=\r\nContent-Type: multipart/mixed; boundary=TEST\r\n\r\n--TEST\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\nUn entretien confirm=C3=A9.\r\n--TEST\r\nContent-Type: text/html\r\n\r\n<script>HIDDEN_HTML</script>\r\n--TEST\r\nContent-Type: text/plain\r\nContent-Disposition: attachment; filename=hidden.txt\r\n\r\nHIDDEN_ATTACHMENT\r\n--TEST--\r\n"
	if e := os.WriteFile(p, []byte(v), 0600); e != nil {
		t.Fatal(e)
	}
	s, _, e := Extract(p, "message.eml")
	if e != nil || !strings.Contains(s, "Réponse") || !strings.Contains(s, "entretien confirmé") || strings.Contains(s, "HIDDEN_") {
		t.Fatal(s, e)
	}
}
func TestOfficeExtraction(t *testing.T) {
	p := filepath.Join(t.TempDir(), "file")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for n, v := range map[string]string{"[Content_Types].xml": "<Types/>", "word/document.xml": `<w:document xmlns:w="urn:test"><w:p><w:r><w:t>Document expérimental</w:t></w:r></w:p><w:p><w:t>Deuxième paragraphe</w:t></w:p></w:document>`, "word/_rels/document.xml.rels": "<external>HIDDEN_RELATION</external>"} {
		w, e := z.Create(n)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(v)); e != nil {
			t.Fatal(e)
		}
	}
	z.Close()
	f.Close()
	s, _, e := Extract(p, "document.docx")
	if e != nil || s != "Document expérimental\nDeuxième paragraphe" {
		t.Fatal(s, e)
	}
}
