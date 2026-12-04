package document

// A structural, read-only view of OOXML. No Office process, macros, HTML,
// relationships outside the archive, formula execution, fonts or embedded
// objects. Limits apply before decompression and to the constructed model.
import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

const officePartLimit = 4 << 20
const officeTotalLimit = 12 << 20
const officeTextLimit = 192 << 10
const officeObjectLimit = 12000
const officeUnits = 200
const officeRows = 100
const officeCols = 32

type OfficeRun struct {
	Text      string `json:"text"`
	Bold      bool   `json:"bold,omitempty"`
	Italic    bool   `json:"italic,omitempty"`
	Underline bool   `json:"underline,omitempty"`
}
type OfficeCell struct {
	Text    string `json:"text"`
	Column  int    `json:"column,omitempty"`
	Formula bool   `json:"formula,omitempty"`
}
type OfficeRow struct {
	Number int          `json:"number,omitempty"`
	Cells  []OfficeCell `json:"cells"`
}
type OfficeBlock struct {
	Kind  string      `json:"kind"`
	Level int         `json:"level,omitempty"`
	Runs  []OfficeRun `json:"runs,omitempty"`
	Rows  []OfficeRow `json:"rows,omitempty"`
}
type OfficeSection struct {
	Name   string        `json:"name"`
	Blocks []OfficeBlock `json:"blocks,omitempty"`
	Rows   []OfficeRow   `json:"rows,omitempty"`
}
type OfficeView struct {
	Format   string          `json:"format"`
	Sections []OfficeSection `json:"sections"`
	Limited  bool            `json:"limited"`
}

type officeNode struct {
	name     string
	attrs    []xml.Attr
	children []*officeNode
	text     strings.Builder
}

func (n *officeNode) attr(k string) string {
	if n != nil {
		for _, a := range n.attrs {
			if a.Name.Local == k {
				return a.Value
			}
		}
	}
	return ""
}
func (n *officeNode) child(k string) *officeNode {
	if n != nil {
		for _, c := range n.children {
			if c.name == k {
				return c
			}
		}
	}
	return nil
}
func (n *officeNode) direct(k string) []*officeNode {
	a := []*officeNode{}
	if n != nil {
		for _, c := range n.children {
			if c.name == k {
				a = append(a, c)
			}
		}
	}
	return a
}
func (n *officeNode) value() string {
	if n == nil {
		return ""
	}
	return n.text.String()
}
func (n *officeNode) collect(k string, out *[]*officeNode) {
	if n == nil {
		return
	}
	if n.name == k {
		*out = append(*out, n)
		return
	}
	for _, c := range n.children {
		c.collect(k, out)
	}
}
func (n *officeNode) texts(k string) string {
	var nodes []*officeNode
	n.collect(k, &nodes)
	var b strings.Builder
	for _, v := range nodes {
		b.WriteString(v.value())
	}
	return b.String()
}

type officeReader struct {
	ctx       context.Context
	files     map[string]*zip.File
	bytes     int64
	remaining int
	objects   int
	result    OfficeView
}

