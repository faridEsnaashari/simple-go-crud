package auth

import (
	"net/http"

	"a.com/test/internal/httpx/middlewares"
)

func GenerateRoutes(mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("POST /auth/signin", middlewares.Config(SinginHandler))

	return mux
}
