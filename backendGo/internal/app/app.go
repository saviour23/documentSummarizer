// Package app assembles the HTTP server: it wires routes to handlers and
// applies cross-cutting middleware (CORS, request logging), playing the
// same role as the Python backend's create_app().
package app

import (
	"log"
	"net/http"
	"slices"
	"time"

	"documentsummarizer/backendgo/internal/api"
	"documentsummarizer/backendgo/internal/config"
)

// NewRouter builds the complete HTTP handler for the API, including
// middleware.
func NewRouter(h *api.Handler, cfg config.Settings) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /summarize", h.Summarize)
	mux.HandleFunc("POST /summarize-stream", h.SummarizeStream)
	mux.HandleFunc("POST /chat-stream", h.ChatStream)

	return withLogging(withCORS(mux, cfg.AllowedOrigins))
}

// withCORS mirrors FastAPI's CORSMiddleware(allow_origins=..., allow_methods=["*"],
// allow_headers=["*"]): any of the configured origins may call any method
// with any headers, and preflight OPTIONS requests are answered directly.
func withCORS(next http.Handler, allowedOrigins []string) http.Handler {
	allowAll := slices.Contains(allowedOrigins, "*")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (allowAll || slices.Contains(allowedOrigins, origin)) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "*")
			if reqHeaders := r.Header.Get("Access-Control-Request-Headers"); reqHeaders != "" {
				w.Header().Set("Access-Control-Allow-Headers", reqHeaders)
			}
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// withLogging logs method, path, status, and latency for every request.
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start))
	})
}

// statusWriter captures the status code passed to WriteHeader so it can be
// logged after the handler completes.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Flush lets statusWriter pass through http.Flusher so SSE handlers can
// still stream through the logging middleware.
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
