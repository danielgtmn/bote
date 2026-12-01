package bote

import (
	"context"
	"errors"
)

// permanentError marks an error that trying again will not fix.
type permanentError struct{ err error }

func (e *permanentError) Error() string { return e.err.Error() }
func (e *permanentError) Unwrap() error { return e.err }

// Permanent marks err as one that trying again will not fix, e.g. a
// mailbox the server says does not exist. The Outbox gives up on such a
// message at once instead of retrying it. Permanent(nil) is nil.
func Permanent(err error) error {
	if err == nil || IsPermanent(err) {
		return err
	}
	return &permanentError{err}
}

// IsPermanent tells whether err, or an error it wraps, was marked with
// Permanent. Errors from a canceled or expired context are never
// permanent: the message may well go out on the next try.
func IsPermanent(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var p *permanentError
	return errors.As(err, &p)
}
