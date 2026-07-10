// Package api implements the HTTP handlers exposed by the Document
// Summarizer service: health, /summarize, /summarize-stream and
// /chat-stream. Handlers are responsible only for request parsing and
// response writing; all business logic lives in the service package.
package api

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"documentsummarizer/backendgo/internal/apierror"
	"documentsummarizer/backendgo/internal/service"
)

// maxUploadBytes bounds the total size of a multipart request body the
// server will read into memory, a little above service.MaxFileBytes to
// leave room for multipart boundaries and form fields. This protects the
// server from unbounded memory use while parsing; the precise 5 MB file
// size rule is still enforced by Validator.ValidateFileSize.
const maxUploadBytes = service.MaxFileBytes + 1<<20 // file cap + 1 MiB headroom

// Handler holds the dependencies shared by every route.
type Handler struct {
	validator *service.Validator
	bedrock   *service.BedrockClient
}

// NewHandler wires a Handler with its dependencies.
func NewHandler(validator *service.Validator, bedrock *service.BedrockClient) *Handler {
	return &Handler{validator: validator, bedrock: bedrock}
}

// uploadedFile is the parsed multipart file field common to every route.
type uploadedFile struct {
	filename string
	contents []byte
}

// readUploadedFile extracts the "file" multipart field from the request,
// enforcing maxUploadBytes on the body before parsing so a malicious
// Content-Length can't force the server to buffer an unbounded amount of
// data.
func readUploadedFile(w http.ResponseWriter, r *http.Request) (uploadedFile, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)

	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		return uploadedFile{}, tooLargeOr(err, http.StatusBadRequest, "Could not parse upload: %v", err)
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		return uploadedFile{}, apierror.New(http.StatusBadRequest, "Missing required file field 'file'.")
	}
	defer file.Close()

	contents, err := io.ReadAll(file)
	if err != nil {
		return uploadedFile{}, tooLargeOr(err, http.StatusBadRequest, "Could not read uploaded file.")
	}

	return uploadedFile{filename: header.Filename, contents: contents}, nil
}

// tooLargeOr translates a body-size overflow from http.MaxBytesReader into
// the same 413 response Validator.ValidateFileSize would give, since a
// request that trips the transport-level cap would otherwise never reach
// that check. Any other error is wrapped with the provided status/format
// instead.
func tooLargeOr(err error, status int, format string, args ...any) error {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return apierror.New(http.StatusRequestEntityTooLarge, "File too large. Maximum allowed size is 5 MB.")
	}
	return apierror.New(status, format, args...)
}

// formValue returns the trimmed form field, or fallback if it was absent.
func formValue(r *http.Request, key, fallback string) string {
	if v := r.FormValue(key); v != "" {
		return v
	}
	return fallback
}

// prepare runs the shared validate-then-extract pipeline used by every
// route: validate the raw upload, extract its text, and validate the
// extracted text's length. It mirrors the Python backend's _prepare.
func (h *Handler) prepare(filename string, contents []byte, style string) (string, error) {
	if err := h.validator.ValidateFile(filename, contents, style); err != nil {
		return "", err
	}

	text, err := service.ExtractText(filename, contents)
	if err != nil {
		log.Printf("api: text extraction failed for %s: %v", filename, err)
		return "", apierror.New(http.StatusBadRequest, "Could not read file. Make sure it is a valid PDF or text file.")
	}
	if strings.TrimSpace(text) == "" {
		return "", apierror.New(http.StatusBadRequest, "File is empty or contains no extractable text.")
	}

	if err := h.validator.ValidateTextLength(filename, text); err != nil {
		return "", err
	}
	return text, nil
}
