package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestHelpDoesNotLoadConfiguration verifies that help bypasses environment-file parsing.
func TestHelpDoesNotLoadConfiguration(t *testing.T) {
	envFile := invalidEnvFile(t)
	for _, args := range [][]string{
		{}, {"--help"}, {"help"}, {"help", "up"},
		{"up", "--help"}, {"down", "--help"}, {"steps", "--help"},
		{"status", "--help"}, {"version", "--help"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			cmd := newCommand()
			var output bytes.Buffer
			cmd.Writer, cmd.ErrWriter = &output, &output
			argv := append([]string{"migrate", "--env-file", envFile}, args...)
			if err := cmd.Run(context.Background(), argv); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), "USAGE:") {
				t.Fatalf("expected help output, got %q", output.String())
			}
		})
	}
}

// TestInvalidArgumentsFailBeforeConfiguration verifies argument rejection before configuration.
func TestInvalidArgumentsFailBeforeConfiguration(t *testing.T) {
	envFile := invalidEnvFile(t)
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"unknown"}, "unknown command"},
		{[]string{"up", "extra"}, "does not accept"},
		{[]string{"down", "extra"}, "does not accept"},
		{[]string{"status", "extra"}, "does not accept"},
		{[]string{"version", "extra"}, "does not accept"},
		{[]string{"steps"}, "exactly one"},
		{[]string{"steps", "1", "2"}, "exactly one"},
		{[]string{"steps", "0"}, "invalid step count"},
		{[]string{"steps", "abc"}, "invalid step count"},
		{[]string{"steps", "999999999999999999999999"}, "invalid step count"},
		{[]string{"steps", "--", strconv.Itoa(math.MinInt)}, "invalid step count"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			argv := append([]string{"migrate", "--env-file", envFile}, tt.args...)
			err := run(context.Background(), argv)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected %q, got %v", tt.want, err)
			}
		})
	}
}

// TestActionsPropagateConfigurationErrors checks configuration errors for each migration action.
func TestActionsPropagateConfigurationErrors(t *testing.T) {
	envFile := invalidEnvFile(t)
	for _, args := range [][]string{
		{"up"}, {"down"}, {"down", "--all"}, {"status"}, {"version"},
		{"steps", "2"}, {"steps", "--", "-1"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			argv := append([]string{"migrate", "--env-file", envFile}, args...)
			err := run(context.Background(), argv)
			if err == nil || !strings.Contains(err.Error(), "load migration configuration") {
				t.Fatalf("expected configuration error, got %v", err)
			}
		})
	}
	if err := run(context.Background(), []string{"migrate", "up", "-f", envFile}); err == nil || !strings.Contains(err.Error(), "load migration configuration") {
		t.Fatalf("subcommand env-file flag: expected configuration error, got %v", err)
	}
}

// TestDefaultEnvFileIsLoaded checks the default environment path relative to the working directory.
func TestDefaultEnvFileIsLoaded(t *testing.T) {
	envFile := invalidEnvFile(t)
	t.Chdir(filepath.Dir(envFile))
	if err := run(context.Background(), []string{"migrate", "up"}); err == nil || !strings.Contains(err.Error(), "loading .env file") {
		t.Fatalf("expected default .env parsing error, got %v", err)
	}
}

// TestMigrationResultDoesNotHideFailures verifies that no-op handling preserves other failures.
func TestMigrationResultDoesNotHideFailures(t *testing.T) {
	operationErr := errors.New("migration failed")
	cleanupErr := errors.New("close failed")
	for _, tt := range []struct {
		name string
		err  error
		want string
	}{
		{"completed", nil, "done\n"},
		{"no change", migrate.ErrNoChange, "none\n"},
		{"failed", operationErr, ""},
		{"no change with cleanup failure", errors.Join(migrate.ErrNoChange, cleanupErr), ""},
		{"wrapped no change with unlock failure", fmt.Errorf("apply migrations: %w", errors.Join(migrate.ErrNoChange, cleanupErr)), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			err := writeMigrationResult(&output, tt.err)
			if output.String() != tt.want {
				t.Fatalf("output: got %q, want %q", output.String(), tt.want)
			}
			if tt.want == "" {
				if err != tt.err {
					t.Fatalf("expected original error %v, got %v", tt.err, err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// invalidEnvFile creates an isolated malformed .env file for configuration-error checks.
func invalidEnvFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("DATABASE_HOST=\"unterminated\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
