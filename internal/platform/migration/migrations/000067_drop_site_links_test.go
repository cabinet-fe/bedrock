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

func TestMigration000067_DropSiteLinks(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "m067.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(gdb) })

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("migration.Up failed: %v", err)
	}

	// Simulate a 2.6.x database: site_links table, seeded menu/actions, and a
	// role binding left over from before the feature was retired.
	if err := gdb.Exec(`CREATE TABLE site_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name VARCHAR(200) NOT NULL,
		url VARCHAR(2000) NOT NULL
	)`).Error; err != nil {
		t.Fatalf("create site_links: %v", err)
	}
	if err := gdb.Exec(`INSERT INTO rbac_resources (code, full_code, type, enabled, sort_key, title, route)
		VALUES ('site_links', 'site_links', 'menu', 1, 30, '网站链接', '/site-links')`).Error; err != nil {
		t.Fatalf("insert site_links menu: %v", err)
	}
	if err := gdb.Exec(`INSERT INTO rbac_resources (code, full_code, type, enabled, sort_key, title)
		VALUES ('view', 'site_links:view', 'action', 1, 10, '查看')`).Error; err != nil {
		t.Fatalf("insert site_links:view: %v", err)
	}
	if err := gdb.Exec(`INSERT INTO rbac_resources (code, full_code, type, enabled, sort_key, title)
		VALUES ('site_links', 'ops_site_links', 'menu', 1, 40, '网站链接')`).Error; err != nil {
		t.Fatalf("insert retired ops_site_links: %v", err)
	}
	if gdb.Migrator().HasTable("role_permissions") {
		if err := gdb.Exec(`INSERT INTO role_permissions (role_id, permission) VALUES (1, 'site_links:view')`).Error; err != nil {
			t.Fatalf("insert role binding: %v", err)
		}
	}
	if err := gdb.Exec("DELETE FROM schema_migrations WHERE version = '000067_drop_site_links'").Error; err != nil {
		t.Fatalf("unapply 000067: %v", err)
	}

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("re-apply 000067 failed: %v", err)
	}

	if gdb.Migrator().HasTable("site_links") {
		t.Fatal("site_links table should be dropped")
	}
	var resourceCount int64
	if err := gdb.Table("rbac_resources").
		Where("full_code LIKE ? OR full_code LIKE ?", "site_links%", "ops_site_links%").
		Count(&resourceCount).Error; err != nil {
		t.Fatalf("count resources: %v", err)
	}
	if resourceCount != 0 {
		t.Fatalf("site link resources should be deleted, got %d", resourceCount)
	}
	if gdb.Migrator().HasTable("role_permissions") {
		var bindingCount int64
		if err := gdb.Table("role_permissions").Where("permission LIKE ?", "site_links%").Count(&bindingCount).Error; err != nil {
			t.Fatalf("count role bindings: %v", err)
		}
		if bindingCount != 0 {
			t.Fatalf("site link role bindings should be deleted, got %d", bindingCount)
		}
	}

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("idempotent migration.Up failed: %v", err)
	}
}
