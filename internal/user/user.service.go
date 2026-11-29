package user

import (
	"context"

	errorx "a.com/test/internal/httpx/errors"
)

func ReadAllUserService(ctx context.Context) ([]User, errorx.HandledError) {
	query := UserRepository.Query(nil).Select("id").Select("name").Order("id")
	r, e := UserRepository.FindAll(ctx, query)
	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	return r, errorx.HandledError{}
}
