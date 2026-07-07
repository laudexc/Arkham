package main

import (
	"context"
	"fmt"
	"os"

	"github.com/laudexc/Arkham/internal/adapters/cli"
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

	if err := cli.Run(context.Background(), os.Args[1:], os.Stdout, app.SessionService); err != nil {
		logger.Error("cli failed", logging.Error(err))
		fmt.Fprintf(os.Stderr, "arkham-cli: %v\n", err)
		os.Exit(1)
	}
}
