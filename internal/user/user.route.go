package user

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

func (module *Module) GenerateRoutes(configModule *middlewares.Module, mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("GET /user/related-user", middlewares.Config(configModule, module.FindRelatedUsersHandler, true))

	return mux
}
