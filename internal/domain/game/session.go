package game

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const setupPendingLocationID = "setup-pending"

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

type GameSession struct {
	ID            string              `json:"id"`
	Status        SessionStatus       `json:"status"`
	AncientOne    AncientOneState     `json:"ancient_one"`
	Turn          TurnState           `json:"turn"`
	Board         BoardState          `json:"board"`
	Investigators []InvestigatorState `json:"investigators"`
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

	return GameSession{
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
	}, nil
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
