package errors

import "fmt"

func ErrInvalidJSON() AppError {
	return AppError{
		Code:    CodeInvalidJSON,
		Message: "invalid JSON body",
	}
}

func ErrMissingField(field string) AppError {
	return AppError{
		Code:    CodeMissingField,
		Message: fmt.Sprintf("%s is required", field),
	}
}

func ErrAlreadyExists(name string) AppError {
	return AppError{
		Code:    CodeAlreadyExists,
		Message: fmt.Sprintf("%q already exists for this team", name),
	}
}

func ErrUseCaseExecution(msg string) AppError {
	return AppError{
		Code:    CodeUseCaseExecution,
		Message: fmt.Sprintf("use case execution failed: %s", msg),
	}
}

func ErrInternal() AppError {
	return AppError{
		Code:    CodeInternalError,
		Message: "internal server error",
	}
}
