// Package apperrors defines structured error types for the order service.
// Every error carries an HTTP status code and a client-safe message.
//
// Spring Boot equivalent:
//
//	Custom exception classes with @ResponseStatus
//
//	@ResponseStatus(HttpStatus.NOT_FOUND)
//	public class OrderNotFoundException extends RuntimeException { ... }
//
//	@ControllerAdvice
//	public class GlobalExceptionHandler {
//	    @ExceptionHandler(OrderNotFoundException.class)
//	    public ResponseEntity<?> handleNotFound(...) { ... }
//	}
//
// In Go there are no annotations or exception handlers.
// Errors are values — you return them, check them, and handle them manually.
package apperrors

import "net/http"

// AppError is a structured error that carries:
//   - Code:    the HTTP status code to send back to the client
//   - Message: a safe message the client can read (never expose internal details)
//
// Spring Boot equivalent:
//
//	A base exception class that all your custom exceptions extend.
type AppError struct {
	Code    int    // HTTP status code: 400, 404, 500, etc.
	Message string // safe to send to client
}

// Error() makes AppError satisfy Go's built-in error interface.
//
// In Go, the "error" type is just an interface:
//
//	type error interface {
//	    Error() string
//	}
//
// Any struct that has an Error() string method IS an error.
// No "implements" keyword needed — Go uses implicit interface satisfaction.
//
// Spring Boot equivalent:
//
//	Extending RuntimeException makes your class throwable.
//	In Go, implementing Error() makes your struct returnable as an error.
func (e *AppError) Error() string {
	return e.Message
}

// NotFound creates a 404 error.
//
// Spring Boot equivalent:
//
//	throw new EntityNotFoundException("Order not found");
//	with @ResponseStatus(HttpStatus.NOT_FOUND) on the exception class.
func NotFound(message string) *AppError {
	return &AppError{Code: http.StatusNotFound, Message: message}
}

// BadRequest creates a 400 error.
//
// Spring Boot equivalent:
//
//	throw new IllegalArgumentException("Invalid input");
//	with @ResponseStatus(HttpStatus.BAD_REQUEST).
func BadRequest(message string) *AppError {
	return &AppError{Code: http.StatusBadRequest, Message: message}
}

// Conflict creates a 409 error — resource already exists.
func Conflict(message string) *AppError {
	return &AppError{Code: http.StatusConflict, Message: message}
}

// Internal creates a 500 error.
// IMPORTANT: never put real error details in the message.
// Log the real error on the server. Send only a generic message to client.
//
// Spring Boot equivalent:
//
//	throw new RuntimeException("something went wrong");
//	handled by @ExceptionHandler returning 500.
func Internal(message string) *AppError {
	return &AppError{Code: http.StatusInternalServerError, Message: message}
}
