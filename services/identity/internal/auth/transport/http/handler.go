package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	authservice "github.com/zzzz417/acking/services/identity/internal/auth/application"
	domain "github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
	"github.com/zzzz417/acking/services/pkg/platform/tracex"
	"go.uber.org/zap"
)

type Handler struct {
	auth *authservice.Service
	log  *zap.Logger
}

func NewHandler(auth *authservice.Service, log *zap.Logger) *Handler {
	return &Handler{
		auth: auth,
		log:  log,
	}
}

func (h *Handler) SendEmailVerifyCode(c *gin.Context) {
	var req domain.SendEmailVerifyCodeRequest
	var logger = h.log.With(zap.String("trace_id", tracex.TraceID(c.Request.Context())))
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("ShouldBindJSON err", zap.Error(err))
		c.JSON(http.StatusBadRequest, httpx.ResponseJson(
			http.StatusBadRequest,
			"invalid email",
			nil,
		))
		return
	}

	if err := h.auth.SendEmailVerifyCode(c.Request.Context(), req.Email); err != nil {
		logger.Warn("Send email verify code err", zap.Error(err))
		c.JSON(http.StatusBadRequest, httpx.ResponseJson(
			http.StatusBadRequest,
			"",
			nil,
		))
		return
	}

	c.JSON(http.StatusOK, httpx.ResponseJson(
		http.StatusOK,
		"OK",
		nil,
	))
}
