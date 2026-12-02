package migrations_test

import (
	"context"
	"path/filepath"
	"testing"

	"bedrock/internal/platform/config"
	"bedrock/internal/platform/db"
	"bedrock/internal/platform/migration"
	_ "bedrock/internal/platform/migration/migrations"

	"gorm.io/gorm"
)

const workspaceRefactorVersion = "000068_workspace_refactor"

func openWorkspaceRefactorDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "m068.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(gdb) })
	return gdb
}

// simulateLegacyRBAC reproduces a pre-3.0 console: three sections still share
// the flat group shape, one menu carries an admin-customized title/icon and a
// custom role holds both old and already-migrated bindings.
func simulateLegacyRBAC(t *testing.T, gdb *gorm.DB) {
	t.Helper()
	if err := gdb.Exec("DELETE FROM schema_migrations WHERE version = ?", workspaceRefactorVersion).Error; err != nil {
		t.Fatalf("unapply %s: %v", workspaceRefactorVersion, err)
	}

	stmt := `INSERT INTO menu_groups (name, code, route_prefix, sort_key, enabled) VALUES (?, ?, ?, ?, 1)`
	for _, row := range [][]any{
		{"工作台", "overview", "", 10},
		{"运维", "ops", "/ops", 20},
		{"资源管理", "resource", "/resource", 25},
		{"CI/CD", "cicd", "/cicd", 30},
		{"项目管理", "project", "/project", 40},
		{"AI", "ai", "/ai", 50},
		{"系统管理", "system", "/system", 90},
		{"自定义板块", "custom_board", "/project/custom", 100},
		{"无前缀板块", "custom_root", "", 110},
	} {
		if err := gdb.Exec(stmt, row...).Error; err != nil {
			t.Fatalf("insert menu group %v: %v", row[1], err)
		}
	}

	var opsGroup struct{ ID uint }
	if err := gdb.Raw("SELECT id FROM menu_groups WHERE code = ?", "ops").Scan(&opsGroup).Error; err != nil {
		t.Fatal(err)
	}
	var aiGroup struct{ ID uint }
	if err := gdb.Raw("SELECT id FROM menu_groups WHERE code = ?", "ai").Scan(&aiGroup).Error; err != nil {
		t.Fatal(err)
	}

	menuStmt := `INSERT INTO rbac_resources (code, full_code, type, group_id, enabled, sort_key, title, route)
		VALUES (?, ?, 'menu', ?, 1, ?, ?, ?)`
	legacyMenus := []struct {
		code, groupID, sortKey, title, route string
	}{
		{"ops_processes", "", "10", "进程", "/ops/processes"},
		{"ops_dev_environments", "", "20", "自定义开发环境标题", "/ops/dev-environments"},
		{"ai_agents", "", "10", "智能体", "/ai/agents"},
		{"ai_providers", "", "40", "服务商", "/ai/providers"},
		{"harness_chat", "", "25", "智能体会话", "/ai/sessions"},
	}
	groupIDs := map[string]uint{"ops_processes": opsGroup.ID, "ops_dev_environments": opsGroup.ID, "ai_agents": aiGroup.ID, "ai_providers": aiGroup.ID, "harness_chat": aiGroup.ID}
	var menuIDs []uint
	for _, m := range legacyMenus {
		if err := gdb.Exec(menuStmt, m.code, m.code, groupIDs[m.code], m.sortKey, m.title, m.route).Error; err != nil {
			t.Fatalf("insert menu %s: %v", m.code, err)
		}
		var id uint
		if err := gdb.Raw("SELECT id FROM rbac_resources WHERE full_code = ?", m.code).Scan(&id).Error; err != nil {
			t.Fatal(err)
		}
		menuIDs = append(menuIDs, id)
	}
	// Admin customization on the dev-environments menu (title + icon).
	if err := gdb.Exec("UPDATE rbac_resources SET icon_base64 = ?, icon_mime = ? WHERE full_code = ?",
		"aWNvbi1ieXRlcw==", "image/png", "ops_dev_environments").Error; err != nil {
		t.Fatalf("customize icon: %v", err)
	}

	featureStmt := `INSERT INTO rbac_resources (code, full_code, type, parent_id, enabled, sort_key, title) VALUES (?, ?, 'action', ?, 1, 10, ?)`
	for i, menuCode := range []string{"ops_processes", "ops_dev_environments", "ai_agents", "ai_runs", "ai_skills", "ai_providers"} {
		parentID := menuIDs[0]
		switch menuCode {
		case "ops_dev_environments":
			parentID = menuIDs[1]
		case "ai_agents":
			parentID = menuIDs[2]
		case "ai_providers":
			parentID = menuIDs[3]
		case "ai_runs", "ai_skills":
			// legacy hidden menus not simulated: attach features to the AI group's agent menu
			parentID = menuIDs[2]
		}
		if err := gdb.Exec(featureStmt, "view", menuCode+":view", parentID, "查看").Error; err != nil {
			t.Fatalf("insert feature %s (i=%d): %v", menuCode, i, err)
		}
	}

	roleStmt := `INSERT INTO roles (name, code, type, data_scope) VALUES (?, ?, 'custom', 'self')`
	if err := gdb.Exec(roleStmt, "自定义运维", "custom_ops").Error; err != nil {
		t.Fatalf("insert role: %v", err)
	}
	var roleID uint
	if err := gdb.Raw("SELECT id FROM roles WHERE code = ?", "custom_ops").Scan(&roleID).Error; err != nil {
		t.Fatal(err)
	}
	// A duplicate binding is the merge artifact the migration must dedupe:
	// system_processes:view already exists next to its legacy twin.
	permissions := []string{
		"ops_processes:view", "ai_agents:view", "ai_providers:view",
		"system_processes:view", "dashboard:view",
	}
	for _, permission := range permissions {
		if err := gdb.Exec("INSERT INTO role_permissions (role_id, permission) VALUES (?, ?)", roleID, permission).Error; err != nil {
			t.Fatalf("insert role permission %s: %v", permission, err)
		}
	}
}

