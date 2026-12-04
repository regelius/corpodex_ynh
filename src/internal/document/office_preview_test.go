package document

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func officeFixture(t *testing.T, entries map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fixture.zip")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	entries["[Content_Types].xml"] = `<Types/>`
	for n, s := range entries {
		w, e := z.Create(n)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(s)); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	return p
}
func TestOfficeStructuralDocx(t *testing.T) {
	p := officeFixture(t, map[string]string{"word/document.xml": `<w:document xmlns:w="urn:word"><w:body><w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:rPr><w:b/><w:i/><w:u w:val="single"/></w:rPr><w:t>Heading &lt;script&gt;</w:t></w:r></w:p><w:tbl><w:tr><w:tc><w:p><w:r><w:t>A</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>B</w:t></w:r></w:p></w:tc></w:tr></w:tbl></w:body></w:document>`})
	v, e := OfficePreview(context.Background(), p, "cv.docx")
	if e != nil {
		t.Fatal(e)
	}
	b := v.Sections[0].Blocks
	if len(b) != 2 || b[0].Level != 1 || b[0].Runs[0].Text != "Heading <script>" || !b[0].Runs[0].Bold || !b[0].Runs[0].Italic || !b[0].Runs[0].Underline || b[1].Rows[0].Cells[1].Text != "B" {
		t.Fatalf("unexpected view %+v", v)
	}
}
func TestOfficeStructuralWorkbook(t *testing.T) {
	p := officeFixture(t, map[string]string{"xl/workbook.xml": `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Second" sheetId="9" r:id="r2"/><sheet name="First" sheetId="2" r:id="r1"/><sheet name="Remote" r:id="r3"/></sheets></workbook>`, "xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="r1" Target="worksheets/sheet1.xml"/><Relationship Id="r2" Target="/xl/worksheets/sheet2.xml"/><Relationship Id="r3" Target="https://example.invalid/sheet.xml" TargetMode="External"/></Relationships>`, "xl/sharedStrings.xml": `<sst><si><r><t>Shared </t></r><r><t>text</t></r></si></sst>`, "xl/worksheets/sheet2.xml": `<worksheet><sheetData><row r="4"><c r="A4" t="s"><v>0</v></c><c r="C4"><f>WEBSERVICE("https://example.invalid")</f><v>42</v></c><c r="AZ4"><v>999</v></c></row></sheetData></worksheet>`, "xl/worksheets/sheet1.xml": `<worksheet><sheetData><row r="1"><c r="B1" t="inlineStr"><is><t>Inline</t></is></c></row></sheetData></worksheet>`})
	v, e := OfficePreview(context.Background(), p, "book.xlsx")
	if e != nil {
		t.Fatal(e)
	}
	s := v.Sections
	if len(s) != 2 || s[0].Name != "Second" || s[1].Name != "First" || !v.Limited || s[0].Rows[0].Number != 4 || len(s[0].Rows[0].Cells) != 2 || s[0].Rows[0].Cells[0].Text != "Shared text" || s[0].Rows[0].Cells[1].Text != "42" || s[0].Rows[0].Cells[1].Column != 3 || !s[0].Rows[0].Cells[1].Formula || s[1].Rows[0].Cells[0].Text != "Inline" {
		t.Fatalf("unexpected %+v", v)
	}
}
func TestOfficeStructuralSlides(t *testing.T) {
	p := officeFixture(t, map[string]string{"ppt/presentation.xml": `<p:presentation xmlns:p="urn:ppt" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><p:sldIdLst><p:sldId id="256" r:id="r2"/><p:sldId id="257" r:id="r1"/></p:sldIdLst></p:presentation>`, "ppt/_rels/presentation.xml.rels": `<Relationships><Relationship Id="r1" Target="slides/slide1.xml"/><Relationship Id="r2" Target="slides/slide10.xml"/></Relationships>`, "ppt/slides/slide1.xml": `<sld><sp><p><r><t>Second slide</t></r></p></sp></sld>`, "ppt/slides/slide10.xml": `<sld><sp><p><r><rPr b="1"/><t>First slide</t></r></p></sp></sld>`})
	v, e := OfficePreview(context.Background(), p, "slides.pptx")
	if e != nil {
		t.Fatal(e)
	}
	if len(v.Sections) != 2 || v.Sections[0].Blocks[0].Runs[0].Text != "First slide" || !v.Sections[0].Blocks[0].Runs[0].Bold || v.Sections[1].Blocks[0].Runs[0].Text != "Second slide" {
		t.Fatalf("unexpected %+v", v)
	}
}
func TestOfficeStructuralBounds(t *testing.T) {
	for name, data := range map[string]string{"doctype": `<!DOCTYPE d SYSTEM "https://example.invalid/a"><document><body/></document>`, "deep": "<document><body>" + strings.Repeat("<p>", 70) + strings.Repeat("</p>", 70) + "</body></document>", "oversize": "<document><body>" + strings.Repeat("x", officePartLimit) + "</body></document>"} {
		t.Run(name, func(t *testing.T) {
			p := officeFixture(t, map[string]string{"word/document.xml": data})
			if _, e := OfficePreview(context.Background(), p, "x.docx"); e == nil {
				t.Fatal("malformed preview accepted")
			}
		})
	}
	p := officeFixture(t, map[string]string{"word/document.xml": "<document><body>" + strings.Repeat("<p><r><t>Sample</t></r></p>", 201) + "</body></document>"})
	v, e := OfficePreview(context.Background(), p, "x.docx")
	if e != nil || !v.Limited || len(v.Sections[0].Blocks) != 200 {
		t.Fatalf("limit not enforced %v %+v", e, v)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := OfficePreview(ctx, p, "x.docx"); !errors.Is(e, context.Canceled) {
		t.Fatalf("cancellation not enforced: %v", e)
	}
}
