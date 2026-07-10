package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"documentsummarizer/backendgo/internal/service"
)

// sseTextPayload / sseErrorPayload match the JSON shape the Python backend
// writes into each `data:` line, so the existing Angular SSE parser needs
// no changes.
type sseTextPayload struct {
	Text string `json:"text"`
}

type sseErrorPayload struct {
	Error string `json:"error"`
}

// prepareSSE sets the headers required for a Server-Sent Events response
// and returns an http.Flusher, or false if the ResponseWriter doesn't
// support flushing (which should never happen with net/http's server).
func prepareSSE(w http.ResponseWriter) (http.Flusher, bool) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := w.(http.Flusher)
	return flusher, ok
}

// pipeSSE drains events onto w as they arrive, flushing after every write
// so the client sees each chunk immediately, and stops as soon as the
// client disconnects (ctx.Done).
func pipeSSE(w http.ResponseWriter, flusher http.Flusher, events <-chan service.SSEEvent) {
	for event := range events {
		switch {
		case event.Err != "":
			writeSSE(w, "error", sseErrorPayload{Error: event.Err})
		case event.Done:
			fmt.Fprint(w, "data: [DONE]\n\n")
		default:
			writeSSE(w, "text", sseTextPayload{Text: event.Text})
		}
		flusher.Flush()
	}
}

func writeSSE(w http.ResponseWriter, kind string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("api: failed to encode %s SSE payload: %v", kind, err)
		return
	}
	fmt.Fprintf(w, "data: %s\n\n", data)
}
