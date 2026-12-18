package http

import (
	"github.com/gin-gonic/gin"
	authservice "github.com/zzzz417/acking/services/identity/internal/auth/application"
	"github.com/zzzz417/acking/services/identity/internal/platform/config"
	"github.com/zzzz417/acking/services/identity/internal/platform/jwtx"
	"github.com/zzzz417/acking/services/pkg/platform/tracex"
	"go.uber.org/zap"
)

// Handler adapts authentication HTTP requests to the application service.
type Handler struct {
	auth   *authservice.Service
	signer *jwtx.Signer
	cfg    *config.Server
	log    *zap.Logger
}

// NewHandler borrows a ready authentication service, access-token signer, server configuration,
// and logger. The signer publishes the public key set; cfg supplies the session cookie attributes.
// All arguments must be non-nil; their lifecycle remains owned by the caller.
func NewHandler(auth *authservice.Service, signer *jwtx.Signer, cfg *config.Server, log *zap.Logger) *Handler {
	return &Handler{
		auth:   auth,
		signer: signer,
		cfg:    cfg,
		log:    log,
	}
}

// traceLog attaches the trace ID from the request context to handler log entries.
func (h *Handler) traceLog(c *gin.Context) *zap.Logger {
	return h.log.With(zap.String("trace_id", tracex.TraceID(c.Request.Context())))
}
