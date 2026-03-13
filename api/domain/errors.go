package domain

import (
	"fmt"
)

type AppErrorCode string

const (
	ErrCodeInternal     AppErrorCode = "INTERNAL_SERVER_ERROR"
	ErrCodeNotFound     AppErrorCode = "NOT_FOUND"
	ErrCodeBadRequest   AppErrorCode = "BAD_REQUEST"
	ErrCodeUnauthorized AppErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden    AppErrorCode = "FORBIDDEN"
	ErrCodeConflict     AppErrorCode = "CONFLICT"
)

type AppError struct {
	Code    AppErrorCode
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewAppError(code AppErrorCode, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

func NewInternalError(message string, err error) *AppError {
	return NewAppError(ErrCodeInternal, message, err)
}

func NewNotFoundError(message string) *AppError {
	return NewAppError(ErrCodeNotFound, message, nil)
}

func NewBadRequestError(message string) *AppError {
	return NewAppError(ErrCodeBadRequest, message, nil)
}

func NewUnauthorizedError(message string) *AppError {
	return NewAppError(ErrCodeUnauthorized, message, nil)
}

func NewForbiddenError(message string) *AppError {
	return NewAppError(ErrCodeForbidden, message, nil)
}

func NewConflictError(message string) *AppError {
	return NewAppError(ErrCodeConflict, message, nil)
}
