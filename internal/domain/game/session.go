package game

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const setupPendingLocationID = "setup-pending"

var (
	ErrSessionAlreadyStarted = errors.New("сессия уже начата")
	ErrSessionNotStarted     = errors.New("сессия еще не начата")
	ErrInvestigatorNotFound  = errors.New("сыщик не найден")
	ErrActionNotFound        = errors.New("запись не найдена")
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
	TerrorLevel int          `json:"terror_level"`
	Enemies     []EnemyState `json:"enemies"`
}

type EnemyState struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	LocationID            string `json:"location_id,omitempty"`
	EngagedInvestigatorID string `json:"engaged_investigator_id,omitempty"`
	Exhausted             bool   `json:"exhausted"`
	Damage                int    `json:"damage"`
	Doom                  int    `json:"doom"`
}

type SessionActionType string

const (
	ActionSessionCreated     SessionActionType = "session_created"
	ActionSessionStarted     SessionActionType = "session_started"
	ActionSessionRenamed     SessionActionType = "session_renamed"
	ActionTableStateUpdated  SessionActionType = "table_state_updated"
	ActionPhaseAdvanced      SessionActionType = "phase_advanced"
	ActionInvestigatorMoved  SessionActionType = "investigator_moved"
	ActionInvestigatorAdjust SessionActionType = "investigator_adjusted"
	ActionCardDrawn          SessionActionType = "card_drawn"
	ActionNoteAdded          SessionActionType = "note_added"
)

type InvestigatorState struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	Role                 string `json:"role,omitempty"`
	Passive              string `json:"passive,omitempty"`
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

type InvestigatorProfile struct {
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

type TableStateUpdate struct {
	Doom                      int
	Awakened                  bool
	TerrorLevel               int
	FirstPlayerInvestigatorID string
}

type GameSession struct {
	ID            string              `json:"id"`
	Name          string              `json:"name"`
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
	Name              string
	AncientOneID      string
	AncientOneName    string
	InvestigatorNames []string
	Now               time.Time
}

func NewGameSession(input NewGameSessionInput) (GameSession, error) {
	sessionID := strings.TrimSpace(input.ID)
	if sessionID == "" {
		return GameSession{}, errors.New("нужен идентификатор сессии")
	}

	ancientOneID := strings.TrimSpace(input.AncientOneID)
	if ancientOneID == "" {
		return GameSession{}, errors.New("нужен идентификатор Древнего")
	}

	ancientOneName := strings.TrimSpace(input.AncientOneName)
	if ancientOneName == "" {
		return GameSession{}, errors.New("нужно имя Древнего")
	}

	sessionName := sanitizeSessionName(input.Name, ancientOneName)

	names := sanitizeNames(input.InvestigatorNames)
	if len(names) < 1 || len(names) > 8 {
		return GameSession{}, fmt.Errorf("число сыщиков должно быть от 1 до 8, сейчас %d", len(names))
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
		Name:   sessionName,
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
			Enemies:     []EnemyState{},
		},
		Investigators: investigators,
		CreatedAt:     startedAt,
		UpdatedAt:     startedAt,
	}
	session.appendAction(startedAt, ActionSessionCreated, "Сессия создана", fmt.Sprintf("Древний: %s", ancientOneName), nil, map[string]string{
		"ancient_one_id": ancientOneID,
		"session_name":   sessionName,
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
		return GameSession{}, fmt.Errorf("нельзя начать сессию со статусом %q", s.Status)
	}

	s.Status = SessionStatusInProgress
	s.Turn.StartedAt = now.UTC()
	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionSessionStarted, "Сессия начата", "", nil, nil)
	return s, nil
}

func (s GameSession) Rename(now time.Time, name string) (GameSession, error) {
	name = sanitizeSessionName(name, s.AncientOne.Name)
	if name == s.Name {
		return s, nil
	}

	previous := s.Name
	s.Name = name
	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionSessionRenamed, "Сессия переименована", name, nil, map[string]string{
		"previous_name": previous,
	})
	return s, nil
}

