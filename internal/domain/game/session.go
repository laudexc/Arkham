package game

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const setupPendingLocationID = "setup-pending"

var (
	ErrSessionAlreadyStarted = errors.New("session already started")
	ErrSessionNotStarted     = errors.New("session has not started yet")
	ErrInvestigatorNotFound  = errors.New("investigator not found")
)

type SessionStatus string

const (
	SessionStatusSetup      SessionStatus = "setup"
	SessionStatusInProgress SessionStatus = "in_progress"
)

type AncientOneState struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Doom     int    `json:"doom"`
	Awakened bool   `json:"awakened"`
}

type TurnState struct {
	CurrentPhase              Phase     `json:"current_phase"`
	Round                     int       `json:"round"`
	FirstPlayerInvestigatorID string    `json:"first_player_investigator_id"`
	StartedAt                 time.Time `json:"started_at"`
}

type BoardState struct {
	TerrorLevel int `json:"terror_level"`
}

type SessionActionType string

const (
	ActionSessionCreated     SessionActionType = "session_created"
	ActionSessionStarted     SessionActionType = "session_started"
	ActionPhaseAdvanced      SessionActionType = "phase_advanced"
	ActionInvestigatorMoved  SessionActionType = "investigator_moved"
	ActionInvestigatorAdjust SessionActionType = "investigator_adjusted"
	ActionCardDrawn          SessionActionType = "card_drawn"
	ActionNoteAdded          SessionActionType = "note_added"
)

type InvestigatorState struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	MaxStamina           int    `json:"max_stamina"`
	Stamina              int    `json:"stamina"`
	MaxSanity            int    `json:"max_sanity"`
	Sanity               int    `json:"sanity"`
	Dollars              int    `json:"dollars"`
	ClueTokens           int    `json:"clue_tokens"`
	FocusPoints          int    `json:"focus_points"`
	MovementPoints       int    `json:"movement_points"`
	LocationID           string `json:"location_id"`
	HomeLocationID       string `json:"home_location_id"`
	Delayed              bool   `json:"delayed"`
	LostInTimeAndSpace   bool   `json:"lost_in_time_and_space"`
	SetupProfileResolved bool   `json:"setup_profile_resolved"`
}

type SessionAction struct {
	ID               string            `json:"id"`
	Type             SessionActionType `json:"type"`
	Round            int               `json:"round"`
	Phase            Phase             `json:"phase"`
	InvestigatorID   string            `json:"investigator_id,omitempty"`
	InvestigatorName string            `json:"investigator_name,omitempty"`
	Summary          string            `json:"summary"`
	Details          string            `json:"details,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	CreatedAt        time.Time         `json:"created_at"`
}

type InvestigatorAdjustment struct {
	InvestigatorID      string
	StaminaDelta        int
	SanityDelta         int
	DollarsDelta        int
	ClueTokensDelta     int
	FocusPointsDelta    int
	MovementPointsDelta int
	Note                string
}

type GameSession struct {
	ID            string              `json:"id"`
	Status        SessionStatus       `json:"status"`
	AncientOne    AncientOneState     `json:"ancient_one"`
	Turn          TurnState           `json:"turn"`
	Board         BoardState          `json:"board"`
	Investigators []InvestigatorState `json:"investigators"`
	ActionLog     []SessionAction     `json:"action_log"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}

type NewGameSessionInput struct {
	ID                string
	AncientOneID      string
	AncientOneName    string
	InvestigatorNames []string
	Now               time.Time
}

