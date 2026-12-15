package auth

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

type Module struct{}

func NewModule() *Module {
	return &Module{}
}

func (module *Module) GenerateRoutes(configModule *middlewares.Module, mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("POST /auth/signin", middlewares.Config(configModule, module.SinginHandler, false))

	return mux
}
