package errorx

import (
	"errors"
	"fmt"
	"net/http"

	"a.com/test/internal/database"
	"a.com/test/internal/httpx/dto/dtotype"
)

type HandledError struct {
	ErrorStatus int                           `json:"errorStatus"`
	Reason      string                        `json:"reason"`
	Message     string                        `json:"message"`
	DtoErrors   []dtotype.DtoValidationFailed `json:"dtoErrors,omitempty"`
}

func NotFoundError(ctx string) *HandledError {
	return &HandledError{
		ErrorStatus: http.StatusNotFound,
		Reason:      fmt.Sprintf("%v not found", ctx),
		Message:     fmt.Sprintf("%v not found", ctx),
	}
}

func NotFoundMessageError(message string) *HandledError {
	return &HandledError{
		ErrorStatus: http.StatusNotFound,
		Reason:      message,
		Message:     message,
	}
}

func ForbiddenError(message string) *HandledError {
	return &HandledError{
		ErrorStatus: http.StatusForbidden,
		Reason:      message,
		Message:     message,
	}
}

func ConflictError(message string) *HandledError {
	return &HandledError{
		ErrorStatus: http.StatusConflict,
		Reason:      message,
		Message:     message,
	}
}

func UnprocessableError(message string) *HandledError {
	return &HandledError{
		ErrorStatus: http.StatusUnprocessableEntity,
		Reason:      message,
		Message:     message,
	}
}

func ValidationError(errors []dtotype.DtoValidationFailed, serverErr error) *HandledError {
	if serverErr != nil {
		return InternalError(serverErr)
	}

	return &HandledError{
		ErrorStatus: http.StatusBadRequest,
		Reason:      "validation error",
		Message:     "validation error",
		DtoErrors:   errors,
	}
}

func DatabaseError(err error) *HandledError {
	if errors.Is(err, database.ErrGormNotFound) {
		return &HandledError{
			ErrorStatus: http.StatusNotFound,
			Reason:      "record not found in database",
			Message:     err.Error(),
		}
	}

	if errors.Is(err, database.ErrGormForeignKey) {
		return &HandledError{
			ErrorStatus: http.StatusBadRequest,
			Reason:      "record still in use",
			Message:     err.Error(),
		}
	}

	return &HandledError{
		ErrorStatus: http.StatusInternalServerError,
		Reason:      "database error",
		Message:     err.Error(),
	}
}

func InternalError(err error) *HandledError {
	message := "internal"
	if err != nil {
		message = err.Error()
	}
	return &HandledError{
		ErrorStatus: http.StatusInternalServerError,
		Reason:      "internal",
		Message:     message,
	}
}

func AuthError(err error) *HandledError {
	message := "auth error"
	if err != nil {
		message = err.Error()
	}
	return &HandledError{
		ErrorStatus: http.StatusUnauthorized,
		Reason:      "auth error",
		Message:     message,
	}
}

func EnumFailed[T ~string](field string, valids []T) dtotype.DtoValidationFailed {
	tag := field + " should be: "

	for _, valid := range valids {
		tag += string(valid) + ", "
	}

	return dtotype.DtoValidationFailed{
		Tag:   tag,
		Field: field,
	}
}
