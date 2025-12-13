package errors

import "errors"

var (
    ErrBadRequest     = errors.New("bad_request")
    ErrAlreadyExists  = errors.New("already_exists")
    ErrInternal       = errors.New("internal_error")
    ErrUnauthorized   = errors.New("unauthorized")
    ErrNotFound       = errors.New("not found")
)

type AppError struct {
    Code    string
    Message string
}

func (e *AppError) Error() string {
    return e.Message
}

func BadRequest(msg string) error {
    return &AppError{Code: "BAD_REQUEST", Message: msg}
}

func AlreadyExists(msg string) error {
    return &AppError{Code: "ALREADY_EXISTS", Message: msg}
}

func Internal(msg string) error {
    return &AppError{Code: "INTERNAL_ERROR", Message: msg}
}

func Unauthorized(msg string) error {
    return &AppError{Code: "UNAUTHORIZED", Message: msg}
}

func NotFound(msg string) error {
    return &AppError{Code: "NOT_FOUND", Message: msg}
}