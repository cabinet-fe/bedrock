package service_test

import (
	"context"
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	authmodel "bedrock/internal/auth/model"
	authrepo "bedrock/internal/auth/repository"
	"bedrock/internal/pkg"
	"bedrock/internal/platform/config"
	"bedrock/internal/platform/db"
	"bedrock/internal/platform/migration"
	_ "bedrock/internal/platform/migration/migrations"
	"bedrock/internal/platform/seed"
	"bedrock/internal/rbac"
	"bedrock/internal/rbac/model"
	rbacrepo "bedrock/internal/rbac/repository"
	"bedrock/internal/rbac/service"
)

func setupRBAC(t *testing.T) (*service.PermissionService, *service.RoleService, *service.ResourceService, *authrepo.UserRepository, *rbacrepo.RoleRepository) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "rbac.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		sqlDB, _ := gdb.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	})
	if err := migration.Up(context.Background(), gdb, "sqlite"); err != nil {
		t.Fatal(err)
	}
	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatal(err)
	}
	if err := seed.EnsureBuiltinRoles(gdb); err != nil {
		t.Fatal(err)
	}
	if err := seed.EnsureSuperAdmin(gdb, config.AdminConfig{
		Username: "admin", Password: "admin123", DisplayName: "Admin",
	}); err != nil {
		t.Fatal(err)
	}

	roles := rbacrepo.NewRoleRepository(gdb)
	resources := rbacrepo.NewResourceRepository(gdb)
	groups := rbacrepo.NewMenuGroupRepository(gdb)
	users := authrepo.NewUserRepository(gdb)
	return service.NewPermissionService(roles, resources, groups),
		service.NewRoleService(roles, resources),
		service.NewResourceService(resources, groups),
		users,
		roles
}

