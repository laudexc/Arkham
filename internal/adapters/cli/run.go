package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/laudexc/Arkham/internal/app/session"
)

type sessionService interface {
	CreateSession(ctx context.Context, input session.CreateSessionInput) (session.CreateSessionResult, error)
	GetSession(ctx context.Context, sessionID string) (session.GetSessionResult, error)
	ListSessions(ctx context.Context) (session.ListSessionsResult, error)
	StartSession(ctx context.Context, sessionID string) (session.StartSessionResult, error)
	AdvancePhase(ctx context.Context, sessionID string) (session.AdvancePhaseResult, error)
}

func Run(ctx context.Context, args []string, out io.Writer, service sessionService) error {
	if len(args) == 0 {
		printUsage(out)
		return nil
	}

	switch args[0] {
	case "new":
		return runNew(ctx, args[1:], out, service)
	case "show":
		return runShow(ctx, args[1:], out, service)
	case "list":
		return runList(ctx, out, service)
	case "start":
		return runStart(ctx, args[1:], out, service)
	case "advance":
		return runAdvance(ctx, args[1:], out, service)
	case "help", "-h", "--help":
		printUsage(out)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runNew(ctx context.Context, args []string, out io.Writer, service sessionService) error {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	ancientOneID := fs.String("ancient-one", "", "ancient one id")
	scenarioID := fs.String("scenario", "", "deprecated alias for ancient one id")
	investigatorsRaw := fs.String("investigators", "", "comma-separated investigator names")

	if err := fs.Parse(args); err != nil {
		return err
	}

	names := parseInvestigatorNames(*investigatorsRaw)
	if len(names) == 0 {
		names = []string{"Amanda Sharpe"}
	}

	result, err := service.CreateSession(ctx, session.CreateSessionInput{
		AncientOneID:      firstNonEmpty(strings.TrimSpace(*ancientOneID), strings.TrimSpace(*scenarioID)),
		InvestigatorNames: names,
	})
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Created session %s\n", result.Session.ID)
	fmt.Fprintf(out, "Ancient One: %s\n", result.Session.AncientOne.Name)
	fmt.Fprintf(out, "Phase: %s\n", result.Session.Turn.CurrentPhase)
	fmt.Fprintf(out, "Investigators:\n")
	for _, investigator := range result.Session.Investigators {
		fmt.Fprintf(out, "- %s (location=%s, setup_profile_resolved=%t)\n", investigator.Name, investigator.LocationID, investigator.SetupProfileResolved)
	}

	return nil
}

func runList(ctx context.Context, out io.Writer, service sessionService) error {
	result, err := service.ListSessions(ctx)
	if err != nil {
		return err
	}

	if len(result.Sessions) == 0 {
		fmt.Fprintln(out, "No sessions found")
		return nil
	}

	for _, gameSession := range result.Sessions {
		fmt.Fprintf(
			out,
			"%s | %s | %s | investigators=%d | updated=%s\n",
			gameSession.ID,
			gameSession.Status,
			gameSession.AncientOne.Name,
			len(gameSession.Investigators),
			gameSession.UpdatedAt.Format("2006-01-02 15:04:05Z07:00"),
		)
	}

	return nil
}

func runShow(ctx context.Context, args []string, out io.Writer, service sessionService) error {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	sessionID := fs.String("id", "", "session id")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*sessionID) == "" {
		return errors.New("show requires -id")
	}

	result, err := service.GetSession(ctx, *sessionID)
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Session: %s\n", result.Session.ID)
	fmt.Fprintf(out, "Status: %s\n", result.Session.Status)
	fmt.Fprintf(out, "Ancient One: %s\n", result.Session.AncientOne.Name)
	fmt.Fprintf(out, "Round: %d\n", result.Session.Turn.Round)
	fmt.Fprintf(out, "Phase: %s\n", result.Session.Turn.CurrentPhase)
	for _, investigator := range result.Session.Investigators {
		fmt.Fprintf(out, "- %s at %s (clues=%d, dollars=%d, profile_resolved=%t)\n", investigator.Name, investigator.LocationID, investigator.ClueTokens, investigator.Dollars, investigator.SetupProfileResolved)
	}

	return nil
}

func runStart(ctx context.Context, args []string, out io.Writer, service sessionService) error {
	sessionID, err := parseSessionIDFlag("start", args)
	if err != nil {
		return err
	}

	result, err := service.StartSession(ctx, sessionID)
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Started session %s\n", result.Session.ID)
	fmt.Fprintf(out, "Status: %s\n", result.Session.Status)
	fmt.Fprintf(out, "Round: %d\n", result.Session.Turn.Round)
	fmt.Fprintf(out, "Phase: %s\n", result.Session.Turn.CurrentPhase)
	return nil
}

func runAdvance(ctx context.Context, args []string, out io.Writer, service sessionService) error {
	sessionID, err := parseSessionIDFlag("advance", args)
	if err != nil {
		return err
	}

	result, err := service.AdvancePhase(ctx, sessionID)
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Advanced session %s\n", result.Session.ID)
	fmt.Fprintf(out, "Round: %d\n", result.Session.Turn.Round)
	fmt.Fprintf(out, "Phase: %s\n", result.Session.Turn.CurrentPhase)
	return nil
}

func parseSessionIDFlag(command string, args []string) (string, error) {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	sessionID := fs.String("id", "", "session id")
	if err := fs.Parse(args); err != nil {
		return "", err
	}

	if strings.TrimSpace(*sessionID) == "" {
		return "", fmt.Errorf("%s requires -id", command)
	}

	return *sessionID, nil
}

func parseInvestigatorNames(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name != "" {
			names = append(names, name)
		}
	}

	return names
}

func printUsage(out io.Writer) {
	fmt.Fprintln(out, "Arkham CLI")
	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "Commands:")
	fmt.Fprintln(out, "  new  -ancient-one base/azathoth -investigators \"Amanda Sharpe,Joe Diamond\"")
	fmt.Fprintln(out, "  show -id <session-id>")
	fmt.Fprintln(out, "  list")
	fmt.Fprintln(out, "  start -id <session-id>")
	fmt.Fprintln(out, "  advance -id <session-id>")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}

	return ""
}
