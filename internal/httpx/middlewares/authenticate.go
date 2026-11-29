package middlewares

import (
	"fmt"
	"net/http"

	"a.com/test/internal/auth"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/user"
)

func WithAuthenticate[T any](
	f func(r *http.Request, user user.User) (res T, herr errorx.HandledError),
	needed bool,
) func(r *http.Request) (res T, herr errorx.HandledError) {
	return func(r *http.Request) (res T, herr errorx.HandledError) {
		if !needed {
			return f(r, user.User{})
		}

		header := r.Header.Get("Authorization")

		token := auth.GetBearerToken(header)

		if len(token) < 1 {
			return res, errorx.AuthError(fmt.Errorf("invalid token"))
		}

		userPayload, err := auth.VerifyUserToken(token)
		if err != nil {
			return res, errorx.AuthError(fmt.Errorf("invalid token"))
		}

		user, userErr := user.UserRepository.FindOneById(r.Context(), userPayload.ID, nil)

		if userErr != nil {
			return res, errorx.AuthError(fmt.Errorf("invalid token"))
		}

		return f(r, user)
	}
}
