package middlewares

import (
	"net/http"

	"a.com/test/internal/auth/authtype"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

type AuthInjects interface {
	GetBearerTokenLogic(authorization string) string
	VerifyUserTokenLogic(token string) (authtype.UserPayload, error)
}

type Module struct {
	authInjects AuthInjects
}

func Config[T any](
	module *Module,
	fn func(r *http.Request, user models.User) (T, errorx.HandledError),
	needAuth bool,
) func(w http.ResponseWriter, r *http.Request) {
	witAuth := withAuthenticate(module, fn, needAuth)
	withSafeCall := withSafeCall(witAuth)
	withHandled := withHandleError(withSafeCall)
	withRes := withResponser(withHandled)
	withLog := withLogger(withRes)

	return withLog
}

func NewModule(authInjects AuthInjects) *Module {
	return &Module{
		authInjects: authInjects,
	}
}
