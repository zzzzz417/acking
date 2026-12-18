package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	"github.com/urfave/cli/v3"
	"github.com/zzzz417/acking/services/identity/migrations"
	"github.com/zzzz417/acking/services/pkg/platform/configx"
	"github.com/zzzz417/acking/services/pkg/platform/databasex"
)

func main() {
	if err := run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run executes the migration CLI using args, including the executable name.
func run(ctx context.Context, args []string) error {
	return newCommand().Run(ctx, args)
}

// newCommand builds the CLI without loading environment files or opening a database.
func newCommand() *cli.Command {
	return &cli.Command{
		Name:  "migrate",
		Usage: "Apply, roll back, and inspect identity database migrations",
		Description: `Use the versioned SQL migrations embedded in this binary.

Database settings come from DATABASE_* environment variables and an optional
env file. The default .env path is relative to the current working directory.
Existing environment variables take precedence over values in the file.
Missing env files are ignored, including paths supplied with --env-file.

up, down, and steps print done after successful execution, or none for a
successful no-op. Failed commands print an error instead.

Run "migrate COMMAND --help" for command details.
Exit status: 0 on success, 1 on error.

Examples:
  migrate status
  migrate --env-file /path/to/config.env up
  migrate down
  migrate steps -- -2`,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "env-file",
				Aliases: []string{"f"},
				Value:   ".env",
				Usage:   "Load optional database settings from `FILE_PATH`",
			},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			if cmd.Args().Present() {
				return fmt.Errorf("unknown command %q", cmd.Args().First())
			}
			return cli.ShowAppHelp(cmd)
		},
		Commands: []*cli.Command{
			{
				Name:  "up",
				Usage: "Apply all pending up migrations",
				Description: `Apply up migrations in version order through the latest embedded version.
An already up-to-date database is a successful no-op. Takes no positional arguments.

Example:
  migrate up`,
				Action: withoutArgs(func(ctx context.Context, cmd *cli.Command) error {
					return runMigration(ctx, cmd, (*databasex.Migrator).Up)
				}),
			},
			{
				Name:  "down",
				Usage: "Roll back one migration; use --all to roll back everything",
				Description: `Run one down migration by default. With --all, run all down migrations
back to the unapplied state. An already unapplied database succeeds with --all;
the default one-step rollback returns an error when no migration is applied.
Rollback SQL may delete tables and data. Takes no positional arguments.

Examples:
  migrate down
  migrate down --all`,
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "all",
						Usage: "Run all down migrations instead of only one",
					},
				},
				Action: withoutArgs(func(ctx context.Context, cmd *cli.Command) error {
					return runMigration(ctx, cmd, func(m *databasex.Migrator) error {
						if cmd.Bool("all") {
							return m.Down()
						}
						return m.Steps(-1)
					})
				}),
			},
			{
				Name:  "status",
				Usage: "Show current and latest migration versions, plus dirty state",
				Description: `Print three fields:
  current: recorded database migration version, or none if unapplied
  latest:  highest migration version embedded in this binary
  dirty:   true if a migration was started but not marked complete

A successful query exits with status 0 even when dirty is true.
This reports migration metadata; it does not verify the database schema.
Takes no positional arguments.

Example:
  migrate status`,
				Action: withoutArgs(statusAction),
			},
			{
				Name:  "version",
				Usage: "Print the database migration version; fail if dirty",
				Description: `Print only the recorded database migration version, followed by a newline.
Print none if no migration is applied. This is the schema version, not the
version of the CLI binary. Takes no positional arguments.

A dirty database returns an error and prints no version to standard output.
Use status to inspect the dirty flag and latest embedded version.

Example:
  migrate version`,
				Action: withoutArgs(versionAction),
			},
			{
				Name:      "steps",
				Usage:     "Move forward or backward by N migrations",
				ArgsUsage: "N",
				Description: `N is a non-zero integer count of migrations, not a target version.
Positive N applies up migrations; negative N applies down migrations.
Put -- before a negative N so it is not parsed as an option. Any options,
including --env-file, must appear before --.

If fewer migrations are available than requested, available migrations may
be applied before an error is returned. The operation is not all-or-nothing.

Examples:
  migrate steps 2
  migrate steps -- -1
  migrate --env-file /path/to/config.env steps -- -2`,
				Action: stepsAction,
			},
		},
	}
}

