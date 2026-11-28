package api

import (
	"errors"

	"github.com/redis/go-redis/v9"
	auth "github.com/zzzz417/acking/services/identity/internal/auth/transport/http"
	"github.com/zzzz417/acking/services/identity/internal/platform/config"
	"github.com/zzzz417/acking/services/identity/internal/platform/emailx"
	"github.com/zzzz417/acking/services/pkg/platform/databasex"
	"go.uber.org/zap"
)

type Container struct {
	Redis  *redis.Client
	Mysql  *databasex.Client
	Logger *zap.Logger
	Mailer *emailx.Mailer
	Config *config.Server

	// handler
	Auth *auth.Handler
}

func NewContainer(opts ...Option) (*Container, error) {
	var err error
	var c *Container = new(Container)
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		err = opt(c)
		if err != nil {
			return nil, err
		}
	}

	return c, err
}

type Option func(*Container) error

func WithRedisClient(r *redis.Client) Option {
	return func(c *Container) error {
		if r == nil {
			return errors.New("redis client is nil")
		}
		c.Redis = r
		return nil
	}
}

func WithLogger(l *zap.Logger) Option {
	return func(c *Container) error {
		if l == nil {
			return errors.New("logger is nil")
		}
		c.Logger = l
		return nil
	}
}

func WithMailer(m *emailx.Mailer) Option {
	return func(c *Container) error {
		if m == nil {
			return errors.New("mailer is nil")
		}
		c.Mailer = m
		return nil
	}
}

func WithDatabase(db *databasex.Client) Option {
	return func(c *Container) error {
		if db == nil {
			return errors.New("database is nil")
		}
		c.Mysql = db
		return nil
	}
}

func WithConfig(cfg *config.Server) Option {
	return func(c *Container) error {
		if cfg == nil {
			return errors.New("configx is nil")
		}
		c.Config = cfg
		return nil
	}
}

func WithAuthHandler(auth *auth.Handler) Option {
	return func(c *Container) error {
		if auth == nil {
			return errors.New("auth's handler is nil")
		}
		c.Auth = auth
		return nil
	}
}
