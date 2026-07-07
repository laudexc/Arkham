package session

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/laudexc/Arkham/internal/adapters/memory"
	"github.com/laudexc/Arkham/internal/domain/game"
	"github.com/stretchr/testify/require"
)

func TestCreateSession(t *testing.T) {
	repo := memory.NewSessionRepository()
	service := NewService(repo)
	service.now = func() time.Time { return time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC) }
	service.newID = func() (string, error) { return "session-1", nil }

	result, err := service.CreateSession(context.Background(), CreateSessionInput{
		AncientOneID:      "",
		InvestigatorNames: []string{"Amanda Sharpe", "Joe Diamond"},
	})
	require.NoError(t, err)
	require.Equal(t, "session-1", result.Session.ID)
	require.Equal(t, "Azathoth", result.Session.AncientOne.Name)
	require.Equal(t, 1, result.Session.Turn.Round)

	gotNames := []string{
		result.Session.Investigators[0].Name,
		result.Session.Investigators[1].Name,
	}
	if diff := cmp.Diff([]string{"Amanda Sharpe", "Joe Diamond"}, gotNames); diff != "" {
		t.Fatalf("unexpected investigator names (-want +got):\n%s", diff)
	}
}

func TestCreateSessionRejectsTooManyInvestigators(t *testing.T) {
	repo := memory.NewSessionRepository()
	service := NewService(repo)
	service.newID = func() (string, error) { return "session-1", nil }

	_, err := service.CreateSession(context.Background(), CreateSessionInput{
		InvestigatorNames: []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"},
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "between 1 and 8")
}

func TestListSessionsReturnsNewestFirst(t *testing.T) {
	repo := memory.NewSessionRepository()
	service := NewService(repo)

	firstTime := time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC)
	secondTime := firstTime.Add(2 * time.Hour)

	service.now = func() time.Time { return firstTime }
	service.newID = func() (string, error) { return "session-1", nil }
	_, err := service.CreateSession(context.Background(), CreateSessionInput{
		InvestigatorNames: []string{"Amanda Sharpe"},
	})
	require.NoError(t, err)

	service.now = func() time.Time { return secondTime }
	service.newID = func() (string, error) { return "session-2", nil }
	_, err = service.CreateSession(context.Background(), CreateSessionInput{
		InvestigatorNames: []string{"Joe Diamond"},
	})
	require.NoError(t, err)

	result, err := service.ListSessions(context.Background())
	require.NoError(t, err)
	require.Len(t, result.Sessions, 2)
	require.Equal(t, "session-2", result.Sessions[0].ID)
	require.Equal(t, "session-1", result.Sessions[1].ID)
}

func TestStartSession(t *testing.T) {
	repo := memory.NewSessionRepository()
	service := NewService(repo)

	createdAt := time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC)
	startedAt := createdAt.Add(15 * time.Minute)

	service.now = func() time.Time { return createdAt }
	service.newID = func() (string, error) { return "session-1", nil }
	created, err := service.CreateSession(context.Background(), CreateSessionInput{
		InvestigatorNames: []string{"Amanda Sharpe"},
	})
	require.NoError(t, err)
	require.Equal(t, game.SessionStatusSetup, created.Session.Status)

	service.now = func() time.Time { return startedAt }
	started, err := service.StartSession(context.Background(), created.Session.ID)
	require.NoError(t, err)
	require.Equal(t, game.SessionStatusInProgress, started.Session.Status)
	require.Equal(t, game.PhaseUpkeep, started.Session.Turn.CurrentPhase)
	require.True(t, started.Session.Turn.StartedAt.Equal(startedAt))
	require.True(t, started.Session.UpdatedAt.Equal(startedAt))
}

func TestAdvancePhaseRequiresStartedSession(t *testing.T) {
	repo := memory.NewSessionRepository()
	service := NewService(repo)
	service.now = func() time.Time { return time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC) }
	service.newID = func() (string, error) { return "session-1", nil }

	created, err := service.CreateSession(context.Background(), CreateSessionInput{
		InvestigatorNames: []string{"Amanda Sharpe"},
	})
	require.NoError(t, err)

	_, err = service.AdvancePhase(context.Background(), created.Session.ID)
	require.ErrorIs(t, err, ErrSessionNotStarted)
}

