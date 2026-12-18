package service

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/pkg/platform/tracex"
	"github.com/zzzz417/acking/services/pkg/utils"
	"go.uber.org/zap"
)

const (
	// adminPageDefault is the page used when a listing request omits or underflows the page.
	adminPageDefault = 1
	// adminPageSizeDefault is the page size used when a listing request omits it.
	adminPageSizeDefault = 20
	// adminPageSizeMax caps the page size so a listing cannot scan the whole table.
	adminPageSizeMax = 100
	// clientStatusActive mirrors client.status for an enabled client.
	clientStatusActive int8 = 1
	// clientStatusDisabled mirrors client.status for a disabled client.
	clientStatusDisabled int8 = 2
	// defaultAccessTokenExpireSec matches the column default for access-token lifetime.
	defaultAccessTokenExpireSec = 600
	// defaultRefreshTokenExpireSec matches the column default for refresh-token lifetime.
	defaultRefreshTokenExpireSec = 604800
)

// CurrentUser returns the active user's safe profile for the supplied session cookie.
func (s *Service) CurrentUser(ctx context.Context, session string) (*domain.AdminUserSummary, error) {
	user, err := s.resolveSession(ctx, session)
	if err != nil {
		return nil, err
	}
	return userSummary(user), nil
}

// Logout deletes the supplied session. An absent, unknown, or expired session is treated as success.
func (s *Service) Logout(ctx context.Context, session string) error {
	if session == "" {
		return nil
	}
	return s.store.DeleteSession(ctx, session)
}

// ListUsers returns a filtered page of users to an administrator.
// Admin users cannot list or filter root accounts; only root administrators may do that.
func (s *Service) ListUsers(ctx context.Context, session string, filter domain.AdminUserFilter) (*domain.AdminUserPage, error) {
	actor, err := s.requireAdmin(ctx, session, false)
	if err != nil {
		return nil, err
	}
	if filter.Page < 1 {
		filter.Page = adminPageDefault
	}
	if filter.PageSize < 1 {
		filter.PageSize = adminPageSizeDefault
	}
	if filter.PageSize > adminPageSizeMax {
		filter.PageSize = adminPageSizeMax
	}
	if (filter.Status != 0 && filter.Status != StatusActive && filter.Status != StatusDisabled) ||
		(filter.Role != 0 && filter.Role != RoleRootAdmin && filter.Role != RoleSimpleUser && filter.Role != RoleAdmin) {
		return nil, domain.ErrInvalidAdminFilter
	}
	if actor.Role != RoleRootAdmin && filter.Role == RoleRootAdmin {
		return nil, domain.ErrForbidden
	}
	items, total, err := s.users.ListAdminUsers(ctx, filter, actor.Role != RoleRootAdmin)
	if err != nil {
		return nil, err
	}
	return &domain.AdminUserPage{Items: items, Page: filter.Page, PageSize: filter.PageSize, Total: total}, nil
}

// GetUser returns a safe user profile to an administrator.
// An admin cannot inspect a root account; only a root administrator may do that.
func (s *Service) GetUser(ctx context.Context, session string, targetID int64) (*domain.AdminUserSummary, error) {
	actor, err := s.requireAdmin(ctx, session, false)
	if err != nil {
		return nil, err
	}
	target, err := s.users.FindByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if target.Role == RoleRootAdmin && actor.Role != RoleRootAdmin {
		return nil, domain.ErrForbidden
	}
	return userSummary(target), nil
}

// DisableUser disables targetID and revokes its sessions, authorization codes, and refresh tokens.
// Only administrators may disable regular users; only root administrators may disable admin users.
// Root users and the caller itself cannot be disabled through this API.
// Access tokens already issued stay valid until they expire because resource servers verify them offline.
func (s *Service) DisableUser(ctx context.Context, session string, targetID int64) error {
	actor, err := s.requireAdmin(ctx, session, false)
	if err != nil {
		return err
	}
	if actor.ID == targetID {
		return domain.ErrForbidden
	}
	target, err := s.users.FindByID(ctx, targetID)
	if err != nil {
		return err
	}
	if !canManage(actor, target) {
		return domain.ErrForbidden
	}
	before := map[string]any{"status": target.Status, "role": target.Role, "tokens_version": target.TokensVersion}
	version, err := s.users.DisableUser(ctx, targetID)
	if err != nil {
		return err
	}
	s.cacheTokensVersion(ctx, targetID, version)
	return s.writeAudit(ctx, actor.ID, "user.disable", strconv.FormatInt(targetID, 10), before,
		map[string]any{"status": StatusDisabled, "tokens_version": version})
}

