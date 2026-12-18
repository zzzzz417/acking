package service

import (
	"context"
	"errors"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/pkg/utils"
)

// SendLoginVerifyCode submits a login verification email for an active account.
// To prevent account enumeration, an unknown or disabled account succeeds without sending an email.
// An unsupported identifier type returns domain.ErrIdentifierTypeNotSupported, a malformed email
// returns domain.ErrInvalidUserInput, and an outstanding code returns domain.ErrVerifyCodeExists.
func (s *Service) SendLoginVerifyCode(ctx context.Context, identifier string, identifierType string) error {
	return s.sendActiveAccountCode(ctx, identifier, identifierType, TypeLogin)
}

// SendResetPasswordVerifyCode submits a password-reset verification email for an active account.
// To prevent account enumeration, an unknown or disabled account succeeds without sending an email.
// An unsupported identifier type returns domain.ErrIdentifierTypeNotSupported, a malformed email
// returns domain.ErrInvalidUserInput, and an outstanding code returns domain.ErrVerifyCodeExists.
func (s *Service) SendResetPasswordVerifyCode(ctx context.Context, identifier string, identifierType string) error {
	return s.sendActiveAccountCode(ctx, identifier, identifierType, TypePassword)
}

// sendActiveAccountCode validates the email address, checks that an active user exists, and
// submits a verification code under codeType. Missing or disabled users return nil silently.
func (s *Service) sendActiveAccountCode(ctx context.Context, identifier string, identifierType string, codeType verifyCodeType) error {
	if identifierType != TypeEmail {
		return domain.ErrIdentifierTypeNotSupported
	}
	email, err := validateEmailAddress(identifier)
	if err != nil {
		return err
	}
	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if user.Status != StatusActive {
		return nil
	}
	return s.SendVerifyCode(ctx, email, TypeEmail, codeType)
}

// SendChangeEmailVerifyCode submits a verification code to newEmail for an authenticated user.
// An invalid session returns domain.ErrInvalidSession; a malformed email or the user's current
// email returns domain.ErrInvalidUserInput; an email already used by another account returns
// domain.ErrIdentifierAlreadyRegistered; an outstanding code returns domain.ErrVerifyCodeExists.
func (s *Service) SendChangeEmailVerifyCode(ctx context.Context, session string, newEmail string) error {
	user, err := s.resolveSession(ctx, session)
	if err != nil {
		return err
	}
	email, err := validateEmailAddress(newEmail)
	if err != nil {
		return err
	}
	if email == user.Email {
		return domain.ErrInvalidUserInput
	}
	exist, err := s.users.CheckExistByEmail(ctx, email)
	if err != nil {
		return err
	}
	if exist > 0 {
		return domain.ErrIdentifierAlreadyRegistered
	}
	return s.SendVerifyCode(ctx, email, TypeEmail, TypeChangeEmail)
}

// ResetPassword consumes a password-reset verification code, updates the password hash, and
// increments tokens_version so all existing sessions and refresh tokens are revoked.
// An unsupported identifier type returns domain.ErrIdentifierTypeNotSupported; an invalid password
// returns domain.ErrInvalidPassword; a disabled user returns domain.ErrUserDisabled; an unknown
// user or unmatched code returns domain.ErrIdentifierNotVerified; concurrent attempts return
// domain.ErrLockContention.
func (s *Service) ResetPassword(ctx context.Context, req *domain.ResetPasswordRequest) error {
	if req.IdentifierType != TypeEmail {
		return domain.ErrIdentifierTypeNotSupported
	}
	if err := validatePassword(req.NewPassword); err != nil {
		return err
	}
	email, err := validateEmailAddress(req.Identifier)
	if err != nil {
		return domain.ErrInvalidUserInput
	}

	namespace := string(TypePassword)
	lockToken, err := utils.RandCodes(10)
	if err != nil {
		return err
	}
	locked, err := s.store.TryLock(ctx, email, namespace, lockToken, s.defaultLockTimeout)
	if err != nil {
		return err
	}
	if !locked {
		return domain.ErrLockContention
	}
	defer s.releaseVerifyLock(ctx, email, namespace, lockToken)

	verified, err := s.store.StoredCode(ctx, email, req.VerifyCode, namespace)
	if err != nil {
		return err
	}
	if !verified {
		return domain.ErrIdentifierNotVerified
	}

	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.ErrIdentifierNotVerified
	}
	if err != nil {
		return err
	}
	if user.Status != StatusActive {
		return domain.ErrUserDisabled
	}

	hash, err := utils.BcryptGen(req.NewPassword)
	if err != nil {
		return err
	}
	version, err := s.users.UpdatePassword(ctx, user.ID, hash)
	if err != nil {
		return err
	}
	s.cacheTokensVersion(ctx, user.ID, version)
	return nil
}

