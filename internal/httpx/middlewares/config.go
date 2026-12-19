package middlewares

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func Config[T any](
	module *Module,
	fn func(r *http.Request, user models.User) (T, *errorx.HandledError),
	needAuth bool,
) func(w http.ResponseWriter, r *http.Request) {
	witAuth := withAuthenticate(module, fn, needAuth)
	withSafeCall := withSafeCall(witAuth)
	withHandled := withHandleError(withSafeCall)
	withRes := withResponser(withHandled)
	withLog := withLogger(withRes)

	return withLog
}
