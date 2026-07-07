package filesystem

import (
	"context"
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
