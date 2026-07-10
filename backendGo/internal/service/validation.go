package service

import (
	"bytes"
	"log"
	"net/http"
	"strings"

	"documentsummarizer/backendgo/internal/apierror"
)

// Validation limits, kept identical to the Python backend's
// app/services/validation.py so both implementations accept/reject the
// same inputs.
const (
	MaxFileBytes = 5 * 1024 * 1024 // 5 MB
	MaxTextChars = 50_000
	MaxPDFPages  = 50
)

// AllowedExtensions is the set of file extensions accepted for upload.
var AllowedExtensions = map[string]bool{".txt": true, ".pdf": true}

// ValidStyles is the set of summary styles the Bedrock service understands.
var ValidStyles = map[string]bool{"brief": true, "bullets": true, "detailed": true}

var pdfMagicBytes = []byte("%PDF")

// Validator performs the upload validation checks previously done by
// ValidationService in the Python backend: extension, size, MIME
// signature, style, PDF page count, and extracted-text length.
type Validator struct{}

// NewValidator constructs a Validator. It holds no state; the constructor
// exists purely for symmetry with other services and future extensibility
// (e.g. injecting configurable limits).
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateExtension rejects any filename whose extension is not in
// AllowedExtensions.
func (v *Validator) ValidateExtension(filename string) error {
	ext := extensionOf(filename)
	if !AllowedExtensions[ext] {
		log.Printf("validation: rejected unsupported extension: %s", filename)
		return apierror.New(http.StatusBadRequest,
			"Unsupported file type. Only .pdf, .txt files are accepted.")
	}
	return nil
}

// ValidateFileSize rejects files larger than MaxFileBytes.
func (v *Validator) ValidateFileSize(filename string, contents []byte) error {
	if len(contents) > MaxFileBytes {
		sizeMB := float64(len(contents)) / (1024 * 1024)
		log.Printf("validation: rejected oversized file: %s (%.1f MB)", filename, sizeMB)
		return apierror.New(http.StatusRequestEntityTooLarge,
			"File too large (%.1f MB). Maximum allowed size is 5 MB.", sizeMB)
	}
	return nil
}

// ValidateMIME checks that files claiming to be PDFs actually start with
// the PDF magic bytes, guarding against extension spoofing.
func (v *Validator) ValidateMIME(filename string, contents []byte) error {
	if strings.HasSuffix(strings.ToLower(filename), ".pdf") && !bytes.HasPrefix(contents, pdfMagicBytes) {
		log.Printf("validation: rejected invalid PDF signature: %s", filename)
		return apierror.New(http.StatusBadRequest, "File does not appear to be a valid PDF.")
	}
	return nil
}

// ValidateStyle rejects any summary style outside ValidStyles.
func (v *Validator) ValidateStyle(style string) error {
	if !ValidStyles[style] {
		log.Printf("validation: rejected invalid style: %q", style)
		return apierror.New(http.StatusBadRequest,
			"Invalid style '%s'. Allowed values: brief, bullets, detailed.", style)
	}
	return nil
}

// ValidatePDFPages rejects PDFs with more than MaxPDFPages pages.
func (v *Validator) ValidatePDFPages(filename string, contents []byte) error {
	pages, err := pdfPageCount(contents)
	if err != nil {
		log.Printf("validation: could not read PDF page count for %s: %v", filename, err)
		return apierror.New(http.StatusBadRequest, "Could not read file. Make sure it is a valid PDF or text file.")
	}
	if pages > MaxPDFPages {
		log.Printf("validation: rejected PDF with %d pages: %s", pages, filename)
		return apierror.New(http.StatusBadRequest,
			"PDF has too many pages (%d). Maximum is %d.", pages, MaxPDFPages)
	}
	return nil
}

// ValidateTextLength rejects extracted text longer than MaxTextChars.
func (v *Validator) ValidateTextLength(filename, text string) error {
	length := len([]rune(text))
	if length > MaxTextChars {
		log.Printf("validation: rejected text exceeding limit: %s (%d chars)", filename, length)
		return apierror.New(http.StatusBadRequest,
			"Document too long (%d chars). Maximum is %d.", length, MaxTextChars)
	}
	return nil
}

// ValidateFile runs every pre-extraction check (extension, size, MIME,
// style, and, for PDFs, page count) in the same order as the Python
// backend's validate_file.
func (v *Validator) ValidateFile(filename string, contents []byte, style string) error {
	if err := v.ValidateExtension(filename); err != nil {
		return err
	}
	if err := v.ValidateFileSize(filename, contents); err != nil {
		return err
	}
	if err := v.ValidateMIME(filename, contents); err != nil {
		return err
	}
	if err := v.ValidateStyle(style); err != nil {
		return err
	}
	if strings.HasSuffix(strings.ToLower(filename), ".pdf") {
		if err := v.ValidatePDFPages(filename, contents); err != nil {
			return err
		}
	}
	return nil
}

// extensionOf returns the lower-cased extension of filename, including the
// leading dot, or "" if it has none.
func extensionOf(filename string) string {
	idx := strings.LastIndex(filename, ".")
	if idx == -1 {
		return ""
	}
	return strings.ToLower(filename[idx:])
}
