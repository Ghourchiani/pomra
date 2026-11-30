// Package safe — panic containment for Pomra core paths.
// Recovered panics never re-raise; callers map them to exit 1 or INCONCLUSIVE.
package safe

import (
	"fmt"
	"runtime/debug"
)

// PanicError is a recovered panic (message + optional stack for stderr).
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("panic: %v", e.Value)
}

// Do runs fn; on panic returns *PanicError (never re-panics).
func Do(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &PanicError{Value: r, Stack: debug.Stack()}
		}
	}()
	fn()
	return nil
}

// Call runs fn and returns its result; on panic returns zero T and *PanicError.
func Call[T any](fn func() T) (out T, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &PanicError{Value: r, Stack: debug.Stack()}
		}
	}()
	return fn(), nil
}
