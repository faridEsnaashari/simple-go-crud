package middlewares

import (
	"fmt"
	"net/http"

	"a.com/test/internal/auth"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func WithAuthenticate[T any](
	f func(r *http.Request, user models.User) (res T, herr errorx.HandledError),
	needed bool,
) func(r *http.Request) (res T, herr errorx.HandledError) {
	return func(r *http.Request) (res T, herr errorx.HandledError) {
		if !needed {
			return f(r, models.User{})
		}

		header := r.Header.Get("Authorization")

		bearer := auth.GetBearerToken(header)

		if len(bearer) < 1 {
			return res, errorx.AuthError(fmt.Errorf("invalid token"))
		}

		userPayload, err := auth.VerifyUserToken(bearer)
		if err != nil {
			return res, errorx.AuthError(fmt.Errorf("invalid token"))
		}

		user, userErr := models.UserRepository.FindOneById(r.Context(), userPayload.ID, nil)

		if userErr != nil {
			return res, errorx.AuthError(fmt.Errorf("invalid token"))
		}

		return f(r, user)
	}
}
