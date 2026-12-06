package logins

import (
	"context"
	"fmt"

	"a.com/test/internal/auth"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func SigninService(ctx context.Context, dto SigninDto) (SigninResponseDto, errorx.HandledError) {
	query := models.UserRepository.
		Query(nil).
		Where("name = ?", dto.Username).
		Where("password = ?", dto.Password)
	r, e := models.UserRepository.FindOne(ctx, query)

	if e != nil || r.Name == "" {
		return SigninResponseDto{}, errorx.AuthError(fmt.Errorf("wrong username or password"))
	}

	jwt, err := auth.CreateUserToken(r.Name, r.ID)
	if err != nil {
		return SigninResponseDto{}, errorx.InternalError(err)
	}

	return SigninResponseDto{Token: jwt}, errorx.HandledError{}
}
