//go:build !linux || localtest || (!amd64 && !arm64)

package document

import (
	"context"
	"errors"
)

const PDFWorkerArg = "-internal-pdf-worker"
const PDFProbeArg = "-internal-pdf-probe"
const PDFRenderArg = "-internal-pdf-render"

var ErrPDFIsolation = errors.New("isolation PDF indisponible")

func ExtractPDF(context.Context, string, string) (string, bool, error) {
	return "", false, ErrPDFIsolation
}
func ProbePDF(context.Context, string) error { return ErrPDFIsolation }
func RunPDFWorker(string, bool, int) error   { return ErrPDFIsolation }

func RenderPDFPage(context.Context, string, string, int) ([]byte, error) { return nil, ErrPDFIsolation }
