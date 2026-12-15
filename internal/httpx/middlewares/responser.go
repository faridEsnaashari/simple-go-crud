package middlewares

import (
	"encoding/json"
	"net/http"

	logx "a.com/test/internal/httpx/logs"
)

type ResponseStatus string

const (
	SuccessResponseStatus ResponseStatus = "success"
	FailedResponseStatus  ResponseStatus = "failed"
)

type StringReponse struct {
	Message string `json:"message"`
}

type Response struct {
	Status     ResponseStatus `json:"status"`
	Message    string         `json:"message"`
	HttpStatus int            `json:"httpStatus,omitempty"`
	Data       any            `json:"data"`
}

func withResponser(
	f func(w http.ResponseWriter, r *http.Request) Response,
) func(w http.ResponseWriter, r *http.Request) Response {
	return func(w http.ResponseWriter, r *http.Request) Response {
		result := f(w, r)

		if message, ok := result.Data.(string); ok {
			result.Data = StringReponse{Message: message}
		}

		status := http.StatusOK
		if result.HttpStatus != 0 && result.HttpStatus != http.StatusOK {
			status = result.HttpStatus
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		err := json.NewEncoder(w).Encode(result)
		if err != nil {
			logx.Error("RESPONSE_ENCODE_ERROR", "err", err)
			return Response{
				Status:     FailedResponseStatus,
				HttpStatus: http.StatusInternalServerError,
			}
		}

		return result
	}
}
