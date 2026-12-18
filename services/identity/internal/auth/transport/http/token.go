package http

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
	"go.uber.org/zap"
)

// ExchangeAuthCode binds a client backend's code-exchange JSON, invokes the service, and writes
// a response envelope. It returns 200 with the issued tokens and user ID; 400 for invalid input
// or an invalid grant; 401 for failed client authentication; and 500 for other errors.
// Responses carry Cache-Control: no-store because they may contain tokens.
func (h *Handler) ExchangeAuthCode(c *gin.Context) {
	var req domain.ExchangeAuthCodeRequest
	var logger = h.traceLog(c)
	var status = http.StatusOK
	var msg = "OK"
	c.Header("Cache-Control", "no-store")

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("ExchangeAuthCode", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Invalid request body"
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}

	res, err := h.auth.ExchangeAuthCode(c.Request.Context(), &req)
	status, msg = h.tokenErrorStatus(c, "ExchangeAuthCode", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, res))
}

// RefreshAccessToken binds a client backend's refresh JSON, invokes the service, and writes a
// response envelope. It returns 200 with a new access token; 400 for invalid input or an invalid
// grant; 401 for failed client authentication; and 500 for other errors.
// Responses carry Cache-Control: no-store because they may contain tokens.
func (h *Handler) RefreshAccessToken(c *gin.Context) {
	var req domain.RefreshAccessTokenRequest
	var logger = h.traceLog(c)
	var status = http.StatusOK
	var msg = "OK"
	c.Header("Cache-Control", "no-store")

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("RefreshAccessToken", zap.Error(err))
		status = http.StatusBadRequest
		msg = "Invalid request body"
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}

	res, err := h.auth.RefreshAccessToken(c.Request.Context(), &req)
	status, msg = h.tokenErrorStatus(c, "RefreshAccessToken", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, res))
}

// JWKS writes the public key set that client backends use to verify access tokens.
// The body is a bare JSON Web Key Set rather than a response envelope, so standard JWT
// libraries can consume the endpoint directly.
func (h *Handler) JWKS(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=300")
	c.JSON(http.StatusOK, h.signer.JWKS())
}

// RevokeRefreshToken binds a client backend's token-revocation JSON and deletes one refresh token.
// It returns 200 on success or when the token is already absent; 400 for invalid input or a token
// owned by another client; 401 for failed client authentication; and 500 for other errors.
func (h *Handler) RevokeRefreshToken(c *gin.Context) {
	var req domain.RevokeTokenRequest
	var logger = h.traceLog(c)
	c.Header("Cache-Control", "no-store")

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("RevokeRefreshToken", zap.Error(err))
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid request body", nil))
		return
	}

	err := h.auth.RevokeRefreshToken(c.Request.Context(), &req)
	status, msg := h.tokenErrorStatus(c, "RevokeRefreshToken", err)
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// UserInfo authenticates a Bearer access token from the Authorization header and returns the
// active user's non-sensitive profile. It returns 200 with the profile, 401 for a missing or
// invalid access token, and 500 for other errors.
func (h *Handler) UserInfo(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token := bearerToken(c.GetHeader("Authorization"))
	info, err := h.auth.UserInfo(c.Request.Context(), token)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, httpx.ResponseJson(http.StatusOK, "OK", info))
	case errors.Is(err, domain.ErrInvalidAccessToken):
		c.JSON(http.StatusUnauthorized, httpx.ResponseJson(http.StatusUnauthorized, "Invalid access token", nil))
	default:
		h.traceLog(c).Error("UserInfo", zap.Error(err))
		c.JSON(http.StatusInternalServerError, httpx.ResponseJson(http.StatusInternalServerError, "Internal Server Error", nil))
	}
}

// bearerToken extracts the token from an "Authorization: Bearer <token>" header value.
func bearerToken(header string) string {
	fields := strings.Fields(header)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ""
	}
	return fields[1]
}

// tokenErrorStatus maps a token-endpoint service error to an HTTP status and message and logs it.
// A nil err maps to 200 OK without logging.
func (h *Handler) tokenErrorStatus(c *gin.Context, op string, err error) (int, string) {
	var logger = h.traceLog(c)
	switch {
	case err == nil:
		return http.StatusOK, "OK"
	case errors.Is(err, domain.ErrInvalidClient):
		logger.Warn(op, zap.Error(err))
		return http.StatusUnauthorized, "Invalid client"
	case errors.Is(err, domain.ErrInvalidGrant):
		logger.Warn(op, zap.Error(err))
		return http.StatusBadRequest, "Invalid grant"
	default:
		logger.Error(op, zap.Error(err))
		return http.StatusInternalServerError, "Internal Server Error"
	}
}
