package document

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits apply to decompressed data and extracted text. No external resource,
// HTML execution, macro, external entity, attachment or network access.
const TextLimit = 128 << 10
const partLimit = 4 << 20

var ErrUnsupported = errors.New("extraction non disponible pour ce format")
var ErrLimit = errors.New("limite d'extraction atteinte")

type accumulator struct {
	b         strings.Builder
	truncated bool
}

func (a *accumulator) add(s string) {
	if a.b.Len() >= TextLimit {
		a.truncated = true
		return
	}
	for _, r := range strings.ToValidUTF8(s, "\uFFFD") {
		if unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r' {
			continue
		}
		if a.b.Len()+utf8.RuneLen(r) > TextLimit {
			a.truncated = true
			return
		}
		a.b.WriteRune(r)
	}
}
func (a *accumulator) text() string { return strings.TrimSpace(a.b.String()) }
func bounded(r io.Reader, n int64) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, n+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) > n {
		return nil, ErrLimit
	}
	return b, nil
}
func latin(b []byte) string {
	var s strings.Builder
	for _, v := range b {
		s.WriteRune(rune(v))
	}
	return s.String()
}
func charsetText(b []byte, cs string) (string, error) {
	switch strings.ToLower(cs) {
	case "", "utf-8", "us-ascii", "ascii":
		if !utf8.Valid(b) {
			return "", errors.New("encodage invalide")
		}
		return string(b), nil
	case "iso-8859-1", "latin1", "latin-1":
		return latin(b), nil
	default:
		return "", ErrUnsupported
	}
}
func xmlText(f *zip.File, a *accumulator, typ string) error {
	if f.UncompressedSize64 > partLimit {
		return ErrLimit
	}
	r, e := f.Open()
	if e != nil {
		return e
	}
	defer r.Close()
	b, e := bounded(r, partLimit)
	if e != nil {
		return e
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	dec.Strict = true
	depth := 0
	textDepth := 0
	for {
		v, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		switch x := v.(type) {
		case xml.Directive:
			return errors.New("directive XML non autorisée")
		case xml.StartElement:
			depth++
			if depth > 128 {
				return ErrLimit
			}
			local := x.Name.Local
			if local == "t" || (typ == "xlsx" && local == "v") {
				textDepth = depth
			}
		case xml.CharData:
			if textDepth != 0 {
				a.add(string(x))
			}
		case xml.EndElement:
			if textDepth == depth {
				textDepth = 0
			}
			depth--
			if x.Name.Local == "p" || x.Name.Local == "tr" || x.Name.Local == "row" || x.Name.Local == "si" || x.Name.Local == "c" {
				a.add("\n")
			}
		}
		if a.truncated {
			return nil
		}
	}
	return nil
}
func extractOffice(filename, ext string, a *accumulator) error {
	if e := validateOffice(filename, ext); e != nil {
		return e
	}
	z, e := zip.OpenReader(filename)
	if e != nil {
		return e
	}
	defer z.Close()
	n := 0
	var total uint64
	for _, f := range z.File {
		p := f.Name
		use := ext == ".docx" && p == "word/document.xml" || ext == ".pptx" && strings.HasPrefix(p, "ppt/slides/slide") && strings.HasSuffix(p, ".xml") && !strings.Contains(strings.TrimPrefix(p, "ppt/slides/"), "/") || ext == ".xlsx" && (p == "xl/sharedStrings.xml" || strings.HasPrefix(p, "xl/worksheets/sheet") && strings.HasSuffix(p, ".xml") && !strings.Contains(strings.TrimPrefix(p, "xl/worksheets/"), "/"))
		if !use {
			continue
		}
		n++
		if n > 128 || f.UncompressedSize64 > uint64(16<<20)-total {
			return ErrLimit
		}
		total += f.UncompressedSize64
		if ext != ".docx" {
			a.add("\n" + p + "\n")
		}
		if e = xmlText(f, a, strings.TrimPrefix(ext, ".")); e != nil {
			return e
		}
		if a.truncated {
			break
		}
	}
	if n == 0 {
		return ErrUnsupported
	}
	return nil
}
func decodedBody(r io.Reader, transfer string) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(transfer)) {
	case "", "7bit", "8bit", "binary":
		return r, nil
	case "base64":
		return base64.NewDecoder(base64.StdEncoding, r), nil
	case "quoted-printable":
		return quotedprintable.NewReader(r), nil
	default:
		return nil, ErrUnsupported
	}
}
func mailPart(h mail.Header, r io.Reader, a *accumulator, depth int, parts *int) error {
	*parts++
	if depth > 8 || *parts > 128 {
		return ErrLimit
	}
	if strings.Contains(strings.ToLower(h.Get("Content-Disposition")), "attachment") {
		return nil
	}
	ct := h.Get("Content-Type")
	if ct == "" {
		ct = "text/plain"
	}
	typ, params, e := mime.ParseMediaType(ct)
	if e != nil {
		return e
	}
	if strings.HasPrefix(typ, "multipart/") {
		if params["boundary"] == "" {
			return ErrFormat
		}
		mr := multipart.NewReader(r, params["boundary"])
		for {
			p, e := mr.NextRawPart()
			if e == io.EOF {
				break
			}
			if e != nil {
				return e
			}
			e = mailPart(mail.Header(p.Header), p, a, depth+1, parts)
			p.Close()
			if e != nil {
				return e
			}
			if a.truncated {
				return nil
			}
		}
		return nil
	}
	if typ != "text/plain" {
		return nil
	}
	if params["name"] != "" {
		return nil
	}
	r, e = decodedBody(r, h.Get("Content-Transfer-Encoding"))
	if e != nil {
		return e
	}
	b, e := bounded(r, partLimit)
	if e != nil {
		return e
	}
	v, e := charsetText(b, params["charset"])
	if e != nil {
		return e
	}
	a.add(v)
	a.add("\n")
	return nil
}
func extractMail(filename string, a *accumulator) error {
	f, e := os.Open(filename)
	if e != nil {
		return e
	}
	defer f.Close()
	b, e := bounded(f, 8<<20)
	if e != nil {
		return e
	}
	m, e := mail.ReadMessage(bytes.NewReader(b))
	if e != nil {
		return e
	}
	dec := mime.WordDecoder{CharsetReader: func(cs string, r io.Reader) (io.Reader, error) {
		b, e := bounded(r, partLimit)
		if e != nil {
			return nil, e
		}
		s, e := charsetText(b, cs)
		return strings.NewReader(s), e
	}}
	for _, k := range []string{"From", "To", "Date", "Subject"} {
		v := m.Header.Get(k)
		if v == "" {
			continue
		}
		if d, e := dec.DecodeHeader(v); e == nil {
			v = d
		}
		a.add(k + ": " + v + "\n")
	}
	a.add("\n")
	parts := 0
	return mailPart(m.Header, m.Body, a, 0, &parts)
}

// Extract returns safe plain text, never an HTML fragment. PDF is handled by
// an optional isolated process elsewhere; this parser never opens a PDF.
func Extract(filename, original string) (text string, truncated bool, err error) {
	a := &accumulator{}
	ext := strings.ToLower(filepath.Ext(original))
	switch ext {
	case ".txt", ".csv":
		f, e := os.Open(filename)
		if e != nil {
			return "", false, e
		}
		defer f.Close()
		b, e := bounded(f, 32<<20)
		if e != nil {
			return "", false, e
		}
		v, e := charsetText(b, "utf-8")
		if e != nil {
			return "", false, e
		}
		a.add(v)
	case ".eml":
		err = extractMail(filename, a)
	case ".docx", ".xlsx", ".pptx":
		err = extractOffice(filename, ext, a)
	default:
		return "", false, ErrUnsupported
	}
	if err != nil {
		return "", false, err
	}
	return a.text(), a.truncated, nil
}