// EnableUser enables a disabled regular user and revokes credentials created before the change.
// Admin can enable regular users; only root can enable admin users. Root users cannot be modified here.
func (s *Service) EnableUser(ctx context.Context, session string, targetID int64) error {
	actor, err := s.requireAdmin(ctx, session, false)
	if err != nil {
		return err
	}
	if actor.ID == targetID {
		return domain.ErrForbidden
	}
	target, err := s.users.FindByID(ctx, targetID)
	if err != nil {
		return err
	}
	if !canManage(actor, target) {
		return domain.ErrForbidden
	}
	before := map[string]any{"status": target.Status, "role": target.Role, "tokens_version": target.TokensVersion}
	version, err := s.users.EnableUser(ctx, targetID)
	if err != nil {
		return err
	}
	s.cacheTokensVersion(ctx, targetID, version)
	return s.writeAudit(ctx, actor.ID, "user.enable", strconv.FormatInt(targetID, 10), before,
		map[string]any{"status": StatusActive, "tokens_version": version})
}

// SetUserRole lets root administrators change a user's role between regular user and admin.
// Root role assignment is not available over HTTP, the actor cannot change their own role,
// and changing the role increments tokens_version to invalidate old sessions and grants.
// Assigning the role the target already holds is a no-op that writes no audit event.
func (s *Service) SetUserRole(ctx context.Context, session string, targetID int64, role int8) error {
	actor, err := s.requireAdmin(ctx, session, true)
	if err != nil {
		return err
	}
	if actor.ID == targetID || (role != RoleSimpleUser && role != RoleAdmin) {
		return domain.ErrForbidden
	}
	target, err := s.users.FindByID(ctx, targetID)
	if err != nil {
		return err
	}
	if target.Role == RoleRootAdmin {
		return domain.ErrForbidden
	}
	if target.Role == role {
		// Nothing changes, so sessions stay valid and no audit event is written.
		return nil
	}
	before := map[string]any{"role": target.Role, "tokens_version": target.TokensVersion}
	version, err := s.users.SetUserRole(ctx, targetID, role)
	if err != nil {
		return err
	}
	s.cacheTokensVersion(ctx, targetID, version)
	return s.writeAudit(ctx, actor.ID, "user.set_role", strconv.FormatInt(targetID, 10), before,
		map[string]any{"role": role, "tokens_version": version})
}

// RevokeUserTokens forces targetID to log out everywhere by incrementing its tokens version.
// Any user may revoke its own tokens; managing another user's tokens follows user administration permissions.
// Access tokens already issued stay valid until they expire.
func (s *Service) RevokeUserTokens(ctx context.Context, session string, targetID int64) (bool, error) {
	actor, err := s.resolveSession(ctx, session)
	if err != nil {
		return false, err
	}
	self := actor.ID == targetID
	var target *domain.User
	if !self {
		if !isAdmin(actor) {
			return false, domain.ErrForbidden
		}
		target, err = s.users.FindByID(ctx, targetID)
		if err != nil {
			return false, err
		}
		if !canManage(actor, target) {
			return false, domain.ErrForbidden
		}
	} else {
		target = actor
	}
	version, err := s.users.IncrementTokensVersion(ctx, targetID)
	if err != nil {
		return false, err
	}
	s.cacheTokensVersion(ctx, targetID, version)
	if err := s.writeAudit(ctx, actor.ID, "user.revoke_tokens", strconv.FormatInt(targetID, 10),
		map[string]any{"tokens_version": target.TokensVersion}, map[string]any{"tokens_version": version}); err != nil {
		return self, err
	}
	return self, nil
}

// RevokeOwnTokens logs the session owner out everywhere by incrementing its tokens version,
// which invalidates the supplied session as well. An invalid session returns domain.ErrInvalidSession.
func (s *Service) RevokeOwnTokens(ctx context.Context, session string) error {
	actor, err := s.resolveSession(ctx, session)
	if err != nil {
		return err
	}
	_, err = s.RevokeUserTokens(ctx, session, actor.ID)
	return err
}

