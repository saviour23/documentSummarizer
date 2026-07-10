package api

import (
	"encoding/json"
	"log"
	"net/http"

	"documentsummarizer/backendgo/internal/apierror"
	"documentsummarizer/backendgo/internal/schema"
)

// ChatStream handles POST /chat-stream: given a document and a question,
// streams back an answer grounded in that document, taking prior
// conversation turns into account.
func (h *Handler) ChatStream(w http.ResponseWriter, r *http.Request) {
	upload, err := readUploadedFile(w, r)
	if err != nil {
		writeError(w, err)
		return
	}

	question := r.FormValue("question")
	if question == "" {
		writeError(w, apierror.New(http.StatusBadRequest, "Missing required field 'question'."))
		return
	}
	log.Printf("api: POST /chat-stream filename=%s question_length=%d", upload.filename, len(question))

	// The style used for validation/extraction doesn't affect chat
	// generation, so it's fixed at "brief" here, matching the Python
	// backend's _prepare(..., "brief") call for this route.
	text, err := h.prepare(upload.filename, upload.contents, "brief")
	if err != nil {
		writeError(w, err)
		return
	}

	history := parseHistory(formValue(r, "history", "[]"))

	flusher, ok := prepareSSE(w)
	if !ok {
		writeError(w, errStreamingUnsupported)
		return
	}
	pipeSSE(w, flusher, h.bedrock.StreamChat(r.Context(), text, question, history))
}

// parseHistory decodes the client-supplied JSON conversation history,
// silently falling back to an empty history on malformed input -- the
// same tolerance the Python backend gives via its try/except
// json.JSONDecodeError.
func parseHistory(raw string) []schema.ChatMessage {
	var history []schema.ChatMessage
	if err := json.Unmarshal([]byte(raw), &history); err != nil {
		return nil
	}
	return history
}
