package databasex

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"math"

	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// Migrator owns a migration engine and its dedicated SQL connection pool.
type Migrator struct {
	pool   *sql.DB
	runner *migrate.Migrate
}

// NewMigrator initializes migration drivers and ensures the version table exists.
// cfg must contain validated database settings. dir is relative to file; use "." for its root.
// An empty table uses the driver's default migration table.
// ctx applies to connection initialization, not subsequent migration execution.
// The caller must call Close after migration operations finish.
func NewMigrator(ctx context.Context, cfg *Config, file fs.FS, dir string, table string) (*Migrator, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}
	if file == nil {
		return nil, fmt.Errorf("file is nil")
	}

	dns, err := makeDSN(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to make dsn: %w", err)
	}

	source, err := iofs.New(file, dir)
	if err != nil {
		return nil, fmt.Errorf("failed to make source: %w", err)
	}

	pool, err := sql.Open(MySQL, dns)
	if err != nil {
		_ = source.Close()
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	pool.SetMaxOpenConns(1)

	conn, err := pool.Conn(ctx)
	if err != nil {
		_ = pool.Close()
		_ = source.Close()
		return nil, fmt.Errorf("acquire migration connection: %w", err)
	}

	driver, err := migratemysql.WithConnection(ctx, conn, &migratemysql.Config{
		DatabaseName:    cfg.DBName,
		MigrationsTable: table,
	})
	if err != nil {
		_ = conn.Close()
		_ = pool.Close()
		_ = source.Close()
		return nil, fmt.Errorf("initialize migration database driver: %w", err)
	}

	runner, err := migrate.NewWithInstance("iofs", source, MySQL, driver)
	if err != nil {
		_ = driver.Close()
		_ = pool.Close()
		_ = source.Close()
		return nil, fmt.Errorf("initialize migration engine: %w", err)
	}

	return &Migrator{
		pool:   pool,
		runner: runner,
	}, nil
}

// Up applies all pending up migrations.
// It returns migrate.ErrNoChange when the database is already at the latest available version.
func (m *Migrator) Up() error {
	err := m.runner.Up()
	if err == migrate.ErrNoChange {
		return err
	}
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

// Down rolls back all applied migrations.
// It returns migrate.ErrNoChange when no migrations are applied.
// Use Steps(-1) to roll back only one migration.
func (m *Migrator) Down() error {
	err := m.runner.Down()
	if err == migrate.ErrNoChange {
		return err
	}
	if err != nil {
		return fmt.Errorf("roll back all migrations: %w", err)
	}
	return nil
}

// Steps applies n up migrations when positive, or -n down migrations when negative.
// Zero and the minimum int are rejected. If fewer migrations are available than requested,
// the engine may apply the available migrations before returning an error.
func (m *Migrator) Steps(n int) error {
	if n == 0 || n == math.MinInt {
		return fmt.Errorf("migration steps must be non-zero with a representable absolute value")
	}
	if err := m.runner.Steps(n); err != nil {
		return fmt.Errorf("migrate %d steps: %w", n, err)
	}
	return nil
}

// Version returns the recorded database version and dirty state.
// It returns migrate.ErrNilVersion when no version has been recorded.
func (m *Migrator) Version() (uint, bool, error) {
	return m.runner.Version()
}

// Close releases the migration source, connection, and dedicated SQL pool.
// Call it once, after migration operations have finished.
func (m *Migrator) Close() error {
	sourceErr, databaseErr := m.runner.Close()
	return errors.Join(sourceErr, databaseErr, m.pool.Close())
}
