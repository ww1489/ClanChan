package utils

import "fmt"

type ErrorCode int

const (
	ErrUnauthorized ErrorCode = 10001
	ErrTokenExpired ErrorCode = 10002
	ErrForbidden    ErrorCode = 10003
	ErrMissingField ErrorCode = 10004
	ErrInvalidField ErrorCode = 10005
	ErrInternal     ErrorCode = 10006
)

type AppError struct {
	Code    ErrorCode
	Message string
}

func (e AppError) Error() string {
	return fmt.Sprintf("%d: %s", e.Code, e.Message)
}
