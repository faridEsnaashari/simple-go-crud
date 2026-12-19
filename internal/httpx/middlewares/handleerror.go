package middlewares

import (
	"cmp"
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	logx "a.com/test/internal/httpx/logs"
)

func withHandleError[T any](
	f func(r *http.Request) (T, *errorx.HandledError),
) func(w http.ResponseWriter, r *http.Request) Response {
	return func(w http.ResponseWriter, r *http.Request) Response {
		result, err := f(r)

		if err == nil {
			return Response{
				Data:    result,
				Success: true,
			}
		}

		if err.ErrorStatus == http.StatusInternalServerError {
			logx.Error("INTERNAL_ERROR", "err", err)
			return Response{
				Data:       "INTERNAL_ERROR",
				Message:    "INTERNAL_ERROR",
				Success:    false,
				HttpStatus: err.ErrorStatus,
			}
		}

		if err.ErrorStatus == http.StatusBadRequest {
			return Response{
				Data:       err.DtoErrors,
				Message:    cmp.Or(err.Message, "failed"),
				Success:    false,
				HttpStatus: err.ErrorStatus,
			}
		}

		return Response{
			Data:       cmp.Or(err.Message, "failed"),
			Message:    cmp.Or(err.Message, "failed"),
			Success:    false,
			HttpStatus: cmp.Or(err.ErrorStatus, http.StatusInternalServerError),
		}
	}
}
