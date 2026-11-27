// Package apperr defines sentinel errors and structured error wrappers
package apperr

import (
	"errors"
	"strings"
)

var (
	// ErrInvalidArgument reports invalid command arguments
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrInput reports an input path that cannot be read
	ErrInput = errors.New("input error")
	// ErrUnsupportedFormat reports an unsupported input format
	ErrUnsupportedFormat = errors.New("unsupported format")
	// ErrDecode reports an image decode failure
	ErrDecode = errors.New("decode failed")
	// ErrEncode reports an image encode failure
	ErrEncode = errors.New("encode failed")
	// ErrOutput reports an output path that cannot be written
	ErrOutput = errors.New("output error")
	// ErrWalk reports a directory traversal failure
	ErrWalk = errors.New("walk failed")
	// ErrConversionFailed reports that one or more files failed to convert
	ErrConversionFailed = errors.New("conversion failed")
)

// Error carries a sentinel error with structured context
type Error struct {
	sentinel   error
	cause      error
	context    string
	resourceID string
}

// Error returns a short stable message without punctuation
func (e *Error) Error() string {
	parts := make([]string, 0, 3)
	if e.context != "" {
		parts = append(parts, e.context)
	}
	if e.sentinel != nil {
		parts = append(parts, e.sentinel.Error())
	} else if e.cause != nil {
		parts = append(parts, e.cause.Error())
	}
	if e.resourceID != "" {
		parts = append(parts, e.resourceID)
	}
	return strings.Join(parts, " ")
}

// Unwrap returns the sentinel error and the underlying cause
func (e *Error) Unwrap() []error {
	errs := make([]error, 0, 2)
	if e.sentinel != nil {
		errs = append(errs, e.sentinel)
	}
	if e.cause != nil {
		errs = append(errs, e.cause)
	}
	return errs
}

// Context returns the contextual message attached to the error
func (e *Error) Context() string {
	return e.context
}

// ResourceID returns the resource identifier attached to the error
func (e *Error) ResourceID() string {
	return e.resourceID
}

// Wrap attaches a sentinel error to an underlying cause
func Wrap(sentinel, cause error) error {
	if sentinel == nil && cause == nil {
		return nil
	}
	return &Error{sentinel: sentinel, cause: cause}
}

// WithContext adds a contextual message to an error
func WithContext(err error, message string) error {
	if err == nil {
		return nil
	}
	if wrapped, ok := err.(*Error); ok {
		wrapped.context = message
		return wrapped
	}
	return &Error{sentinel: err, context: message}
}

// WithResourceID adds a resource identifier to an error
func WithResourceID(err error, resourceID string) error {
	if err == nil {
		return nil
	}
	if wrapped, ok := err.(*Error); ok {
		wrapped.resourceID = resourceID
		return wrapped
	}
	return &Error{sentinel: err, resourceID: resourceID}
}
