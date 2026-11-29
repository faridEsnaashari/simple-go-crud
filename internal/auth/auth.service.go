package auth

import (
	"context"
	"fmt"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/user"
)

func SigninService(ctx context.Context, dto SigninDto) (SigninResponseDto, errorx.HandledError) {
	query := user.UserRepository.Query(nil).Where("name = ?", dto.Username).Where("password = ?", dto.Password)
	r, e := user.UserRepository.FindOne(ctx, query)

	if e != nil || r.Name == "" {
		return SigninResponseDto{}, errorx.AuthError(fmt.Errorf("wrong username or password"))
	}

	token, err := CreateUserToken(r.Name, r.ID)
	if err != nil {
		return SigninResponseDto{}, errorx.InternalError(err)
	}

	return SigninResponseDto{Token: token}, errorx.HandledError{}
}