func TestResolvePermissionsRoleUnion(t *testing.T) {
	perm, roles, _, users, _ := setupRBAC(t)

	hash, _ := pkg.HashPassword("pass")
	u := &authmodel.User{Username: "u1", PasswordHash: hash, IsActive: true}
	if err := users.Create(u); err != nil {
		t.Fatal(err)
	}

	roleA, err := roles.Create("A", "role_a", "", "",
		[]string{"system_users:view", "system_repositories:view"})
	if err != nil {
		t.Fatal(err)
	}
	roleB, err := roles.Create("B", "role_b", "", "", []string{"system_repositories:create"})
	if err != nil {
		t.Fatal(err)
	}
	if err := roles.SetUserRoles(u.ID, []uint{roleA.ID, roleB.ID}); err != nil {
		t.Fatal(err)
	}

	codes, err := perm.ResolvePermissions(u.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	set := rbac.ToSet(codes)
	for _, want := range []string{
		"system_users:view", "system_repositories:view", "system_repositories:create",
	} {
		if !rbac.HasPermission(set, want) {
			t.Fatalf("missing %s in %v", want, codes)
		}
	}
	for _, gated := range []string{"dashboard:system_info", "dashboard:system_status", "system_roles:view"} {
		if rbac.HasPermission(set, gated) {
			t.Fatalf("unbound/super_admin_only %s leaked: %v", gated, codes)
		}
	}
	if _, err := perm.ResolvePermissions(u.ID, true); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardCardsAreSuperAdminOnly(t *testing.T) {
	perm, roles, _, users, _ := setupRBAC(t)

	hash, _ := pkg.HashPassword("pass")
	u := &authmodel.User{Username: "cardfan", PasswordHash: hash, IsActive: true}
	if err := users.Create(u); err != nil {
		t.Fatal(err)
	}
	sysRole, err := roles.Create("SysViewer", "sys_viewer", "", "", []string{"system_users:view"})
	if err != nil {
		t.Fatal(err)
	}
	if err := roles.SetUserRoles(u.ID, []uint{sysRole.ID}); err != nil {
		t.Fatal(err)
	}

	for _, code := range []string{"dashboard:system_info", "dashboard:system_status"} {
		if err := perm.CheckAccess(u.ID, false, code); err == nil || !service.IsForbidden(err) {
			t.Fatalf("expected 403 for %s, got %v", code, err)
		}
		if err := perm.CheckAccess(u.ID, true, code); err != nil {
			t.Fatalf("super-admin should pass %s: %v", code, err)
		}
	}
	if err := perm.CheckAccess(u.ID, false, "system_users:view"); err != nil {
		t.Fatalf("system_users:view should pass via bound role: %v", err)
	}
	if err := perm.CheckAccess(u.ID, false, "system_roles:view"); err == nil || !service.IsForbidden(err) {
		t.Fatalf("unbound permission should be denied, got %v", err)
	}
}

func TestResolveDataScopeWidestWins(t *testing.T) {
	perm, roles, _, users, _ := setupRBAC(t)

	hash, _ := pkg.HashPassword("pass")
	u := &authmodel.User{Username: "scope_user", PasswordHash: hash, IsActive: true}
	if err := users.Create(u); err != nil {
		t.Fatal(err)
	}

	selfRole, err := roles.Create("SelfOnly", "self_only", "", model.DataScopeSelf, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := roles.SetUserRoles(u.ID, []uint{selfRole.ID}); err != nil {
		t.Fatal(err)
	}
	scope, err := perm.ResolveDataScope(u.ID, false)
	if err != nil || scope != model.DataScopeSelf {
		t.Fatalf("expected self, got %q err=%v", scope, err)
	}

	allRole, err := roles.Create("AllScope", "all_scope", "", model.DataScopeAll, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := roles.SetUserRoles(u.ID, []uint{selfRole.ID, allRole.ID}); err != nil {
		t.Fatal(err)
	}
	scope, err = perm.ResolveDataScope(u.ID, false)
	if err != nil || scope != model.DataScopeAll {
		t.Fatalf("expected all from union, got %q err=%v", scope, err)
	}

	scope, err = perm.ResolveDataScope(u.ID, true)
	if err != nil || scope != model.DataScopeAll {
		t.Fatalf("super-admin must be all, got %q err=%v", scope, err)
	}
}

func TestProjectScopeActionsAreSeededAndResolvable(t *testing.T) {
	perm, roles, resources, users, _ := setupRBAC(t)

	tree, err := resources.ListTree(service.ListResourcesFilter{})
	if err != nil {
		t.Fatal(err)
	}
	actions := map[string]model.RbacResource{}
	var collect func([]model.RbacResource)
	collect = func(nodes []model.RbacResource) {
		for _, node := range nodes {
			actions[node.FullCode] = node
			collect(node.Children)
		}
	}
	collect(tree)
	for _, permission := range []string{
		"project_projects:view_all",
		"project_projects:manage_all",
	} {
		action, ok := actions[permission]
		if !ok || action.Type != model.ResourceTypeAction {
			t.Fatalf("seeded scope action %q = %#v", permission, action)
		}
	}

	user := &authmodel.User{Username: "project_scope", PasswordHash: "hash", IsActive: true}
	if err := users.Create(user); err != nil {
		t.Fatal(err)
	}

	scopeRole, err := roles.Create("ProjectScope", "project_scope_role", "", "",
		[]string{"project_projects:view_all", "project_projects:manage_all"})
	if err != nil {
		t.Fatal(err)
	}
	if err := roles.SetUserRoles(user.ID, []uint{scopeRole.ID}); err != nil {
		t.Fatal(err)
	}

	resolved, err := perm.ResolvePermissions(user.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, permission := range []string{
		"project_projects:view_all",
		"project_projects:manage_all",
	} {
		if !rbac.HasPermission(rbac.ToSet(resolved), permission) {
			t.Fatalf("resolved permissions missing %s: %v", permission, resolved)
		}
	}
}

func TestSuperAdminOnlyGate(t *testing.T) {
	perm, roles, _, users, _ := setupRBAC(t)

	hash, _ := pkg.HashPassword("pass")
	u := &authmodel.User{Username: "opsfan", PasswordHash: hash, IsActive: true}
	if err := users.Create(u); err != nil {
		t.Fatal(err)
	}

	if _, err := roles.Create("Ops", "ops_role", "", "",
		[]string{"system_processes:view", "system_dev_environments:execute"}); err != nil {
		t.Fatal(err)
	}
	all, _, err := roles.List(pkg.ListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	var opsRoleID uint
	for _, r := range all {
		if r.Code == "ops_role" {
			opsRoleID = r.ID
		}
	}
	if opsRoleID == 0 {
		t.Fatal("ops_role not created")
	}

	// Unbound user: ops permissions are plain missing, dashboard cards stay
	// super_admin_only hard-gated.
	codes, err := perm.ResolvePermissions(u.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range codes {
		if strings.HasPrefix(c, "ops_") {
			t.Fatalf("ops permission leaked without binding: %s", c)
		}
	}
	if err := perm.CheckAccess(u.ID, false, "system_processes:view"); err == nil || !service.IsForbidden(err) {
		t.Fatalf("expected 403 without binding, got %v", err)
	}
	if err := perm.CheckAccess(u.ID, false, "dashboard:system_info"); err == nil || !service.IsForbidden(err) {
		t.Fatalf("expected super_admin_only hard gate 403, got %v", err)
	}

	if err := roles.SetUserRoles(u.ID, []uint{opsRoleID}); err != nil {
		t.Fatal(err)
	}
	if err := perm.CheckAccess(u.ID, false, "system_processes:view"); err != nil {
		t.Fatalf("ops should pass via bound role: %v", err)
	}
	if err := perm.CheckAccess(1, true, "system_processes:view"); err != nil {
		t.Fatalf("super-admin should pass ops: %v", err)
	}
}

func TestSuperAdminOnlyRejectsRoleBinding(t *testing.T) {
	_, roles, _, _, roleRepo := setupRBAC(t)

	if _, err := roles.Create("系统卡片", "system_card_role", "", "", []string{"dashboard:system_info"}); err == nil || !strings.Contains(err.Error(), "超级管理员") {
		t.Fatalf("expected role bind reject, got %v", err)
	}
	if _, err := roleRepo.FindByCode("system_card_role"); err == nil {
		t.Fatal("rejected role was persisted")
	}

	role, err := roles.Create("手册", "handbook_only", "", "", []string{"handbook:view"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := roles.SetPermissions(role.ID, []string{"dashboard:system_info", "handbook:view"}); err == nil || !strings.Contains(err.Error(), "超级管理员") {
		t.Fatalf("expected SetPermissions reject, got %v", err)
	}
	kept, err := roles.Get(role.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept.Permissions) != 1 || kept.Permissions[0].Permission != "handbook:view" {
		t.Fatalf("permissions changed after rejected bind: %+v", kept.Permissions)
	}
}

func TestMenuTrimTwoLevelGroups(t *testing.T) {
	perm, roles, _, users, roleRepo := setupRBAC(t)

	hash, _ := pkg.HashPassword("pass")
	u := &authmodel.User{Username: "viewer", PasswordHash: hash, IsActive: true}
	if err := users.Create(u); err != nil {
		t.Fatal(err)
	}

	// Role-less users hold no menu permissions, so no group is returned.
	menus, err := perm.TrimMenus(u.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(menus) != 0 {
		t.Fatalf("expected no menus without a role grant, got %+v", menus)
	}
	dev, err := roleRepo.FindByCode(model.RoleCodeDeveloper)
	if err != nil {
		t.Fatal(err)
	}
	if err := roles.SetUserRoles(u.ID, []uint{dev.ID}); err != nil {
		t.Fatal(err)
	}
	menus, err = perm.TrimMenus(u.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(menus) == 0 {
		t.Fatal("expected non-empty nav for developer role")
	}
	superUser := &authmodel.User{Username: "superviewer", PasswordHash: hash, IsActive: true}
	if err := users.Create(superUser); err != nil {
		t.Fatal(err)
	}
	_ = roles.SetUserRoles(superUser.ID, []uint{1})
	superMenus, err := perm.TrimMenus(superUser.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(superMenus) == 0 {
		t.Fatal("expected non-empty nav for super admin")
	}
}

func TestHiddenMenusExcludedFromNav(t *testing.T) {
	perm, _, resources, _, _ := setupRBAC(t)
	tree, err := resources.ListTree(service.ListResourcesFilter{Type: model.ResourceTypeMenu})
	if err != nil || len(tree) == 0 {
		t.Fatalf("need menus: %v", err)
	}
	var gid *uint
	for _, m := range tree {
		if m.Code == "dashboard" && m.GroupID != nil {
			gid = m.GroupID
			break
		}
	}
	if gid == nil {
		t.Fatal("dashboard menu missing group_id")
	}
	hidden := true
	enabled := true
	if _, err := resources.Create(service.CreateResourceInput{
		Type: model.ResourceTypeMenu, Code: "hidden_mount", Title: "隐藏挂载",
		GroupID: gid, Hidden: &hidden, Enabled: &enabled,
	}, true); err != nil {
		t.Fatal(err)
	}
	menus, err := perm.TrimMenus(1, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range menus {
		for _, item := range g.Children {
			if item.Title == "隐藏挂载" {
				t.Fatalf("hidden menu leaked into nav: %+v", item)
			}
		}
	}
}

func TestListTreeFilterKeepsAncestors(t *testing.T) {
	_, _, resources, _, _ := setupRBAC(t)

	tree, err := resources.ListTree(service.ListResourcesFilter{Keyword: "system_users"})
	if err != nil {
		t.Fatal(err)
	}
	if len(tree) != 1 || tree[0].Code != "system_users" {
		t.Fatalf("expected system_users root, got %+v", summarizeTree(tree))
	}
	var foundView bool
	var walk func([]model.RbacResource)
	walk = func(nodes []model.RbacResource) {
		for _, n := range nodes {
			if n.FullCode == "system_users:view" {
				foundView = true
			}
			walk(n.Children)
		}
	}
	walk(tree)
	if !foundView {
		t.Fatalf("expected system_users:view under menu, got %+v", summarizeTree(tree))
	}

	actions, err := resources.ListTree(service.ListResourcesFilter{Type: model.ResourceTypeAction})
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) == 0 {
		t.Fatal("expected action matches with ancestors")
	}
	var walkActions func([]model.RbacResource)
	walkActions = func(nodes []model.RbacResource) {
		for _, n := range nodes {
			if len(n.Children) == 0 && n.Type != model.ResourceTypeAction {
				t.Fatalf("leaf %q should be action when filtering type=action", n.FullCode)
			}
			walkActions(n.Children)
		}
	}
	walkActions(actions)

	if _, err := resources.ListTree(service.ListResourcesFilter{Type: "nope"}); err == nil {
		t.Fatal("expected invalid type error")
	}
}

func summarizeTree(nodes []model.RbacResource) []string {
	var out []string
	var walk func([]model.RbacResource, string)
	walk = func(items []model.RbacResource, prefix string) {
		for _, n := range items {
			out = append(out, prefix+n.FullCode+":"+n.Type)
			walk(n.Children, prefix+"  ")
		}
	}
	walk(nodes, "")
	return out
}

func TestMenuIconRejectOver32KB(t *testing.T) {
	_, _, resources, _, _ := setupRBAC(t)

	tree, err := resources.ListTree(service.ListResourcesFilter{Type: model.ResourceTypeMenu})
	if err != nil {
		t.Fatal(err)
	}
	var menuID uint
	for _, n := range tree {
		if n.Code == "system_users" {
			menuID = n.ID
			break
		}
	}
	if menuID == 0 {
		t.Fatal("system_users menu not found")
	}

	big := make([]byte, rbac.MaxMenuIconBytes+1)
	for i := range big {
		big[i] = 'A'
	}
	payload := base64.StdEncoding.EncodeToString(big)
	_, err = resources.UpdateMenuIcon(menuID, payload, "image/png")
	if err == nil || !strings.Contains(err.Error(), "32KB") {
		t.Fatalf("expected 32KB reject, got %v", err)
	}

	ok := make([]byte, 16)
	_, err = resources.UpdateMenuIcon(menuID, base64.StdEncoding.EncodeToString(ok), "image/png")
	if err != nil {
		t.Fatalf("small icon should pass: %v", err)
	}
}

func TestBuiltinRoleGuards(t *testing.T) {
	_, roles, _, users, roleRepo := setupRBAC(t)

	builtin, err := roleRepo.FindByCode(model.RoleCodeSuperAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if err := roles.Delete(builtin.ID); err == nil {
		t.Fatal("expected delete builtin reject")
	}

	hash, _ := pkg.HashPassword("pass")
	u := &authmodel.User{Username: "normal", PasswordHash: hash, IsActive: true}
	if err := users.Create(u); err != nil {
		t.Fatal(err)
	}
	if err := roles.SetUserRoles(u.ID, []uint{builtin.ID}); err == nil {
		t.Fatal("expected reject binding super_admin role")
	}
}

func TestBuiltinRoleMatrix(t *testing.T) {
	perm, roles, _, users, roleRepo := setupRBAC(t)

	hash, _ := pkg.HashPassword("pass")
	u := &authmodel.User{Username: "matrix_user", PasswordHash: hash, IsActive: true}
	if err := users.Create(u); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		code    string
		granted []string
		denied  []string
	}{
		{
			code: model.RoleCodeDeveloper,
			granted: []string{
				"dashboard:view", "cicd_build_jobs:execute", "project_bugs:delete",
				"cicd_agents:execute", "system_repositories:create", "project_requirements:delete",
			},
			denied: []string{"system_users:view", "system_processes:view", "project_projects:manage_all"},
		},
		{
			code: model.RoleCodeTester,
			granted: []string{
				"project_bugs:delete", "cicd_build_jobs:execute", "cicd_pipelines:view",
				"project_requirements:update", "cicd_agents:execute",
			},
			denied: []string{"cicd_build_jobs:create", "system_users:view", "system_dev_environments:view", "project_projects:create"},
		},
		{
			code: model.RoleCodeOps,
			granted: []string{
				"system_processes:execute", "system_dev_environments:delete", "system_servers:delete",
				"system_credentials:use", "system_backup:restore", "cicd_pipelines:execute",
			},
			denied: []string{"system_users:view", "project_bugs:delete", "dashboard:agent_run_summary"},
		},
		{
			code: model.RoleCodeImplementer,
			granted: []string{
				"cicd_build_runs:view", "project_bugs:update", "project_dev_docs:update",
				"system_credentials:use",
			},
			denied: []string{"cicd_build_jobs:execute", "project_projects:create", "system_users:view"},
		},
		{
			code: model.RoleCodeProduct,
			granted: []string{
				"project_requirements:delete", "project_projects:create", "project_bugs:update",
				"cicd_agents:execute",
			},
			denied: []string{"cicd_build_jobs:view", "system_servers:view", "system_roles:view", "project_projects:view_all"},
		},
	}
	for _, tc := range cases {
		role, err := roleRepo.FindByCode(tc.code)
		if err != nil {
			t.Fatalf("%s not seeded: %v", tc.code, err)
		}
		if role.DataScope != model.DataScopeSelf {
			t.Fatalf("%s data_scope = %s, want self", tc.code, role.DataScope)
		}
		if err := roles.SetUserRoles(u.ID, []uint{role.ID}); err != nil {
			t.Fatalf("bind %s: %v", tc.code, err)
		}
		for _, p := range tc.granted {
			if err := perm.CheckAccess(u.ID, false, p); err != nil {
				t.Fatalf("%s should grant %s: %v", tc.code, p, err)
			}
		}
		for _, p := range tc.denied {
			if err := perm.CheckAccess(u.ID, false, p); err == nil || !service.IsForbidden(err) {
				t.Fatalf("%s should deny %s, got %v", tc.code, p, err)
			}
		}
	}
}

func TestMenuGroupWorkspaceValidation(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "menu_group_workspace.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		sqlDB, _ := gdb.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	})
	if err := migration.Up(context.Background(), gdb, "sqlite"); err != nil {
		t.Fatal(err)
	}
	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatal(err)
	}

	svc := service.NewMenuGroupService(rbacrepo.NewMenuGroupRepository(gdb))

	// Empty workspace defaults to the system section.
	created, err := svc.Create(service.CreateMenuGroupInput{Name: "临时", Code: "tmp_ws"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Workspace != model.WorkspaceSystem {
		t.Fatalf("default workspace = %q, want %q", created.Workspace, model.WorkspaceSystem)
	}

	if _, err := svc.Create(service.CreateMenuGroupInput{
		Name: "坏板块", Code: "bad_ws", Workspace: "settings",
	}); err == nil || !strings.Contains(err.Error(), "workspace") {
		t.Fatalf("expected workspace enum reject on create, got %v", err)
	}

	workspace := "cicd"
	updated, err := svc.Update(created.ID, service.UpdateMenuGroupInput{Workspace: &workspace})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Workspace != model.WorkspaceCicd {
		t.Fatalf("workspace = %q, want cicd", updated.Workspace)
	}

	bogus := "ai"
	if _, err := svc.Update(created.ID, service.UpdateMenuGroupInput{Workspace: &bogus}); err == nil {
		t.Fatal("expected workspace enum reject on update")
	}
}

// Seeded groups expose the three-section console shape and the renamed menus.
func TestSeededMenuGroupsAndCodes(t *testing.T) {
	perm, _, resources, _, _ := setupRBAC(t)

	catalog, err := perm.PermissionCatalog()
	if err != nil {
		t.Fatal(err)
	}
	workspaceByCode := map[string]string{}
	menuCodes := map[string]bool{}
	for _, group := range catalog {
		workspaceByCode[group.Code] = group.Workspace
		for _, menu := range group.Menus {
			menuCodes[menu.Code] = true
		}
	}
	for code, want := range map[string]string{
		"overview":        model.WorkspaceGlobal,
		"project":         model.WorkspaceProject,
		"cicd_delivery":   model.WorkspaceCicd,
		"cicd_ai":         model.WorkspaceCicd,
		"system_ops":      model.WorkspaceSystem,
		"system_resource": model.WorkspaceSystem,
		"system_ai":       model.WorkspaceSystem,
		"system":          model.WorkspaceSystem,
	} {
		if got := workspaceByCode[code]; got != want {
			t.Fatalf("catalog group %s workspace = %q, want %q", code, got, want)
		}
	}
	for _, code := range []string{
		"system_processes", "system_dev_environments", "system_repositories", "system_servers",
		"system_credentials", "system_tokens", "system_ai_providers",
		"cicd_agents", "cicd_agent_runs", "cicd_skills", "harness_chat",
	} {
		if !menuCodes[code] {
			t.Fatalf("catalog missing seeded menu %s", code)
		}
	}
	for _, retired := range []string{
		"ops_processes", "ops_dev_environments", "resource_repositories", "resource_servers",
		"resource_credentials", "resource_tokens", "ai_providers", "ai_agents", "ai_runs", "ai_skills",
	} {
		if menuCodes[retired] {
			t.Fatalf("retired menu %s still seeded", retired)
		}
	}

	tree, err := resources.ListTree(service.ListResourcesFilter{Type: model.ResourceTypeMenu})
	if err != nil {
		t.Fatal(err)
	}
	routes := map[string]string{}
	for _, menu := range tree {
		routes[menu.Code] = menu.Route
	}
	for code, want := range map[string]string{
		"system_processes":    "/system/processes",
		"system_repositories": "/system/repositories",
		"system_ai_providers": "/system/ai-providers",
		"cicd_agents":         "/cicd/agents",
		"cicd_skills":         "/cicd/skills",
	} {
		if got := routes[code]; got != want {
			t.Fatalf("menu %s route = %q, want %q", code, got, want)
		}
	}
}

func TestMenuGroupDeleteRejectsNonEmpty(t *testing.T) {
	gdb, err := db.Open(&config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "menu_groups.sqlite"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		sqlDB, _ := gdb.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	})
	if err := migration.Up(context.Background(), gdb, "sqlite"); err != nil {
		t.Fatal(err)
	}
	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatal(err)
	}

	groups := rbacrepo.NewMenuGroupRepository(gdb)
	svc := service.NewMenuGroupService(groups)

	if _, err := svc.Create(service.CreateMenuGroupInput{Name: "Bad", Code: "bad.group"}); err == nil {
		t.Fatal("expected dotted code reject")
	}

	created, err := svc.Create(service.CreateMenuGroupInput{
		Name: "临时分组", Code: "tmp_group", RoutePrefix: "/tmp", SortKey: 999,
	})
	if err != nil {
		t.Fatal(err)
	}
	items, err := groups.List()
	if err != nil {
		t.Fatal(err)
	}
	var systemID uint
	for _, item := range items {
		if item.Code == "system" {
			systemID = item.ID
			break
		}
	}
	if systemID == 0 {
		t.Fatal("system menu group not found")
	}
	if err := svc.Delete(systemID); err == nil {
		t.Fatal("expected delete non-empty group reject")
	}
	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("empty group should delete: %v", err)
	}
}
