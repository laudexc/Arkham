package memory

import (
	"context"
	"slices"
	"sync"

	"github.com/laudexc/Arkham/internal/domain/game"
	"github.com/laudexc/Arkham/internal/ports"
)

type SessionRepository struct {
	mu       sync.RWMutex
	sessions map[string]game.GameSession
}

func NewSessionRepository() *SessionRepository {
	return &SessionRepository{
		sessions: make(map[string]game.GameSession),
	}
}

func (r *SessionRepository) Save(_ context.Context, session game.GameSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.sessions[session.ID] = session
	return nil
}

func (r *SessionRepository) Get(_ context.Context, sessionID string) (game.GameSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	session, ok := r.sessions[sessionID]
	if !ok {
		return game.GameSession{}, ports.ErrSessionNotFound
	}

	return session, nil
}

func (r *SessionRepository) List(_ context.Context) ([]game.GameSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	sessions := make([]game.GameSession, 0, len(r.sessions))
	for _, session := range r.sessions {
		sessions = append(sessions, session)
	}

	slices.SortFunc(sessions, func(left, right game.GameSession) int {
		switch {
		case left.UpdatedAt.After(right.UpdatedAt):
			return -1
		case left.UpdatedAt.Before(right.UpdatedAt):
			return 1
		default:
			return 0
		}
	})

	return sessions, nil
}

func (r *SessionRepository) Delete(_ context.Context, sessionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.sessions[sessionID]; !ok {
		return ports.ErrSessionNotFound
	}

	delete(r.sessions, sessionID)
	return nil
}
