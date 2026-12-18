package http

import (
	"github.com/gin-gonic/gin"
	authservice "github.com/zzzz417/acking/services/identity/internal/auth/application"
	"github.com/zzzz417/acking/services/pkg/platform/tracex"
	"go.uber.org/zap"
)

// Handler adapts authentication HTTP requests to the application service.
type Handler struct {
	auth *authservice.Service
	log  *zap.Logger
}

// NewHandler borrows a ready authentication service and logger.
// auth and log must be non-nil; their lifecycle remains owned by the caller.
func NewHandler(auth *authservice.Service, log *zap.Logger) *Handler {
	return &Handler{
		auth: auth,
		log:  log,
	}
}

// traceLog attaches the trace ID from the request context to handler log entries.
func (h *Handler) traceLog(c *gin.Context) *zap.Logger {
	return h.log.With(zap.String("trace_id", tracex.TraceID(c.Request.Context())))
}
