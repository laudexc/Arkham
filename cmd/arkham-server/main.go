package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	httpadapter "github.com/laudexc/Arkham/internal/adapters/http"
	"github.com/laudexc/Arkham/internal/adapters/logging"
	"github.com/laudexc/Arkham/internal/bootstrap"
	"github.com/laudexc/Arkham/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	logger := logging.New(cfg.LogLevel)
	defer func() {
		_ = logger.Sync()
	}()

	app, err := bootstrap.New(context.Background(), cfg)
	if err != nil {
		logger.Error("bootstrap failed", logging.Error(err))
		fmt.Fprintf(os.Stderr, "bootstrap: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := app.Close(); err != nil {
			logger.Error("shutdown failed", logging.Error(err))
		}
	}()

	handler := httpadapter.NewServer(logger, app.SessionService)

	addr := cfg.Server.Address()
	logger.Info("starting arkham server", logging.String("addr", addr))

	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Error("server stopped", logging.Error(err))
		fmt.Fprintf(os.Stderr, "arkham-server: %v\n", err)
		os.Exit(1)
	}
}
