package account

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

func (module *Module) GenerateRoutes(configModule *middlewares.Module, mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("GET /account", middlewares.Config(configModule, module.FindAllAccountsHandler, true))
	mux.HandleFunc(
		"GET /account/static/group-by-unit",
		middlewares.Config(configModule, module.GetGroupByUnitHandler, true),
	)
	mux.HandleFunc(
		"GET /account/static/weekly-payment-income",
		middlewares.Config(configModule, module.GetWeeklyPaymentIncomeHandler, true),
	)
	mux.HandleFunc("GET /account/{id}", middlewares.Config(configModule, module.FindOneAccountHandler, true))
	mux.HandleFunc("POST /account", middlewares.Config(configModule, module.CreateAccountHandler, true))
	mux.HandleFunc("DELETE /account/{id}", middlewares.Config(configModule, module.DeleteAccountHandler, true))

	return mux
}
