package errorx

import (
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
	if err == database.ErrGormNotFound {
		return &HandledError{
			ErrorStatus: http.StatusNotFound,
			Reason:      "record not found in database",
			Message:     err.Error(),
		}
	}

	if err == database.ErrGormForeignKey {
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