func NewGameSession(input NewGameSessionInput) (GameSession, error) {
	sessionID := strings.TrimSpace(input.ID)
	if sessionID == "" {
		return GameSession{}, errors.New("session id is required")
	}

	ancientOneID := strings.TrimSpace(input.AncientOneID)
	if ancientOneID == "" {
		return GameSession{}, errors.New("ancient one id is required")
	}

	ancientOneName := strings.TrimSpace(input.AncientOneName)
	if ancientOneName == "" {
		return GameSession{}, errors.New("ancient one name is required")
	}

	names := sanitizeNames(input.InvestigatorNames)
	if len(names) < 1 || len(names) > 8 {
		return GameSession{}, fmt.Errorf("investigator count must be between 1 and 8, got %d", len(names))
	}

	startedAt := input.Now.UTC()
	investigators := make([]InvestigatorState, 0, len(names))
	for index, name := range names {
		investigators = append(investigators, InvestigatorState{
			ID:                   fmt.Sprintf("investigator-%d", index+1),
			Name:                 name,
			LocationID:           setupPendingLocationID,
			SetupProfileResolved: false,
		})
	}

	session := GameSession{
		ID:     sessionID,
		Status: SessionStatusSetup,
		AncientOne: AncientOneState{
			ID:   ancientOneID,
			Name: ancientOneName,
		},
		Turn: TurnState{
			CurrentPhase:              PhaseUpkeep,
			Round:                     1,
			FirstPlayerInvestigatorID: investigators[0].ID,
			StartedAt:                 startedAt,
		},
		Board: BoardState{
			TerrorLevel: 0,
		},
		Investigators: investigators,
		CreatedAt:     startedAt,
		UpdatedAt:     startedAt,
	}
	session.appendAction(startedAt, ActionSessionCreated, "Session created", fmt.Sprintf("Ancient One: %s", ancientOneName), nil, map[string]string{
		"ancient_one_id": ancientOneID,
	})

	return session, nil
}

func sanitizeNames(names []string) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		clean := strings.TrimSpace(name)
		if clean != "" {
			result = append(result, clean)
		}
	}

	return result
}

func (s GameSession) Start(now time.Time) (GameSession, error) {
	switch s.Status {
	case SessionStatusSetup:
	case SessionStatusInProgress:
		return GameSession{}, ErrSessionAlreadyStarted
	default:
		return GameSession{}, fmt.Errorf("cannot start session from status %q", s.Status)
	}

	s.Status = SessionStatusInProgress
	s.Turn.StartedAt = now.UTC()
	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionSessionStarted, "Session started", "", nil, nil)
	return s, nil
}

func (s GameSession) AdvancePhase(now time.Time) (GameSession, error) {
	if s.Status != SessionStatusInProgress {
		if s.Status == SessionStatusSetup {
			return GameSession{}, ErrSessionNotStarted
		}

		return GameSession{}, fmt.Errorf("cannot advance phase from status %q", s.Status)
	}

	nextPhase, rolledRound, err := s.Turn.CurrentPhase.Next()
	if err != nil {
		return GameSession{}, err
	}

	s.Turn.CurrentPhase = nextPhase
	if rolledRound {
		s.Turn.Round++
		s.Turn.StartedAt = now.UTC()
	}

	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionPhaseAdvanced, "Phase advanced", "", nil, map[string]string{
		"phase": string(s.Turn.CurrentPhase),
		"round": fmt.Sprintf("%d", s.Turn.Round),
	})
	return s, nil
}

func (s GameSession) MoveInvestigator(now time.Time, investigatorID, locationID, note string) (GameSession, error) {
	locationID = strings.TrimSpace(locationID)
	if locationID == "" {
		return GameSession{}, errors.New("location id is required")
	}

	investigator, err := s.investigatorByID(strings.TrimSpace(investigatorID))
	if err != nil {
		return GameSession{}, err
	}

	investigator.LocationID = locationID
	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionInvestigatorMoved, "Investigator moved", strings.TrimSpace(note), investigator, map[string]string{
		"location_id": locationID,
	})
	return s, nil
}

