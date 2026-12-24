package bank

import (
	"context"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) ReadAllBanksService(ctx context.Context) ([]models.Bank, *errorx.HandledError) {
	query := models.BankRepository.Query(nil).Order("id")
	r, e := models.BankRepository.FindAll(ctx, query)

	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	return r, nil
}
