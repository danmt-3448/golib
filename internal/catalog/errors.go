package catalog

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrNoCopies     = errors.New("no copies available")
	ErrLimitReached = errors.New("loan limit reached")
	ErrNotBorrowed  = errors.New("book not borrowed")
)

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Msg
}
