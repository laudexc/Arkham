package postgres

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/laudexc/Arkham/internal/domain/game"
	"github.com/laudexc/Arkham/internal/ports"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type OpenConfig struct {
	DSN         string
	MaxConns    int32
	AutoMigrate bool
}

type SessionRepository struct {
	pool *pgxpool.Pool
}

func OpenSessionRepository(ctx context.Context, cfg OpenConfig) (*SessionRepository, error) {
	poolConfig, err := pgxpool.ParseConfig(strings.TrimSpace(cfg.DSN))
	if err != nil {
		return nil, fmt.Errorf("parse postgres dsn: %w", err)
	}

	if cfg.MaxConns > 0 {
		poolConfig.MaxConns = cfg.MaxConns
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("open postgres pool: %w", err)
	}

	repository := &SessionRepository{pool: pool}
	if err := repository.pool.Ping(ctx); err != nil {
		_ = repository.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if cfg.AutoMigrate {
		if err := repository.ensureSchema(ctx); err != nil {
			_ = repository.Close()
			return nil, err
		}
	}

	return repository, nil
}

func (r *SessionRepository) Close() error {
	r.pool.Close()
	return nil
}

func (r *SessionRepository) Save(ctx context.Context, session game.GameSession) error {
	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal session payload: %w", err)
	}

	const query = `
INSERT INTO game_sessions (
    id,
    status,
    ancient_one_id,
    ancient_one_name,
    current_phase,
    turn_number,
    payload,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9)
ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    ancient_one_id = EXCLUDED.ancient_one_id,
    ancient_one_name = EXCLUDED.ancient_one_name,
    current_phase = EXCLUDED.current_phase,
    turn_number = EXCLUDED.turn_number,
    payload = EXCLUDED.payload,
    updated_at = EXCLUDED.updated_at
`

	_, err = r.pool.Exec(
		ctx,
		query,
		session.ID,
		string(session.Status),
		session.AncientOne.ID,
		session.AncientOne.Name,
		string(session.Turn.CurrentPhase),
		session.Turn.Round,
		payload,
		session.CreatedAt,
		session.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("save session %s: %w", session.ID, err)
	}

	return nil
}

func (r *SessionRepository) Get(ctx context.Context, sessionID string) (game.GameSession, error) {
	const query = `
SELECT payload
FROM game_sessions
WHERE id = $1
`

	var payload []byte
	if err := r.pool.QueryRow(ctx, query, sessionID).Scan(&payload); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return game.GameSession{}, ports.ErrSessionNotFound
		}
		return game.GameSession{}, fmt.Errorf("get session %s: %w", sessionID, err)
	}

	return decodeSession(payload)
}

func (r *SessionRepository) List(ctx context.Context) ([]game.GameSession, error) {
	const query = `
SELECT payload
FROM game_sessions
ORDER BY updated_at DESC
`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	sessions := make([]game.GameSession, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan session payload: %w", err)
		}

		session, err := decodeSession(payload)
		if err != nil {
			return nil, err
		}

		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}

	return sessions, nil
}

func (r *SessionRepository) Delete(ctx context.Context, sessionID string) error {
	const query = `
DELETE FROM game_sessions
WHERE id = $1
`

	tag, err := r.pool.Exec(ctx, query, sessionID)
	if err != nil {
		return fmt.Errorf("delete session %s: %w", sessionID, err)
	}
	if tag.RowsAffected() == 0 {
		return ports.ErrSessionNotFound
	}

	return nil
}

func (r *SessionRepository) ensureSchema(ctx context.Context) error {
	entries, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("list postgres migrations: %w", err)
	}

	for _, name := range entries {
		migration, err := migrationFiles.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read postgres migration %s: %w", name, err)
		}

		if _, err := r.pool.Exec(ctx, string(migration)); err != nil {
			return fmt.Errorf("apply postgres migration %s: %w", name, err)
		}
	}

	return nil
}

func decodeSession(payload []byte) (game.GameSession, error) {
	var session game.GameSession
	if err := json.Unmarshal(payload, &session); err != nil {
		return game.GameSession{}, fmt.Errorf("decode session payload: %w", err)
	}

	if strings.TrimSpace(session.AncientOne.ID) != "" {
		if session.ActionLog == nil {
			session.ActionLog = []game.SessionAction{}
		}
		if session.Board.Enemies == nil {
			session.Board.Enemies = []game.EnemyState{}
		}
		return session, nil
	}

	var legacy legacyGameSession
	if err := json.Unmarshal(payload, &legacy); err != nil {
		return game.GameSession{}, fmt.Errorf("decode legacy session payload: %w", err)
	}

	return legacy.toCurrent(), nil
}

