package apperrors

type ErrorCode string

const (
	ErrorInvalidClient  ErrorCode = "invalid_client"
	ErrorInvalidRequest ErrorCode = "invalid_request"
	ErrorInvalidGrant   ErrorCode = "invalid_grant"
	ErrorServerError    ErrorCode = "server_error"
	ErrorNotFound       ErrorCode = "not_found"
)

type AppError struct {
	Code    ErrorCode
	Message string
}

func (e *AppError) Error() string {
	if e.Message == "" {
		return string(e.Code)
	}
	return string(e.Code) + ": " + e.Message
}

func New(code ErrorCode, msg string) *AppError {
	return &AppError{Code: code, Message: msg}
}
