package filesystem

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/laudexc/Arkham/internal/domain/game"
	"github.com/stretchr/testify/require"
)

func TestSessionRepositoryPersistsAndListsSessions(t *testing.T) {
	repository, err := NewSessionRepository(t.TempDir())
	require.NoError(t, err)

	now := time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC)
	first, err := game.NewGameSession(game.NewGameSessionInput{
		ID:                "session-1",
		AncientOneID:      "base/azathoth",
		AncientOneName:    "Azathoth",
		InvestigatorNames: []string{"Amanda Sharpe"},
		Now:               now,
	})
	require.NoError(t, err)

	second, err := game.NewGameSession(game.NewGameSessionInput{
		ID:                "session-2",
		AncientOneID:      "base/azathoth",
		AncientOneName:    "Azathoth",
		InvestigatorNames: []string{"Joe Diamond"},
		Now:               now.Add(time.Hour),
	})
	require.NoError(t, err)

	require.NoError(t, repository.Save(context.Background(), first))
	require.NoError(t, repository.Save(context.Background(), second))

	loaded, err := repository.Get(context.Background(), "session-1")
	require.NoError(t, err)
	require.Equal(t, "session-1", loaded.ID)
	require.Len(t, loaded.ActionLog, 1)

	list, err := repository.List(context.Background())
	require.NoError(t, err)
	require.Len(t, list, 2)
	require.Equal(t, "session-2", list[0].ID)
	require.Equal(t, "session-1", list[1].ID)
}

func TestSessionRepositoryNormalizesMissingActionLog(t *testing.T) {
	dir := t.TempDir()
	repository, err := NewSessionRepository(dir)
	require.NoError(t, err)

	payload := map[string]any{
		"id":      "legacy-session",
		"status":  "setup",
		"ancient_one": map[string]any{"id": "base/azathoth", "name": "Azathoth"},
		"turn":    map[string]any{"current_phase": "upkeep", "round": 1, "started_at": time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC)},
		"board":   map[string]any{"terror_level": 0},
		"investigators": []map[string]any{{"id": "investigator-1", "name": "Amanda Sharpe"}},
		"created_at": time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC),
		"updated_at": time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC),
	}

	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(dir, "legacy-session.json"), raw, 0o644)
	require.NoError(t, err)

	session, err := repository.Get(context.Background(), "legacy-session")
	require.NoError(t, err)
	require.NotNil(t, session.ActionLog)
	require.Len(t, session.ActionLog, 0)
}

func TestSessionRepositoryRejectsPathTraversalSessionID(t *testing.T) {
	repository, err := NewSessionRepository(t.TempDir())
	require.NoError(t, err)

	_, err = repository.Get(context.Background(), "..\\outside")
	require.Error(t, err)
	require.ErrorContains(t, err, "invalid session id")
}
