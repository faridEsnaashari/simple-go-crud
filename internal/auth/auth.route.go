package auth

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

func (module *Module) GenerateRoutes(configModule *middlewares.Module, mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("POST /auth/signin", middlewares.Config(configModule, module.SigninHandler, false))

	return mux
}