func (r *officeReader) read(n string) (*officeNode, error) {
	if e := r.ctx.Err(); e != nil {
		return nil, e
	}
	f := r.files[n]
	if f == nil {
		return nil, ErrFormat
	}
	if f.UncompressedSize64 > officePartLimit || int64(f.UncompressedSize64) > officeTotalLimit-r.bytes {
		return nil, ErrLimit
	}
	r.bytes += int64(f.UncompressedSize64)
	z, e := f.Open()
	if e != nil {
		return nil, e
	}
	defer z.Close()
	raw, e := bounded(z, officePartLimit)
	if e != nil {
		return nil, e
	}
	if uint64(len(raw)) != f.UncompressedSize64 {
		return nil, ErrFormat
	}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = true
	var root *officeNode
	var stack []*officeNode
	count := 0
	for {
		if count&1023 == 0 {
			if e := r.ctx.Err(); e != nil {
				return nil, e
			}
		}
		v, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		count++
		if count > 120000 {
			return nil, ErrLimit
		}
		switch x := v.(type) {
		case xml.Directive:
			return nil, ErrFormat
		case xml.StartElement:
			if len(stack) >= 64 || len(x.Attr) > 64 {
				return nil, ErrLimit
			}
			a := &officeNode{name: x.Name.Local, attrs: append([]xml.Attr(nil), x.Attr...)}
			if len(stack) == 0 {
				if root != nil {
					return nil, ErrFormat
				}
				root = a
			} else {
				p := stack[len(stack)-1]
				p.children = append(p.children, a)
			}
			stack = append(stack, a)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text.Write(x)
			}
		case xml.EndElement:
			if len(stack) == 0 {
				return nil, ErrFormat
			}
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil || len(stack) != 0 {
		return nil, ErrFormat
	}
	return root, nil
}
func (r *officeReader) text(s string) string {
	s = strings.ToValidUTF8(s, "\uFFFD")
	if len(s) > r.remaining {
		n := r.remaining
		for n > 0 && !utf8.RuneStart(s[n]) {
			n--
		}
		s = s[:n]
		r.result.Limited = true
	}
	r.remaining -= len(s)
	return s
}
func (r *officeReader) relationships(part string) (map[string]string, error) {
	rel := path.Join(path.Dir(part), "_rels", path.Base(part)+".rels")
	n, e := r.read(rel)
	if e != nil {
		return nil, e
	}
	out := map[string]string{}
	for _, x := range n.direct("Relationship") {
		target := x.attr("Target")
		id := x.attr("Id")
		if id == "" || target == "" || strings.EqualFold(x.attr("TargetMode"), "External") || strings.ContainsAny(target, "\\:\x00?#%") || strings.HasPrefix(target, "//") {
			continue
		}
		if strings.HasPrefix(target, "/") {
			target = path.Clean(strings.TrimPrefix(target, "/"))
		} else {
			target = path.Join(path.Dir(part), target)
		}
		if target == ".." || strings.HasPrefix(target, "../") || r.files[target] == nil {
			continue
		}
		if _, ok := out[id]; ok {
			return nil, ErrFormat
		}
		out[id] = target
	}
	return out, nil
}
func officeOn(n *officeNode) bool {
	if n == nil {
		return false
	}
	v := strings.ToLower(n.attr("val"))
	return v != "0" && v != "false" && v != "off" && v != "none"
}
func (r *officeReader) paragraph(n *officeNode) OfficeBlock {
	b := OfficeBlock{Kind: "paragraph"}
	style := n.child("pPr").child("pStyle").attr("val")
	if strings.HasPrefix(strings.ToLower(style), "heading") {
		v, _ := strconv.Atoi(style[7:])
		if v >= 1 && v <= 6 {
			b.Level = v
		}
	}
	var runs []*officeNode
	n.collect("r", &runs)
	for _, v := range runs {
		r.objects++
		if r.objects >= officeObjectLimit || len(b.Runs) >= 500 {
			r.result.Limited = true
			break
		}
		var text strings.Builder
		for _, c := range v.children {
			switch c.name {
			case "t":
				text.WriteString(c.value())
			case "tab":
				text.WriteByte('\t')
			case "br", "cr":
				text.WriteByte('\n')
			}
		}
		p := v.child("rPr")
		t := r.text(text.String())
		if t == "" {
			continue
		}
		b.Runs = append(b.Runs, OfficeRun{Text: t, Bold: officeOn(p.child("b")) || p.attr("b") == "1", Italic: officeOn(p.child("i")) || p.attr("i") == "1", Underline: officeOn(p.child("u")) || (p.attr("u") != "" && p.attr("u") != "none")})
	}
	return b
}
func (r *officeReader) docx() error {
	n, e := r.read("word/document.xml")
	if e != nil {
		return e
	}
	body := n.child("body")
	if body == nil {
		return ErrFormat
	}
	s := OfficeSection{Name: "Document"}
	for _, v := range body.children {
		r.objects++
		if len(s.Blocks) >= officeUnits || r.remaining == 0 || r.objects >= officeObjectLimit {
			r.result.Limited = true
			break
		}
		switch v.name {
		case "p":
			s.Blocks = append(s.Blocks, r.paragraph(v))
		case "tbl":
			b := OfficeBlock{Kind: "table"}
			for _, row := range v.direct("tr") {
				r.objects++
				if len(b.Rows) >= officeRows || r.objects >= officeObjectLimit {
					r.result.Limited = true
					break
				}
				x := OfficeRow{Cells: []OfficeCell{}}
				for _, c := range row.direct("tc") {
					r.objects++
					if r.objects >= officeObjectLimit || len(x.Cells) >= officeCols {
						r.result.Limited = true
						break
					}
					p := c.direct("p")
					a := []string{}
					for _, v := range p {
						a = append(a, v.texts("t"))
					}
					x.Cells = append(x.Cells, OfficeCell{Text: r.text(strings.Join(a, "\n"))})
				}
				b.Rows = append(b.Rows, x)
			}
			s.Blocks = append(s.Blocks, b)
		}
	}
	r.result.Sections = append(r.result.Sections, s)
	return nil
}
func officeColumn(ref string) (int, int) {
	if len(ref) < 2 || len(ref) > 12 {
		return 0, 0
	}
	col, i := 0, 0
	for i < len(ref) && ref[i] >= 'A' && ref[i] <= 'Z' {
		col = col*26 + int(ref[i]-'A'+1)
		i++
		if col > 16384 {
			return 0, 0
		}
	}
	if i == 0 {
		return 0, 0
	}
	row, e := strconv.Atoi(ref[i:])
	if e != nil || row < 1 || row > 1048576 {
		return 0, 0
	}
	return col, row
}
func (r *officeReader) xlsx() error {
	const part = "xl/workbook.xml"
	n, e := r.read(part)
	if e != nil {
		return e
	}
	rels, e := r.relationships(part)
	if e != nil {
		return e
	}
	var ss []string
	// Shared strings are local values, never interpreted as markup or formulas.
	if r.files["xl/sharedStrings.xml"] != nil {
		s, e := r.read("xl/sharedStrings.xml")
		if e != nil {
			return e
		}
		for _, x := range s.direct("si") {
			if len(ss) >= 50000 {
				return ErrLimit
			}
			ss = append(ss, x.texts("t"))
		}
	}
	for _, x := range n.child("sheets").direct("sheet") {
		if len(r.result.Sections) >= 32 || r.remaining == 0 || r.objects >= officeObjectLimit {
			r.result.Limited = true
			break
		}
		target := rels[x.attr("id")]
		if !strings.HasPrefix(target, "xl/worksheets/") || !strings.HasSuffix(target, ".xml") {
			r.result.Limited = true
			continue
		}
		sheet, e := r.read(target)
		if e != nil {
			if errors.Is(e, ErrLimit) && len(r.result.Sections) > 0 {
				r.result.Limited = true
				break
			}
			return e
		}
		s := OfficeSection{Name: r.text(x.attr("name")), Rows: []OfficeRow{}}
		for _, row := range sheet.child("sheetData").direct("row") {
			r.objects++
			if len(s.Rows) >= officeRows || r.remaining == 0 || r.objects >= officeObjectLimit {
				r.result.Limited = true
				break
			}
			rn, _ := strconv.Atoi(row.attr("r"))
			z := OfficeRow{Number: rn, Cells: []OfficeCell{}}
			prev := 0
			for _, cell := range row.direct("c") {
				r.objects++
				if r.objects >= officeObjectLimit {
					r.result.Limited = true
					break
				}
				col, rr := officeColumn(cell.attr("r"))
				if col == 0 {
					col = prev + 1
				}
				prev = col
				if col > officeCols || len(z.Cells) >= officeCols {
					r.result.Limited = true
					continue
				}
				if z.Number == 0 && rr > 0 {
					z.Number = rr
				}
				v := cell.child("v").value()
				switch cell.attr("t") {
				case "s":
					i, e := strconv.Atoi(v)
					if e != nil || i < 0 || i >= len(ss) {
						return ErrFormat
					}
					v = ss[i]
				case "inlineStr":
					v = cell.child("is").texts("t")
				}
				z.Cells = append(z.Cells, OfficeCell{Text: r.text(v), Column: col, Formula: cell.child("f") != nil})
			}
			s.Rows = append(s.Rows, z)
		}
		r.result.Sections = append(r.result.Sections, s)
	}
	return nil
}
func (r *officeReader) pptx() error {
	const part = "ppt/presentation.xml"
	n, e := r.read(part)
	if e != nil {
		return e
	}
	rels, e := r.relationships(part)
	if e != nil {
		return e
	}
	for i, x := range n.child("sldIdLst").direct("sldId") {
		if len(r.result.Sections) >= 100 || r.remaining == 0 || r.objects >= officeObjectLimit {
			r.result.Limited = true
			break
		}
		id := ""
		for _, a := range x.attrs {
			if a.Name.Local == "id" && strings.HasSuffix(a.Name.Space, "/relationships") {
				id = a.Value
			}
		}
		target := rels[id]
		if !strings.HasPrefix(target, "ppt/slides/") || !strings.HasSuffix(target, ".xml") {
			r.result.Limited = true
			continue
		}
		sl, e := r.read(target)
		if e != nil {
			if errors.Is(e, ErrLimit) && len(r.result.Sections) > 0 {
				r.result.Limited = true
				break
			}
			return e
		}
		s := OfficeSection{Name: strconv.Itoa(i + 1)}
		var p []*officeNode
		sl.collect("p", &p)
		for _, v := range p {
			r.objects++
			if len(s.Blocks) >= officeUnits || r.remaining == 0 || r.objects >= officeObjectLimit {
				r.result.Limited = true
				break
			}
			b := r.paragraph(v)
			if len(b.Runs) > 0 {
				s.Blocks = append(s.Blocks, b)
			}
		}
		r.result.Sections = append(r.result.Sections, s)
	}
	return nil
}

// OfficePreview is bounded and returns only data. An invalid or unsupported
// structure leaves the original and the existing extracted-text view intact.
func OfficePreview(ctx context.Context, filename, original string) (OfficeView, error) {
	ext := strings.ToLower(filepath.Ext(original))
	if ext != ".docx" && ext != ".xlsx" && ext != ".pptx" {
		return OfficeView{}, ErrUnsupported
	}
	if e := validateOffice(filename, ext); e != nil {
		return OfficeView{}, e
	}
	z, e := zip.OpenReader(filename)
	if e != nil {
		return OfficeView{}, e
	}
	defer z.Close()
	r := officeReader{ctx: ctx, files: map[string]*zip.File{}, remaining: officeTextLimit, result: OfficeView{Format: ext[1:], Sections: []OfficeSection{}}}
	for _, f := range z.File {
		r.files[f.Name] = f
	}
	switch ext {
	case ".docx":
		e = r.docx()
	case ".xlsx":
		e = r.xlsx()
	case ".pptx":
		e = r.pptx()
	}
	if e != nil {
		return OfficeView{}, e
	}
	if len(r.result.Sections) == 0 {
		return OfficeView{}, ErrFormat
	}
	return r.result, nil
}
