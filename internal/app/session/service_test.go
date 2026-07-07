package session

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/laudexc/Arkham/internal/adapters/memory"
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