// withoutArgs rejects unexpected arguments before loading configuration or opening the database.
func withoutArgs(action cli.ActionFunc) cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		if cmd.Args().Present() {
			return fmt.Errorf("%s does not accept positional arguments", cmd.Name)
		}
		return action(ctx, cmd)
	}
}

// withMigrator owns the migrator for one action and preserves both action and cleanup errors.
func withMigrator(ctx context.Context, envFile string, action func(*databasex.Migrator) error) (err error) {
	cfg := &struct {
		Database *databasex.Config `env:",init" envPrefix:"DATABASE_"`
	}{}
	if err := configx.Load(cfg, envFile); err != nil {
		return fmt.Errorf("load migration configuration: %w", err)
	}

	m, err := databasex.NewMigrator(ctx, cfg.Database, migrations.SQL, ".", "")
	if err != nil {
		return fmt.Errorf("initialize migrator: %w", err)
	}
	defer func() {
		if closeErr := m.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close migrator: %w", closeErr))
		}
	}()
	return action(m)
}

// runMigration reports a result only after the operation and resource cleanup succeed.
func runMigration(ctx context.Context, cmd *cli.Command, action func(*databasex.Migrator) error) error {
	return writeMigrationResult(cmd.Writer, withMigrator(ctx, cmd.String("env-file"), action))
}

// writeMigrationResult prints done for success or none for an exact ErrNoChange sentinel.
// Other errors pass through without success output, including joined cleanup failures.
func writeMigrationResult(output io.Writer, err error) error {
	message := "done"
	switch err {
	case nil:
	case migrate.ErrNoChange:
		message = "none"
	default:
		// A joined error may include ErrNoChange alongside a failed unlock or cleanup.
		// Only the standalone sentinel represents a successful no-op.
		return err
	}
	_, err = fmt.Fprintln(output, message)
	return err
}

// stepsAction validates a non-zero step count before initializing the migrator.
// Negative counts roll back migrations; partial progress is possible if too few are available.
func stepsAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("steps requires exactly one non-zero integer; use steps -- -N to roll back")
	}
	n, err := strconv.Atoi(cmd.Args().First())
	if err != nil || n == 0 || n == math.MinInt {
		// The engine negates negative steps, so the minimum int cannot be represented safely.
		return fmt.Errorf("invalid step count %q: expected a non-zero integer with a representable absolute value", cmd.Args().First())
	}
	return runMigration(ctx, cmd, func(m *databasex.Migrator) error {
		return m.Steps(n)
	})
}

// statusAction prints current and embedded migration versions and the database dirty flag.
// A dirty schema is reported as status data rather than treated as an execution error.
func statusAction(ctx context.Context, cmd *cli.Command) error {
	latest, err := migrations.LatestVersion()
	if err != nil {
		return err
	}
	return withMigrator(ctx, cmd.String("env-file"), func(m *databasex.Migrator) error {
		version, dirty, err := m.Version()
		current := "none"
		if err == nil {
			current = strconv.FormatUint(uint64(version), 10)
		} else if !errors.Is(err, migrate.ErrNilVersion) {
			return fmt.Errorf("read migration version: %w", err)
		}
		_, err = fmt.Fprintf(cmd.Writer, "current: %s\nlatest: %d\ndirty: %t\n", current, latest, dirty)
		return err
	})
}

// versionAction prints the recorded migration version or none for an unapplied database.
// A dirty version returns an error without printing a version.
func versionAction(ctx context.Context, cmd *cli.Command) error {
	return withMigrator(ctx, cmd.String("env-file"), func(m *databasex.Migrator) error {
		version, dirty, err := m.Version()
		if errors.Is(err, migrate.ErrNilVersion) {
			_, err = fmt.Fprintln(cmd.Writer, "none")
			return err
		}
		if err != nil {
			return fmt.Errorf("read migration version: %w", err)
		}
		if dirty {
			return fmt.Errorf("database schema version %d is dirty; inspect and repair the failed migration before continuing", version)
		}
		_, err = fmt.Fprintln(cmd.Writer, version)
		return err
	})
}
