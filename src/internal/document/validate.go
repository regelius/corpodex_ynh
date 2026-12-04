// Package document performs limited, local file-format checks. It does not
// claim to detect malware or render/execute any untrusted file.
package document

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/mail"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

var ErrFormat = errors.New("format de fichier non pris en charge ou incohérent")

func Validate(filename, original string) error {
	f, e := os.Open(filename)
	if e != nil {
		return e
	}
	defer f.Close()
	b := make([]byte, 1024)
	n, e := io.ReadFull(f, b)
	if e != nil && e != io.ErrUnexpectedEOF && e != io.EOF {
		return e
	}
	b = b[:n]
	ext := strings.ToLower(filepath.Ext(original))
	switch ext {
	case ".pdf":
		if bytes.HasPrefix(b, []byte("%PDF-")) {
			return nil
		}
	case ".png":
		if bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) {
			return nil
		}
	case ".jpg", ".jpeg":
		if bytes.HasPrefix(b, []byte{0xff, 0xd8, 0xff}) {
			return nil
		}
	case ".gif":
		if bytes.HasPrefix(b, []byte("GIF87a")) || bytes.HasPrefix(b, []byte("GIF89a")) {
			return nil
		}
	case ".webp":
		if len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP" {
			return nil
		}
	case ".txt", ".csv":
		if _, e = f.Seek(0, 0); e != nil {
			return e
		}
		data, e := io.ReadAll(io.LimitReader(f, (32<<20)+1))
		if e == nil && len(data) <= 32<<20 && utf8.Valid(data) && !bytes.Contains(data, []byte{0}) {
			return nil
		}
	case ".eml":
		if _, e = f.Seek(0, 0); e != nil {
			return e
		}
		m, e := mail.ReadMessage(io.LimitReader(f, 128<<10))
		if e == nil && (m.Header.Get("From") != "" || m.Header.Get("Subject") != "" || m.Header.Get("Date") != "") {
			return nil
		}
	case ".docx", ".xlsx", ".pptx":
		return validateOffice(filename, ext)
	}
	return ErrFormat
}
func validateOffice(filename, ext string) error {
	z, e := zip.OpenReader(filename)
	if e != nil {
		return ErrFormat
	}
	defer z.Close()
	if len(z.File) > 10000 {
		return ErrFormat
	}
	required := map[string]string{".docx": "word/document.xml", ".xlsx": "xl/workbook.xml", ".pptx": "ppt/presentation.xml"}[ext]
	seen := map[string]bool{}
	var total uint64
	for _, f := range z.File {
		n := f.Name
		clean := strings.TrimSuffix(n, "/")
		if n == "" || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || strings.ContainsAny(n, "\\:\x00") || path.Clean(clean) != clean || strings.Count(clean, "/") > 20 || seen[n] || (!f.Mode().IsRegular() && !f.Mode().IsDir()) || f.Flags&1 != 0 || f.UncompressedSize64 > uint64(256<<20)-total {
			return ErrFormat
		}
		total += f.UncompressedSize64
		seen[n] = true
		if strings.Contains(strings.ToLower(n), "vbaproject") || strings.Contains(strings.ToLower(n), "activex/") {
			return ErrFormat
		}
	}
	if !seen["[Content_Types].xml"] || !seen[required] {
		return ErrFormat
	}
	return nil
}