type legacyGameSession struct {
	ID            string                    `json:"id"`
	Status        game.SessionStatus        `json:"status"`
	Scenario      legacyScenarioState       `json:"scenario"`
	Investigators []legacyInvestigatorState `json:"investigators"`
	Enemies       []legacyEnemyState        `json:"enemies"`
	CreatedAt     time.Time                 `json:"created_at"`
	UpdatedAt     time.Time                 `json:"updated_at"`
}

type legacyScenarioState struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	CurrentPhase game.Phase `json:"current_phase"`
	Round        int        `json:"round"`
	StartedAt    time.Time  `json:"started_at"`
}

type legacyInvestigatorState struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Health     int    `json:"health"`
	Sanity     int    `json:"sanity"`
	Damage     int    `json:"damage"`
	Horror     int    `json:"horror"`
	Resources  int    `json:"resources"`
	LocationID string `json:"location_id"`
}

type legacyEnemyState struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	LocationID            string `json:"location_id"`
	EngagedInvestigatorID string `json:"engaged_investigator_id"`
	Exhausted             bool   `json:"exhausted"`
	Damage                int    `json:"damage"`
	Doom                  int    `json:"doom"`
}

func (session legacyGameSession) toCurrent() game.GameSession {
	investigators := make([]game.InvestigatorState, 0, len(session.Investigators))
	for _, investigator := range session.Investigators {
		stamina := investigator.Health - investigator.Damage
		if stamina < 0 {
			stamina = 0
		}

		sanity := investigator.Sanity - investigator.Horror
		if sanity < 0 {
			sanity = 0
		}

		investigators = append(investigators, game.InvestigatorState{
			ID:                   investigator.ID,
			Name:                 investigator.Name,
			MaxStamina:           investigator.Health,
			Stamina:              stamina,
			MaxSanity:            investigator.Sanity,
			Sanity:               sanity,
			Dollars:              investigator.Resources,
			LocationID:           investigator.LocationID,
			SetupProfileResolved: true,
		})
	}

	firstPlayerInvestigatorID := ""
	if len(investigators) > 0 {
		firstPlayerInvestigatorID = investigators[0].ID
	}

	return game.GameSession{
		ID:     session.ID,
		Name:   strings.TrimSpace(session.Scenario.Title) + " table",
		Status: session.Status,
		AncientOne: game.AncientOneState{
			ID:   session.Scenario.ID,
			Name: session.Scenario.Title,
		},
		Turn: game.TurnState{
			CurrentPhase:              normalizeLegacyPhase(session.Scenario.CurrentPhase),
			Round:                     session.Scenario.Round,
			FirstPlayerInvestigatorID: firstPlayerInvestigatorID,
			StartedAt:                 session.Scenario.StartedAt,
		},
		Board: game.BoardState{
			Enemies: convertLegacyEnemies(session.Enemies),
		},
		Investigators: investigators,
		ActionLog:     []game.SessionAction{},
		CreatedAt:     session.CreatedAt,
		UpdatedAt:     session.UpdatedAt,
	}
}

func convertLegacyEnemies(enemies []legacyEnemyState) []game.EnemyState {
	if len(enemies) == 0 {
		return []game.EnemyState{}
	}

	result := make([]game.EnemyState, 0, len(enemies))
	for _, enemy := range enemies {
		result = append(result, game.EnemyState{
			ID:                    enemy.ID,
			Name:                  enemy.Name,
			LocationID:            enemy.LocationID,
			EngagedInvestigatorID: enemy.EngagedInvestigatorID,
			Exhausted:             enemy.Exhausted,
			Damage:                enemy.Damage,
			Doom:                  enemy.Doom,
		})
	}

	return result
}

func normalizeLegacyPhase(phase game.Phase) game.Phase {
	switch phase {
	case "investigation":
		return game.PhaseMovement
	case "enemy":
		return game.PhaseArkhamEncounters
	default:
		return phase
	}
}
