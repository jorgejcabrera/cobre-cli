package errors

// ErrorCode is a machine-readable error identifier included in API error responses.
type ErrorCode string

const (
	CodeInvalidJSON      ErrorCode = "invalid_json"
	CodeMissingField     ErrorCode = "missing_field"
	CodeAlreadyExists    ErrorCode = "already_exists"
	CodeUseCaseExecution ErrorCode = "use_case_execution_error"
	CodeInternalError    ErrorCode = "internal_error"
)

// AppError is a typed application error that carries a machine-readable code and a message.
// The REST middleware intercepts it and maps the code to the appropriate HTTP status.
type AppError struct {
	Code    ErrorCode
	Message string
}

func (e AppError) Error() string { return e.Message }
