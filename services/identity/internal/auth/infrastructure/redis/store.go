package authredis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	domain "github.com/zzzz417/acking/services/identity/internal/auth/domain"
)

const (
	emailVerifyCodePrefix = "email_verify_code"
)

type Store struct {
	redis                *redis.Client
	serverName           string
	verifyCodeExpiration time.Duration
}

func NewStore(
	redis *redis.Client,
	serverName string,
	verifyCodeExpiration time.Duration,
) *Store {
	return &Store{
		redis:                redis,
		serverName:           serverName,
		verifyCodeExpiration: verifyCodeExpiration,
	}
}

func (s *Store) SetCode(c context.Context, code string, email string) error {
	var key string = fmt.Sprintf("%s://%s://%s", s.serverName, emailVerifyCodePrefix, email)
	status, err := s.redis.SetNX(c, key, code, s.verifyCodeExpiration).Result()
	if err != nil {
		return err
	}
	if !status {
		return domain.ErrCodeAlreadySent
	}
	return nil
}

func (s *Store) UnsetCode(c context.Context, email string) error {
	var key string = fmt.Sprintf("%s://%s://%s", s.serverName, emailVerifyCodePrefix, email)
	_, err := s.redis.Del(c, key).Result()
	if err != nil {
		return err
	}
	return nil
}

func (s *Store) SetCodeWithCancel(c context.Context, code string, email string) (func() error, error) {
	var key string = codeKey(s.serverName, email)
	status, err := s.redis.SetNX(c, key, code, s.verifyCodeExpiration).Result()
	if err != nil {
		return nil, err
	}
	if !status {
		return nil, domain.ErrCodeAlreadySent
	}
	return func() error {
		return s.UnsetCode(c, email)
	}, nil
}

func codeKey(serverName, email string) string {
	return fmt.Sprintf("%s://%s://%s", serverName, emailVerifyCodePrefix, email)
}