func TestAdvancePhaseCyclesRound(t *testing.T) {
	repo := memory.NewSessionRepository()
	service := NewService(repo)

	baseTime := time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return baseTime }
	service.newID = func() (string, error) { return "session-1", nil }

	created, err := service.CreateSession(context.Background(), CreateSessionInput{
		InvestigatorNames: []string{"Amanda Sharpe"},
	})
	require.NoError(t, err)

	service.now = func() time.Time { return baseTime.Add(time.Minute) }
	_, err = service.StartSession(context.Background(), created.Session.ID)
	require.NoError(t, err)

	expected := []struct {
		phase game.Phase
		round int
	}{
		{phase: game.PhaseMovement, round: 1},
		{phase: game.PhaseArkhamEncounters, round: 1},
		{phase: game.PhaseOtherWorldEncounters, round: 1},
		{phase: game.PhaseMythos, round: 1},
		{phase: game.PhaseUpkeep, round: 2},
	}

	for index, want := range expected {
		phaseTime := baseTime.Add(time.Duration(index+2) * time.Minute)
		service.now = func() time.Time { return phaseTime }

		result, advanceErr := service.AdvancePhase(context.Background(), created.Session.ID)
		require.NoError(t, advanceErr)
		require.Equal(t, want.phase, result.Session.Turn.CurrentPhase)
		require.Equal(t, want.round, result.Session.Turn.Round)
		if want.phase == game.PhaseUpkeep {
			require.True(t, result.Session.Turn.StartedAt.Equal(phaseTime))
		}
	}
}

func TestMoveAdjustDrawAndNotePersistInSession(t *testing.T) {
	repo := memory.NewSessionRepository()
	service := NewService(repo)

	baseTime := time.Date(2026, time.July, 7, 10, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return baseTime }
	service.newID = func() (string, error) { return "session-1", nil }

	created, err := service.CreateSession(context.Background(), CreateSessionInput{
		InvestigatorNames: []string{"Amanda Sharpe"},
	})
	require.NoError(t, err)
	investigatorID := created.Session.Investigators[0].ID

	service.now = func() time.Time { return baseTime.Add(time.Minute) }
	moved, err := service.MoveInvestigator(context.Background(), MoveInvestigatorInput{
		SessionID:      created.Session.ID,
		InvestigatorID: investigatorID,
		LocationID:     "merchant-district",
		Note:           "Moved by hand on the real board",
	})
	require.NoError(t, err)
	require.Equal(t, "merchant-district", moved.Session.Investigators[0].LocationID)
	require.Equal(t, game.ActionInvestigatorMoved, moved.Session.ActionLog[0].Type)

	service.now = func() time.Time { return baseTime.Add(2 * time.Minute) }
	adjusted, err := service.AdjustInvestigator(context.Background(), AdjustInvestigatorInput{
		SessionID:       created.Session.ID,
		InvestigatorID:  investigatorID,
		DollarsDelta:    3,
		ClueTokensDelta: 1,
		StaminaDelta:    -1,
		Note:            "Bought supplies and took damage",
	})
	require.NoError(t, err)
	require.Equal(t, 3, adjusted.Session.Investigators[0].Dollars)
	require.Equal(t, 1, adjusted.Session.Investigators[0].ClueTokens)
	require.Equal(t, 0, adjusted.Session.Investigators[0].Stamina)
	require.Equal(t, game.ActionInvestigatorAdjust, adjusted.Session.ActionLog[0].Type)

	service.now = func() time.Time { return baseTime.Add(3 * time.Minute) }
	drawn, err := service.RecordCardDraw(context.Background(), RecordCardDrawInput{
		SessionID:      created.Session.ID,
		InvestigatorID: investigatorID,
		Deck:           "common-items",
		CardName:       ".38 Revolver",
		Note:           "Shop purchase",
	})
	require.NoError(t, err)
	require.Equal(t, game.ActionCardDrawn, drawn.Session.ActionLog[0].Type)
	require.Equal(t, "common-items", drawn.Session.ActionLog[0].Metadata["deck"])

	service.now = func() time.Time { return baseTime.Add(4 * time.Minute) }
	noted, err := service.AddNote(context.Background(), AddNoteInput{
		SessionID: created.Session.ID,
		Text:      "Gate opened in the woods",
	})
	require.NoError(t, err)
	require.Equal(t, game.ActionNoteAdded, noted.Session.ActionLog[0].Type)
	require.Equal(t, "Gate opened in the woods", noted.Session.ActionLog[0].Details)
	require.Len(t, noted.Session.ActionLog, 5)
}
