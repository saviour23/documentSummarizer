package service

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

// pdfPageCount returns the number of pages in a PDF without extracting any
// text, used by validation to reject documents that are too long before
// paying the cost of full extraction.
func pdfPageCount(contents []byte) (int, error) {
	r, err := pdf.NewReader(bytes.NewReader(contents), int64(len(contents)))
	if err != nil {
		return 0, fmt.Errorf("parse pdf: %w", err)
	}
	return r.NumPage(), nil
}

// extractPDFText concatenates the plain text of every page in a PDF,
// mirroring the Python backend's use of pypdf's page.extract_text().
func extractPDFText(contents []byte) (string, error) {
	r, err := pdf.NewReader(bytes.NewReader(contents), int64(len(contents)))
	if err != nil {
		return "", fmt.Errorf("parse pdf: %w", err)
	}

	var sb strings.Builder
	total := r.NumPage()
	for i := 1; i <= total; i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			// A single unreadable page shouldn't fail the whole document;
			// skip it and keep extracting the rest, same tolerance pypdf
			// gives us via `extract_text() or ""`.
			continue
		}
		sb.WriteString(text)
		sb.WriteString("\n")
	}
	return sb.String(), nil
}
