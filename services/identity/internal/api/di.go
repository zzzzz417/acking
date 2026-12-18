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

// Container holds dependencies borrowed by the HTTP router and handlers.
// It does not own or close any client, worker, or logger.
type Container struct {
	// Redis is an optional shared client retained for handlers that need direct access.
	Redis *redis.Client
	// Mysql is an optional database client whose connection pool remains caller-owned.
	Mysql *databasex.Client
	// Logger records HTTP access and handler events.
	Logger *zap.Logger
	// Mailer is an optional running email worker and task-submission client.
	Mailer *emailx.Mailer
	// Config supplies HTTP middleware and server settings.
	Config *config.Server

	// Auth handles the authentication routes registered by NewRouter.
	Auth *auth.Handler
}

// NewContainer applies non-nil options in order and stops at the first option error.
// It skips nil options and does not verify that all router dependencies are populated.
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

// Option populates a container dependency and may reject its supplied value.
type Option func(*Container) error

// WithRedisClient returns an option that rejects nil and borrows r.
func WithRedisClient(r *redis.Client) Option {
	return func(c *Container) error {
		if r == nil {
			return errors.New("redis client is nil")
		}
		c.Redis = r
		return nil
	}
}

// WithLogger returns an option that rejects nil and borrows l.
func WithLogger(l *zap.Logger) Option {
	return func(c *Container) error {
		if l == nil {
			return errors.New("logger is nil")
		}
		c.Logger = l
		return nil
	}
}

// WithMailer returns an option that rejects nil and borrows the running mailer m.
func WithMailer(m *emailx.Mailer) Option {
	return func(c *Container) error {
		if m == nil {
			return errors.New("mailer is nil")
		}
		c.Mailer = m
		return nil
	}
}

// WithDatabase returns an option that rejects nil and borrows db without owning its pool.
func WithDatabase(db *databasex.Client) Option {
	return func(c *Container) error {
		if db == nil {
			return errors.New("database is nil")
		}
		c.Mysql = db
		return nil
	}
}

// WithConfig returns an option that rejects nil and retains cfg without validating its fields.
func WithConfig(cfg *config.Server) Option {
	return func(c *Container) error {
		if cfg == nil {
			return errors.New("configx is nil")
		}
		c.Config = cfg
		return nil
	}
}

// WithAuthHandler returns an option that rejects nil and retains the authentication handler.
func WithAuthHandler(auth *auth.Handler) Option {
	return func(c *Container) error {
		if auth == nil {
			return errors.New("auth's handler is nil")
		}
		c.Auth = auth
		return nil
	}
}
