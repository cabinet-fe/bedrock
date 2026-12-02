package seed_test

import (
	"context"
	"path/filepath"
	"testing"

	authmodel "bedrock/internal/auth/model"
	authrepo "bedrock/internal/auth/repository"
	"bedrock/internal/platform/config"
	"bedrock/internal/platform/db"
	"bedrock/internal/platform/migration"
	_ "bedrock/internal/platform/migration/migrations"
	"bedrock/internal/platform/seed"
	rbacmodel "bedrock/internal/rbac/model"
	rbacrepo "bedrock/internal/rbac/repository"
	rbacservice "bedrock/internal/rbac/service"
)

func TestEnsureRBACResources_SystemBackup(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "seed_backup.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("migration.Up failed: %v", err)
	}

	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatalf("EnsureRBACResources failed: %v", err)
	}

	// Verify menu resource
	var menu rbacmodel.RbacResource
	if err := gdb.Where("full_code = ? AND type = ?", "system_backup", rbacmodel.ResourceTypeMenu).First(&menu).Error; err != nil {
		t.Fatalf("expected system_backup menu resource: %v", err)
	}
	if menu.Title != "系统备份" || menu.Route != "/system/backup" {
		t.Errorf("unexpected menu title/route: %s / %s", menu.Title, menu.Route)
	}

	// Verify 5 action features
	expectedActions := map[string]string{
		"system_backup:view":     "查看",
		"system_backup:create":   "创建",
		"system_backup:restore":  "恢复",
		"system_backup:download": "下载",
		"system_backup:delete":   "删除",
	}

	for fullCode, expectedTitle := range expectedActions {
		var feat rbacmodel.RbacResource
		if err := gdb.Where("full_code = ? AND type = ?", fullCode, rbacmodel.ResourceTypeAction).First(&feat).Error; err != nil {
			t.Errorf("expected feature %s: %v", fullCode, err)
			continue
		}
		if feat.Title != expectedTitle {
			t.Errorf("feature %s title = %q, want %q", fullCode, feat.Title, expectedTitle)
		}
	}

	// Verify super-admin receives all 5 actions
	roles := rbacrepo.NewRoleRepository(gdb)
	resources := rbacrepo.NewResourceRepository(gdb)
	groups := rbacrepo.NewMenuGroupRepository(gdb)
	permSvc := rbacservice.NewPermissionService(roles, resources, groups)

	perms, err := permSvc.ResolvePermissions(1, true)
	if err != nil {
		t.Fatalf("ResolvePermissions for super admin: %v", err)
	}

	permSet := make(map[string]bool)
	for _, p := range perms {
		permSet[p] = true
	}

	for fullCode := range expectedActions {
		if !permSet[fullCode] {
			t.Errorf("super admin missing permission: %s", fullCode)
		}
	}
}

func TestEnsureRBACResources_SystemSettings(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "seed_settings.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("migration.Up failed: %v", err)
	}

	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatalf("EnsureRBACResources failed: %v", err)
	}

	// Verify menu resource
	var menu rbacmodel.RbacResource
	if err := gdb.Where("full_code = ? AND type = ?", "system_settings", rbacmodel.ResourceTypeMenu).First(&menu).Error; err != nil {
		t.Fatalf("expected system_settings menu resource: %v", err)
	}
	if menu.Title != "邮件设置" || menu.Route != "/system/mail-settings" {
		t.Errorf("unexpected menu title/route: %s / %s", menu.Title, menu.Route)
	}
	if menu.SuperAdminOnly {
		t.Errorf("system_settings menu should be grantable to custom roles")
	}

	// Verify action features
	expectedActions := map[string]string{
		"system_settings:view":   "查看",
		"system_settings:update": "更新",
	}

	for fullCode, expectedTitle := range expectedActions {
		var feat rbacmodel.RbacResource
		if err := gdb.Where("full_code = ? AND type = ?", fullCode, rbacmodel.ResourceTypeAction).First(&feat).Error; err != nil {
			t.Errorf("expected feature %s: %v", fullCode, err)
			continue
		}
		if feat.Title != expectedTitle {
			t.Errorf("feature %s title = %q, want %q", fullCode, feat.Title, expectedTitle)
		}
		if feat.SuperAdminOnly {
			t.Errorf("feature %s should be grantable to custom roles", fullCode)
		}
	}

	// Verify super-admin receives both actions
	roles := rbacrepo.NewRoleRepository(gdb)
	resources := rbacrepo.NewResourceRepository(gdb)
	groups := rbacrepo.NewMenuGroupRepository(gdb)
	permSvc := rbacservice.NewPermissionService(roles, resources, groups)

	perms, err := permSvc.ResolvePermissions(1, true)
	if err != nil {
		t.Fatalf("ResolvePermissions for super admin: %v", err)
	}

	permSet := make(map[string]bool)
	for _, p := range perms {
		permSet[p] = true
	}

	for fullCode := range expectedActions {
		if !permSet[fullCode] {
			t.Errorf("super admin missing permission: %s", fullCode)
		}
	}
}

