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

func (e *Error) Error() string    { return fmt.Sprintf("%s: %s", e.Code, e.Message) }
func New(c Code, m string) *Error { return &Error{Code: c, Message: m} }
