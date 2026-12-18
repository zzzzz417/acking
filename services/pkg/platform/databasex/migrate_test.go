package databasex

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/stub"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func TestMigratorAppliesAndRollsBack(t *testing.T) {
	m, driver := newTestMigrator(t)
	if _, _, err := m.Version(); !errors.Is(err, migrate.ErrNilVersion) {
		t.Fatalf("expected unapplied database, got %v", err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != migrate.ErrNoChange {
		t.Fatalf("expected no change on repeated up, got %v", err)
	}
	if err := m.Steps(-1); err != nil {
		t.Fatal(err)
	}
	if driver.CurrentVersion != 1 {
		t.Fatalf("expected one rollback to version 1, got %d", driver.CurrentVersion)
	}
	if err := m.Down(); err != nil {
		t.Fatal(err)
	}
	if err := m.Down(); err != migrate.ErrNoChange {
		t.Fatalf("expected no change on repeated down, got %v", err)
	}
	if driver.CurrentVersion != database.NilVersion || driver.IsDirty {
		t.Fatalf("expected clean unapplied database, got version=%d dirty=%t", driver.CurrentVersion, driver.IsDirty)
	}
	want := []string{"up 1", "up 2", "down 2", "down 1"}
	if !reflect.DeepEqual(driver.MigrationSequence, want) {
		t.Fatalf("migration sequence: got %v, want %v", driver.MigrationSequence, want)
	}
}

func TestMigratorPreservesDirtyErrors(t *testing.T) {
	for _, operation := range []string{"up", "down", "steps"} {
		t.Run(operation, func(t *testing.T) {
			m, driver := newTestMigrator(t)
			driver.CurrentVersion, driver.IsDirty = 1, true
			var err error
			switch operation {
			case "up":
				err = m.Up()
			case "down":
				err = m.Down()
			case "steps":
				err = m.Steps(1)
			}
			var dirty migrate.ErrDirty
			if !errors.As(err, &dirty) || dirty.Version != 1 {
				t.Fatalf("expected dirty version 1 error, got %v", err)
			}
			if len(driver.MigrationSequence) != 0 {
				t.Fatal("dirty database must not run migrations")
			}
		})
	}
}

func TestStepsPreservesPartialProgressError(t *testing.T) {
	m, driver := newTestMigrator(t)
	err := m.Steps(3)
	var short migrate.ErrShortLimit
	if !errors.As(err, &short) || short.Short != 1 {
		t.Fatalf("expected one missing migration, got %v", err)
	}
	if driver.CurrentVersion != 2 || driver.IsDirty {
		t.Fatalf("expected available migrations to be applied cleanly, got version=%d dirty=%t", driver.CurrentVersion, driver.IsDirty)
	}
}

func TestStepsRejectsInvalidCounts(t *testing.T) {
	for _, n := range []int{0, math.MinInt} {
		if err := (&Migrator{}).Steps(n); err == nil {
			t.Fatalf("expected error for %d steps", n)
		}
	}
}

func newTestMigrator(t *testing.T) (*Migrator, *stub.Stub) {
	t.Helper()
	source, err := iofs.New(fstest.MapFS{
		"1_first.up.sql":    {Data: []byte("up 1")},
		"1_first.down.sql":  {Data: []byte("down 1")},
		"2_second.up.sql":   {Data: []byte("up 2")},
		"2_second.down.sql": {Data: []byte("down 2")},
	}, ".")
	if err != nil {
		t.Fatal(err)
	}
	driver := &stub.Stub{CurrentVersion: database.NilVersion}
	runner, err := migrate.NewWithInstance("iofs", source, "stub", driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sourceErr, dbErr := runner.Close(); sourceErr != nil || dbErr != nil {
			t.Errorf("close test migration engine: %v", errors.Join(sourceErr, dbErr))
		}
	})
	return &Migrator{runner: runner}, driver
}
