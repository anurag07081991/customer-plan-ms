package errors

import "fmt"

// Custom error types for reliable handling

// BusinessError represents an error based on invalid business state or rules.
// Example: Attempting to activate an inactive plan.
type BusinessError struct {
	Message string
	Err     error // Optional original error
}

func (e *BusinessError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("Business Error: %s (wrapped: %v)", e.Message, e.Err)
	}
	return fmt.Sprintf("Business Error: %s", e.Message)
}

func NewBusinessError(message string) *BusinessError {
	return &BusinessError{Message: message}
}

// NotFoundError represents an error where a resource (Plan, Subscription) could not be found.
type NotFoundError struct {
	Message string
	Err     error
}

func (e *NotFoundError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("Not Found: %s (wrapped: %v)", e.Message, e.Err)
	}
	return fmt.Sprintf("Not Found: %s", e.Message)
}

func NewNotFoundError(message string) *NotFoundError {
	return &NotFoundError{Message: message}
}

// Utility function to wrap an existing error with context (e.g., from DB)
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	// Check if it's already a recognized error type (e.g., NotFound)
	if _, ok := err.(*NotFoundError); ok {
		return err // Keep the specific error type
	}

	// Default wrapping for internal errors
	return fmt.Errorf("%s: %w", message, err)
}
