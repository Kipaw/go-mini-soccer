package error

import "errors"

const (
	Success = "success"
	Error   = "error"
)

var (
	ErrorInternalServerError = errors.New("internal server error")
	ErrSQLError              = errors.New("database server failed to execute query")
	ErrTooManyRequests       = errors.New("too many requests")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrForbidden             = errors.New("forbidden")
)

var GeneralErrors = []error{
	ErrorInternalServerError,
	ErrSQLError,
	ErrTooManyRequests,
	ErrUnauthorized,
	ErrForbidden,
}
