package errs

import (
	"errors"
	"fmt"
	"testing"
)

func TestUserMessageInvalidInput(t *testing.T) {
	err := fmt.Errorf("%w: file must be 10 MB or smaller", ErrInvalidInput)
	if got := UserMessage(err); got != "file must be 10 MB or smaller" {
		t.Fatalf("got %q", got)
	}
}

func TestUserMessageInternalTag(t *testing.T) {
	err := errors.New("no such module: fts5")
	if got := UserMessage(err); got != "Something went wrong. Please try again." {
		t.Fatalf("got %q", got)
	}
}