func (s GameSession) AdvancePhase(now time.Time) (GameSession, error) {
	if s.Status != SessionStatusInProgress {
		if s.Status == SessionStatusSetup {
			return GameSession{}, ErrSessionNotStarted
		}

		return GameSession{}, fmt.Errorf("нельзя перейти к следующей фазе из статуса %q", s.Status)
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
	s.appendAction(now, ActionPhaseAdvanced, "Фаза переключена", "", nil, map[string]string{
		"phase": string(s.Turn.CurrentPhase),
		"round": fmt.Sprintf("%d", s.Turn.Round),
	})
	return s, nil
}

func (s GameSession) MoveInvestigator(now time.Time, investigatorID, locationID, note string) (GameSession, error) {
	locationID = strings.TrimSpace(locationID)
	if locationID == "" {
		return GameSession{}, errors.New("нужен идентификатор локации")
	}

	investigator, err := s.investigatorByID(strings.TrimSpace(investigatorID))
	if err != nil {
		return GameSession{}, err
	}

	investigator.LocationID = locationID
	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionInvestigatorMoved, "Сыщик перемещен", strings.TrimSpace(note), investigator, map[string]string{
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
	s.appendAction(now, ActionInvestigatorAdjust, "Параметры сыщика изменены", strings.TrimSpace(input.Note), investigator, map[string]string{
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
		return GameSession{}, errors.New("нужно указать колоду")
	}

	cardName = strings.TrimSpace(cardName)
	if cardName == "" {
		return GameSession{}, errors.New("нужно указать название карты")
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
	s.appendAction(now, ActionCardDrawn, "Карта записана", strings.TrimSpace(note), investigator, map[string]string{
		"deck":      deck,
		"card_name": cardName,
	})
	return s, nil
}

func (s GameSession) AddNote(now time.Time, investigatorID, text string) (GameSession, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return GameSession{}, errors.New("нужен текст заметки")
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
	s.appendAction(now, ActionNoteAdded, "Заметка добавлена", text, investigator, nil)
	return s, nil
}

func (s GameSession) UpdateInvestigatorProfile(now time.Time, profile InvestigatorProfile) (GameSession, error) {
	investigator, err := s.investigatorByID(strings.TrimSpace(profile.InvestigatorID))
	if err != nil {
		return GameSession{}, err
	}

	name := strings.TrimSpace(profile.Name)
	if name != "" {
		investigator.Name = name
	}

	investigator.Role = strings.TrimSpace(profile.Role)
	investigator.Passive = strings.TrimSpace(profile.Passive)
	investigator.HomeLocationID = strings.TrimSpace(profile.HomeLocationID)

	maxStamina := applyFloorValue(profile.MaxStamina)
	maxSanity := applyFloorValue(profile.MaxSanity)

	investigator.MaxStamina = maxStamina
	investigator.Stamina = clampResource(profile.Stamina, maxStamina)
	investigator.MaxSanity = maxSanity
	investigator.Sanity = clampResource(profile.Sanity, maxSanity)
	investigator.Dollars = applyFloorValue(profile.Dollars)
	investigator.ClueTokens = applyFloorValue(profile.ClueTokens)
	investigator.FocusPoints = applyFloorValue(profile.FocusPoints)
	investigator.MovementPoints = applyFloorValue(profile.MovementPoints)

	locationID := strings.TrimSpace(profile.LocationID)
	if locationID == "" {
		locationID = setupPendingLocationID
	}
	investigator.LocationID = locationID
	investigator.Delayed = profile.Delayed
	investigator.LostInTimeAndSpace = profile.LostInTimeAndSpace
	investigator.SetupProfileResolved = profileResolved(*investigator)

	s.UpdatedAt = now.UTC()
	return s, nil
}

func (s GameSession) UpdateTableState(now time.Time, update TableStateUpdate) (GameSession, error) {
	firstPlayerID := strings.TrimSpace(update.FirstPlayerInvestigatorID)
	if firstPlayerID == "" {
		return GameSession{}, errors.New("нужен идентификатор первого игрока")
	}

	firstPlayer, err := s.investigatorByID(firstPlayerID)
	if err != nil {
		return GameSession{}, err
	}

	s.AncientOne.Doom = applyFloorValue(update.Doom)
	s.AncientOne.Awakened = update.Awakened
	s.Board.TerrorLevel = applyFloorValue(update.TerrorLevel)
	s.Turn.FirstPlayerInvestigatorID = firstPlayer.ID
	s.UpdatedAt = now.UTC()
	s.appendAction(now, ActionTableStateUpdated, "Состояние стола обновлено", "", nil, map[string]string{
		"doom":                         fmt.Sprintf("%d", s.AncientOne.Doom),
		"awakened":                     fmt.Sprintf("%t", s.AncientOne.Awakened),
		"terror_level":                 fmt.Sprintf("%d", s.Board.TerrorLevel),
		"first_player_investigator_id": firstPlayer.ID,
		"first_player_name":            firstPlayer.Name,
	})
	return s, nil
}

func (s GameSession) UpdateActionDetails(now time.Time, actionID, details string) (GameSession, error) {
	action, err := s.actionByID(strings.TrimSpace(actionID))
	if err != nil {
		return GameSession{}, err
	}

	details = strings.TrimSpace(details)
	if action.Type == ActionNoteAdded && details == "" {
		return GameSession{}, errors.New("нужен текст заметки")
	}

	action.Details = details
	s.UpdatedAt = now.UTC()
	return s, nil
}

func (s GameSession) DeleteAction(now time.Time, actionID string) (GameSession, error) {
	actionID = strings.TrimSpace(actionID)
	if actionID == "" {
		return GameSession{}, errors.New("нужен идентификатор записи")
	}

	for index := range s.ActionLog {
		if s.ActionLog[index].ID != actionID {
			continue
		}

		s.ActionLog = append(s.ActionLog[:index], s.ActionLog[index+1:]...)
		s.UpdatedAt = now.UTC()
		return s, nil
	}

	return GameSession{}, fmt.Errorf("%w: %s", ErrActionNotFound, actionID)
}

func (s GameSession) ClearActionLog(now time.Time) GameSession {
	s.ActionLog = []SessionAction{}
	s.UpdatedAt = now.UTC()
	return s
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

func (s *GameSession) actionByID(actionID string) (*SessionAction, error) {
	for index := range s.ActionLog {
		if s.ActionLog[index].ID == actionID {
			return &s.ActionLog[index], nil
		}
	}

	return nil, fmt.Errorf("%w: %s", ErrActionNotFound, actionID)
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

func applyFloorValue(value int) int {
	if value < 0 {
		return 0
	}

	return value
}

func clampResource(current, max int) int {
	current = applyFloorValue(current)
	if max > 0 && current > max {
		return max
	}

	return current
}

func sanitizeSessionName(name, ancientOneName string) string {
	name = strings.TrimSpace(name)
	if name != "" {
		return name
	}

	return fmt.Sprintf("Стол: %s", ancientOneName)
}

func profileResolved(investigator InvestigatorState) bool {
	return strings.TrimSpace(investigator.HomeLocationID) != "" &&
		strings.TrimSpace(investigator.LocationID) != "" &&
		investigator.LocationID != setupPendingLocationID &&
		investigator.MaxStamina > 0 &&
		investigator.MaxSanity > 0
}
