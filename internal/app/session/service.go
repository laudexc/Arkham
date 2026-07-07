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
var ErrActionNotFound = game.ErrActionNotFound

const defaultAncientOneID = "base/azathoth"

type CreateSessionInput struct {
	Name              string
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

type RenameSessionInput struct {
	SessionID string
	Name      string
}

type RenameSessionResult struct {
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

type UpdateInvestigatorProfileInput struct {
	SessionID          string
	InvestigatorID     string
	Name               string
	Role               string
	Passive            string
	HomeLocationID     string
	MaxStamina         int
	Stamina            int
	MaxSanity          int
	Sanity             int
	Dollars            int
	ClueTokens         int
	FocusPoints        int
	MovementPoints     int
	LocationID         string
	Delayed            bool
	LostInTimeAndSpace bool
}

type UpdateInvestigatorProfileResult struct {
	Session game.GameSession
}

type UpdateTableStateInput struct {
	SessionID                 string
	Doom                      int
	Awakened                  bool
	TerrorLevel               int
	FirstPlayerInvestigatorID string
}

type UpdateTableStateResult struct {
	Session game.GameSession
}

type UpdateActionDetailsInput struct {
	SessionID string
	ActionID  string
	Details   string
}

type UpdateActionDetailsResult struct {
	Session game.GameSession
}

type DeleteActionInput struct {
	SessionID string
	ActionID  string
}

type DeleteActionResult struct {
	Session game.GameSession
}

type ClearSessionHistoryResult struct{}

type DeleteSessionResult struct{}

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
		Name:              input.Name,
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

func (s *Service) RenameSession(ctx context.Context, input RenameSessionInput) (RenameSessionResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return RenameSessionResult{}, err
	}

	gameSession, err = gameSession.Rename(s.now(), input.Name)
	if err != nil {
		return RenameSessionResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return RenameSessionResult{}, err
	}

	return RenameSessionResult{Session: gameSession}, nil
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

func (s *Service) UpdateInvestigatorProfile(ctx context.Context, input UpdateInvestigatorProfileInput) (UpdateInvestigatorProfileResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return UpdateInvestigatorProfileResult{}, err
	}

	gameSession, err = gameSession.UpdateInvestigatorProfile(s.now(), game.InvestigatorProfile{
		InvestigatorID:     input.InvestigatorID,
		Name:               input.Name,
		Role:               input.Role,
		Passive:            input.Passive,
		HomeLocationID:     input.HomeLocationID,
		MaxStamina:         input.MaxStamina,
		Stamina:            input.Stamina,
		MaxSanity:          input.MaxSanity,
		Sanity:             input.Sanity,
		Dollars:            input.Dollars,
		ClueTokens:         input.ClueTokens,
		FocusPoints:        input.FocusPoints,
		MovementPoints:     input.MovementPoints,
		LocationID:         input.LocationID,
		Delayed:            input.Delayed,
		LostInTimeAndSpace: input.LostInTimeAndSpace,
	})
	if err != nil {
		return UpdateInvestigatorProfileResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return UpdateInvestigatorProfileResult{}, err
	}

	return UpdateInvestigatorProfileResult{Session: gameSession}, nil
}

func (s *Service) UpdateTableState(ctx context.Context, input UpdateTableStateInput) (UpdateTableStateResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return UpdateTableStateResult{}, err
	}

	gameSession, err = gameSession.UpdateTableState(s.now(), game.TableStateUpdate{
		Doom:                      input.Doom,
		Awakened:                  input.Awakened,
		TerrorLevel:               input.TerrorLevel,
		FirstPlayerInvestigatorID: input.FirstPlayerInvestigatorID,
	})
	if err != nil {
		return UpdateTableStateResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return UpdateTableStateResult{}, err
	}

	return UpdateTableStateResult{Session: gameSession}, nil
}

func (s *Service) UpdateActionDetails(ctx context.Context, input UpdateActionDetailsInput) (UpdateActionDetailsResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return UpdateActionDetailsResult{}, err
	}

	gameSession, err = gameSession.UpdateActionDetails(s.now(), input.ActionID, input.Details)
	if err != nil {
		return UpdateActionDetailsResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return UpdateActionDetailsResult{}, err
	}

	return UpdateActionDetailsResult{Session: gameSession}, nil
}

func (s *Service) DeleteAction(ctx context.Context, input DeleteActionInput) (DeleteActionResult, error) {
	gameSession, err := s.loadSession(ctx, input.SessionID)
	if err != nil {
		return DeleteActionResult{}, err
	}

	gameSession, err = gameSession.DeleteAction(s.now(), input.ActionID)
	if err != nil {
		return DeleteActionResult{}, err
	}

	if err := s.repository.Save(ctx, gameSession); err != nil {
		return DeleteActionResult{}, err
	}

	return DeleteActionResult{Session: gameSession}, nil
}

func (s *Service) ClearSessionHistory(ctx context.Context, sessionID string) (ClearSessionHistoryResult, error) {
	gameSession, err := s.loadSession(ctx, sessionID)
	if err != nil {
		return ClearSessionHistoryResult{}, err
	}

	gameSession = gameSession.ClearActionLog(s.now())
	if err := s.repository.Save(ctx, gameSession); err != nil {
		return ClearSessionHistoryResult{}, err
	}

	return ClearSessionHistoryResult{}, nil
}

func (s *Service) DeleteSession(ctx context.Context, sessionID string) (DeleteSessionResult, error) {
	if _, err := s.loadSession(ctx, sessionID); err != nil {
		return DeleteSessionResult{}, err
	}

	if err := s.repository.Delete(ctx, sessionID); err != nil {
		return DeleteSessionResult{}, err
	}

	return DeleteSessionResult{}, nil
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
