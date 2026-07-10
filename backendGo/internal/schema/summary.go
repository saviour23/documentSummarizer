// Package schema contains the JSON request/response contracts exposed by
// the API. Keeping them in their own package (mirroring the Python
// backend's app/schemas package) keeps handler and service code free of
// wire-format concerns.
package schema

// SummaryResponse is returned by the blocking POST /summarize endpoint.
type SummaryResponse struct {
	Filename string `json:"filename"`
	Style    string `json:"style"`
	Summary  string `json:"summary"`
}

// ErrorResponse is the JSON body written for any handled error, matching
// FastAPI's default {"detail": "..."} shape so the existing Angular
// frontend needs no changes.
type ErrorResponse struct {
	Detail string `json:"detail"`
}

// ChatMessage is one turn of prior conversation history sent by the client
// alongside a /chat-stream request.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
