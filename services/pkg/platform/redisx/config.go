package redisx

import "time"

// Config contains connection, authentication, pooling, and timeout settings for Redis.
type Config struct {
	// Host is the Redis server hostname or IP address without a port.
	Host string `env:"HOST" validate:"required"`
	// Port is the Redis TCP port.
	Port int `env:"PORT" validate:"required,gte=1,lte=65535"`
	// Username is the optional Redis ACL username.
	Username string `env:"USERNAME"`
	// Password is the optional Redis authentication password.
	Password string `env:"PASSWORD"`
	// DB selects the logical Redis database.
	DB int `env:"DB" validate:"gte=0"`
	// ServiceName
	ServiceName string `env:"SERVICE_NAME" validate:"required"`

	// TLS enables TLS for the Redis connection.
	TLS bool `env:"TLS" envDefault:"false"`
	// PoolSize is the maximum number of socket connections in the pool.
	PoolSize int `env:"POOL_SIZE" envDefault:"20" validate:"gte=1"`
	// MinIdleConns is the minimum number of idle connections maintained by the pool.
	MinIdleConns int `env:"MIN_IDLE_CONN" envDefault:"2" validate:"gte=0,ltefield=MaxIdleConns"`
	// MaxIdleConns is the maximum number of idle connections retained by the pool.
	MaxIdleConns int `env:"MAX_IDLE_CONN" envDefault:"10" validate:"gte=0,ltefield=PoolSize"`
	// MaxConnAge is the maximum time a connection may be reused before replacement.
	MaxConnAge time.Duration `env:"MAX_CONN_AGE" envDefault:"30m" validate:"gt=0"`
	// PoolTimeout limits how long an operation waits for an available pooled connection.
	PoolTimeout time.Duration `env:"POOL_TIMEOUT" envDefault:"5s" validate:"gt=0"`
	// WriteTimeout limits socket writes for Redis commands; zero uses the go-redis default.
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" validate:"gte=0"`
	// ReadTimeout limits socket reads for Redis responses; zero uses the go-redis default.
	ReadTimeout time.Duration `env:"READ_TIMEOUT" validate:"gte=0"`
	// DialTimeout limits connection establishment; zero uses the go-redis default.
	DialTimeout time.Duration `env:"DIAL_TIMEOUT" validate:"gte=0"`
}
