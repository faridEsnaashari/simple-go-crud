package middlewares

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func Config[T any](
	fn func(r *http.Request, user models.User) (T, errorx.HandledError),
	needAuth bool,
) func(w http.ResponseWriter, r *http.Request) {
	witAuth := WithAuthenticate(fn, needAuth)
	withSafeCall := WithSafeCall(witAuth)
	withHandled := WithHandleError(withSafeCall)
	withRes := WithResponser(withHandled)
	withLog := WithLogger(withRes)

	return withLog
}
