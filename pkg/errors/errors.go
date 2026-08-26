package errors

import "fmt"

type Code string

const (
	BadRequest  Code = "BAD_REQUEST"
	NotFound    Code = "NOT_FOUND"
	Conflict    Code = "CONFLICT"
	Internal    Code = "INTERNAL"
	Unavailable Code = "UNAVAILABLE"
)

type Error struct {
	Code      Code
	Message   string
	RequestID string
}

func (e *Error) Error() string {
	msg := fmt.Sprintf("%s: %s", e.Code, e.Message)
	if e.RequestID != "" {
		return fmt.Sprintf("%s [request_id=%s]", msg, e.RequestID)
	}
	return msg
}
func New(c Code, m string) *Error { return &Error{Code: c, Message: m} }
