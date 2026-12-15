package user

import (
	"context"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) ReadAllUserService(ctx context.Context) ([]models.User, errorx.HandledError) {
	query := models.UserRepository.Query(nil).Select("id").Select("name").Order("id")
	r, e := models.UserRepository.FindAll(ctx, query)

	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	return r, errorx.HandledError{}
}