func TestMigration000068_FreshInstall(t *testing.T) {
	gdb := openWorkspaceRefactorDB(t)
	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("migration.Up failed: %v", err)
	}
	if !gdb.Migrator().HasColumn("menu_groups", "workspace") {
		t.Fatal("menu_groups.workspace column missing after fresh install")
	}

	// Idempotent: a second run must not error on empty tables.
	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("idempotent migration.Up failed: %v", err)
	}

	// A fresh install has no builtin groups yet (the seed creates them), so the
	// migration must not fabricate them either.
	var count int64
	if err := gdb.Table("menu_groups").Where("code = ?", "system_ai").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("migration should leave fresh-install groups to the seed, got %d system_ai rows", count)
	}
}

func TestMigration000068_LegacyUpgrade(t *testing.T) {
	gdb := openWorkspaceRefactorDB(t)
	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("migration.Up failed: %v", err)
	}
	simulateLegacyRBAC(t, gdb)

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("re-apply %s failed: %v", workspaceRefactorVersion, err)
	}

	workspaceOf := func(code string) string {
		var workspace string
		if err := gdb.Raw("SELECT workspace FROM menu_groups WHERE code = ?", code).Scan(&workspace).Error; err != nil {
			t.Fatalf("read group %s: %v", code, err)
		}
		return workspace
	}
	for code, want := range map[string]string{
		"overview":        "global",
		"project":         "project",
		"cicd_delivery":   "cicd",
		"cicd_ai":         "cicd",
		"system_ops":      "system",
		"system_resource": "system",
		"system_ai":       "system",
		"system":          "system",
	} {
		if got := workspaceOf(code); got != want {
			t.Fatalf("menu group %s workspace = %q, want %q", code, got, want)
		}
	}

	var legacyGroups int64
	if err := gdb.Table("menu_groups").Where("code IN ?", []string{"ops", "ai", "resource"}).Count(&legacyGroups).Error; err != nil {
		t.Fatal(err)
	}
	if legacyGroups != 0 {
		t.Fatalf("legacy group codes should be renamed, %d left", legacyGroups)
	}

	// Custom groups take the section of their route prefix; unprefixed ones
	// fall back to the global shell.
	if got := workspaceOf("custom_board"); got != "project" {
		t.Fatalf("custom group workspace = %q, want project", got)
	}
	if got := workspaceOf("custom_root"); got != "global" {
		t.Fatalf("unprefixed custom group workspace = %q, want global", got)
	}

	var menu struct {
		Code       string
		FullCode   string
		GroupID    uint
		Route      string
		Title      string
		IconBase64 string
		IconMime   string
	}
	if err := gdb.Raw(`SELECT code, full_code, group_id, route, title, icon_base64, icon_mime
		FROM rbac_resources WHERE full_code = ?`, "system_dev_environments").Scan(&menu).Error; err != nil {
		t.Fatal(err)
	}
	if menu.Code != "system_dev_environments" || menu.Route != "/system/dev-environments" {
		t.Fatalf("menu not migrated: %+v", menu)
	}
	if menu.Title != "自定义开发环境标题" || menu.IconBase64 != "aWNvbi1ieXRlcw==" || menu.IconMime != "image/png" {
		t.Fatalf("admin menu customization lost: %+v", menu)
	}
	var systemOpsID uint
	if err := gdb.Raw("SELECT id FROM menu_groups WHERE code = ?", "system_ops").Scan(&systemOpsID).Error; err != nil {
		t.Fatal(err)
	}
	if menu.GroupID != systemOpsID {
		t.Fatalf("menu group = %d, want system_ops (%d)", menu.GroupID, systemOpsID)
	}

	// Feature children follow their menu prefix.
	for _, fullCode := range []string{"system_processes:view", "system_ai_providers:view", "cicd_agents:view"} {
		var n int64
		if err := gdb.Table("rbac_resources").Where("full_code = ?", fullCode).Count(&n).Error; err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("expected migrated feature %s, got %d rows", fullCode, n)
		}
	}

	// harness_chat keeps its full_code but joins the global section.
	var harness struct {
		FullCode string
		GroupID  uint
		Route    string
	}
	if err := gdb.Raw("SELECT full_code, group_id, route FROM rbac_resources WHERE full_code = ?", "harness_chat").Scan(&harness).Error; err != nil {
		t.Fatal(err)
	}
	var overviewID uint
	if err := gdb.Raw("SELECT id FROM menu_groups WHERE code = ?", "overview").Scan(&overviewID).Error; err != nil {
		t.Fatal(err)
	}
	if harness.FullCode != "harness_chat" || harness.GroupID != overviewID || harness.Route != "/" {
		t.Fatalf("harness_chat not moved to the global section: %+v", harness)
	}

	// Role bindings moved to the new prefix and deduped without widening scope.
	var permissions []string
	if err := gdb.Raw("SELECT permission FROM role_permissions ORDER BY permission").Scan(&permissions).Error; err != nil {
		t.Fatal(err)
	}
	want := []string{"cicd_agents:view", "dashboard:view", "system_ai_providers:view", "system_processes:view"}
	if len(permissions) != len(want) {
		t.Fatalf("role permissions = %v, want %v", permissions, want)
	}
	for i, permission := range want {
		if permissions[i] != permission {
			t.Fatalf("role permission[%d] = %q, want %q (all: %v)", i, permissions[i], permission, permissions)
		}
	}

	// Third run must stay a no-op.
	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("idempotent re-apply failed: %v", err)
	}
	if err := gdb.Raw("SELECT permission FROM role_permissions ORDER BY permission").Scan(&permissions).Error; err != nil {
		t.Fatal(err)
	}
	if len(permissions) != len(want) {
		t.Fatalf("role permissions changed on idempotent run: %v", permissions)
	}
}
