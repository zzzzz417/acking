package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
	"go.uber.org/zap"
)

// LoginWithSession binds the session-login JSON, reads the session cookie, and issues an
// authorization code without asking for a password. It returns 200 with the authorization code
// and redirect URI; 400 for invalid input or an unknown client or redirect URI; 401 for an
// invalid session, in which case the stale cookie is cleared; and 500 for other errors.
func (h *Handler) LoginWithSession(c *gin.Context) {
	var req domain.LoginWithSessionRequest
	var logger = h.traceLog(c)
	var status = http.StatusOK
	var msg = "OK"

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("LoginWithSession", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Invalid request body"
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}

	grant, err := h.auth.LoginWithSession(c.Request.Context(), h.sessionCookie(c), &req)
	switch {
	case err == nil:
	case errors.Is(err, domain.ErrClientNotSupported):
		logger.Warn("LoginWithSession", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Invalid client or redirect uri"
	case errors.Is(err, domain.ErrInvalidSession):
		// Expected whenever the user has not logged in yet, so it is not logged.
		h.clearSessionCookie(c)
		status = http.StatusUnauthorized
		msg = "Login required"
	default:
		logger.Error("LoginWithSession", zap.Error(err))
		status = http.StatusInternalServerError
		msg = "Internal Server Error"
	}
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, &domain.LoginWithPasswordResponse{
		AuthCode:    grant.AuthCode,
		RedirectURI: grant.RedirectURI,
	}))
}

// sessionCookie returns the raw session-cookie value, or an empty string when it is absent.
func (h *Handler) sessionCookie(c *gin.Context) string {
	value, err := c.Cookie(h.cfg.SessionCookieName)
	if err != nil {
		return ""
	}
	return value
}

// setSessionCookie writes the HttpOnly, SameSite=Lax session cookie with the configured
// name, path, domain, and Secure attribute. A negative maxAge deletes the cookie.
func (h *Handler) setSessionCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		h.cfg.SessionCookieName,
		value,
		maxAge,
		h.cfg.SessionCookiePath,
		h.cfg.SessionCookieDomain,
		h.cfg.SessionCookieSecure,
		true,
	)
}

// clearSessionCookie tells the browser to delete the session cookie.
func (h *Handler) clearSessionCookie(c *gin.Context) {
	h.setSessionCookie(c, "", -1)
}
