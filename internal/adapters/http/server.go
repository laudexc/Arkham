package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/laudexc/Arkham/internal/adapters/logging"
	"github.com/laudexc/Arkham/internal/app/session"
	"go.uber.org/zap"
)

type sessionService interface {
	CreateSession(ctx context.Context, input session.CreateSessionInput) (session.CreateSessionResult, error)
	GetSession(ctx context.Context, sessionID string) (session.GetSessionResult, error)
	ListSessions(ctx context.Context) (session.ListSessionsResult, error)
	StartSession(ctx context.Context, sessionID string) (session.StartSessionResult, error)
	AdvancePhase(ctx context.Context, sessionID string) (session.AdvancePhaseResult, error)
	AddNote(ctx context.Context, input session.AddNoteInput) (session.AddNoteResult, error)
	MoveInvestigator(ctx context.Context, input session.MoveInvestigatorInput) (session.MoveInvestigatorResult, error)
	AdjustInvestigator(ctx context.Context, input session.AdjustInvestigatorInput) (session.AdjustInvestigatorResult, error)
	RecordCardDraw(ctx context.Context, input session.RecordCardDrawInput) (session.RecordCardDrawResult, error)
}

type Server struct {
	logger  *zap.Logger
	service sessionService
}

type createSessionRequest struct {
	AncientOneID      string   `json:"ancient_one_id"`
	ScenarioID        string   `json:"scenario_id"`
	InvestigatorNames []string `json:"investigator_names"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type addNoteRequest struct {
	InvestigatorID string `json:"investigator_id"`
	Text           string `json:"text"`
}

type moveInvestigatorRequest struct {
	InvestigatorID string `json:"investigator_id"`
	LocationID     string `json:"location_id"`
	Note           string `json:"note"`
}

type adjustInvestigatorRequest struct {
	InvestigatorID      string `json:"investigator_id"`
	StaminaDelta        int    `json:"stamina_delta"`
	SanityDelta         int    `json:"sanity_delta"`
	DollarsDelta        int    `json:"dollars_delta"`
	ClueTokensDelta     int    `json:"clue_tokens_delta"`
	FocusPointsDelta    int    `json:"focus_points_delta"`
	MovementPointsDelta int    `json:"movement_points_delta"`
	Note                string `json:"note"`
}

type recordCardDrawRequest struct {
	InvestigatorID string `json:"investigator_id"`
	Deck           string `json:"deck"`
	CardName       string `json:"card_name"`
	Note           string `json:"note"`
}

func NewServer(logger *zap.Logger, service sessionService) http.Handler {
	server := &Server{
		logger:  logger,
		service: service,
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(server.requestLogger())

	registerWeb(router)
	router.GET("/healthz", server.healthz)
	router.POST("/api/v1/sessions", server.createSession)
	router.GET("/api/v1/sessions", server.listSessions)
	router.GET("/api/v1/sessions/:id", server.getSession)
	router.POST("/api/v1/sessions/:id/start", server.startSession)
	router.POST("/api/v1/sessions/:id/advance", server.advancePhase)
	router.POST("/api/v1/sessions/:id/note", server.addNote)
	router.POST("/api/v1/sessions/:id/move", server.moveInvestigator)
	router.POST("/api/v1/sessions/:id/adjust", server.adjustInvestigator)
	router.POST("/api/v1/sessions/:id/draw", server.recordCardDraw)

	return router
}

func (s *Server) healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) createSession(c *gin.Context) {
	var req createSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	result, err := s.service.CreateSession(c.Request.Context(), session.CreateSessionInput{
		AncientOneID:      firstNonEmpty(req.AncientOneID, req.ScenarioID),
		InvestigatorNames: req.InvestigatorNames,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result.Session)
}

func (s *Server) getSession(c *gin.Context) {
	result, err := s.service.GetSession(c.Request.Context(), c.Param("id"))
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) listSessions(c *gin.Context) {
	result, err := s.service.ListSessions(c.Request.Context())
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"sessions": result.Sessions})
}

func (s *Server) startSession(c *gin.Context) {
	result, err := s.service.StartSession(c.Request.Context(), c.Param("id"))
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) advancePhase(c *gin.Context) {
	result, err := s.service.AdvancePhase(c.Request.Context(), c.Param("id"))
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) addNote(c *gin.Context) {
	var req addNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	result, err := s.service.AddNote(c.Request.Context(), session.AddNoteInput{
		SessionID:      c.Param("id"),
		InvestigatorID: req.InvestigatorID,
		Text:           req.Text,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) moveInvestigator(c *gin.Context) {
	var req moveInvestigatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	result, err := s.service.MoveInvestigator(c.Request.Context(), session.MoveInvestigatorInput{
		SessionID:      c.Param("id"),
		InvestigatorID: req.InvestigatorID,
		LocationID:     req.LocationID,
		Note:           req.Note,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) adjustInvestigator(c *gin.Context) {
	var req adjustInvestigatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	result, err := s.service.AdjustInvestigator(c.Request.Context(), session.AdjustInvestigatorInput{
		SessionID:           c.Param("id"),
		InvestigatorID:      req.InvestigatorID,
		StaminaDelta:        req.StaminaDelta,
		SanityDelta:         req.SanityDelta,
		DollarsDelta:        req.DollarsDelta,
		ClueTokensDelta:     req.ClueTokensDelta,
		FocusPointsDelta:    req.FocusPointsDelta,
		MovementPointsDelta: req.MovementPointsDelta,
		Note:                req.Note,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) recordCardDraw(c *gin.Context) {
	var req recordCardDrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	result, err := s.service.RecordCardDraw(c.Request.Context(), session.RecordCardDrawInput{
		SessionID:      c.Param("id"),
		InvestigatorID: req.InvestigatorID,
		Deck:           req.Deck,
		CardName:       req.CardName,
		Note:           req.Note,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		s.logger.Info(
			"http request",
			logging.String("method", c.Request.Method),
			logging.String("path", c.FullPath()),
			logging.Int("status", c.Writer.Status()),
		)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}

	return ""
}

func (s *Server) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, session.ErrSessionNotFound):
		c.JSON(http.StatusNotFound, errorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
	}
}
