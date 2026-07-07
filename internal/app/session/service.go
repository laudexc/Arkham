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
var ErrSessionAlreadyStarted = game.ErrSessionAlreadyStarted
var ErrSessionNotStarted = game.ErrSessionNotStarted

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

type StartSessionResult struct {
	Session game.GameSession
}

type AdvancePhaseResult struct {
	Session game.GameSession
}

type AddNoteInput struct {
	SessionID      string
	InvestigatorID string
	Text           string
}

type AddNoteResult struct {
	Session game.GameSession
}

type MoveInvestigatorInput struct {
	SessionID      string
	InvestigatorID string
	LocationID     string
	Note           string
}

type MoveInvestigatorResult struct {
	Session game.GameSession
}

type AdjustInvestigatorInput struct {
	SessionID           string
	InvestigatorID      string
	StaminaDelta        int
	SanityDelta         int
	DollarsDelta        int
	ClueTokensDelta     int
	FocusPointsDelta    int
	MovementPointsDelta int
	Note                string
}

type AdjustInvestigatorResult struct {
	Session game.GameSession
}

type RecordCardDrawInput struct {
	SessionID      string
	InvestigatorID string
	Deck           string
	CardName       string
	Note           string
}

type RecordCardDrawResult struct {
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
	gameSession, err := s.loadSession(ctx, sessionID)
	if err != nil {
		return GetSessionResult{}, err
	}

	return GetSessionResult{Session: gameSession}, nil
}

func (s *Service) StartSession(ctx context.Context, sessionID string) (StartSessionResult, error) {
	gameSession, err := s.loadSession(ctx, sessionID)
	if err != nil {
		return StartSessionResult{}, err
	}

	gameSession, err = gameSession.Start(s.now())
	if err != nil {
		return StartSessionResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return StartSessionResult{}, err
	}

	return StartSessionResult{Session: gameSession}, nil
}

func (s *Service) AdvancePhase(ctx context.Context, sessionID string) (AdvancePhaseResult, error) {
	gameSession, err := s.loadSession(ctx, sessionID)
	if err != nil {
		return AdvancePhaseResult{}, err
	}

	gameSession, err = gameSession.AdvancePhase(s.now())
	if err != nil {
		return AdvancePhaseResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return AdvancePhaseResult{}, err
	}

	return AdvancePhaseResult{Session: gameSession}, nil
}

func (s *Service) ListSessions(ctx context.Context) (ListSessionsResult, error) {
	sessions, err := s.repository.List(ctx)
	if err != nil {
		return ListSessionsResult{}, err
	}

	return ListSessionsResult{Sessions: sessions}, nil
}

func (s *Service) AddNote(ctx context.Context, input AddNoteInput) (AddNoteResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return AddNoteResult{}, err
	}

	gameSession, err = gameSession.AddNote(s.now(), input.InvestigatorID, input.Text)
	if err != nil {
		return AddNoteResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return AddNoteResult{}, err
	}

	return AddNoteResult{Session: gameSession}, nil
}

func (s *Service) MoveInvestigator(ctx context.Context, input MoveInvestigatorInput) (MoveInvestigatorResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return MoveInvestigatorResult{}, err
	}

	gameSession, err = gameSession.MoveInvestigator(s.now(), input.InvestigatorID, input.LocationID, input.Note)
	if err != nil {
		return MoveInvestigatorResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return MoveInvestigatorResult{}, err
	}

	return MoveInvestigatorResult{Session: gameSession}, nil
}

func (s *Service) AdjustInvestigator(ctx context.Context, input AdjustInvestigatorInput) (AdjustInvestigatorResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return AdjustInvestigatorResult{}, err
	}

	gameSession, err = gameSession.AdjustInvestigator(s.now(), game.InvestigatorAdjustment{
		InvestigatorID:      input.InvestigatorID,
		StaminaDelta:        input.StaminaDelta,
		SanityDelta:         input.SanityDelta,
		DollarsDelta:        input.DollarsDelta,
		ClueTokensDelta:     input.ClueTokensDelta,
		FocusPointsDelta:    input.FocusPointsDelta,
		MovementPointsDelta: input.MovementPointsDelta,
		Note:                input.Note,
	})
	if err != nil {
		return AdjustInvestigatorResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return AdjustInvestigatorResult{}, err
	}

	return AdjustInvestigatorResult{Session: gameSession}, nil
}

func (s *Service) RecordCardDraw(ctx context.Context, input RecordCardDrawInput) (RecordCardDrawResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return RecordCardDrawResult{}, err
	}

	gameSession, err = gameSession.RecordCardDraw(s.now(), input.InvestigatorID, input.Deck, input.CardName, input.Note)
	if err != nil {
		return RecordCardDrawResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return RecordCardDrawResult{}, err
	}

	return RecordCardDrawResult{Session: gameSession}, nil
}

func newSessionID() (string, error) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(raw[:]), nil
}

func (s *Service) loadSession(ctx context.Context, sessionID string) (game.GameSession, error) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return game.GameSession{}, errors.New("session id is required")
	}

	return s.repository.Get(ctx, sessionID)
}
