package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
	"go.uber.org/zap"
)

// CurrentUser returns the profile of the session owner.
// It returns 200 with the profile, 401 for an invalid session, and 500 for other errors.
func (h *Handler) CurrentUser(c *gin.Context) {
	user, err := h.auth.CurrentUser(c.Request.Context(), h.sessionCookie(c))
	status, msg := h.adminErrorStatus(c, "CurrentUser", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, user))
}

// Logout deletes the caller's session and clears the session cookie.
// It returns 200 even when no valid session exists, and 500 when the session record cannot be deleted.
func (h *Handler) Logout(c *gin.Context) {
	err := h.auth.Logout(c.Request.Context(), h.sessionCookie(c))
	status, msg := h.adminErrorStatus(c, "Logout", err)
	if err == nil {
		h.clearSessionCookie(c)
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// RevokeOwnTokens logs the caller out on every device and clears the session cookie.
// It returns 200 on success, 401 for an invalid session, and 500 for other errors.
func (h *Handler) RevokeOwnTokens(c *gin.Context) {
	err := h.auth.RevokeOwnTokens(c.Request.Context(), h.sessionCookie(c))
	status, msg := h.adminErrorStatus(c, "RevokeOwnTokens", err)
	if err == nil {
		h.clearSessionCookie(c)
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// ListUsers returns a filtered page of users. Query parameters are email, status, role, page,
// and page_size; omitted numeric filters mean any value.
// It returns 200 with the page; 400 for a malformed filter; 401 for an invalid session;
// 403 when the caller is not an administrator or an admin filters by the root role; and 500 otherwise.
func (h *Handler) ListUsers(c *gin.Context) {
	filter := domain.AdminUserFilter{Email: c.Query("email")}
	var ok bool
	if filter.Status, ok = queryInt8(c, "status"); !ok {
		return
	}
	if filter.Role, ok = queryInt8(c, "role"); !ok {
		return
	}
	if filter.Page, ok = queryInt(c, "page"); !ok {
		return
	}
	if filter.PageSize, ok = queryInt(c, "page_size"); !ok {
		return
	}
	page, err := h.auth.ListUsers(c.Request.Context(), h.sessionCookie(c), filter)
	status, msg := h.adminErrorStatus(c, "ListUsers", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, page))
}

// GetUser returns the profile of the user named by the :id path parameter.
// Admins cannot read root accounts. Status codes follow adminErrorStatus.
func (h *Handler) GetUser(c *gin.Context) {
	targetID, ok := h.userIDParam(c)
	if !ok {
		return
	}
	user, err := h.auth.GetUser(c.Request.Context(), h.sessionCookie(c), targetID)
	status, msg := h.adminErrorStatus(c, "GetUser", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, user))
}

// DisableUser disables the user named by the :id path parameter and revokes its credentials.
// It returns 409 when the user is already disabled; other status codes follow adminErrorStatus.
func (h *Handler) DisableUser(c *gin.Context) {
	h.userMutation(c, "DisableUser", func(session string, id int64) error {
		return h.auth.DisableUser(c.Request.Context(), session, id)
	})
}

// EnableUser enables the user named by the :id path parameter.
// It returns 409 when the user is already active; other status codes follow adminErrorStatus.
func (h *Handler) EnableUser(c *gin.Context) {
	h.userMutation(c, "EnableUser", func(session string, id int64) error {
		return h.auth.EnableUser(c.Request.Context(), session, id)
	})
}

// RevokeUserTokens forces the user named by the :id path parameter to log out everywhere.
// Revoking the caller itself also clears its session cookie. Status codes follow adminErrorStatus.
func (h *Handler) RevokeUserTokens(c *gin.Context) {
	h.userMutation(c, "RevokeUserTokens", func(session string, id int64) error {
		self, err := h.auth.RevokeUserTokens(c.Request.Context(), session, id)
		if err == nil && self {
			h.clearSessionCookie(c)
		}
		return err
	})
}

// SetUserRole changes the role of the user named by the :id path parameter to regular user (2)
// or admin (3). Only root administrators may call it. Status codes follow adminErrorStatus.
func (h *Handler) SetUserRole(c *gin.Context) {
	var req domain.SetUserRoleRequest
	if !h.bindJSON(c, "SetUserRole", &req) {
		return
	}
	h.userMutation(c, "SetUserRole", func(session string, id int64) error {
		return h.auth.SetUserRole(c.Request.Context(), session, id, req.Role)
	})
}

// ListClients returns all clients and their active redirect URIs. Only root administrators may call it.
func (h *Handler) ListClients(c *gin.Context) {
	clients, err := h.auth.ListClients(c.Request.Context(), h.sessionCookie(c))
	status, msg := h.adminErrorStatus(c, "ListClients", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, clients))
}

// CreateClient creates a client and returns its secret once. Only root administrators may call it.
// It returns 409 when the client ID already exists. The response carries Cache-Control: no-store.
func (h *Handler) CreateClient(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var req domain.CreateClientRequest
	if !h.bindJSON(c, "CreateClient", &req) {
		return
	}
	res, err := h.auth.CreateClient(c.Request.Context(), h.sessionCookie(c), &req)
	status, msg := h.adminErrorStatus(c, "CreateClient", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	h.traceLog(c).Info("CreateClient", zap.String("client_id", req.ClientID))
	c.JSON(status, httpx.ResponseJson(status, msg, res))
}

// SetClientStatus enables or disables the client named by the :client_id path parameter.
// Only root administrators may call it.
func (h *Handler) SetClientStatus(c *gin.Context) {
	var req domain.SetClientStatusRequest
	if !h.bindJSON(c, "SetClientStatus", &req) {
		return
	}
	clientID := c.Param("client_id")
	err := h.auth.SetClientStatus(c.Request.Context(), h.sessionCookie(c), clientID, req.Status)
	status, msg := h.adminErrorStatus(c, "SetClientStatus", err)
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// RotateClientSecret replaces the secret of the client named by the :client_id path parameter and
// returns the new secret once. Only root administrators may call it. The response carries
// Cache-Control: no-store.
func (h *Handler) RotateClientSecret(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	clientID := c.Param("client_id")
	res, err := h.auth.RotateClientSecret(c.Request.Context(), h.sessionCookie(c), clientID)
	status, msg := h.adminErrorStatus(c, "RotateClientSecret", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	h.traceLog(c).Info("RotateClientSecret", zap.String("client_id", clientID))
	c.JSON(status, httpx.ResponseJson(status, msg, res))
}

// AddRedirectURI registers an exact redirect URI for the client named by the :client_id path parameter.
// Only root administrators may call it. It returns 409 when the URI is already registered.
func (h *Handler) AddRedirectURI(c *gin.Context) {
	var req domain.CreateRedirectURIRequestBody
	if !h.bindJSON(c, "AddRedirectURI", &req) {
		return
	}
	err := h.auth.AddRedirectURI(c.Request.Context(), h.sessionCookie(c), c.Param("client_id"), &req)
	status, msg := h.adminErrorStatus(c, "AddRedirectURI", err)
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// DeleteRedirectURI removes the redirect URI named by the :uri_id path parameter from the client
// named by :client_id. Only root administrators may call it.
func (h *Handler) DeleteRedirectURI(c *gin.Context) {
	uriID, err := strconv.ParseInt(c.Param("uri_id"), 10, 64)
	if err != nil || uriID <= 0 {
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid redirect uri id", nil))
		return
	}
	err = h.auth.DeleteRedirectURI(c.Request.Context(), h.sessionCookie(c), c.Param("client_id"), uriID)
	status, msg := h.adminErrorStatus(c, "DeleteRedirectURI", err)
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// GetClient returns one client and all of its non-deleted redirect URI registrations.
// Only root administrators may call it.
func (h *Handler) GetClient(c *gin.Context) {
	client, err := h.auth.GetClient(c.Request.Context(), h.sessionCookie(c), c.Param("client_id"))
	status, msg := h.adminErrorStatus(c, "GetClient", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, client))
}

// UpdateRedirectURI partially updates the status or token lifetimes of the redirect URI named by
// :uri_id under :client_id. Only root administrators may call it.
func (h *Handler) UpdateRedirectURI(c *gin.Context) {
	uriID, err := strconv.ParseInt(c.Param("uri_id"), 10, 64)
	if err != nil || uriID <= 0 {
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid redirect uri id", nil))
		return
	}
	var req domain.UpdateRedirectURIRequest
	if !h.bindJSON(c, "UpdateRedirectURI", &req) {
		return
	}
	updated, err := h.auth.UpdateRedirectURI(c.Request.Context(), h.sessionCookie(c), c.Param("client_id"), uriID, &req)
	status, msg := h.adminErrorStatus(c, "UpdateRedirectURI", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, updated))
}

// ListAuditLogs returns a filtered page of administrative audit events ordered newest first.
// Query parameters are actor_user_id, action, target, from, to (RFC3339), page, and page_size.
// Only root administrators may call it.
func (h *Handler) ListAuditLogs(c *gin.Context) {
	filter := domain.AdminAuditFilter{
		Action: c.Query("action"),
		Target: c.Query("target"),
	}
	var ok bool
	if filter.ActorUserID, ok = queryInt64(c, "actor_user_id"); !ok {
		return
	}
	if filter.From, ok = queryTime(c, "from"); !ok {
		return
	}
	if filter.To, ok = queryTime(c, "to"); !ok {
		return
	}
	if filter.Page, ok = queryInt(c, "page"); !ok {
		return
	}
	if filter.PageSize, ok = queryInt(c, "page_size"); !ok {
		return
	}
	page, err := h.auth.ListAuditLogs(c.Request.Context(), h.sessionCookie(c), filter)
	status, msg := h.adminErrorStatus(c, "ListAuditLogs", err)
	if err != nil {
		c.JSON(status, httpx.ResponseJson(status, msg, nil))
		return
	}
	c.JSON(status, httpx.ResponseJson(status, msg, page))
}

// userMutation parses the :id path parameter, runs op with the caller's session cookie, logs a
// successful change, and writes the response envelope.
func (h *Handler) userMutation(c *gin.Context, name string, op func(session string, id int64) error) {
	targetID, ok := h.userIDParam(c)
	if !ok {
		return
	}
	err := op(h.sessionCookie(c), targetID)
	status, msg := h.adminErrorStatus(c, name, err)
	if err == nil {
		h.traceLog(c).Info(name, zap.Int64("target_user_id", targetID))
	}
	c.JSON(status, httpx.ResponseJson(status, msg, nil))
}

// bindJSON binds the request body into dst. On failure it logs, writes a 400 response, and returns false.
func (h *Handler) bindJSON(c *gin.Context, name string, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		h.traceLog(c).Warn(name, zap.Error(err))
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid request body", nil))
		return false
	}
	return true
}

// userIDParam parses the :id path parameter as a positive user ID.
// On failure it writes a 400 response and returns false.
func (h *Handler) userIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid user id", nil))
		return 0, false
	}
	return id, true
}

// queryInt8 parses an optional small integer query parameter; absent means zero.
// On failure it writes a 400 response and returns false.
func queryInt8(c *gin.Context, key string) (int8, bool) {
	raw := c.Query(key)
	if raw == "" {
		return 0, true
	}
	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid "+key, nil))
		return 0, false
	}
	return int8(v), true
}

