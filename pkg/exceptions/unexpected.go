package exceptions

import "fmt"

type SystemError struct {
	originalError error
}

func (e *SystemError) Error() string {
	return fmt.Sprintf("system error: %v", e.originalError)
}

func (e *SystemError) OriginalError() error {
	return e.originalError
}

func NewSystemError(originalError error) *SystemError {
	return &SystemError{originalError: originalError}
}

type InvalidCondition struct {
	originalError error
}

func (e *InvalidCondition) Error() string {
	return fmt.Sprintf("invalid condition: %v", e.originalError)
}

func (e *InvalidCondition) OriginalError() error {
	return e.originalError
}

func NewInvalidCondition(originalError error) *InvalidCondition {
	return &InvalidCondition{originalError: originalError}
}
