package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	LogLevel string
	Server   ServerConfig
	Storage  StorageConfig
}

type ServerConfig struct {
	Host string
	Port int
}

type StorageConfig struct {
	Driver   string
	Files    FilesConfig
	Postgres PostgresConfig
}

type FilesConfig struct {
	Dir string
}

type PostgresConfig struct {
	DSN         string
	MaxConns    int
	AutoMigrate bool
}

func (c ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func Load() (Config, error) {
	v := viper.New()
	v.SetEnvPrefix("ARKHAM")
	v.AutomaticEnv()

	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("SERVER_HOST", "127.0.0.1")
	v.SetDefault("SERVER_PORT", 8081)
	v.SetDefault("STORAGE_DRIVER", "memory")
	v.SetDefault("FILES_DIR", "saves")
	v.SetDefault("POSTGRES_MAX_CONNS", 4)
	v.SetDefault("POSTGRES_AUTO_MIGRATE", true)

	cfg := Config{
		LogLevel: v.GetString("LOG_LEVEL"),
		Server: ServerConfig{
			Host: v.GetString("SERVER_HOST"),
			Port: v.GetInt("SERVER_PORT"),
		},
		Storage: StorageConfig{
			Driver: strings.ToLower(strings.TrimSpace(v.GetString("STORAGE_DRIVER"))),
			Files: FilesConfig{
				Dir: strings.TrimSpace(v.GetString("FILES_DIR")),
			},
			Postgres: PostgresConfig{
				DSN:         strings.TrimSpace(v.GetString("POSTGRES_DSN")),
				MaxConns:    v.GetInt("POSTGRES_MAX_CONNS"),
				AutoMigrate: v.GetBool("POSTGRES_AUTO_MIGRATE"),
			},
		},
	}

	switch cfg.Storage.Driver {
	case "", "memory":
		cfg.Storage.Driver = "memory"
	case "files":
		if cfg.Storage.Files.Dir == "" {
			return Config{}, errors.New("ARKHAM_FILES_DIR is required when ARKHAM_STORAGE_DRIVER=files")
		}
	case "postgres":
		if cfg.Storage.Postgres.DSN == "" {
			return Config{}, errors.New("ARKHAM_POSTGRES_DSN is required when ARKHAM_STORAGE_DRIVER=postgres")
		}
	default:
		return Config{}, fmt.Errorf("unsupported storage driver %q", cfg.Storage.Driver)
	}

	return cfg, nil
}
