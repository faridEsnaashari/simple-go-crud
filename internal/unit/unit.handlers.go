package unit

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) ReadAllUnitsHandler(req *http.Request, _ models.User) ([]models.Unit, *errorx.HandledError) {
	return module.ReadAllUnitsService(req.Context())
}
