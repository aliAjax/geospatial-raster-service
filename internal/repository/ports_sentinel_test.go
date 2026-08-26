package repository

import "testing"

func TestErrJobNotFoundExists(t *testing.T) {
	if ErrJobNotFound.Error() != "job not found" {
		t.Fatalf("unexpected sentinel: %s", ErrJobNotFound.Error())
	}
}
