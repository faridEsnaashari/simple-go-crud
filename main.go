package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"a.com/test/internal/bootstrap"
	logx "a.com/test/internal/httpx/logs"
)

func main() {
	modules := bootstrap.BootStrap()

	mux := http.NewServeMux()
	mux = modules.UserModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.AuthModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.UnitModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.BankModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.PaymentModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.AccountModule.GenerateRoutes(modules.MiddlewareModule, mux)

	config := modules.CommonModule.MainConfigs
	logx.InfoString("MAIN", fmt.Sprintf("running on port: %s", config.AppPort))
	server := http.Server{
		Addr:              config.AppPort,
		Handler:           mux,
		ReadHeaderTimeout: 60 * time.Second,
	}

	err := server.ListenAndServe()
	if err != nil {
		logx.Error("MAIN_SERVER_ERROR", "err", err)
		os.Exit(1)
	}
}
