package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Register binds registration JSON, invokes the service, and writes a response envelope.
// It returns 400 for invalid input, 409 for an existing email, 401 for an unmatched
// verification code, 500 for other service errors, and 200 with nil data on success.
func (h *Handler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	var logger = h.traceLog(c)
	var status = http.StatusOK
	var msg = "Ok"
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("ShouldBindJSON err", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Bad Request"
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}

	err := h.auth.Register(c.Request.Context(), &req)
	var logLevel zapcore.Level = zap.InfoLevel
	switch {
	case err == nil:
	case errors.Is(err, domain.ErrLockContention):
		logLevel = zap.WarnLevel
		status = http.StatusTooManyRequests
		msg = "Too many requests registered"
	case errors.Is(err, domain.ErrIdentifierAlreadyRegistered):
		logLevel = zap.WarnLevel
		status = http.StatusConflict
		msg = "Identifier already registered"
	case errors.Is(err, domain.ErrIdentifierTypeNotSupported):
		logLevel = zap.WarnLevel
		status = http.StatusBadRequest
		msg = "Identifier type not supported"
	case errors.Is(err, domain.ErrInvalidPassword):
		logLevel = zap.WarnLevel
		status = http.StatusBadRequest
		msg = "Password must be 8 to 72 bytes"
	case errors.Is(err, domain.ErrInvalidUserInput):
		logLevel = zap.WarnLevel
		status = http.StatusBadRequest
		msg = "Invalid email or user name"
	case errors.Is(err, domain.ErrIdentifierNotVerified):
		logLevel = zap.WarnLevel
		status = http.StatusUnauthorized
		msg = "Identifier Not authorized"
	case errors.Is(err, domain.ErrRedisServiceError):
		logLevel = zap.ErrorLevel
		status = http.StatusInternalServerError
		msg = "Internal Server Error"
	default:
		logLevel = zap.ErrorLevel
		status = http.StatusInternalServerError
		msg = "Internal Server Error"
	}
	if logLevel != zap.InfoLevel {
		logger.Log(logLevel, "Register", zap.Error(err))
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
	return
}
