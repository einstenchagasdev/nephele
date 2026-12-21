// Package diag defines Nephele's pure 0-I/O diagnostic model and 0/1/2 exit triad.
package diag

import (
	"errors"
	"fmt"
)

// Kind distinguishes unexpected runtime failures (exit 1) from deterministic
// contract or security-invariant violations (exit 2).
type Kind string

const (
	KindRuntime  Kind = "runtime"
	KindContract Kind = "contract"
)

const (
	ExitOK       = 0
	ExitRuntime  = 1
	ExitContract = 2
)

// Error is a structured, machine-readable diagnostic returned across all internal layers.
type Error struct {
	Code    string `json:"code"`
	Kind    Kind   `json:"kind"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("%s (%s): %s", e.Code, e.Kind, e.Message)
}

// Contract constructs a deterministic exit-2 contract/policy violation.
func Contract(code, message string) *Error {
	return &Error{
		Code:    code,
		Kind:    KindContract,
		Message: message,
	}
}

// Runtime constructs an unexpected exit-1 runtime/OS failure.
func Runtime(code, message string) *Error {
	return &Error{
		Code:    code,
		Kind:    KindRuntime,
		Message: message,
	}
}

// ExitCode maps any error deterministically onto the 0 / 1 / 2 exit triad.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	var de *Error
	if errors.As(err, &de) && de.Kind == KindContract {
		return ExitContract
	}
	return ExitRuntime
}
