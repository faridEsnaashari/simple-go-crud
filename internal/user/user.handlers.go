package user

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

type Handler struct{}

func (module *Module) ReadAllUserHandler(req *http.Request, user models.User) ([]models.User, errorx.HandledError) {
	return module.ReadAllUserService(req.Context())
}
