package domain

import "fmt"

// ============ Error Types ============
// Custom error types for different error scenarios
// Allow handlers to discriminate and respond appropriately

// ValidationError = Business rule violation (400)
// Example: quantity <= 0, empty items
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewValidationError(format string, args ...interface{}) *ValidationError {
	return &ValidationError{
		Message: fmt.Sprintf(format, args...),
	}
}

// NotFoundError = Resource not found (404)
// Example: coffee ID ไม่มี, order ไม่มี
type NotFoundError struct {
	Message string
	Resource string // "coffee", "order"
}

func (e *NotFoundError) Error() string {
	return e.Message
}

func NewNotFoundError(resource, id string) *NotFoundError {
	return &NotFoundError{
		Message: fmt.Sprintf("%s not found with ID: %s", resource, id),
		Resource: resource,
	}
}

// DatabaseError = Database operation failed (500)
// Example: connection error, query error
type DatabaseError struct {
	Message string
	Err     error // underlying error
}

func (e *DatabaseError) Error() string {
	return e.Message
}

func NewDatabaseError(format string, err error) *DatabaseError {
	return &DatabaseError{
		Message: fmt.Sprintf(format, err),
		Err:     err,
	}
}

// ConflictError = Resource already exists (409)
// Example: order ID ซ้ำ
type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string {
	return e.Message
}

func NewConflictError(format string, args ...interface{}) *ConflictError {
	return &ConflictError{
		Message: fmt.Sprintf(format, args...),
	}
}
