// Package apierror defines a typed error that carries an HTTP status code,
// playing the same role as FastAPI's HTTPException in the Python backend:
// service and validation code raises one of these, and the HTTP layer is
// the only place that translates it into a response.
package apierror

import "fmt"

// Error is an error with an associated HTTP status code and a message that
// is safe to return to the client.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%d: %s", e.Status, e.Message)
}

// New creates an *Error with the given status and formatted message.
func New(status int, format string, args ...any) *Error {
	return &Error{Status: status, Message: fmt.Sprintf(format, args...)}
}