func (s GameSession) AdjustInvestigator(now time.Time, input InvestigatorAdjustment) (GameSession, error) {
	investigator, err := s.investigatorByID(strings.TrimSpace(input.InvestigatorID))
	if err != nil {
		return GameSession{}, err
	}

	investigator.Stamina = applyBoundedDelta(investigator.Stamina, input.StaminaDelta, investigator.MaxStamina)
	investigator.Sanity = applyBoundedDelta(investigator.Sanity, input.SanityDelta, investigator.MaxSanity)
	investigator.Dollars = applyFloorDelta(investigator.Dollars, input.DollarsDelta)
	investigator.ClueTokens = applyFloorDelta(investigator.ClueTokens, input.ClueTokensDelta)
	investigator.FocusPoints = applyFloorDelta(investigator.FocusPoints, input.FocusPointsDelta)
	investigator.MovementPoints = applyFloorDelta(investigator.MovementPoints, input.MovementPointsDelta)
	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionInvestigatorAdjust, "Investigator adjusted", strings.TrimSpace(input.Note), investigator, map[string]string{
		"stamina_delta":         fmt.Sprintf("%d", input.StaminaDelta),
		"sanity_delta":          fmt.Sprintf("%d", input.SanityDelta),
		"dollars_delta":         fmt.Sprintf("%d", input.DollarsDelta),
		"clue_tokens_delta":     fmt.Sprintf("%d", input.ClueTokensDelta),
		"focus_points_delta":    fmt.Sprintf("%d", input.FocusPointsDelta),
		"movement_points_delta": fmt.Sprintf("%d", input.MovementPointsDelta),
	})
	return s, nil
}

func (s GameSession) RecordCardDraw(now time.Time, investigatorID, deck, cardName, note string) (GameSession, error) {
	deck = strings.TrimSpace(deck)
	if deck == "" {
		return GameSession{}, errors.New("deck is required")
	}

	cardName = strings.TrimSpace(cardName)
	if cardName == "" {
		return GameSession{}, errors.New("card name is required")
	}

	var investigator *InvestigatorState
	var err error
	if strings.TrimSpace(investigatorID) != "" {
		investigator, err = s.investigatorByID(strings.TrimSpace(investigatorID))
		if err != nil {
			return GameSession{}, err
		}
	}

	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionCardDrawn, "Card drawn", strings.TrimSpace(note), investigator, map[string]string{
		"deck":      deck,
		"card_name": cardName,
	})
	return s, nil
}

func (s GameSession) AddNote(now time.Time, investigatorID, text string) (GameSession, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return GameSession{}, errors.New("note text is required")
	}

	var investigator *InvestigatorState
	var err error
	if strings.TrimSpace(investigatorID) != "" {
		investigator, err = s.investigatorByID(strings.TrimSpace(investigatorID))
		if err != nil {
			return GameSession{}, err
		}
	}

	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionNoteAdded, "Note added", text, investigator, nil)
	return s, nil
}

func (s *GameSession) appendAction(now time.Time, actionType SessionActionType, summary, details string, investigator *InvestigatorState, metadata map[string]string) {
	action := SessionAction{
		ID:        fmt.Sprintf("action-%d", len(s.ActionLog)+1),
		Type:      actionType,
		Round:     s.Turn.Round,
		Phase:     s.Turn.CurrentPhase,
		Summary:   summary,
		Details:   details,
		Metadata:  metadata,
		CreatedAt: now.UTC(),
	}

	if investigator != nil {
		action.InvestigatorID = investigator.ID
		action.InvestigatorName = investigator.Name
	}

	s.ActionLog = append([]SessionAction{action}, s.ActionLog...)
}

func (s *GameSession) investigatorByID(investigatorID string) (*InvestigatorState, error) {
	for index := range s.Investigators {
		if s.Investigators[index].ID == investigatorID {
			return &s.Investigators[index], nil
		}
	}

	return nil, fmt.Errorf("%w: %s", ErrInvestigatorNotFound, investigatorID)
}

func applyFloorDelta(current, delta int) int {
	next := current + delta
	if next < 0 {
		return 0
	}

	return next
}

func applyBoundedDelta(current, delta, max int) int {
	next := applyFloorDelta(current, delta)
	if max > 0 && next > max {
		return max
	}

	return next
}
