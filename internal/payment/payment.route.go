package payment

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

func (module *Module) GenerateRoutes(configModule *middlewares.Module, mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc(
		"GET /payment/categories",
		middlewares.Config(configModule, module.GetPaymentCategoriesHandler, true),
	)
	mux.HandleFunc("GET /payment", middlewares.Config(configModule, module.GetAllPaymentsHandler, true))
	mux.HandleFunc("POST /payment", middlewares.Config(configModule, module.CreatePaymentHandler, true))
	mux.HandleFunc("PUT /payment/{id}", middlewares.Config(configModule, module.UpdatePaymentHandler, true))
	mux.HandleFunc("DELETE /payment/{id}", middlewares.Config(configModule, module.DeletePaymentHandler, true))

	return mux
}
