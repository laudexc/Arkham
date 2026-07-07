package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/laudexc/Arkham/internal/domain/game"
	"github.com/laudexc/Arkham/internal/ports"
)

var ErrSessionNotFound = ports.ErrSessionNotFound

const defaultAncientOneID = "base/azathoth"

type CreateSessionInput struct {
	AncientOneID      string
	InvestigatorNames []string
}

type CreateSessionResult struct {
	Session game.GameSession
}

type GetSessionResult struct {
	Session game.GameSession
}

type ListSessionsResult struct {
	Sessions []game.GameSession
}

type Service struct {
	repository  ports.SessionRepository
	now         func() time.Time
	newID       func() (string, error)
	ancientOnes map[string]string
}

func NewService(repository ports.SessionRepository) *Service {
	return &Service{
		repository: repository,
		now:        time.Now,
		newID:      newSessionID,
		ancientOnes: map[string]string{
			defaultAncientOneID: "Azathoth",
		},
	}
}

func (s *Service) CreateSession(ctx context.Context, input CreateSessionInput) (CreateSessionResult, error) {
	ancientOneID := strings.TrimSpace(input.AncientOneID)
	if ancientOneID == "" {
		ancientOneID = defaultAncientOneID
	}

	ancientOneName, ok := s.ancientOnes[ancientOneID]
	if !ok {
		ancientOneName = ancientOneID
	}

	sessionID, err := s.newID()
	if err != nil {
		return CreateSessionResult{}, err
	}

	gameSession, err := game.NewGameSession(game.NewGameSessionInput{
		ID:                sessionID,
		AncientOneID:      ancientOneID,
		AncientOneName:    ancientOneName,
		InvestigatorNames: input.InvestigatorNames,
		Now:               s.now(),
	})
	if err != nil {
		return CreateSessionResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return CreateSessionResult{}, err
	}

	return CreateSessionResult{Session: gameSession}, nil
}

func (s *Service) GetSession(ctx context.Context, sessionID string) (GetSessionResult, error) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return GetSessionResult{}, errors.New("session id is required")
	}

	gameSession, err := s.repository.Get(ctx, sessionID)
	if err != nil {
		return GetSessionResult{}, err
	}

	return GetSessionResult{Session: gameSession}, nil
}

func (s *Service) ListSessions(ctx context.Context) (ListSessionsResult, error) {
	sessions, err := s.repository.List(ctx)
	if err != nil {
		return ListSessionsResult{}, err
	}

	return ListSessionsResult{Sessions: sessions}, nil
}

func newSessionID() (string, error) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(raw[:]), nil
}
