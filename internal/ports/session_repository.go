package ports

import (
	"context"
	"errors"

	"github.com/laudexc/Arkham/internal/domain/game"
)

var ErrSessionNotFound = errors.New("сессия не найдена")

type SessionRepository interface {
	Save(ctx context.Context, session game.GameSession) error
	Get(ctx context.Context, sessionID string) (game.GameSession, error)
	List(ctx context.Context) ([]game.GameSession, error)
	Delete(ctx context.Context, sessionID string) error
}
