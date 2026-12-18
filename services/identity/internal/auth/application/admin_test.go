package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/pkg/utils"
)

// Fixture users: 1 is root, 3 is admin, 7 is a regular user.
type sessions struct{ root, admin, user string }

func (f *fixture) sessions(t *testing.T) sessions {
	t.Helper()
	return sessions{
		root:  f.loginAs(t, testAdminEmail).Session,
		admin: f.loginAs(t, testAdmin2Email).Session,
		user:  f.login(t).Session,
	}
}

func TestUserAdminPermissionMatrix(t *testing.T) {
	ctx := context.Background()
	type op func(f *fixture, session string, target int64) error
	ops := map[string]op{
		"get":     func(f *fixture, s string, id int64) error { _, err := f.svc.GetUser(ctx, s, id); return err },
		"disable": func(f *fixture, s string, id int64) error { return f.svc.DisableUser(ctx, s, id) },
		"revoke":  func(f *fixture, s string, id int64) error { _, err := f.svc.RevokeUserTokens(ctx, s, id); return err },
		"role":    func(f *fixture, s string, id int64) error { return f.svc.SetUserRole(ctx, s, id, RoleAdmin) },
	}
	cases := []struct {
		op     string
		actor  string
		target int64
		want   error
	}{
		{"get", "user", 3, domain.ErrForbidden},
		{"get", "admin", 7, nil},
		{"get", "admin", 1, domain.ErrForbidden},
		{"get", "root", 1, nil},
		{"get", "", 7, domain.ErrInvalidSession},

		{"disable", "user", 7, domain.ErrForbidden},
		{"disable", "admin", 7, nil},
		{"disable", "admin", 3, domain.ErrForbidden},
		{"disable", "admin", 1, domain.ErrForbidden},
		{"disable", "root", 3, nil},
		{"disable", "root", 1, domain.ErrForbidden},

		{"revoke", "user", 3, domain.ErrForbidden},
		{"revoke", "user", 7, nil},
		{"revoke", "admin", 7, nil},
		{"revoke", "admin", 1, domain.ErrForbidden},
		{"revoke", "root", 3, nil},

		{"role", "user", 7, domain.ErrForbidden},
		{"role", "admin", 7, domain.ErrForbidden},
		{"role", "root", 7, nil},
		{"role", "root", 1, domain.ErrForbidden},
		{"role", "root", 999, domain.ErrUserNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.op+"/"+tc.actor, func(t *testing.T) {
			f := newFixture(t)
			s := f.sessions(t)
			session := map[string]string{"root": s.root, "admin": s.admin, "user": s.user, "": ""}[tc.actor]
			if err := ops[tc.op](f, session, tc.target); !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}
}

func TestSetUserRoleRevokesOldSessionAndAudits(t *testing.T) {
	f := newFixture(t)
	s := f.sessions(t)
	ctx := context.Background()

	if err := f.svc.SetUserRole(ctx, s.root, 7, RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if f.users.byID[7].Role != RoleAdmin {
		t.Fatal("role not changed")
	}
	// Re-assigning the same role changes nothing and is not audited.
	if err := f.svc.SetUserRole(ctx, s.root, 7, RoleAdmin); err != nil || f.users.byID[7].TokensVersion != 2 {
		t.Fatalf("same role: err=%v version=%d", err, f.users.byID[7].TokensVersion)
	}
	// The promoted user's old session must not carry the new privileges.
	if _, err := f.svc.ListUsers(ctx, s.user, domain.AdminUserFilter{}); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("old session after role change: want ErrInvalidSession, got %v", err)
	}
	// Root cannot be assigned over the API.
	if err := f.svc.SetUserRole(ctx, s.root, 7, RoleRootAdmin); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("assign root: want ErrForbidden, got %v", err)
	}
	// A demoted admin loses administrator access immediately.
	if err := f.svc.SetUserRole(ctx, s.root, 3, RoleSimpleUser); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ListUsers(ctx, s.admin, domain.AdminUserFilter{}); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("demoted admin: want ErrInvalidSession, got %v", err)
	}
	if got := f.audit.actions(); !slices.Equal(got, []string{"user.set_role", "user.set_role"}) {
		t.Fatalf("audit actions = %v", got)
	}
	if f.audit.events[0].ActorUserID != 1 || f.audit.events[0].Target != "7" {
		t.Fatalf("audit event = %+v", f.audit.events[0])
	}
}

