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
	RenameSession(ctx context.Context, input session.RenameSessionInput) (session.RenameSessionResult, error)
	DeleteSession(ctx context.Context, sessionID string) (session.DeleteSessionResult, error)
	AdvancePhase(ctx context.Context, sessionID string) (session.AdvancePhaseResult, error)
	ClearSessionHistory(ctx context.Context, sessionID string) (session.ClearSessionHistoryResult, error)
	AddNote(ctx context.Context, input session.AddNoteInput) (session.AddNoteResult, error)
	MoveInvestigator(ctx context.Context, input session.MoveInvestigatorInput) (session.MoveInvestigatorResult, error)
	AdjustInvestigator(ctx context.Context, input session.AdjustInvestigatorInput) (session.AdjustInvestigatorResult, error)
	RecordCardDraw(ctx context.Context, input session.RecordCardDrawInput) (session.RecordCardDrawResult, error)
	UpdateInvestigatorProfile(ctx context.Context, input session.UpdateInvestigatorProfileInput) (session.UpdateInvestigatorProfileResult, error)
	UpdateTableState(ctx context.Context, input session.UpdateTableStateInput) (session.UpdateTableStateResult, error)
	UpdateActionDetails(ctx context.Context, input session.UpdateActionDetailsInput) (session.UpdateActionDetailsResult, error)
	DeleteAction(ctx context.Context, input session.DeleteActionInput) (session.DeleteActionResult, error)
}

type Server struct {
	logger  *zap.Logger
	service sessionService
}

type createSessionRequest struct {
	Name              string   `json:"name"`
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

type renameSessionRequest struct {
	Name string `json:"name"`
}

type updateInvestigatorProfileRequest struct {
	Name               string `json:"name"`
	Role               string `json:"role"`
	Passive            string `json:"passive"`
	HomeLocationID     string `json:"home_location_id"`
	MaxStamina         int    `json:"max_stamina"`
	Stamina            int    `json:"stamina"`
	MaxSanity          int    `json:"max_sanity"`
	Sanity             int    `json:"sanity"`
	Dollars            int    `json:"dollars"`
	ClueTokens         int    `json:"clue_tokens"`
	FocusPoints        int    `json:"focus_points"`
	MovementPoints     int    `json:"movement_points"`
	LocationID         string `json:"location_id"`
	Delayed            bool   `json:"delayed"`
	LostInTimeAndSpace bool   `json:"lost_in_time_and_space"`
}

type updateActionRequest struct {
	Details string `json:"details"`
}

type updateTableStateRequest struct {
	Doom                      int    `json:"doom"`
	Awakened                  bool   `json:"awakened"`
	TerrorLevel               int    `json:"terror_level"`
	FirstPlayerInvestigatorID string `json:"first_player_investigator_id"`
}

const invalidJSONMessage = "Некорректные данные запроса"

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
	router.PATCH("/api/v1/sessions/:id", server.renameSession)
	router.DELETE("/api/v1/sessions/:id", server.deleteSession)
	router.POST("/api/v1/sessions/:id/start", server.startSession)
	router.POST("/api/v1/sessions/:id/advance", server.advancePhase)
	router.POST("/api/v1/sessions/:id/history/clear", server.clearSessionHistory)
	router.POST("/api/v1/sessions/:id/note", server.addNote)
	router.POST("/api/v1/sessions/:id/move", server.moveInvestigator)
	router.POST("/api/v1/sessions/:id/adjust", server.adjustInvestigator)
	router.POST("/api/v1/sessions/:id/draw", server.recordCardDraw)
	router.PUT("/api/v1/sessions/:id/investigators/:investigatorId/profile", server.updateInvestigatorProfile)
	router.PUT("/api/v1/sessions/:id/table-state", server.updateTableState)
	router.PATCH("/api/v1/sessions/:id/actions/:actionId", server.updateActionDetails)
	router.DELETE("/api/v1/sessions/:id/actions/:actionId", server.deleteAction)

	return router
}

func (s *Server) healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) createSession(c *gin.Context) {
	var req createSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
		return
	}

	result, err := s.service.CreateSession(c.Request.Context(), session.CreateSessionInput{
		Name:              req.Name,
		AncientOneID:      firstNonEmpty(req.AncientOneID, req.ScenarioID),
		InvestigatorNames: req.InvestigatorNames,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result.Session)
}

func (s *Server) renameSession(c *gin.Context) {
	var req renameSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
		return
	}

	result, err := s.service.RenameSession(c.Request.Context(), session.RenameSessionInput{
		SessionID: c.Param("id"),
		Name:      req.Name,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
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

func (s *Server) deleteSession(c *gin.Context) {
	if _, err := s.service.DeleteSession(c.Request.Context(), c.Param("id")); err != nil {
		s.respondError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (s *Server) advancePhase(c *gin.Context) {
	result, err := s.service.AdvancePhase(c.Request.Context(), c.Param("id"))
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) clearSessionHistory(c *gin.Context) {
	if _, err := s.service.ClearSessionHistory(c.Request.Context(), c.Param("id")); err != nil {
		s.respondError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (s *Server) addNote(c *gin.Context) {
	var req addNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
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
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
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
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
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
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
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

func (s *Server) updateInvestigatorProfile(c *gin.Context) {
	var req updateInvestigatorProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
		return
	}

	result, err := s.service.UpdateInvestigatorProfile(c.Request.Context(), session.UpdateInvestigatorProfileInput{
		SessionID:          c.Param("id"),
		InvestigatorID:     c.Param("investigatorId"),
		Name:               req.Name,
		Role:               req.Role,
		Passive:            req.Passive,
		HomeLocationID:     req.HomeLocationID,
		MaxStamina:         req.MaxStamina,
		Stamina:            req.Stamina,
		MaxSanity:          req.MaxSanity,
		Sanity:             req.Sanity,
		Dollars:            req.Dollars,
		ClueTokens:         req.ClueTokens,
		FocusPoints:        req.FocusPoints,
		MovementPoints:     req.MovementPoints,
		LocationID:         req.LocationID,
		Delayed:            req.Delayed,
		LostInTimeAndSpace: req.LostInTimeAndSpace,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) updateTableState(c *gin.Context) {
	var req updateTableStateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
		return
	}

	result, err := s.service.UpdateTableState(c.Request.Context(), session.UpdateTableStateInput{
		SessionID:                 c.Param("id"),
		Doom:                      req.Doom,
		Awakened:                  req.Awakened,
		TerrorLevel:               req.TerrorLevel,
		FirstPlayerInvestigatorID: req.FirstPlayerInvestigatorID,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) updateActionDetails(c *gin.Context) {
	var req updateActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: invalidJSONMessage})
		return
	}

	result, err := s.service.UpdateActionDetails(c.Request.Context(), session.UpdateActionDetailsInput{
		SessionID: c.Param("id"),
		ActionID:  c.Param("actionId"),
		Details:   req.Details,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.Session)
}

func (s *Server) deleteAction(c *gin.Context) {
	result, err := s.service.DeleteAction(c.Request.Context(), session.DeleteActionInput{
		SessionID: c.Param("id"),
		ActionID:  c.Param("actionId"),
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
	case errors.Is(err, session.ErrActionNotFound):
		c.JSON(http.StatusNotFound, errorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
	}
}
