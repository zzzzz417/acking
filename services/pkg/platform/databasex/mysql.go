package databasex

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"time"

	_ "time/tzdata"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	// MySQL is the database/sql driver name registered by go-sql-driver/mysql.
	MySQL string = "mysql"
)

// Client owns the SQL connection pool and the GORM handle backed by that pool.
type Client struct {
	// pool manages the underlying SQL connections.
	pool *sql.DB
	// GormDB exposes the GORM handle used by repositories.
	GormDB *gorm.DB
}

// NewClient creates a MySQL connection pool, verifies connectivity, and initializes GORM.
// The caller owns the returned Client and must call Close when shutting down.
func NewClient(cfg *Config) (*Client, error) {
	dns, err := makeDSN(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to make dsn: %w", err)
	}

	pool, err := sql.Open(MySQL, dns)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	pool.SetMaxIdleConns(cfg.MaxIdleConns)
	pool.SetMaxOpenConns(cfg.MaxOpenConns)
	pool.SetConnMaxLifetime(cfg.MaxLifetime)
	pool.SetConnMaxIdleTime(cfg.MaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.DialTimeout)
	defer cancel()
	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	gormDB, err := gorm.Open(mysql.New(mysql.Config{Conn: pool}), &gorm.Config{
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
		Logger:                 logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("failed to open gorm: %w", err)
	}

	return &Client{
		pool:   pool,
		GormDB: gormDB,
	}, nil
}

// makeDSN builds a go-sql-driver/mysql DSN from cfg.
func makeDSN(cfg *Config) (string, error) {
	location, err := time.LoadLocation(cfg.TimePlace)
	if err != nil {
		return "", fmt.Errorf("load database time location %q: %w", cfg.TimePlace, err)
	}
	driverCfg := mysqlDriver.NewConfig()
	driverCfg.User = cfg.Username
	driverCfg.Passwd = cfg.Password
	driverCfg.Net = "tcp"
	driverCfg.Addr = net.JoinHostPort(
		cfg.Host,
		strconv.Itoa(cfg.Port),
	)
	driverCfg.DBName = cfg.DBName

	driverCfg.ParseTime = true
	driverCfg.Loc = location
	driverCfg.TLSConfig = strconv.FormatBool(cfg.TLS)
	driverCfg.MultiStatements = true
	driverCfg.Timeout = cfg.DialTimeout
	driverCfg.ReadTimeout = cfg.ReadTimeout
	driverCfg.WriteTimeout = cfg.WriteTimeout

	timeZone := fmt.Sprintf("'%s'", cfg.TimePlace)
	driverCfg.Params = map[string]string{
		"charset":   "utf8mb4",
		"time_zone": timeZone,
	}
	return driverCfg.FormatDSN(), nil
}

// Close releases the SQL connection pool and its underlying network resources.
func (c *Client) Close() error {
	return c.pool.Close()
}

// SQLDb returns the underlying database/sql connection pool.
// The caller must not close it; Client retains ownership.
func (c *Client) SQLDb() *sql.DB {
	return c.pool
}
