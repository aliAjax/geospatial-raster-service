package errors

import (
	"strings"
	"testing"
)

func TestErrorIncludesRequestID(t *testing.T) {
	e := New(BadRequest, "bad input")
	e.RequestID = "req-123"
	if !strings.Contains(e.Error(), "req-123") {
		t.Fatalf("error message should include request id, got: %s", e.Error())
	}
}
