package user

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

func GenerateRoutes(mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("GET /user", middlewares.Config(ReadAllUserHandler, true))

	return mux
}
