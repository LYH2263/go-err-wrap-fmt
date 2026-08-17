package storex

import (
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")

func Get(ok bool) error {
	if !ok {
		// BUG: not %w
		return fmt.Errorf("get: %v", ErrMissing)
	}
	return nil
}
