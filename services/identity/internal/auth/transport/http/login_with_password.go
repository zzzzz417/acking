package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
	"go.uber.org/zap"
)

// LoginWithPassword binds password-login JSON, invokes the service, and writes a response envelope.
// On success it sets the HttpOnly, SameSite=Lax session cookie and returns 200 with the
// authorization code and redirect URI; the login frontend appends its own state and redirects.
// It returns 400 for invalid input, an unsupported identifier type, or an unknown client or
// redirect URI; 401 for invalid credentials; 403 for a disabled user; and 500 for other errors.
func (h *Handler) LoginWithPassword(c *gin.Context) {
	var req domain.LoginWithPasswordRequest
	var logger = h.traceLog(c)
	var status = http.StatusOK
	var msg = "OK"

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("LoginWithPassword", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Invalid request body"
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}

	grant, err := h.auth.LoginWithPassword(c.Request.Context(), &req)
	switch {
	case err == nil:
	case errors.Is(err, domain.ErrIdentifierTypeNotSupported):
		logger.Warn("LoginWithPassword", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Identifier type not supported"
	case errors.Is(err, domain.ErrClientNotSupported):
		logger.Warn("LoginWithPassword", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Invalid client or redirect uri"
	case errors.Is(err, domain.ErrInvalidCredentials):
		logger.Warn("LoginWithPassword", zap.Error(err))
		status = http.StatusUnauthorized
		msg = "Invalid identifier or password"
	case errors.Is(err, domain.ErrUserDisabled):
		logger.Warn("LoginWithPassword", zap.Error(err))
		status = http.StatusForbidden
		msg = "User disabled"
	default:
		logger.Error("LoginWithPassword", zap.Error(err))
		status = http.StatusInternalServerError
		msg = "Internal Server Error"
	}
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}

	h.setSessionCookie(c, grant.Session, int(grant.SessionTTL.Seconds()))
	c.JSON(status, httpx.ResponseJson(status, msg, &domain.LoginWithPasswordResponse{
		AuthCode:    grant.AuthCode,
		RedirectURI: grant.RedirectURI,
	}))
}
