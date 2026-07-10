package api

import (
	"log"
	"net/http"

	"documentsummarizer/backendgo/internal/schema"
)

// Summarize handles POST /summarize: a blocking request that returns the
// full summary as JSON once generation completes.
func (h *Handler) Summarize(w http.ResponseWriter, r *http.Request) {
	upload, err := readUploadedFile(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	style := formValue(r, "style", "brief")
	log.Printf("api: POST /summarize filename=%s style=%s", upload.filename, style)

	text, err := h.prepare(upload.filename, upload.contents, style)
	if err != nil {
		writeError(w, err)
		return
	}

	summary, err := h.bedrock.GetSummary(r.Context(), text, style)
	if err != nil {
		writeError(w, err)
		return
	}

	log.Printf("api: completed /summarize filename=%s summary_length=%d", upload.filename, len(summary))
	writeJSON(w, http.StatusOK, schema.SummaryResponse{
		Filename: upload.filename,
		Style:    style,
		Summary:  summary,
	})
}

// SummarizeStream handles POST /summarize-stream: same inputs as
// Summarize, but the response is a Server-Sent Events stream of summary
// text chunks as they're generated.
func (h *Handler) SummarizeStream(w http.ResponseWriter, r *http.Request) {
	upload, err := readUploadedFile(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	style := formValue(r, "style", "brief")
	log.Printf("api: POST /summarize-stream filename=%s style=%s", upload.filename, style)

	text, err := h.prepare(upload.filename, upload.contents, style)
	if err != nil {
		writeError(w, err)
		return
	}

	flusher, ok := prepareSSE(w)
	if !ok {
		writeError(w, errStreamingUnsupported)
		return
	}
	pipeSSE(w, flusher, h.bedrock.StreamSummary(r.Context(), text, style))
}