func TestEnsureRBACResources_ProjectBugs(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "seed_bugs.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("migration.Up failed: %v", err)
	}

	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatalf("EnsureRBACResources failed: %v", err)
	}

	// Verify menu resource
	var menu rbacmodel.RbacResource
	if err := gdb.Where("full_code = ? AND type = ?", "project_bugs", rbacmodel.ResourceTypeMenu).First(&menu).Error; err != nil {
		t.Fatalf("expected project_bugs menu resource: %v", err)
	}
	if menu.Title != "缺陷" || menu.Route != "/project/bugs" {
		t.Errorf("unexpected menu title/route: %s / %s", menu.Title, menu.Route)
	}
	if menu.Hidden {
		t.Errorf("project_bugs menu should not be hidden")
	}

	// Verify 4 action features (standardCRUD; execute removed with bug AI)
	expectedActions := map[string]string{
		"project_bugs:view":   "查看",
		"project_bugs:create": "创建",
		"project_bugs:update": "更新",
		"project_bugs:delete": "删除",
	}

	for fullCode, expectedTitle := range expectedActions {
		var feat rbacmodel.RbacResource
		if err := gdb.Where("full_code = ? AND type = ?", fullCode, rbacmodel.ResourceTypeAction).First(&feat).Error; err != nil {
			t.Errorf("expected feature %s: %v", fullCode, err)
			continue
		}
		if feat.Title != expectedTitle {
			t.Errorf("feature %s title = %q, want %q", fullCode, feat.Title, expectedTitle)
		}
	}
	var executeCount int64
	if err := gdb.Model(&rbacmodel.RbacResource{}).Where("full_code = ?", "project_bugs:execute").Count(&executeCount).Error; err != nil {
		t.Fatal(err)
	}
	if executeCount != 0 {
		t.Errorf("project_bugs:execute feature should not be seeded")
	}

	// Verify super-admin receives all 4 actions
	roles := rbacrepo.NewRoleRepository(gdb)
	resources := rbacrepo.NewResourceRepository(gdb)
	groups := rbacrepo.NewMenuGroupRepository(gdb)
	permSvc := rbacservice.NewPermissionService(roles, resources, groups)

	perms, err := permSvc.ResolvePermissions(1, true)
	if err != nil {
		t.Fatalf("ResolvePermissions for super admin: %v", err)
	}

	permSet := make(map[string]bool)
	for _, p := range perms {
		permSet[p] = true
	}

	for fullCode := range expectedActions {
		if !permSet[fullCode] {
			t.Errorf("super admin missing permission: %s", fullCode)
		}
	}
}

// The harness chat handlers enforce harness_chat:view/send/approve, so the
// seed must expose exactly those feature codes under a hidden menu.
func TestEnsureRBACResources_HarnessChat(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "seed_harness_chat.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatalf("migration.Up failed: %v", err)
	}

	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatalf("EnsureRBACResources failed: %v", err)
	}

	var menu rbacmodel.RbacResource
	if err := gdb.Where("full_code = ? AND type = ?", "harness_chat", rbacmodel.ResourceTypeMenu).First(&menu).Error; err != nil {
		t.Fatalf("expected harness_chat hidden menu: %v", err)
	}
	if !menu.Hidden || menu.SuperAdminOnly {
		t.Errorf("harness_chat menu should be hidden and grantable, hidden=%v super_admin_only=%v", menu.Hidden, menu.SuperAdminOnly)
	}

	expectedActions := map[string]string{
		"harness_chat:view":    "查看",
		"harness_chat:send":    "发送",
		"harness_chat:approve": "审批",
	}
	for fullCode, expectedTitle := range expectedActions {
		var feat rbacmodel.RbacResource
		if err := gdb.Where("full_code = ? AND type = ?", fullCode, rbacmodel.ResourceTypeAction).First(&feat).Error; err != nil {
			t.Errorf("expected feature %s: %v", fullCode, err)
			continue
		}
		if feat.Title != expectedTitle {
			t.Errorf("feature %s title = %q, want %q", fullCode, feat.Title, expectedTitle)
		}
		if feat.SuperAdminOnly {
			t.Errorf("feature %s should be grantable to custom roles", fullCode)
		}
	}

	// A user bound to a custom role must resolve the harness_chat permissions
	// (all features resolve system-wide except super_admin_only ones).
	roles := rbacrepo.NewRoleRepository(gdb)
	resources := rbacrepo.NewResourceRepository(gdb)
	groups := rbacrepo.NewMenuGroupRepository(gdb)
	permSvc := rbacservice.NewPermissionService(roles, resources, groups)
	roleSvc := rbacservice.NewRoleService(roles, resources)
	user := &authmodel.User{Username: "harness_user", PasswordHash: "hash", IsActive: true}
	if err := authrepo.NewUserRepository(gdb).Create(user); err != nil {
		t.Fatal(err)
	}
	granted := []string{"harness_chat:view", "harness_chat:send", "harness_chat:approve"}
	role, err := roleSvc.Create("会话用户", "harness_chat_user", "", "", granted)
	if err != nil {
		t.Fatalf("create role: %v", err)
	}
	if err := roleSvc.SetUserRoles(user.ID, []uint{role.ID}); err != nil {
		t.Fatal(err)
	}
	codes, err := permSvc.ResolvePermissions(user.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	permSet := make(map[string]bool)
	for _, p := range codes {
		permSet[p] = true
	}
	for _, fullCode := range granted {
		if !permSet[fullCode] {
			t.Errorf("expected harness permission resolved: %s", fullCode)
		}
	}
}

