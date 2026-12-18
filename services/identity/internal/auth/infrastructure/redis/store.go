package authredis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// emailVerifyCodePrefix separates verification records from other service keys.
	emailVerifyCodePrefix = "email_verify_code"

	lockFix = "lock"
	// attemptsFix namespaces per-code failed verification attempt counters.
	attemptsFix = "attempts"
	// maxVerifyCodeAttempts destroys a verification code after this many failed matches.
	maxVerifyCodeAttempts = 5
)

// Store persists verification codes, operation locks, and login token records using a
// caller-owned Redis client.
type Store struct {
	redis                *redis.Client
	serverName           string
	verifyCodeExpiration time.Duration
}

// NewStore borrows redis and records the key namespace and verification-code expiration.
// redis must be non-nil and remain open while the Store is used.
// The constructor applies no defaults or argument validation.
func NewStore(redis *redis.Client, serverName string, verifyCodeExpiration time.Duration) *Store {
	return &Store{
		redis:                redis,
		serverName:           serverName,
		verifyCodeExpiration: verifyCodeExpiration,
	}
}

// codeKey identifies the outstanding verification record for one service and email.
func codeKey(serverName, email string, obj ...string) string {
	key := fmt.Sprintf("%s://%s://%s", serverName, emailVerifyCodePrefix, email)
	for _, b := range obj {
		key = fmt.Sprintf("%s://%s", key, b)
	}
	return key
}

// SetCode uses SET NX to create a verification record without replacing an existing key.
// It returns false, nil when the key exists. A zero configured expiration omits the TTL.
// Creating a new record clears any stale failed-attempt counter for that identifier and namespace.
// Redis execution errors are returned to the caller.
func (s *Store) SetCode(c context.Context, identifier string, code string, namespace string) (bool, error) {
	var key string = codeKey(s.serverName, identifier, namespace)
	status, err := s.redis.SetNX(c, key, code, s.verifyCodeExpiration).Result()
	if err == nil && status {
		_ = s.redis.Del(c, codeKey(s.serverName, identifier, namespace, attemptsFix)).Err()
	}
	return status, err
}

// UnsetCode deletes the verification key and its failed-attempt counter for identifier and namespace,
// returning the number of keys removed.
func (s *Store) UnsetCode(c context.Context, identifier string, namespace string) (int64, error) {
	var key string = codeKey(s.serverName, identifier, namespace)
	var attemptsKey string = codeKey(s.serverName, identifier, namespace, attemptsFix)
	v, err := s.redis.Del(c, key, attemptsKey).Result()
	return v, err
}

// StoredCode atomically matches code against the stored value and deletes a match.
// An absent, expired, or mismatched code returns false, nil.
// Repeated mismatches increment the per-code attempt counter and invalidate the code after
// maxVerifyCodeAttempts failures. A successful match returns true, nil; script and Redis errors propagate.
func (s *Store) StoredCode(c context.Context, identifier string, code string, namespace string) (bool, error) {
	var key string = codeKey(s.serverName, identifier, namespace)
	var attemptsKey string = codeKey(s.serverName, identifier, namespace, attemptsFix)
	keys := []string{key, attemptsKey}
	res, err := storeCodeScript.Run(c, s.redis, keys, code, maxVerifyCodeAttempts).Int64()
	return res == 1, err
}

func (s *Store) TryLock(c context.Context, identifier string, namespace string, lockSecret string, lockTimeout time.Duration) (bool, error) {
	var key string = codeKey(s.serverName, identifier, namespace, lockFix)
	keys := []string{key}
	res, err := tryLockScript.Run(c, s.redis, keys, lockSecret, lockTimeout.Milliseconds()).Int64()
	return res == 1, err
}

func (s *Store) Unlock(c context.Context, identifier string, namespace string, lockKey string) (bool, error) {
	var key string = codeKey(s.serverName, identifier, namespace, lockFix)
	keys := []string{key}

	res, err := unlockScript.Run(c, s.redis, keys, lockKey).Int64()
	return res == 1, err
}