// CreateClient provisions an OAuth client and its callback registrations, returning the secret once.
// Only root administrators may create clients. Redirects must be exact HTTPS URLs, except localhost HTTP.
func (s *Service) CreateClient(ctx context.Context, session string, req *domain.CreateClientRequest) (*domain.CreateClientResponse, error) {
	actor, err := s.requireAdmin(ctx, session, true)
	if err != nil {
		return nil, err
	}
	if !validClientID(req.ClientID) || len(req.RedirectURIs) == 0 {
		return nil, domain.ErrInvalidAdminInput
	}
	secret, err := utils.RandToken(32)
	if err != nil {
		return nil, err
	}
	client := &domain.Client{
		ClientID: req.ClientID, ClientSecretHash: utils.SHA256Hex(secret), Status: clientStatusActive,
	}
	uris := make([]domain.ClientRedirectUri, 0, len(req.RedirectURIs))
	seen := make(map[string]struct{}, len(req.RedirectURIs))
	for _, item := range req.RedirectURIs {
		if err := validateRedirectURI(item.RedirectURI); err != nil {
			return nil, err
		}
		if _, dup := seen[item.RedirectURI]; dup {
			return nil, domain.ErrInvalidAdminInput
		}
		seen[item.RedirectURI] = struct{}{}
		accessTTL, refreshTTL := tokenLifetimes(item.AccessTokenExpireSec, item.RefreshTokenExpireSec)
		uris = append(uris, domain.ClientRedirectUri{
			RedirectUri: item.RedirectURI, Status: clientStatusActive,
			AccessTokenExpireSec: accessTTL, RefreshTokenExpireSec: refreshTTL,
		})
	}
	if err := s.clients.CreateAdminClient(ctx, client, uris); err != nil {
		return nil, err
	}
	if err := s.writeAudit(ctx, actor.ID, "client.create", req.ClientID, nil,
		map[string]any{"client_id": req.ClientID, "redirect_uri_count": len(uris)}); err != nil {
		return nil, err
	}
	created, err := s.clients.ListAdminClients(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range created {
		if item.ClientID == req.ClientID {
			return &domain.CreateClientResponse{Client: item, ClientSecret: secret}, nil
		}
	}
	return nil, errors.New("created client not found after insert")
}

// ListClients returns clients and their active redirect URI registrations to a root administrator.
func (s *Service) ListClients(ctx context.Context, session string) ([]domain.AdminClient, error) {
	if _, err := s.requireAdmin(ctx, session, true); err != nil {
		return nil, err
	}
	return s.clients.ListAdminClients(ctx)
}

// SetClientStatus enables or disables an OAuth client. Only root administrators may manage clients.
func (s *Service) SetClientStatus(ctx context.Context, session string, clientID string, status int8) error {
	actor, err := s.requireAdmin(ctx, session, true)
	if err != nil {
		return err
	}
	if status != clientStatusActive && status != clientStatusDisabled {
		return domain.ErrInvalidAdminInput
	}
	before := map[string]any{"status": "unknown"}
	if client, err := s.clients.FindByClientID(ctx, clientID); err == nil {
		before["status"] = client.Status
	} else if !errors.Is(err, domain.ErrClientNotSupported) {
		return err
	}
	if err := s.clients.SetAdminClientStatus(ctx, clientID, status); err != nil {
		return err
	}
	return s.writeAudit(ctx, actor.ID, "client.set_status", clientID, before, map[string]any{"status": status})
}

// RotateClientSecret replaces a client's secret and returns the new plaintext secret once.
// Only root administrators may rotate a client secret.
func (s *Service) RotateClientSecret(ctx context.Context, session string, clientID string) (*domain.RotateClientSecretResponse, error) {
	actor, err := s.requireAdmin(ctx, session, true)
	if err != nil {
		return nil, err
	}
	secret, err := utils.RandToken(32)
	if err != nil {
		return nil, err
	}
	if err := s.clients.RotateAdminClientSecret(ctx, clientID, utils.SHA256Hex(secret)); err != nil {
		return nil, err
	}
	if err := s.writeAudit(ctx, actor.ID, "client.rotate_secret", clientID, nil, map[string]any{"rotated": true}); err != nil {
		return nil, err
	}
	return &domain.RotateClientSecretResponse{ClientID: clientID, ClientSecret: secret}, nil
}

// AddRedirectURI adds or reactivates an exact callback URL for a client.
// Only root administrators may modify client registrations.
func (s *Service) AddRedirectURI(ctx context.Context, session string, clientID string, req *domain.CreateRedirectURIRequestBody) error {
	actor, err := s.requireAdmin(ctx, session, true)
	if err != nil {
		return err
	}
	if err := validateRedirectURI(req.RedirectURI); err != nil {
		return err
	}
	accessTTL, refreshTTL := tokenLifetimes(req.AccessTokenExpireSec, req.RefreshTokenExpireSec)
	uri := &domain.ClientRedirectUri{
		RedirectUri: req.RedirectURI, Status: clientStatusActive,
		AccessTokenExpireSec: accessTTL, RefreshTokenExpireSec: refreshTTL,
	}
	if err := s.clients.AddAdminRedirectURI(ctx, clientID, uri); err != nil {
		return err
	}
	return s.writeAudit(ctx, actor.ID, "client.redirect_uri.add", clientID,
		nil, map[string]any{"redirect_uri": req.RedirectURI})
}

// DeleteRedirectURI soft-deletes a callback URL registration.
// Only root administrators may modify client registrations.
func (s *Service) DeleteRedirectURI(ctx context.Context, session string, clientID string, uriID int64) error {
	actor, err := s.requireAdmin(ctx, session, true)
	if err != nil {
		return err
	}
	if err := s.clients.DeleteAdminRedirectURI(ctx, clientID, uriID); err != nil {
		return err
	}
	return s.writeAudit(ctx, actor.ID, "client.redirect_uri.delete", clientID,
		map[string]any{"redirect_uri_id": uriID}, nil)
}

// GetClient returns one client and all of its non-deleted redirect URI registrations.
// Only root administrators may inspect client registrations.
func (s *Service) GetClient(ctx context.Context, session string, clientID string) (*domain.AdminClient, error) {
	if _, err := s.requireAdmin(ctx, session, true); err != nil {
		return nil, err
	}
	return s.clients.GetAdminClient(ctx, clientID)
}

// UpdateRedirectURI partially updates a callback URL registration's status or token lifetimes.
// Only root administrators may modify client registrations. At least one field in req must be set.
func (s *Service) UpdateRedirectURI(ctx context.Context, session string, clientID string, uriID int64, req *domain.UpdateRedirectURIRequest) (*domain.ClientRedirectUri, error) {
	actor, err := s.requireAdmin(ctx, session, true)
	if err != nil {
		return nil, err
	}
	if req == nil || (req.Status == nil && req.AccessTokenExpireSec == nil && req.RefreshTokenExpireSec == nil) {
		return nil, domain.ErrInvalidAdminInput
	}
	updates := make(map[string]any, 3)
	if req.Status != nil {
		if *req.Status != clientStatusActive && *req.Status != clientStatusDisabled {
			return nil, domain.ErrInvalidAdminInput
		}
		updates["status"] = *req.Status
	}
	if req.AccessTokenExpireSec != nil {
		if *req.AccessTokenExpireSec < 1 || *req.AccessTokenExpireSec > 86400 {
			return nil, domain.ErrInvalidAdminInput
		}
		updates["access_token_expire_sec"] = *req.AccessTokenExpireSec
	}
	if req.RefreshTokenExpireSec != nil {
		if *req.RefreshTokenExpireSec < 1 || *req.RefreshTokenExpireSec > 31536000 {
			return nil, domain.ErrInvalidAdminInput
		}
		updates["refresh_token_expire_sec"] = *req.RefreshTokenExpireSec
	}

	var before map[string]any
	if client, err := s.clients.GetAdminClient(ctx, clientID); err == nil {
		for _, u := range client.RedirectURIs {
			if u.ID == uriID {
				before = map[string]any{
					"redirect_uri_id":          u.ID,
					"status":                   u.Status,
					"access_token_expire_sec":  u.AccessTokenExpireSec,
					"refresh_token_expire_sec": u.RefreshTokenExpireSec,
				}
				break
			}
		}
	} else if !errors.Is(err, domain.ErrClientNotSupported) {
		return nil, err
	}

	updated, err := s.clients.UpdateAdminRedirectURI(ctx, clientID, uriID, updates)
	if err != nil {
		return nil, err
	}
	after := map[string]any{
		"redirect_uri_id":          updated.ID,
		"status":                   updated.Status,
		"access_token_expire_sec":  updated.AccessTokenExpireSec,
		"refresh_token_expire_sec": updated.RefreshTokenExpireSec,
	}
	if err := s.writeAudit(ctx, actor.ID, "client.redirect_uri.update", clientID, before, after); err != nil {
		return nil, err
	}
	return updated, nil
}

// ListAuditLogs returns a filtered page of administrative audit events ordered newest first.
// Only root administrators may read audit logs.
func (s *Service) ListAuditLogs(ctx context.Context, session string, filter domain.AdminAuditFilter) (*domain.AdminAuditPage, error) {
	if _, err := s.requireAdmin(ctx, session, true); err != nil {
		return nil, err
	}
	if filter.Page < 1 {
		filter.Page = adminPageDefault
	}
	if filter.PageSize < 1 {
		filter.PageSize = adminPageSizeDefault
	}
	if filter.PageSize > adminPageSizeMax {
		filter.PageSize = adminPageSizeMax
	}
	if filter.ActorUserID < 0 {
		return nil, domain.ErrInvalidAdminFilter
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return nil, domain.ErrInvalidAdminFilter
	}
	items, total, err := s.audit.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &domain.AdminAuditPage{
		Items:    items,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Total:    total,
	}, nil
}

// requireAdmin validates session status and role; rootOnly requires the root administrator role.
func (s *Service) requireAdmin(ctx context.Context, session string, rootOnly bool) (*domain.User, error) {
	user, err := s.resolveSession(ctx, session)
	if err != nil {
		return nil, err
	}
	if rootOnly && user.Role != RoleRootAdmin {
		return nil, domain.ErrForbidden
	}
	if !rootOnly && !isAdmin(user) {
		return nil, domain.ErrForbidden
	}
	return user, nil
}

// writeAudit writes one sensitive mutation event with trace context and redacted JSON payloads.
func (s *Service) writeAudit(ctx context.Context, actorID int64, action string, target string, before any, after any) error {
	beforeJSON, err := marshalAuditValue(before)
	if err != nil {
		return err
	}
	afterJSON, err := marshalAuditValue(after)
	if err != nil {
		return err
	}
	return s.audit.Create(ctx, &domain.AdminAuditRecord{
		ActorUserID: actorID, Action: action, Target: target,
		BeforeJSON: beforeJSON, AfterJSON: afterJSON, TraceID: tracex.TraceID(ctx),
	})
}

// marshalAuditValue returns empty for nil or a JSON encoding for a redacted audit value.
func marshalAuditValue(value any) (string, error) {
	if value == nil {
		return "", nil
	}
	b, err := json.Marshal(value)
	return string(b), err
}

// validateRedirectURI accepts absolute HTTPS URLs and localhost HTTP URLs, and rejects
// credentials, fragments, query wildcards, and wildcard hosts.
func validateRedirectURI(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" || strings.Contains(u.Host, "*") {
		return domain.ErrInvalidAdminInput
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return nil
	case "http":
		host := u.Hostname()
		if host == "localhost" || net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback() {
			return nil
		}
	}
	return domain.ErrInvalidAdminInput
}

