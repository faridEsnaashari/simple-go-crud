package unit

import (
	"context"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) ReadAllUnitsService(ctx context.Context) ([]models.Unit, *errorx.HandledError) {
	query := models.UnitRepository.Query(nil).Order("id")
	r, e := models.UnitRepository.FindAll(ctx, query)

	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	return r, nil
}
