package user

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

type Module struct{}

func (module *Module) GenerateRoutes(configModule *middlewares.Module, mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("GET /user", middlewares.Config(configModule, module.ReadAllUserHandler, true))

	return mux
}

func NewModule() *Module {
	return &Module{}
}