// tokenLifetimes substitutes the column defaults for zero access and refresh lifetimes.
func tokenLifetimes(access, refresh int64) (int64, int64) {
	if access == 0 {
		access = defaultAccessTokenExpireSec
	}
	if refresh == 0 {
		refresh = defaultRefreshTokenExpireSec
	}
	return access, refresh
}

// validClientID reports whether id is 3 to 64 ASCII letters, digits, '-' or '_'.
func validClientID(id string) bool {
	if len(id) < 3 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// userSummary creates a response-safe user representation.
func userSummary(user *domain.User) *domain.AdminUserSummary {
	return &domain.AdminUserSummary{
		ID: user.ID, Email: user.Email, UserName: user.UserName, Status: user.Status,
		Role: user.Role, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt,
	}
}

// cacheTokensVersion writes a version already committed to MySQL into Redis.
// A failed write is logged: every credential check reads MySQL, so revocation still takes effect.
func (s *Service) cacheTokensVersion(ctx context.Context, userID int64, version int64) {
	if err := s.store.SetTokensVersion(ctx, userID, version, s.sessionTTL); err != nil {
		s.logWithTrace(ctx).Warn("cache tokens version failed", zap.Int64("user_id", userID), zap.Error(err))
	}
}

// isAdmin reports whether user holds an administrator role.
func isAdmin(user *domain.User) bool {
	return user.Role == RoleRootAdmin || user.Role == RoleAdmin
}

// canManage reports whether actor may modify target: admins manage regular users and root manages admins.
func canManage(actor *domain.User, target *domain.User) bool {
	switch target.Role {
	case RoleSimpleUser:
		return isAdmin(actor)
	case RoleAdmin:
		return actor.Role == RoleRootAdmin
	default:
		return false
	}
}
