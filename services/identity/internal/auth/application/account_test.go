package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
)

func TestLoginWithCodeFlowAndAntiEnumeration(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	// Unknown account returns nil without sending email to prevent enumeration.
	if err := f.svc.SendLoginVerifyCode(ctx, "nobody@example.com", TypeEmail); err != nil {
		t.Fatalf("expected silent success for unknown email, got %v", err)
	}
	if len(f.codes.sent) != 0 {
		t.Fatalf("expected no email sent for unknown account, got %v", f.codes.sent)
	}

	if err := f.svc.SendLoginVerifyCode(ctx, testEmail, TypeEmail); err != nil {
		t.Fatalf("SendLoginVerifyCode failed: %v", err)
	}
	code := f.codes.sent[testEmail]
	if len(code) != 6 {
		t.Fatalf("want 6-digit code, got %q", code)
	}

	grant, err := f.svc.LoginWithCode(ctx, &domain.LoginWithCodeRequest{
		Identifier: testEmail, IdentifierType: TypeEmail, VerifyCode: code,
		ClientID: testClientID, RedirectURI: testRedirectURI,
	})
	if err != nil {
		t.Fatalf("LoginWithCode failed: %v", err)
	}
	if grant.AuthCode == "" || grant.Session == "" {
		t.Fatalf("expected auth code and session, got %+v", grant)
	}

	// Reusing the same code must fail.
	if _, err := f.svc.LoginWithCode(ctx, &domain.LoginWithCodeRequest{
		Identifier: testEmail, IdentifierType: TypeEmail, VerifyCode: code,
		ClientID: testClientID, RedirectURI: testRedirectURI,
	}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("reused code: want ErrInvalidCredentials, got %v", err)
	}
}

func TestVerifyCodeBruteForceDestroysCode(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	if err := f.svc.SendLoginVerifyCode(ctx, testEmail, TypeEmail); err != nil {
		t.Fatalf("SendLoginVerifyCode: %v", err)
	}
	realCode := f.codes.sent[testEmail]

	for i := 0; i < 5; i++ {
		_, err := f.svc.LoginWithCode(ctx, &domain.LoginWithCodeRequest{
			Identifier: testEmail, IdentifierType: TypeEmail, VerifyCode: "000000",
			ClientID: testClientID, RedirectURI: testRedirectURI,
		})
		if !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("attempt %d: want ErrInvalidCredentials, got %v", i+1, err)
		}
	}

	// After 5 wrong attempts the real code must already be destroyed.
	if _, err := f.svc.LoginWithCode(ctx, &domain.LoginWithCodeRequest{
		Identifier: testEmail, IdentifierType: TypeEmail, VerifyCode: realCode,
		ClientID: testClientID, RedirectURI: testRedirectURI,
	}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("real code after 5 failed attempts: want ErrInvalidCredentials, got %v", err)
	}
}

func TestResetPasswordRevokesExistingSessionsAndTokens(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	grant := f.login(t)
	tokens, err := f.exchange(grant.AuthCode)
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}

	// Short password rejected before consuming code.
	if err := f.svc.SendResetPasswordVerifyCode(ctx, testEmail, TypeEmail); err != nil {
		t.Fatalf("SendResetPasswordVerifyCode: %v", err)
	}
	code := f.codes.sent[testEmail]
	if err := f.svc.ResetPassword(ctx, &domain.ResetPasswordRequest{
		Identifier: testEmail, IdentifierType: TypeEmail, VerifyCode: code, NewPassword: "short",
	}); !errors.Is(err, domain.ErrInvalidPassword) {
		t.Fatalf("short password: want ErrInvalidPassword, got %v", err)
	}

	newPassword := "new-strong-password-123"
	if err := f.svc.ResetPassword(ctx, &domain.ResetPasswordRequest{
		Identifier: testEmail, IdentifierType: TypeEmail, VerifyCode: code, NewPassword: newPassword,
	}); err != nil {
		t.Fatalf("ResetPassword failed: %v", err)
	}

	// Existing session and refresh token must be rejected.
	if _, err := f.svc.CurrentUser(ctx, grant.Session); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("old session after reset: want ErrInvalidSession, got %v", err)
	}
	if _, err := f.refresh(tokens.RefreshToken); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("old refresh token after reset: want ErrInvalidGrant, got %v", err)
	}

	// New password works for login.
	if _, err := f.svc.LoginWithPassword(ctx, &domain.LoginWithPasswordRequest{
		Identifier: testEmail, IdentifierType: TypeEmail, Password: newPassword,
		ClientID: testClientID, RedirectURI: testRedirectURI,
	}); err != nil {
		t.Fatalf("login with new password failed: %v", err)
	}
}

