package bank

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

func (module *Module) GenerateRoutes(configModule *middlewares.Module, mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("GET /bank", middlewares.Config(configModule, module.ReadAllBanksHandler, true))

	return mux
}
