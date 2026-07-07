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

func NewServer(logger *zap.Logger, service sessionService) http.Handler {
	server := &Server{
		logger:  logger,
		service: service,
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(server.requestLogger())

	router.GET("/healthz", server.healthz)
	router.POST("/api/v1/sessions", server.createSession)
	router.GET("/api/v1/sessions", server.listSessions)
	router.GET("/api/v1/sessions/:id", server.getSession)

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
