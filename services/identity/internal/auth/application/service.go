package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/identity/internal/platform/config"
	"github.com/zzzz417/acking/services/pkg/platform/tracex"
	"github.com/zzzz417/acking/services/pkg/snowflakes"
	"github.com/zzzz417/acking/services/pkg/utils"
	"go.uber.org/zap"
)

// Service coordinates registration, verification-code submission, password login,
// authorization-code exchange, and access-token refresh.
// Its dependencies remain owned by the caller.
type Service struct {
	codes   CodeService
	users   userService
	clients clientService
	store   redisStore
	signer  tokenSigner
	audit   auditWriter

	// idGen assigns user identifiers before persistence.
	idGen *snowflakes.Generator
	// codeSize is the number of decimal digits copied from server configuration.
	codeSize uint

	// sessionTTL is the lifetime of login-session records.
	sessionTTL time.Duration
	// authCodeTTL is the lifetime of one-time authorization codes.
	authCodeTTL time.Duration

	defaultLockTimeout time.Duration

	log *zap.Logger
}

// NewService wires authentication dependencies and copies the verification-code size,
// session lifetime, and authorization-code lifetime from cfg.
// cfg, idGen, codes, store, users, clients, signer, and audit must be non-nil and ready for use.
// It does not validate configuration or open or close dependency resources.
func NewService(
	codes CodeService,
	store redisStore,
	users userService,
	clients clientService,
	signer tokenSigner,
	audit auditWriter,
	cfg *config.Server,
	idGen *snowflakes.Generator,
	log *zap.Logger,
) *Service {
	return &Service{
		codes:              codes,
		store:              store,
		users:              users,
		clients:            clients,
		signer:             signer,
		audit:              audit,
		codeSize:           cfg.VerifyCodeSize,
		sessionTTL:         cfg.SessionTimeout,
		authCodeTTL:        cfg.AuthCodeTimeout,
		idGen:              idGen,
		defaultLockTimeout: 10 * time.Second,
		log:                log,
	}
}

func (s *Service) logWithTrace(ctx context.Context) *zap.Logger {
	return s.log.With(zap.String("trace_id", tracex.TraceID(ctx)))
}

const (
	// RoleDefault is the role assigned during registration.
	RoleDefault int8 = 2
	// RoleRootAdmin identifies a root administrator in persisted user records.
	RoleRootAdmin int8 = 1
	// RoleSimpleUser identifies a regular user in persisted user records.
	RoleSimpleUser int8 = 2
	// RoleAdmin identifies an administrator in persisted user records.
	RoleAdmin int8 = 3

	// StatusDefault is the user state assigned during registration.
	StatusDefault int8 = 1
	// StatusActive identifies an enabled user record.
	StatusActive int8 = 1
	// StatusDisabled identifies a disabled user record.
	StatusDisabled int8 = 2

	// TokenVersionDefault initializes the persisted token-invalidation version.
	TokenVersionDefault = 1
)

type verifyCodeType string

const (
	TypeRegister    verifyCodeType = "register"
	TypeLogin       verifyCodeType = "login"
	TypePassword    verifyCodeType = "password"
	TypeChangeEmail verifyCodeType = "change_email"
)

const (
	TypeEmail string = "email"
	TypePhone string = "phone"

	// minPasswordBytes is the shortest plaintext password accepted by registration and password changes.
	minPasswordBytes = 8
	// maxPasswordBytes matches bcrypt's 72-byte input limit so passwords are never silently truncated.
	maxPasswordBytes = 72
	// maxUserNameRunes matches the user.user_name VARCHAR(32) column limit.
	maxUserNameRunes = 32
	// maxEmailLen matches the user.email VARCHAR(256) column limit.
	maxEmailLen = 256
)

