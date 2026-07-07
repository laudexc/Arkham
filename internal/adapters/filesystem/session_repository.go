package filesystem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/laudexc/Arkham/internal/domain/game"
	"github.com/laudexc/Arkham/internal/ports"
)

type SessionRepository struct {
	mu  sync.RWMutex
	dir string
}

var errInvalidSessionID = errors.New("invalid session id")

func NewSessionRepository(dir string) (*SessionRepository, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil, fmt.Errorf("filesystem session repository requires a directory")
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create session directory %s: %w", dir, err)
	}

	return &SessionRepository{dir: dir}, nil
}

func (r *SessionRepository) Save(_ context.Context, session game.GameSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	sessionID, err := normalizeSessionID(session.ID)
	if err != nil {
		return err
	}

	payload, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal session %s: %w", sessionID, err)
	}

	target := r.pathFor(sessionID)
	temp := target + ".tmp"
	if err := os.WriteFile(temp, payload, 0o644); err != nil {
		return fmt.Errorf("write temp session file %s: %w", temp, err)
	}

	if err := os.Rename(temp, target); err != nil {
		return fmt.Errorf("replace session file %s: %w", target, err)
	}

	return nil
}

func (r *SessionRepository) Get(_ context.Context, sessionID string) (game.GameSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedID, err := normalizeSessionID(sessionID)
	if err != nil {
		return game.GameSession{}, err
	}

	payload, err := os.ReadFile(r.pathFor(normalizedID))
	if err != nil {
		if os.IsNotExist(err) {
			return game.GameSession{}, ports.ErrSessionNotFound
		}

		return game.GameSession{}, fmt.Errorf("read session %s: %w", normalizedID, err)
	}

	var session game.GameSession
	if err := json.Unmarshal(payload, &session); err != nil {
		return game.GameSession{}, fmt.Errorf("decode session %s: %w", normalizedID, err)
	}
	if session.ActionLog == nil {
		session.ActionLog = []game.SessionAction{}
	}

	return session, nil
}

func (r *SessionRepository) List(_ context.Context) ([]game.GameSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, fmt.Errorf("list sessions in %s: %w", r.dir, err)
	}

	sessions := make([]game.GameSession, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		payload, err := os.ReadFile(filepath.Join(r.dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read session file %s: %w", entry.Name(), err)
		}

		var session game.GameSession
		if err := json.Unmarshal(payload, &session); err != nil {
			return nil, fmt.Errorf("decode session file %s: %w", entry.Name(), err)
		}
		if session.ActionLog == nil {
			session.ActionLog = []game.SessionAction{}
		}

		sessions = append(sessions, session)
	}

	slices.SortFunc(sessions, func(left, right game.GameSession) int {
		switch {
		case left.UpdatedAt.After(right.UpdatedAt):
			return -1
		case left.UpdatedAt.Before(right.UpdatedAt):
			return 1
		default:
			return strings.Compare(left.ID, right.ID)
		}
	})

	return sessions, nil
}

func (r *SessionRepository) Delete(_ context.Context, sessionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedID, err := normalizeSessionID(sessionID)
	if err != nil {
		return err
	}

	target := r.pathFor(normalizedID)
	if err := os.Remove(target); err != nil {
		if os.IsNotExist(err) {
			return ports.ErrSessionNotFound
		}

		return fmt.Errorf("delete session %s: %w", normalizedID, err)
	}

	return nil
}

func (r *SessionRepository) pathFor(sessionID string) string {
	return filepath.Join(r.dir, sessionID+".json")
}

func normalizeSessionID(sessionID string) (string, error) {
	sessionID = strings.TrimSpace(sessionID)
	switch {
	case sessionID == "":
		return "", errInvalidSessionID
	case strings.Contains(sessionID, ".."):
		return "", fmt.Errorf("%w: %s", errInvalidSessionID, sessionID)
	case strings.ContainsAny(sessionID, `/\`):
		return "", fmt.Errorf("%w: %s", errInvalidSessionID, sessionID)
	default:
		return sessionID, nil
	}
}
