package authredis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/pkg/utils"
)

const (
	// tokensVersionPrefix namespaces the per-user tokens-version records.
	tokensVersionPrefix = "tokens_version"
	// sessionPrefix namespaces login-session records keyed by the session-token hash.
	sessionPrefix = "session"
	// authCodePrefix namespaces one-time authorization-code records keyed by the raw code.
	authCodePrefix = "auth_code"
	// refreshTokenPrefix namespaces refresh-token records keyed by the token hash.
	refreshTokenPrefix = "refresh_token"
)

// recordKey builds the {serverName}://{prefix}://{id} key used by token records.
func recordKey(serverName, prefix, id string) string {
	return fmt.Sprintf("%s://%s://%s", serverName, prefix, id)
}

// InitTokensVersion returns the tokens version cached for userID, storing version when none exists.
// ttl is rounded up to whole seconds; an existing record whose remaining TTL is shorter is extended to ttl.
func (s *Store) InitTokensVersion(c context.Context, userID int64, version int64, ttl time.Duration) (int64, error) {
	key := recordKey(s.serverName, tokensVersionPrefix, strconv.FormatInt(userID, 10))
	res, err := initTokensVersionScript.Run(c, s.redis, []string{key}, version, ttlSeconds(ttl)).Text()
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(res, 10, 64)
}

// GetTokensVersion returns the tokens version cached for userID.
// A missing record returns 0, false, nil; Redis and parse errors are returned to the caller.
func (s *Store) GetTokensVersion(c context.Context, userID int64) (int64, bool, error) {
	key := recordKey(s.serverName, tokensVersionPrefix, strconv.FormatInt(userID, 10))
	res, err := s.redis.Get(c, key).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return res, true, nil
}

// SetTokensVersion overwrites the user's cached tokens version. ttl <= 0 stores it without expiry.
func (s *Store) SetTokensVersion(c context.Context, userID int64, version int64, ttl time.Duration) error {
	key := recordKey(s.serverName, tokensVersionPrefix, strconv.FormatInt(userID, 10))
	return s.redis.Set(c, key, version, ttl).Err()
}

// GetSession returns the session record stored under the SHA-256 hash of session.
// A missing or expired session returns nil, false, nil.
func (s *Store) GetSession(c context.Context, session string) (*domain.SessionRecord, bool, error) {
	key := recordKey(s.serverName, sessionPrefix, utils.SHA256Hex(session))
	data, err := s.redis.Get(c, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	record := new(domain.SessionRecord)
	if err := json.Unmarshal(data, record); err != nil {
		return nil, false, fmt.Errorf("decode session record: %w", err)
	}
	return record, true, nil
}

// DeleteSession removes the record stored under the SHA-256 hash of session.
// A missing session is not an error.
func (s *Store) DeleteSession(c context.Context, session string) error {
	key := recordKey(s.serverName, sessionPrefix, utils.SHA256Hex(session))
	return s.redis.Del(c, key).Err()
}

// SetSession stores record under the SHA-256 hash of session for ttl.
func (s *Store) SetSession(c context.Context, session string, record *domain.SessionRecord, ttl time.Duration) error {
	key := recordKey(s.serverName, sessionPrefix, utils.SHA256Hex(session))
	return s.setJSON(c, key, record, ttl)
}

// SetAuthCode stores record under the raw authorization code for ttl.
func (s *Store) SetAuthCode(c context.Context, authCode string, record *domain.AuthCodeRecord, ttl time.Duration) error {
	key := recordKey(s.serverName, authCodePrefix, authCode)
	return s.setJSON(c, key, record, ttl)
}

// TakeAuthCode atomically reads and deletes the record for authCode with GETDEL, so a code
// can be redeemed at most once. A missing or expired code returns nil, false, nil.
func (s *Store) TakeAuthCode(c context.Context, authCode string) (*domain.AuthCodeRecord, bool, error) {
	key := recordKey(s.serverName, authCodePrefix, authCode)
	data, err := s.redis.GetDel(c, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	record := new(domain.AuthCodeRecord)
	if err := json.Unmarshal(data, record); err != nil {
		return nil, false, fmt.Errorf("decode auth code record: %w", err)
	}
	return record, true, nil
}

// SetRefreshToken stores record under the SHA-256 hash of refreshToken for ttl.
func (s *Store) SetRefreshToken(c context.Context, refreshToken string, record *domain.RefreshTokenRecord, ttl time.Duration) error {
	key := recordKey(s.serverName, refreshTokenPrefix, utils.SHA256Hex(refreshToken))
	return s.setJSON(c, key, record, ttl)
}

// GetRefreshToken returns the record stored for refreshToken without consuming it.
// A missing or expired token returns nil, false, nil.
func (s *Store) GetRefreshToken(c context.Context, refreshToken string) (*domain.RefreshTokenRecord, bool, error) {
	key := recordKey(s.serverName, refreshTokenPrefix, utils.SHA256Hex(refreshToken))
	data, err := s.redis.Get(c, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	record := new(domain.RefreshTokenRecord)
	if err := json.Unmarshal(data, record); err != nil {
		return nil, false, fmt.Errorf("decode refresh token record: %w", err)
	}
	return record, true, nil
}

// DeleteRefreshToken removes the record stored under the SHA-256 hash of refreshToken.
// A missing token is not an error.
func (s *Store) DeleteRefreshToken(c context.Context, refreshToken string) error {
	key := recordKey(s.serverName, refreshTokenPrefix, utils.SHA256Hex(refreshToken))
	return s.redis.Del(c, key).Err()
}

// setJSON stores the JSON encoding of value under key with ttl.
func (s *Store) setJSON(c context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.redis.Set(c, key, data, ttl).Err()
}

// ttlSeconds converts ttl to whole seconds, rounding up so a positive TTL never becomes zero.
func ttlSeconds(ttl time.Duration) int64 {
	return int64((ttl + time.Second - 1) / time.Second)
}
