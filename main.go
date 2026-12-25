package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"a.com/test/internal/bootstrap"
	logx "a.com/test/internal/httpx/logs"
)

func main() {
	if err := run(); err != nil {
		logx.Error("MAIN_SERVER_ERROR", "err", err)
		os.Exit(1)
	}

	logx.InfoString("MAIN_DEAD", "server stoped")
}

func run() error {
	modules := bootstrap.BootStrap()
	mux := http.NewServeMux()
	mux = modules.UserModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.AuthModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.UnitModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.BankModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.PaymentModule.GenerateRoutes(modules.MiddlewareModule, mux)
	mux = modules.AccountModule.GenerateRoutes(modules.MiddlewareModule, mux)

	config := modules.CommonModule.MainConfigs
	server := http.Server{
		Addr:              config.AppPort,
		Handler:           mux,
		ReadHeaderTimeout: 60 * time.Second,
	}

	signalCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErrorCh := make(chan error, 1)
	go func() {
		logx.InfoString("MAIN", fmt.Sprintf("running on port: %s", config.AppPort))
		err := server.ListenAndServe()
		serverErrorCh <- err
	}()

	select {
	case err := <-serverErrorCh:
		return errors.Join(err, modules.DatabaseModule.Close())
	case <-signalCtx.Done():
		logx.InfoString("MAIN", "shutdown signal received")
	}

	tCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	shErr := server.Shutdown(tCtx)
	clErr := modules.DatabaseModule.Close()

	return errors.Join(shErr, clErr)
}