func TestEnableUser(t *testing.T) {
	f := newFixture(t)
	s := f.sessions(t)
	ctx := context.Background()
	if err := f.svc.EnableUser(ctx, s.admin, 7); !errors.Is(err, domain.ErrUserAlreadyActive) {
		t.Fatalf("enable active: want ErrUserAlreadyActive, got %v", err)
	}
	if err := f.svc.DisableUser(ctx, s.admin, 7); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.EnableUser(ctx, s.user, 7); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("disabled user enables itself: want ErrInvalidSession, got %v", err)
	}
	if err := f.svc.EnableUser(ctx, s.admin, 7); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if f.users.byID[7].Status != StatusActive || f.users.byID[7].TokensVersion != 3 {
		t.Fatalf("user after enable: %+v", f.users.byID[7])
	}
	// The session from before the disable stays revoked after re-enabling.
	if _, err := f.svc.CurrentUser(ctx, s.user); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("pre-disable session: want ErrInvalidSession, got %v", err)
	}
}

func TestListUsersHidesRootFromAdmin(t *testing.T) {
	f := newFixture(t)
	s := f.sessions(t)
	ctx := context.Background()

	page, err := f.svc.ListUsers(ctx, s.admin, domain.AdminUserFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || page.Page != 1 || page.PageSize != adminPageSizeDefault {
		t.Fatalf("admin page = %+v", page)
	}
	for _, u := range page.Items {
		if u.Role == RoleRootAdmin {
			t.Fatal("admin can see root")
		}
	}
	if _, err := f.svc.ListUsers(ctx, s.admin, domain.AdminUserFilter{Role: RoleRootAdmin}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin filters root: want ErrForbidden, got %v", err)
	}
	if _, err := f.svc.ListUsers(ctx, s.admin, domain.AdminUserFilter{Status: 9}); !errors.Is(err, domain.ErrInvalidAdminFilter) {
		t.Fatalf("bad status: want ErrInvalidAdminFilter, got %v", err)
	}
	page, err = f.svc.ListUsers(ctx, s.root, domain.AdminUserFilter{PageSize: 1000})
	if err != nil || page.Total != 3 || page.PageSize != adminPageSizeMax {
		t.Fatalf("root page = %+v, %v", page, err)
	}
}

func TestClientAdminIsRootOnly(t *testing.T) {
	f := newFixture(t)
	s := f.sessions(t)
	ctx := context.Background()
	req := &domain.CreateClientRequest{ClientID: "oj-web", RedirectURIs: []domain.CreateRedirectURIRequest{
		{RedirectURI: "https://oj.example.com/callback"},
	}}

	if _, err := f.svc.CreateClient(ctx, s.admin, req); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin creates client: want ErrForbidden, got %v", err)
	}
	if _, err := f.svc.ListClients(ctx, s.admin); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin lists clients: want ErrForbidden, got %v", err)
	}
	if _, err := f.svc.RotateClientSecret(ctx, s.admin, testClientID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin rotates secret: want ErrForbidden, got %v", err)
	}

	created, err := f.svc.CreateClient(ctx, s.root, req)
	if err != nil {
		t.Fatalf("root creates client: %v", err)
	}
	if created.ClientSecret == "" || created.Client.ClientID != "oj-web" {
		t.Fatalf("create response = %+v", created)
	}
	if f.created(t, "oj-web").ClientSecretHash != utils.SHA256Hex(created.ClientSecret) {
		t.Fatal("stored secret hash does not match returned secret")
	}
	if _, err := f.svc.CreateClient(ctx, s.root, req); !errors.Is(err, domain.ErrClientAlreadyExists) {
		t.Fatalf("duplicate client: want ErrClientAlreadyExists, got %v", err)
	}

	// Rotating the secret makes the old one fail client authentication.
	rotated, err := f.svc.RotateClientSecret(ctx, s.root, testClientID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.exchange("any-code"); !errors.Is(err, domain.ErrInvalidClient) {
		t.Fatalf("old secret after rotation: want ErrInvalidClient, got %v", err)
	}
	if rotated.ClientSecret == testClientSecret {
		t.Fatal("secret did not change")
	}
	if !slices.Contains(f.audit.actions(), "client.rotate_secret") {
		t.Fatalf("audit actions = %v", f.audit.actions())
	}
	for _, e := range f.audit.events {
		if e.AfterJSON != "" && (strings.Contains(e.AfterJSON, rotated.ClientSecret) || strings.Contains(e.AfterJSON, created.ClientSecret)) {
			t.Fatalf("secret leaked into audit: %+v", e)
		}
	}
}

