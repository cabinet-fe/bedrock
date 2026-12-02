package migrations_test

import (
	"context"
	"path/filepath"
	"testing"

	"bedrock/internal/platform/config"
	"bedrock/internal/platform/db"
	"bedrock/internal/platform/migration"
	_ "bedrock/internal/platform/migration/migrations"
)

type legacyProjectIssue struct {
	ID          uint  `gorm:"primaryKey"`
	IterationID *uint `gorm:"index:idx_project_issues_iteration_id"`
}

func (legacyProjectIssue) TableName() string { return "project_issues" }

func TestMigration000069_DropProjectIterations(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "m069.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(gdb) })

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("migration.Up failed: %v", err)
	}

	assertIterationsDropped := func(stage string) {
		t.Helper()
		if gdb.Migrator().HasTable("project_iterations") {
			t.Fatalf("%s: project_iterations table should be dropped", stage)
		}
		if gdb.Migrator().HasColumn("project_issues", "iteration_id") {
			t.Fatalf("%s: project_issues.iteration_id should be dropped", stage)
		}
	}
	assertIterationsDropped("fresh install")

	// Simulate a pre-000069 database: iteration table, column and index.
	if err := gdb.Exec(`CREATE TABLE project_iterations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL,
		name VARCHAR(200) NOT NULL
	)`).Error; err != nil {
		t.Fatalf("create project_iterations: %v", err)
	}
	if err := gdb.Migrator().AddColumn(&legacyProjectIssue{}, "IterationID"); err != nil {
		t.Fatalf("add iteration_id: %v", err)
	}
	if err := gdb.Migrator().CreateIndex(&legacyProjectIssue{}, "idx_project_issues_iteration_id"); err != nil {
		t.Fatalf("create iteration index: %v", err)
	}
	if err := gdb.Exec("DELETE FROM schema_migrations WHERE version = '000069_drop_project_iterations'").Error; err != nil {
		t.Fatalf("unapply 000069: %v", err)
	}

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("re-apply 000069 failed: %v", err)
	}
	assertIterationsDropped("upgrade")

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("idempotent migration.Up failed: %v", err)
	}
	assertIterationsDropped("idempotent")
}
