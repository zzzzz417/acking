package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
	"go.uber.org/zap"
)

// SendLoginVerifyCode binds an email request and submits a login verification code.
// To prevent account enumeration, missing or disabled accounts return 200 without sending mail.
// Invalid input, unsupported identifier types, or an outstanding code return 400; other errors return 500.
func (h *Handler) SendLoginVerifyCode(c *gin.Context) {
	h.sendAccountCode(c, "SendLoginVerifyCode", h.auth.SendLoginVerifyCode)
}

// SendResetPasswordVerifyCode binds an email request and submits a password-reset verification code.
// To prevent account enumeration, missing or disabled accounts return 200 without sending mail.
// Invalid input, unsupported identifier types, or an outstanding code return 400; other errors return 500.
func (h *Handler) SendResetPasswordVerifyCode(c *gin.Context) {
	h.sendAccountCode(c, "SendResetPasswordVerifyCode", h.auth.SendResetPasswordVerifyCode)
}

// sendAccountCode shares binding and error mapping for email verification code endpoints.
func (h *Handler) sendAccountCode(
	c *gin.Context,
	op string,
	send func(ctx context.Context, identifier string, identifierType string) error,
) {
	var req domain.SendRegisterVerifyCodeRequest
	logger := h.traceLog(c)
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn(op, zap.Error(err))
		c.JSON(http.StatusBadRequest, httpx.ResponseJson(http.StatusBadRequest, "Invalid request body", nil))
		return
	}
	err := send(c.Request.Context(), req.Identifier, req.IdentifierType)
	status, msg := http.StatusOK, "OK"
	switch {
	case err == nil:
	case errors.Is(err, domain.ErrVerifyCodeExists):
		logger.Warn(op, zap.Error(err))
		status, msg = http.StatusBadRequest, "Verification code already exists, please retry later"
	case errors.Is(err, domain.ErrIdentifierTypeNotSupported):
		logger.Warn(op, zap.Error(err))
		status, msg = http.StatusBadRequest, "Identifier type not supported"
	case errors.Is(err, domain.ErrInvalidUserInput):
		logger.Warn(op, zap.Error(err))
		status, msg = http.StatusBadRequest, "Invalid identifier"
	default:
		logger.Error(op, zap.Error(err))
		status, msg = http.StatusInternalServerError, "Internal Server Error"
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// SendChangeEmailVerifyCode submits a verification code to a new email address for the logged-in user.
// It returns 200 on submission; 400 for invalid input or an outstanding code; 401 for an invalid
// session; 409 when the new email is already registered; and 500 for other errors.
func (h *Handler) SendChangeEmailVerifyCode(c *gin.Context) {
	var req domain.SendChangeEmailCodeRequest
	if !h.bindJSON(c, "SendChangeEmailVerifyCode", &req) {
		return
	}
	err := h.auth.SendChangeEmailVerifyCode(c.Request.Context(), h.sessionCookie(c), req.NewEmail)
	logger := h.traceLog(c)
	status, msg := http.StatusOK, "OK"
	switch {
	case err == nil:
	case errors.Is(err, domain.ErrInvalidSession):
		status, msg = http.StatusUnauthorized, "Login required"
	case errors.Is(err, domain.ErrInvalidUserInput):
		status, msg = http.StatusBadRequest, "Invalid email"
	case errors.Is(err, domain.ErrIdentifierAlreadyRegistered):
		status, msg = http.StatusConflict, "Email already registered"
	case errors.Is(err, domain.ErrVerifyCodeExists):
		status, msg = http.StatusBadRequest, "Verification code already exists, please retry later"
	default:
		logger.Error("SendChangeEmailVerifyCode", zap.Error(err))
		status, msg = http.StatusInternalServerError, "Internal Server Error"
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// LoginWithCode binds verification-code login JSON, sets the session cookie on success, and
// returns the authorization code and validated redirect URI.
// It returns 400 for invalid input, an unsupported identifier type, or an unknown client or
// redirect URI; 401 for invalid credentials; 403 for a disabled user; 429 for concurrent attempts;
// and 500 for other errors.
func (h *Handler) LoginWithCode(c *gin.Context) {
	var req domain.LoginWithCodeRequest
	logger := h.traceLog(c)
	if !h.bindJSON(c, "LoginWithCode", &req) {
		return
	}
	grant, err := h.auth.LoginWithCode(c.Request.Context(), &req)
	status, msg := http.StatusOK, "OK"
	switch {
	case err == nil:
	case errors.Is(err, domain.ErrIdentifierTypeNotSupported):
		logger.Warn("LoginWithCode", zap.Error(err))
		status, msg = http.StatusBadRequest, "Identifier type not supported"
	case errors.Is(err, domain.ErrClientNotSupported):
		logger.Warn("LoginWithCode", zap.Error(err))
		status, msg = http.StatusBadRequest, "Invalid client or redirect uri"
	case errors.Is(err, domain.ErrLockContention):
		logger.Warn("LoginWithCode", zap.Error(err))
		status, msg = http.StatusTooManyRequests, "Too many requests"
	case errors.Is(err, domain.ErrInvalidCredentials):
		logger.Warn("LoginWithCode", zap.Error(err))
		status, msg = http.StatusUnauthorized, "Invalid identifier or verification code"
	case errors.Is(err, domain.ErrUserDisabled):
		logger.Warn("LoginWithCode", zap.Error(err))
		status, msg = http.StatusForbidden, "User disabled"
	default:
		logger.Error("LoginWithCode", zap.Error(err))
		status, msg = http.StatusInternalServerError, "Internal Server Error"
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

// ResetPassword binds password-reset JSON, validates the verification code, and updates the
// account's password while revoking all existing sessions and refresh tokens.
// It returns 200 on success; 400 for invalid input or password length; 401 for an invalid code;
// 403 for a disabled user; 429 for concurrent attempts; and 500 for other errors.
func (h *Handler) ResetPassword(c *gin.Context) {
	var req domain.ResetPasswordRequest
	logger := h.traceLog(c)
	if !h.bindJSON(c, "ResetPassword", &req) {
		return
	}
	err := h.auth.ResetPassword(c.Request.Context(), &req)
	status, msg := http.StatusOK, "OK"
	switch {
	case err == nil:
	case errors.Is(err, domain.ErrIdentifierTypeNotSupported):
		status, msg = http.StatusBadRequest, "Identifier type not supported"
	case errors.Is(err, domain.ErrInvalidPassword):
		status, msg = http.StatusBadRequest, "Password must be 8 to 72 bytes"
	case errors.Is(err, domain.ErrInvalidUserInput):
		status, msg = http.StatusBadRequest, "Invalid identifier"
	case errors.Is(err, domain.ErrLockContention):
		status, msg = http.StatusTooManyRequests, "Too many requests"
	case errors.Is(err, domain.ErrIdentifierNotVerified):
		status, msg = http.StatusUnauthorized, "Invalid verification code"
	case errors.Is(err, domain.ErrUserDisabled):
		status, msg = http.StatusForbidden, "User disabled"
	default:
		logger.Error("ResetPassword", zap.Error(err))
		status, msg = http.StatusInternalServerError, "Internal Server Error"
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// UpdateProfile updates the authenticated user's display name and returns the updated summary.
// It returns 200 with the profile; 400 for an invalid display name; 401 for an invalid session;
// and 500 for other errors.
func (h *Handler) UpdateProfile(c *gin.Context) {
	var req domain.UpdateProfileRequest
	if !h.bindJSON(c, "UpdateProfile", &req) {
		return
	}
	user, err := h.auth.UpdateProfile(c.Request.Context(), h.sessionCookie(c), &req)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, httpx.ResponseJson(http.StatusOK, "OK", user))
	case errors.Is(err, domain.ErrInvalidSession):
		c.JSON(http.StatusUnauthorized, httpx.ResponseJson(http.StatusUnauthorized, "Login required", nil))
	case errors.Is(err, domain.ErrInvalidUserInput):
		c.JSON(http.StatusBadRequest, httpx.ResponseJson(http.StatusBadRequest, "Invalid user name", nil))
	default:
		h.traceLog(c).Error("UpdateProfile", zap.Error(err))
		c.JSON(http.StatusInternalServerError, httpx.ResponseJson(http.StatusInternalServerError, "Internal Server Error", nil))
	}
}

// ChangePassword verifies the caller's current password, replaces it with the new password,
// revokes all tokens, and clears the session cookie.
// It returns 200 on success; 400 for an invalid new password; 401 for an invalid session or wrong
// current password; and 500 for other errors.
func (h *Handler) ChangePassword(c *gin.Context) {
	var req domain.ChangePasswordRequest
	if !h.bindJSON(c, "ChangePassword", &req) {
		return
	}
	err := h.auth.ChangePassword(c.Request.Context(), h.sessionCookie(c), &req)
	status, msg := http.StatusOK, "OK"
	switch {
	case err == nil:
		h.clearSessionCookie(c)
	case errors.Is(err, domain.ErrInvalidSession):
		status, msg = http.StatusUnauthorized, "Login required"
	case errors.Is(err, domain.ErrInvalidCredentials):
		status, msg = http.StatusUnauthorized, "Invalid current password"
	case errors.Is(err, domain.ErrInvalidPassword):
		status, msg = http.StatusBadRequest, "Password must be 8 to 72 bytes"
	default:
		h.traceLog(c).Error("ChangePassword", zap.Error(err))
		status, msg = http.StatusInternalServerError, "Internal Server Error"
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// ChangeEmail verifies the caller's password and new-email verification code, replaces the email,
// revokes all tokens, and clears the session cookie.
// It returns 200 on success; 400 for an invalid email; 401 for an invalid session, wrong password,
// or invalid verification code; 409 when the new email is already registered; 429 for concurrent
// attempts; and 500 for other errors.
func (h *Handler) ChangeEmail(c *gin.Context) {
	var req domain.ChangeEmailRequest
	if !h.bindJSON(c, "ChangeEmail", &req) {
		return
	}
	err := h.auth.ChangeEmail(c.Request.Context(), h.sessionCookie(c), &req)
	status, msg := http.StatusOK, "OK"
	switch {
	case err == nil:
		h.clearSessionCookie(c)
	case errors.Is(err, domain.ErrInvalidSession):
		status, msg = http.StatusUnauthorized, "Login required"
	case errors.Is(err, domain.ErrInvalidCredentials):
		status, msg = http.StatusUnauthorized, "Invalid password"
	case errors.Is(err, domain.ErrIdentifierNotVerified):
		status, msg = http.StatusUnauthorized, "Invalid verification code"
	case errors.Is(err, domain.ErrInvalidUserInput):
		status, msg = http.StatusBadRequest, "Invalid email"
	case errors.Is(err, domain.ErrIdentifierAlreadyRegistered):
		status, msg = http.StatusConflict, "Email already registered"
	case errors.Is(err, domain.ErrLockContention):
		status, msg = http.StatusTooManyRequests, "Too many requests"
	default:
		h.traceLog(c).Error("ChangeEmail", zap.Error(err))
		status, msg = http.StatusInternalServerError, "Internal Server Error"
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}
