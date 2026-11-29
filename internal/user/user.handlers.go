package user

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
)

func ReadAllUserHandler(req *http.Request) ([]User, errorx.HandledError) {
	return ReadAllUserService(req.Context())
}
