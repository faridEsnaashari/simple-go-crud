package unit

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

func (module *Module) GenerateRoutes(configModule *middlewares.Module, mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("GET /unit", middlewares.Config(configModule, module.ReadAllUnitsHandler, true))

	return mux
}
