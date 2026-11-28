package redisx

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// pingTimeout limits the startup Redis health check.
const pingTimeout = 5 * time.Second

// NewClient creates a Redis client from redisCfg and verifies the connection with PING.
// If the health check fails, it closes the connection pool before returning an error.
func NewClient(redisCfg *Config) (*redis.Client, error) {
	options := &redis.Options{
		Addr:                  makeURL(redisCfg.Host, redisCfg.Port),
		Password:              redisCfg.Password,
		Username:              redisCfg.Username,
		DB:                    redisCfg.DB,
		PoolSize:              redisCfg.PoolSize,
		MinIdleConns:          redisCfg.MinIdleConns,
		MaxIdleConns:          redisCfg.MaxIdleConns,
		ConnMaxLifetime:       redisCfg.MaxConnAge,
		PoolTimeout:           redisCfg.PoolTimeout,
		WriteTimeout:          redisCfg.WriteTimeout,
		ReadTimeout:           redisCfg.ReadTimeout,
		DialTimeout:           redisCfg.DialTimeout,
		ContextTimeoutEnabled: true,
	}
	if redisCfg.TLS {
		serverName := redisCfg.Host
		if host, _, err := net.SplitHostPort(serverName); err == nil {
			serverName = host
		}
		options.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, ServerName: serverName}
	}
	c := redis.NewClient(options)

	// Verify connectivity before exposing the client to the application.
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return c, nil
}

// makeURL joins Host and Port into a Redis network address.
// It encloses IPv6 literals in brackets while leaving hostnames and IPv4 addresses unchanged.
func makeURL(host string, port int) string {
	return net.JoinHostPort(
		host,
		strconv.Itoa(port),
	)
}
