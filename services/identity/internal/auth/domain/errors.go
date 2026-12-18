package domain

import "errors"

var (
	// ErrServiceNotFound is a reserved sentinel for missing service dependencies.
	ErrServiceNotFound = errors.New("service not found")
	// ErrIdentifierAlreadyRegistered indicates that a non-deleted user already uses the email.
	ErrIdentifierAlreadyRegistered = errors.New("email already registered")
	// ErrIdentifierNotVerified indicates that no matching verification code was consumed.
	ErrIdentifierNotVerified = errors.New("email not verified")
	// ErrVerifyCodeExists indicates that an outstanding code prevented record creation.
	ErrVerifyCodeExists = errors.New("verify code exists")

	// ErrLockContention indicates that another request holds the per-identifier operation lock.
	ErrLockContention = errors.New("lock contention")
	// ErrIdentifierTypeNotSupported indicates an identifier type other than the supported ones.
	ErrIdentifierTypeNotSupported = errors.New("identifier type not supported")

	// ErrKVNotExists is a legacy missing-record sentinel; the current store uses false, nil.
	ErrKVNotExists = errors.New("KV does not exists")
	// ErrRedisServiceError classifies Redis failures in the HTTP handler.
	// The current store returns execution errors without adding this sentinel.
	ErrRedisServiceError = errors.New("redis service error")
)