// queryInt parses an optional non-negative integer query parameter; absent means zero.
// On failure it writes a 400 response and returns false.
func queryInt(c *gin.Context, key string) (int, bool) {
	raw := c.Query(key)
	if raw == "" {
		return 0, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid "+key, nil))
		return 0, false
	}
	return v, true
}

// queryInt64 parses an optional non-negative 64-bit integer query parameter; absent means zero.
// On failure it writes a 400 response and returns false.
func queryInt64(c *gin.Context, key string) (int64, bool) {
	raw := c.Query(key)
	if raw == "" {
		return 0, true
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 0 {
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid "+key, nil))
		return 0, false
	}
	return v, true
}

// queryTime parses an optional RFC3339 timestamp query parameter; absent means nil.
// On failure it writes a 400 response and returns false.
func queryTime(c *gin.Context, key string) (*time.Time, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		status := http.StatusBadRequest
		c.JSON(status, httpx.ResponseJson(status, "Invalid "+key, nil))
		return nil, false
	}
	return &t, true
}

// adminErrorStatus maps a session or administration service error to an HTTP status and message
// and logs it. A nil err maps to 200 OK without logging.
func (h *Handler) adminErrorStatus(c *gin.Context, op string, err error) (int, string) {
	var logger = h.traceLog(c)
	switch {
	case err == nil:
		return http.StatusOK, "OK"
	case errors.Is(err, domain.ErrInvalidSession):
		return http.StatusUnauthorized, "Login required"
	case errors.Is(err, domain.ErrForbidden):
		logger.Warn(op, zap.Error(err))
		return http.StatusForbidden, "Forbidden"
	case errors.Is(err, domain.ErrUserNotFound):
		return http.StatusNotFound, "User not found"
	case errors.Is(err, domain.ErrClientNotSupported):
		return http.StatusNotFound, "Client or redirect uri not found"
	case errors.Is(err, domain.ErrInvalidAdminFilter), errors.Is(err, domain.ErrInvalidAdminInput):
		return http.StatusBadRequest, "Invalid request"
	case errors.Is(err, domain.ErrUserAlreadyDisabled):
		return http.StatusConflict, "User already disabled"
	case errors.Is(err, domain.ErrUserAlreadyActive):
		return http.StatusConflict, "User already active"
	case errors.Is(err, domain.ErrClientAlreadyExists):
		return http.StatusConflict, "Client already exists"
	case errors.Is(err, domain.ErrRedirectURIExists):
		return http.StatusConflict, "Redirect uri already exists"
	default:
		logger.Error(op, zap.Error(err))
		return http.StatusInternalServerError, "Internal Server Error"
	}
}