// Register consumes an email verification code and persists a new user.
// req must be non-nil and contain the caller-validated registration fields.
// An invalid password returns domain.ErrInvalidPassword; a malformed email or display name
// returns domain.ErrInvalidUserInput; an existing non-deleted user returns
// domain.ErrIdentifierAlreadyRegistered; an unmatched code returns domain.ErrIdentifierNotVerified.
// Other dependency errors propagate.
// Code consumption precedes ID generation, password hashing, and SQL insertion;
// failures in those later operations do not restore the consumed code.
func (s *Service) Register(ctx context.Context, req *domain.RegisterRequest) error {
	// now only allow email, temp
	switch req.IdentifierType {
	case TypeEmail:
	default:
		return domain.ErrIdentifierTypeNotSupported
	}

	if err := validatePassword(req.Password); err != nil {
		return err
	}
	userName, err := validateUserName(req.UserName)
	if err != nil {
		return err
	}

	var user *domain.User
	var sCodeType = string(TypeRegister)
	var identifier string
	// Check exist
	switch req.IdentifierType {
	case TypeEmail:
		emailV, err := validateEmailAddress(req.Identifier)
		if err != nil {
			return err
		}
		identifier = emailV
		exist, err := s.users.CheckExistByEmail(ctx, emailV)
		if err != nil {
			return err
		}
		if exist > 0 {
			return domain.ErrIdentifierAlreadyRegistered
		}

		user = &domain.User{}
		user.Email = emailV
	case TypePhone:
		return domain.ErrIdentifierTypeNotSupported
	default:
		return domain.ErrIdentifierTypeNotSupported
	}

	// Try Lock
	token, err := utils.RandCodes(10)
	if err != nil {
		return err
	}
	res, err := s.store.TryLock(ctx, identifier, sCodeType, token, s.defaultLockTimeout)
	if err != nil {
		return err
	}
	if !res {
		return domain.ErrLockContention
	}
	// Unlock defer
	defer s.releaseVerifyLock(ctx, identifier, sCodeType, token)

	verify, err := s.store.StoredCode(ctx, identifier, req.VerifyCode, sCodeType)
	if err != nil {
		return err
	}
	if !verify {
		return domain.ErrIdentifierNotVerified
	}

	preSelectID, err := s.idGen.NextID()
	if err != nil {
		return err
	}

	secret, err := utils.BcryptGen(req.Password)
	if err != nil {
		return err
	}

	user.ID = preSelectID
	user.PasswordHash = secret
	user.Status = StatusActive
	user.Role = RoleDefault
	user.TokensVersion = TokenVersionDefault
	user.UserName = userName

	if err := s.users.CreateUser(ctx, user); err != nil {
		return err
	}
	return nil
}

// SendVerifyCode reserves a random code and submits its email delivery request.
// identifier is validated as an email address when identifierType is TypeEmail.
// An existing record returns domain.ErrVerifyCodeExists.
// Submission errors trigger a record-removal attempt; errors.Join preserves both failures.
// A nil error confirms submission to the sender, not final email delivery.
func (s *Service) SendVerifyCode(ctx context.Context, identifier string, identifierType string, codeType verifyCodeType) error {
	// now only allow email, temp
	switch identifierType {
	case TypeEmail:
		var err error
		identifier, err = validateEmailAddress(identifier)
		if err != nil {
			return err
		}
	default:
		return domain.ErrIdentifierTypeNotSupported
	}

	var sCodeType = string(codeType)
	// Try Lock
	token, err := utils.RandCodes(10)
	if err != nil {
		return err
	}
	res, err := s.store.TryLock(ctx, identifier, sCodeType, token, s.defaultLockTimeout)
	if err != nil {
		return err
	}
	if !res {
		return domain.ErrVerifyCodeExists
	}
	// Unlock defer
	defer s.releaseVerifyLock(ctx, identifier, sCodeType, token)

	// Generat random code
	code, err := utils.RandCodes(s.codeSize)
	if err != nil {
		return err
	}

	// Set Key-Code on Redis
	setStatus, err := s.store.SetCode(ctx, identifier, code, sCodeType)
	if err != nil {
		return err
	}
	if !setStatus {
		return domain.ErrVerifyCodeExists
	}

	// Send code
	switch identifierType {
	case TypeEmail:
		err = s.codes.SendCode(ctx, []string{identifier}, code)
		if err == nil {
			return nil
		}
	case TypePhone:
		return domain.ErrIdentifierTypeNotSupported
	default:
		return domain.ErrIdentifierTypeNotSupported
	}

	// Del key-code
	_, err1 := s.store.UnsetCode(ctx, identifier, sCodeType)
	if err1 != nil {
		return errors.Join(err, err1)
	}
	return err
}

// validatePassword checks that password meets the 8 to 72 byte length requirement.
func validatePassword(password string) error {
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return domain.ErrInvalidPassword
	}
	return nil
}

// validateUserName trims surrounding whitespace and requires 1 to 32 runes.
func validateUserName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(name)
	if n == 0 || n > maxUserNameRunes {
		return "", domain.ErrInvalidUserInput
	}
	return name, nil
}

// validateEmailAddress trims surrounding whitespace and requires a bare RFC 5322 address within
// the 256-byte column limit.
func validateEmailAddress(raw string) (string, error) {
	email := strings.TrimSpace(raw)
	if email == "" || len(email) > maxEmailLen {
		return "", domain.ErrInvalidUserInput
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, "@") {
		return "", domain.ErrInvalidUserInput
	}
	return email, nil
}

func (s *Service) releaseVerifyLock(
	ctx context.Context,
	identifier string,
	namespace string,
	token string,
) {
	cleanupCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		time.Second,
	)
	defer cancel()

	release, err := s.store.Unlock(cleanupCtx, identifier, namespace, token)
	if err != nil {
		s.logWithTrace(ctx).Error("unlock verification lock failed", zap.Error(err))
		return
	}
	if !release {
		s.logWithTrace(ctx).Info("unlock verification lock expired")
		return
	}
}
