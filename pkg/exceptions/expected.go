package exceptions

import "fmt"

type NoValueError struct {
	ErrorMsg string
}

func (e *NoValueError) Error() string {
	return fmt.Sprintf("value does not exists: %v", e.ErrorMsg)
}

func (e *NoValueError) OriginalError() error {
	return nil
}

func NewNoValueError(errorMsg string) *NoValueError {
	return &NoValueError{ErrorMsg: errorMsg}
}

type NoAccessError struct {
	ClientId      int64
	originalError error
}

func (e *NoAccessError) Error() string {
	return fmt.Sprintf("client %v does not have access", e.ClientId)
}

func (e *NoAccessError) OriginalError() error {
	return e.originalError
}

func NewNoAccessError(clientId int64, originalError error) *NoAccessError {
	return &NoAccessError{clientId, originalError}
}

type ValueCollision struct {
}

func (e *ValueCollision) Error() string {
	return "value already exists"
}

func (e *ValueCollision) OriginalError() error {
	return e
}

func NewValueCollision() *ValueCollision {
	return &ValueCollision{}
}