// UpdateProfile updates the authenticated user's display name and returns the updated summary.
// An invalid session returns domain.ErrInvalidSession; a blank or oversized display name returns
// domain.ErrInvalidUserInput.
func (s *Service) UpdateProfile(ctx context.Context, session string, req *domain.UpdateProfileRequest) (*domain.AdminUserSummary, error) {
	user, err := s.resolveSession(ctx, session)
	if err != nil {
		return nil, err
	}
	name, err := validateUserName(req.UserName)
	if err != nil {
		return nil, err
	}
	updated, err := s.users.UpdateUserName(ctx, user.ID, name)
	if err != nil {
		return nil, err
	}
	return userSummary(updated), nil
}

// ChangePassword verifies the caller's current password, replaces the stored password hash, and
// increments tokens_version so all sessions and refresh tokens are invalidated.
// An invalid session returns domain.ErrInvalidSession; a wrong current password returns
// domain.ErrInvalidCredentials; an invalid replacement password returns domain.ErrInvalidPassword.
func (s *Service) ChangePassword(ctx context.Context, session string, req *domain.ChangePasswordRequest) error {
	user, err := s.resolveSession(ctx, session)
	if err != nil {
		return err
	}
	if !utils.BcryptVerify(user.PasswordHash, req.OldPassword) {
		return domain.ErrInvalidCredentials
	}
	if err := validatePassword(req.NewPassword); err != nil {
		return err
	}
	hash, err := utils.BcryptGen(req.NewPassword)
	if err != nil {
		return err
	}
	version, err := s.users.UpdatePassword(ctx, user.ID, hash)
	if err != nil {
		return err
	}
	s.cacheTokensVersion(ctx, user.ID, version)
	return nil
}

// ChangeEmail verifies the caller's password and a verification code sent to req.NewEmail,
// then updates the user's email address and increments tokens_version to revoke old sessions.
// An invalid session returns domain.ErrInvalidSession; a wrong password returns
// domain.ErrInvalidCredentials; a malformed email or the user's current email returns
// domain.ErrInvalidUserInput; a conflicting email returns domain.ErrIdentifierAlreadyRegistered;
// an unmatched verification code returns domain.ErrIdentifierNotVerified; concurrent attempts
// return domain.ErrLockContention.
func (s *Service) ChangeEmail(ctx context.Context, session string, req *domain.ChangeEmailRequest) error {
	user, err := s.resolveSession(ctx, session)
	if err != nil {
		return err
	}
	if !utils.BcryptVerify(user.PasswordHash, req.Password) {
		return domain.ErrInvalidCredentials
	}
	newEmail, err := validateEmailAddress(req.NewEmail)
	if err != nil {
		return err
	}
	if newEmail == user.Email {
		return domain.ErrInvalidUserInput
	}
	exist, err := s.users.CheckExistByEmail(ctx, newEmail)
	if err != nil {
		return err
	}
	if exist > 0 {
		return domain.ErrIdentifierAlreadyRegistered
	}

	namespace := string(TypeChangeEmail)
	lockToken, err := utils.RandCodes(10)
	if err != nil {
		return err
	}
	locked, err := s.store.TryLock(ctx, newEmail, namespace, lockToken, s.defaultLockTimeout)
	if err != nil {
		return err
	}
	if !locked {
		return domain.ErrLockContention
	}
	defer s.releaseVerifyLock(ctx, newEmail, namespace, lockToken)

	verified, err := s.store.StoredCode(ctx, newEmail, req.VerifyCode, namespace)
	if err != nil {
		return err
	}
	if !verified {
		return domain.ErrIdentifierNotVerified
	}

	version, err := s.users.UpdateEmail(ctx, user.ID, newEmail)
	if err != nil {
		return err
	}
	s.cacheTokensVersion(ctx, user.ID, version)
	return nil
}