func TestSelfServiceProfilePasswordAndEmail(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	grant := f.login(t)

	// UpdateProfile
	if _, err := f.svc.UpdateProfile(ctx, grant.Session, &domain.UpdateProfileRequest{UserName: "   "}); !errors.Is(err, domain.ErrInvalidUserInput) {
		t.Fatalf("blank username: want ErrInvalidUserInput, got %v", err)
	}
	updated, err := f.svc.UpdateProfile(ctx, grant.Session, &domain.UpdateProfileRequest{UserName: "  bob  "})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if updated.UserName != "bob" {
		t.Fatalf("want bob, got %q", updated.UserName)
	}

	// ChangePassword wrong old password
	if err := f.svc.ChangePassword(ctx, grant.Session, &domain.ChangePasswordRequest{
		OldPassword: "wrong-password", NewPassword: "new-password-456",
	}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("wrong old password: want ErrInvalidCredentials, got %v", err)
	}
	if err := f.svc.ChangePassword(ctx, grant.Session, &domain.ChangePasswordRequest{
		OldPassword: testPassword, NewPassword: "new-password-456",
	}); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if _, err := f.svc.CurrentUser(ctx, grant.Session); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("session after password change: want ErrInvalidSession, got %v", err)
	}

	// Re-login and test ChangeEmail
	grant2, err := f.svc.LoginWithPassword(ctx, &domain.LoginWithPasswordRequest{
		Identifier: testEmail, IdentifierType: TypeEmail, Password: "new-password-456",
		ClientID: testClientID, RedirectURI: testRedirectURI,
	})
	if err != nil {
		t.Fatalf("re-login: %v", err)
	}
	// Existing email conflict
	if err := f.svc.SendChangeEmailVerifyCode(ctx, grant2.Session, testAdminEmail); !errors.Is(err, domain.ErrIdentifierAlreadyRegistered) {
		t.Fatalf("conflict email: want ErrIdentifierAlreadyRegistered, got %v", err)
	}
	newEmail := "alice-new@example.com"
	if err := f.svc.SendChangeEmailVerifyCode(ctx, grant2.Session, newEmail); err != nil {
		t.Fatalf("SendChangeEmailVerifyCode: %v", err)
	}
	changeCode := f.codes.sent[newEmail]
	if err := f.svc.ChangeEmail(ctx, grant2.Session, &domain.ChangeEmailRequest{
		Password: "new-password-456", NewEmail: newEmail, VerifyCode: changeCode,
	}); err != nil {
		t.Fatalf("ChangeEmail: %v", err)
	}
	if f.users.byID[7].Email != newEmail {
		t.Fatalf("want email %s, got %s", newEmail, f.users.byID[7].Email)
	}
	if _, err := f.svc.CurrentUser(ctx, grant2.Session); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("session after email change: want ErrInvalidSession, got %v", err)
	}
}

