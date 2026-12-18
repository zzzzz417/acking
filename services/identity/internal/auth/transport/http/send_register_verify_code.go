package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/auth/application"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
	"go.uber.org/zap"
)

// SendRegisterVerifyCode binds an email request and submits verification-code delivery.
// Invalid input and domain.ErrCodeAlreadySent return 400; other service errors return 500.
// A 200 response confirms task submission, not SMTP acceptance or recipient delivery.
func (h *Handler) SendRegisterVerifyCode(c *gin.Context) {
	var req domain.SendRegisterVerifyCodeRequest
	var logger = h.traceLog(c)
	var status = http.StatusOK
	var msg = "Ok"
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("ShouldBindJSON err", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Invalid request body"
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}

	err := h.auth.SendVerifyCode(
		c.Request.Context(),
		req.Identifier,
		req.IdentifierType,
		service.TypeRegister,
	)
	switch {
	case err == nil:
		break
	case errors.Is(err, domain.ErrVerifyCodeExists):
		logger.Warn("Send verify code", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Verification code already exists, please retry later"
	case errors.Is(err, domain.ErrIdentifierTypeNotSupported):
		logger.Warn("Send verify code", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Identifier type not supported"
	case errors.Is(err, domain.ErrInvalidUserInput):
		logger.Warn("Send verify code", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Invalid identifier"
	default:
		logger.Error("Send verify code", zap.Error(err))
		status = http.StatusInternalServerError
		msg = "retry later"
	}

	c.JSON(status, httpx.ResponseJson(status, msg, nil))
	return
}