func TestClientInputValidation(t *testing.T) {
	f := newFixture(t)
	s := f.sessions(t)
	ctx := context.Background()
	bad := map[string]*domain.CreateClientRequest{
		"client id chars": {ClientID: "bad id!", RedirectURIs: []domain.CreateRedirectURIRequest{{RedirectURI: "https://x.example.com/cb"}}},
		"plain http":      {ClientID: "x1", RedirectURIs: []domain.CreateRedirectURIRequest{{RedirectURI: "http://x.example.com/cb"}}},
		"wildcard host":   {ClientID: "x2", RedirectURIs: []domain.CreateRedirectURIRequest{{RedirectURI: "https://*.example.com/cb"}}},
		"fragment":        {ClientID: "x3", RedirectURIs: []domain.CreateRedirectURIRequest{{RedirectURI: "https://x.example.com/cb#frag"}}},
		"userinfo":        {ClientID: "x4", RedirectURIs: []domain.CreateRedirectURIRequest{{RedirectURI: "https://u:p@x.example.com/cb"}}},
		"duplicate uri": {ClientID: "x5", RedirectURIs: []domain.CreateRedirectURIRequest{
			{RedirectURI: "https://x.example.com/cb"}, {RedirectURI: "https://x.example.com/cb"},
		}},
	}
	for name, req := range bad {
		if _, err := f.svc.CreateClient(ctx, s.root, req); !errors.Is(err, domain.ErrInvalidAdminInput) {
			t.Errorf("%s: want ErrInvalidAdminInput, got %v", name, err)
		}
	}
	ok := &domain.CreateClientRequest{ClientID: "local_dev-1", RedirectURIs: []domain.CreateRedirectURIRequest{
		{RedirectURI: "http://localhost:5174/callback"}, {RedirectURI: "http://127.0.0.1:5174/callback"},
	}}
	if _, err := f.svc.CreateClient(ctx, s.root, ok); err != nil {
		t.Fatalf("loopback http: %v", err)
	}
	err := f.svc.AddRedirectURI(ctx, s.root, testClientID, &domain.CreateRedirectURIRequestBody{RedirectURI: testRedirectURI})
	if !errors.Is(err, domain.ErrRedirectURIExists) {
		t.Fatalf("existing uri: want ErrRedirectURIExists, got %v", err)
	}
	if err := f.svc.SetClientStatus(ctx, s.root, testClientID, 9); !errors.Is(err, domain.ErrInvalidAdminInput) {
		t.Fatalf("bad status: want ErrInvalidAdminInput, got %v", err)
	}
}

func TestSelfServiceSessions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	first := f.login(t).Session
	second := f.login(t).Session

	me, err := f.svc.CurrentUser(ctx, first)
	if err != nil || me.ID != 7 {
		t.Fatalf("me = %+v, %v", me, err)
	}
	if err := f.svc.Logout(ctx, first); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CurrentUser(ctx, first); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("after logout: want ErrInvalidSession, got %v", err)
	}
	if _, err := f.svc.CurrentUser(ctx, second); err != nil {
		t.Fatalf("logout must only end one session: %v", err)
	}
	if err := f.svc.Logout(ctx, ""); err != nil {
		t.Fatalf("logout without session: %v", err)
	}
	if err := f.svc.RevokeOwnTokens(ctx, second); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CurrentUser(ctx, second); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("after revoke-all: want ErrInvalidSession, got %v", err)
	}
}

func (f *fixture) created(t *testing.T, clientID string) domain.Client {
	t.Helper()
	for _, c := range f.clients.created {
		if c.ClientID == clientID {
			return c
		}
	}
	t.Fatalf("client %s not created", clientID)
	return domain.Client{}
}