func TestRevokeRefreshTokenAndUserInfo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	grant := f.login(t)
	tokens, err := f.exchange(grant.AuthCode)
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}

	// UserInfo works with valid access token.
	info, err := f.svc.UserInfo(ctx, tokens.AccessToken)
	if err != nil {
		t.Fatalf("UserInfo: %v", err)
	}
	if info.ID != 7 || info.Email != testEmail || info.UserName != "alice" {
		t.Fatalf("unexpected userinfo: %+v", info)
	}
	if _, err := f.svc.UserInfo(ctx, "not-a-jwt"); !errors.Is(err, domain.ErrInvalidAccessToken) {
		t.Fatalf("bad jwt: want ErrInvalidAccessToken, got %v", err)
	}

	// RevokeRefreshToken invalidates only that refresh token, and is idempotent.
	if err := f.svc.RevokeRefreshToken(ctx, &domain.RevokeTokenRequest{
		ClientID: testClientID, ClientSecret: "wrong-secret", RefreshToken: tokens.RefreshToken,
	}); !errors.Is(err, domain.ErrInvalidClient) {
		t.Fatalf("wrong secret: want ErrInvalidClient, got %v", err)
	}
	if err := f.svc.RevokeRefreshToken(ctx, &domain.RevokeTokenRequest{
		ClientID: testClientID, ClientSecret: testClientSecret, RefreshToken: tokens.RefreshToken,
	}); err != nil {
		t.Fatalf("RevokeRefreshToken: %v", err)
	}
	if err := f.svc.RevokeRefreshToken(ctx, &domain.RevokeTokenRequest{
		ClientID: testClientID, ClientSecret: testClientSecret, RefreshToken: tokens.RefreshToken,
	}); err != nil {
		t.Fatalf("idempotent RevokeRefreshToken: %v", err)
	}
	if _, err := f.refresh(tokens.RefreshToken); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("refresh after revoke: want ErrInvalidGrant, got %v", err)
	}

	// Disabled user fails UserInfo even if access token is not expired yet.
	f.users.byID[7].Status = StatusDisabled
	if _, err := f.svc.UserInfo(ctx, tokens.AccessToken); !errors.Is(err, domain.ErrInvalidAccessToken) {
		t.Fatalf("disabled userinfo: want ErrInvalidAccessToken, got %v", err)
	}
}

func TestAdminClientDetailUpdateRedirectAndAuditLogs(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	rootSession := f.loginAs(t, testAdminEmail).Session
	adminSession := f.loginAs(t, testAdmin2Email).Session

	// Non-root admin is forbidden from client detail, redirect update, and audit logs.
	if _, err := f.svc.GetClient(ctx, adminSession, testClientID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin GetClient: want ErrForbidden, got %v", err)
	}
	if _, err := f.svc.ListAuditLogs(ctx, adminSession, domain.AdminAuditFilter{}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin ListAuditLogs: want ErrForbidden, got %v", err)
	}

	// Root can fetch client detail.
	client, err := f.svc.GetClient(ctx, rootSession, testClientID)
	if err != nil {
		t.Fatalf("GetClient: %v", err)
	}
	if client.ClientID != testClientID || len(client.RedirectURIs) != 1 {
		t.Fatalf("unexpected client detail: %+v", client)
	}

	// Empty UpdateRedirectURI rejected.
	if _, err := f.svc.UpdateRedirectURI(ctx, rootSession, testClientID, 10, &domain.UpdateRedirectURIRequest{}); !errors.Is(err, domain.ErrInvalidAdminInput) {
		t.Fatalf("empty update: want ErrInvalidAdminInput, got %v", err)
	}

	statusDisabled := int8(2)
	accessTTL := int64(900)
	updated, err := f.svc.UpdateRedirectURI(ctx, rootSession, testClientID, 10, &domain.UpdateRedirectURIRequest{
		Status:               &statusDisabled,
		AccessTokenExpireSec: &accessTTL,
	})
	if err != nil {
		t.Fatalf("UpdateRedirectURI: %v", err)
	}
	if updated.Status != 2 || updated.AccessTokenExpireSec != 900 {
		t.Fatalf("unexpected updated redirect uri: %+v", updated)
	}

	// Audit log query returns the mutation event.
	page, err := f.svc.ListAuditLogs(ctx, rootSession, domain.AdminAuditFilter{
		Action: "client.redirect_uri.update",
		Target: testClientID,
	})
	if err != nil {
		t.Fatalf("ListAuditLogs: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ActorUserID != 1 {
		t.Fatalf("unexpected audit page: %+v", page)
	}

	// Invalid time range rejected.
	from := time.Now()
	to := from.Add(-time.Minute)
	if _, err := f.svc.ListAuditLogs(ctx, rootSession, domain.AdminAuditFilter{From: &from, To: &to}); !errors.Is(err, domain.ErrInvalidAdminFilter) {
		t.Fatalf("inverted time range: want ErrInvalidAdminFilter, got %v", err)
	}
}
