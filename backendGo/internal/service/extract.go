package service

import (
	"fmt"
	"strings"
)

// ExtractText pulls plain text out of an uploaded file's contents. PDFs are
// parsed page by page; anything else is treated as UTF-8 plain text,
// matching the Python backend's _extract_text.
func ExtractText(filename string, contents []byte) (string, error) {
	if strings.HasSuffix(strings.ToLower(filename), ".pdf") {
		text, err := extractPDFText(contents)
		if err != nil {
			return "", fmt.Errorf("extract pdf text: %w", err)
		}
		return text, nil
	}
	return string(contents), nil
}
