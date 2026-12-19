package auth

import (
	"context"
	"fmt"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) SigninService(ctx context.Context, dto SigninDto) (string, *errorx.HandledError) {
	query := models.UserRepository.
		Query(nil).
		Where("name = ?", dto.Username).
		Where("password = ?", dto.Password)
	r, e := models.UserRepository.FindOne(ctx, query)

	if e != nil || r.Name == "" {
		return "", errorx.AuthError(fmt.Errorf("wrong username or password"))
	}

	token, err := module.CreateUserTokenLogic(r.Name, r.ID)
	if err != nil {
		return "", errorx.InternalError(err)
	}

	return token, nil
}