func TestEnsureRBACResources_WorkspaceSections(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "seed_workspace.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatal(err)
	}
	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatal(err)
	}

	workspaces := map[string]string{}
	var groups []rbacmodel.MenuGroup
	if err := gdb.Order("sort_key ASC, id ASC").Find(&groups).Error; err != nil {
		t.Fatal(err)
	}
	for _, group := range groups {
		if !rbacmodel.IsValidWorkspace(group.Workspace) {
			t.Fatalf("seeded group %s has invalid workspace %q", group.Code, group.Workspace)
		}
		workspaces[group.Code] = group.Workspace
	}
	for code, want := range map[string]string{
		"overview":        rbacmodel.WorkspaceGlobal,
		"project":         rbacmodel.WorkspaceProject,
		"cicd_delivery":   rbacmodel.WorkspaceCicd,
		"cicd_ai":         rbacmodel.WorkspaceCicd,
		"system_ops":      rbacmodel.WorkspaceSystem,
		"system_resource": rbacmodel.WorkspaceSystem,
		"system_ai":       rbacmodel.WorkspaceSystem,
		"system":          rbacmodel.WorkspaceSystem,
	} {
		if got := workspaces[code]; got != want {
			t.Fatalf("group %s workspace = %q, want %q", code, got, want)
		}
	}

	// Renamed menus land under their new section groups with new routes.
	var menu rbacmodel.RbacResource
	if err := gdb.Where("full_code = ? AND type = ?", "cicd_skills", rbacmodel.ResourceTypeMenu).First(&menu).Error; err != nil {
		t.Fatalf("cicd_skills menu missing: %v", err)
	}
	if menu.Route != "/cicd/skills" || menu.Title != "技能库" {
		t.Fatalf("cicd_skills route/title = %q/%q", menu.Route, menu.Title)
	}
	var aiConfig rbacmodel.MenuGroup
	if err := gdb.Where("code = ?", "system_ai").First(&aiConfig).Error; err != nil {
		t.Fatal(err)
	}
	var provider rbacmodel.RbacResource
	if err := gdb.Where("full_code = ? AND type = ?", "system_ai_providers", rbacmodel.ResourceTypeMenu).First(&provider).Error; err != nil {
		t.Fatalf("system_ai_providers menu missing: %v", err)
	}
	if provider.GroupID == nil || *provider.GroupID != aiConfig.ID {
		t.Fatalf("system_ai_providers group = %v, want system_ai (%d)", provider.GroupID, aiConfig.ID)
	}
}

func TestEnsureRBACResources_RetiredSiteLinksRemoved(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "seed_site_links.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatal(err)
	}
	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatal(err)
	}

	var retiredCount int64
	if err := gdb.Model(&rbacmodel.RbacResource{}).Where("full_code LIKE ?", "site_links%").Count(&retiredCount).Error; err != nil {
		t.Fatal(err)
	}
	if retiredCount != 0 {
		t.Fatalf("site_links resources should not be seeded, count=%d", retiredCount)
	}
	if gdb.Migrator().HasTable("site_links") {
		t.Fatal("site_links table should be dropped")
	}

	for _, code := range []string{"dashboard", "handbook", "system_processes", "system_dev_environments"} {
		var res rbacmodel.RbacResource
		if err := gdb.Where("full_code = ?", code).First(&res).Error; err != nil {
			t.Fatal(err)
		}
		if res.SuperAdminOnly {
			t.Errorf("%s should stay grantable", code)
		}
	}
}
