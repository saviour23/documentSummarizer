package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"documentsummarizer/backendgo/internal/apierror"
	"documentsummarizer/backendgo/internal/schema"
)

// errStreamingUnsupported is returned if the ResponseWriter doesn't
// implement http.Flusher, which would prevent incremental SSE delivery.
// This should never happen with net/http's built-in server.
var errStreamingUnsupported = apierror.New(http.StatusInternalServerError, "Streaming is not supported by this server.")

// writeJSON marshals v as JSON and writes it with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("api: failed to encode response: %v", err)
	}
}

// writeError translates err into an HTTP response. *apierror.Error values
// carry their own status and a message that is safe to show the client;
// anything else is logged server-side and reported as a generic 500, so
// internal details never leak to the client (matching the Python
// backend's behavior of logging exceptions but returning generic errors).
func writeError(w http.ResponseWriter, err error) {
	var apiErr *apierror.Error
	if errors.As(err, &apiErr) {
		writeJSON(w, apiErr.Status, schema.ErrorResponse{Detail: apiErr.Message})
		return
	}
	log.Printf("api: unhandled error: %v", err)
	writeJSON(w, http.StatusInternalServerError, schema.ErrorResponse{Detail: "Internal server error."})
}
