package user

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func ReadAllUserHandler(req *http.Request, user models.User) ([]models.User, errorx.HandledError) {
	return ReadAllUserService(req.Context())
}
