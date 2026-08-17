package storex

import (
	"errors"
	"testing"
)

func TestErrorsIs(t *testing.T) {
	err := Get(false)
	if !errors.Is(err, ErrMissing) {
		t.Fatalf("%v", err)
	}
}
