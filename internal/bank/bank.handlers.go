package bank

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) ReadAllBanksHandler(req *http.Request, _ models.User) ([]models.Bank, *errorx.HandledError) {
	return module.ReadAllBanksService(req.Context())
}
