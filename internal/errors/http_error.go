package errors

import "fmt"

// HTTPError represents an error with an associated HTTP status code
type HTTPError struct {
	StatusCode int
	Message    string
	Err        error
}

// Error implements the error interface
func (e *HTTPError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.StatusCode, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.StatusCode, e.Message)
}

// Unwrap returns the underlying error
func (e *HTTPError) Unwrap() error {
	return e.Err
}

// NewHTTPError creates a new HTTPError
func NewHTTPError(statusCode int, message string, err error) *HTTPError {
	return &HTTPError{
		StatusCode: statusCode,
		Message:    message,
		Err:        err,
	}
}

// NotFound creates a 404 error
func NotFound(message string) *HTTPError {
	return &HTTPError{
		StatusCode: 404,
		Message:    message,
		Err:        nil,
	}
}

// InternalServerError creates a 500 error
func InternalServerError(message string, err error) *HTTPError {
	return &HTTPError{
		StatusCode: 500,
		Message:    message,
		Err:        err,
	}
}

// BadRequest creates a 400 error
func BadRequest(message string) *HTTPError {
	return &HTTPError{
		StatusCode: 400,
		Message:    message,
		Err:        nil,
	}
}

// TooManyRequests creates a 429 error
func TooManyRequests(message string) *HTTPError {
	return &HTTPError{
		StatusCode: 429,
		Message:    message,
		Err:        nil,
	}
}
