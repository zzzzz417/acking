package service

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
)

type fakeCodes struct {
	sent map[string]string
}

func (f *fakeCodes) SendCode(_ context.Context, emails []string, code string) error {
	if f.sent == nil {
		f.sent = make(map[string]string)
	}
	for _, e := range emails {
		f.sent[e] = code
	}
	return nil
}

func (f *fakeUsers) UpdateUserName(_ context.Context, id int64, userName string) (*domain.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	u.UserName = userName
	cp := *u
	return &cp, nil
}

func (f *fakeUsers) UpdatePassword(_ context.Context, id int64, passwordHash string) (int64, error) {
	u, ok := f.byID[id]
	if !ok {
		return 0, domain.ErrUserNotFound
	}
	u.PasswordHash = passwordHash
	u.TokensVersion++
	return u.TokensVersion, nil
}

func (f *fakeUsers) UpdateEmail(_ context.Context, id int64, newEmail string) (int64, error) {
	u, ok := f.byID[id]
	if !ok {
		return 0, domain.ErrUserNotFound
	}
	for _, other := range f.byID {
		if other.ID != id && other.Email == newEmail {
			return 0, domain.ErrIdentifierAlreadyRegistered
		}
	}
	u.Email = newEmail
	u.TokensVersion++
	return u.TokensVersion, nil
}

func (f *fakeUsers) EnableUser(_ context.Context, id int64) (int64, error) {
	u, ok := f.byID[id]
	if !ok {
		return 0, domain.ErrUserNotFound
	}
	if u.Status == StatusActive {
		return 0, domain.ErrUserAlreadyActive
	}
	u.Status = StatusActive
	u.TokensVersion++
	return u.TokensVersion, nil
}

func (f *fakeUsers) SetUserRole(_ context.Context, id int64, role int8) (int64, error) {
	u, ok := f.byID[id]
	if !ok || u.Role == RoleRootAdmin {
		return 0, domain.ErrUserNotFound
	}
	if u.Role != role {
		u.Role = role
		u.TokensVersion++
	}
	return u.TokensVersion, nil
}

func (f *fakeUsers) ListAdminUsers(_ context.Context, filter domain.AdminUserFilter, hideRoot bool) ([]domain.AdminUserSummary, int64, error) {
	ids := make([]int64, 0, len(f.byID))
	for id := range f.byID {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var matched []domain.AdminUserSummary
	for _, id := range ids {
		u := f.byID[id]
		if hideRoot && u.Role == RoleRootAdmin ||
			filter.Role != 0 && u.Role != filter.Role ||
			filter.Status != 0 && u.Status != filter.Status ||
			filter.Email != "" && !strings.Contains(u.Email, filter.Email) {
			continue
		}
		matched = append(matched, *userSummary(u))
	}
	start := min((filter.Page-1)*filter.PageSize, len(matched))
	end := min(start+filter.PageSize, len(matched))
	return matched[start:end], int64(len(matched)), nil
}

func (f *fakeClients) ListAdminClients(context.Context) ([]domain.AdminClient, error) {
	out := []domain.AdminClient{{ID: f.client.ID, ClientID: f.client.ClientID, Status: f.client.Status,
		RedirectURIs: []domain.ClientRedirectUri{f.redirect}}}
	for _, c := range f.created {
		out = append(out, domain.AdminClient{ID: c.ID, ClientID: c.ClientID, Status: c.Status})
	}
	return out, nil
}

func (f *fakeClients) CreateAdminClient(_ context.Context, client *domain.Client, _ []domain.ClientRedirectUri) error {
	if client.ClientID == f.client.ClientID {
		return domain.ErrClientAlreadyExists
	}
	for _, c := range f.created {
		if c.ClientID == client.ClientID {
			return domain.ErrClientAlreadyExists
		}
	}
	client.ID = int64(100 + len(f.created))
	f.created = append(f.created, *client)
	return nil
}

func (f *fakeClients) SetAdminClientStatus(_ context.Context, clientID string, status int8) error {
	if clientID != f.client.ClientID {
		return domain.ErrClientNotSupported
	}
	f.client.Status = status
	return nil
}

func (f *fakeClients) RotateAdminClientSecret(_ context.Context, clientID string, hash string) error {
	if clientID != f.client.ClientID {
		return domain.ErrClientNotSupported
	}
	f.client.ClientSecretHash = hash
	return nil
}

func (f *fakeClients) AddAdminRedirectURI(_ context.Context, clientID string, uri *domain.ClientRedirectUri) error {
	if clientID != f.client.ClientID {
		return domain.ErrClientNotSupported
	}
	if uri.RedirectUri == f.redirect.RedirectUri {
		return domain.ErrRedirectURIExists
	}
	return nil
}

func (f *fakeClients) DeleteAdminRedirectURI(_ context.Context, clientID string, _ int64) error {
	if clientID != f.client.ClientID {
		return domain.ErrClientNotSupported
	}
	return nil
}

func (f *fakeClients) GetAdminClient(_ context.Context, clientID string) (*domain.AdminClient, error) {
	if clientID != f.client.ClientID {
		return nil, domain.ErrClientNotSupported
	}
	return &domain.AdminClient{
		ID:           f.client.ID,
		ClientID:     f.client.ClientID,
		Status:       f.client.Status,
		RedirectURIs: []domain.ClientRedirectUri{f.redirect},
	}, nil
}

func (f *fakeClients) UpdateAdminRedirectURI(_ context.Context, clientID string, uriID int64, updates map[string]any) (*domain.ClientRedirectUri, error) {
	if clientID != f.client.ClientID || uriID != f.redirect.ID {
		return nil, domain.ErrClientNotSupported
	}
	if v, ok := updates["status"].(int8); ok {
		f.redirect.Status = v
	}
	if v, ok := updates["access_token_expire_sec"].(int64); ok {
		f.redirect.AccessTokenExpireSec = v
	}
	if v, ok := updates["refresh_token_expire_sec"].(int64); ok {
		f.redirect.RefreshTokenExpireSec = v
	}
	cp := f.redirect
	return &cp, nil
}

type fakeAudit struct {
	events []domain.AdminAuditRecord
}

func (f *fakeAudit) Create(_ context.Context, event *domain.AdminAuditRecord) error {
	cp := *event
	cp.ID = int64(len(f.events) + 1)
	if cp.CreatedAt.IsZero() {
		cp.CreatedAt = time.Now()
	}
	f.events = append(f.events, cp)
	return nil
}

func (f *fakeAudit) List(_ context.Context, filter domain.AdminAuditFilter) ([]domain.AdminAuditRecord, int64, error) {
	matched := make([]domain.AdminAuditRecord, 0, len(f.events))
	for i := len(f.events) - 1; i >= 0; i-- {
		e := f.events[i]
		if filter.ActorUserID > 0 && e.ActorUserID != filter.ActorUserID {
			continue
		}
		if filter.Action != "" && e.Action != filter.Action {
			continue
		}
		if filter.Target != "" && e.Target != filter.Target {
			continue
		}
		if filter.From != nil && e.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && e.CreatedAt.After(*filter.To) {
			continue
		}
		matched = append(matched, e)
	}
	start := min((filter.Page-1)*filter.PageSize, len(matched))
	end := min(start+filter.PageSize, len(matched))
	return matched[start:end], int64(len(matched)), nil
}

func (f *fakeAudit) actions() []string {
	out := make([]string, 0, len(f.events))
	for _, e := range f.events {
		out = append(out, e.Action)
	}
	return out
}
