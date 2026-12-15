package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"a.com/test/internal/auth"
	"a.com/test/internal/bootstrap"
	"a.com/test/internal/common"
	logx "a.com/test/internal/httpx/logs"
	"a.com/test/internal/httpx/middlewares"
	"a.com/test/internal/user"
)

func main() {
	bootstrap.BootStrap()

	authModule := auth.NewModule()
	userModule := user.NewModule()
	configModule := middlewares.NewModule(authModule)

	mux := http.NewServeMux()
	mux = userModule.GenerateRoutes(configModule, mux)
	mux = authModule.GenerateRoutes(configModule, mux)

	config := common.GetMainConfigs()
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
