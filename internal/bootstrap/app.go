package bootstrap

import (
	"context"
	"errors"

	"github.com/laudexc/Arkham/internal/adapters/filesystem"
	"github.com/laudexc/Arkham/internal/adapters/memory"
	"github.com/laudexc/Arkham/internal/adapters/postgres"
	"github.com/laudexc/Arkham/internal/app/session"
	"github.com/laudexc/Arkham/internal/config"
	"github.com/laudexc/Arkham/internal/ports"
)

type App struct {
	SessionService *session.Service
	Close          func() error
}

func New(ctx context.Context, cfg config.Config) (App, error) {
	repository, closeFn, err := openSessionRepository(ctx, cfg)
	if err != nil {
		return App{}, err
	}

	return App{
		SessionService: session.NewService(repository),
		Close:          closeFn,
	}, nil
}

func openSessionRepository(ctx context.Context, cfg config.Config) (ports.SessionRepository, func() error, error) {
	switch cfg.Storage.Driver {
	case "memory":
		return memory.NewSessionRepository(), func() error { return nil }, nil
	case "files":
		repository, err := filesystem.NewSessionRepository(cfg.Storage.Files.Dir)
		if err != nil {
			return nil, nil, err
		}

		return repository, func() error { return nil }, nil
	case "postgres":
		repository, err := postgres.OpenSessionRepository(ctx, postgres.OpenConfig{
			DSN:         cfg.Storage.Postgres.DSN,
			MaxConns:    int32(cfg.Storage.Postgres.MaxConns),
			AutoMigrate: cfg.Storage.Postgres.AutoMigrate,
		})
		if err != nil {
			return nil, nil, err
		}

		return repository, repository.Close, nil
	default:
		return nil, nil, errors.New("no storage driver configured")
	}
}
