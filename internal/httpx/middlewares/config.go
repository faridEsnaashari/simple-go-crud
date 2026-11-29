package middlewares

import (
	"net/http"

	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/user"
)

func Config[T any](fn func(r *http.Request, user user.User) (T, errorx.HandledError)) func(w http.ResponseWriter, r *http.Request) {
	witAuth := WithAuthenticate(fn, true)
	withSafeCall := WithSafeCall(witAuth)
	withHandled := WithHandleError(withSafeCall)
	withRes := WithResponser(withHandled)
	withLog := WithLogger(withRes)

	return withLog
}
