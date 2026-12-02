package migrations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"bedrock/internal/platform/migration"
)

func init() {
	migration.Register("000068_workspace_refactor", upWorkspaceRefactor)
}

// Workspaces are frozen copies of rbac model constants: migrations must not
// follow later domain changes.
const (
	workspaceGlobal  = "global"
	workspaceProject = "project"
	workspaceCicd    = "cicd"
	workspaceSystem  = "system"
)

// groupMigration reshapes a builtin menu group into the three-section console.
// Menus keep their group_id, so renaming a group in place is enough for them.
type groupMigration struct {
	oldCode     string
	newCode     string
	oldName     string
	newName     string
	routePrefix string
	workspace   string
	sortKey     int
}

var workspaceGroupMigrations = []groupMigration{
	{oldCode: "overview", newCode: "overview", oldName: "工作台", newName: "工作台", routePrefix: "", workspace: workspaceGlobal, sortKey: 10},
	{oldCode: "project", newCode: "project", oldName: "项目管理", newName: "项目管理", routePrefix: "/project", workspace: workspaceProject, sortKey: 10},
	{oldCode: "cicd", newCode: "cicd_delivery", oldName: "CI/CD", newName: "交付", routePrefix: "/cicd", workspace: workspaceCicd, sortKey: 10},
	{oldCode: "ai", newCode: "cicd_ai", oldName: "AI", newName: "AI 自动化", routePrefix: "/cicd", workspace: workspaceCicd, sortKey: 20},
	{oldCode: "ops", newCode: "system_ops", oldName: "运维", newName: "宿主机运维", routePrefix: "/system", workspace: workspaceSystem, sortKey: 10},
	{oldCode: "resource", newCode: "system_resource", oldName: "资源管理", newName: "资源管理", routePrefix: "/system", workspace: workspaceSystem, sortKey: 20},
	{oldCode: "system", newCode: "system", oldName: "系统管理", newName: "系统与权限", routePrefix: "/system", workspace: workspaceSystem, sortKey: 40},
}

// The AI provider menu splits off the AI group into its own system group.
const (
	workspaceSystemAIGroupCode = "system_ai"
	workspaceSystemAIGroupName = "AI 配置"
	workspaceSystemAIGroupSort = 30
)

// menuMigration renames one builtin menu and moves it to its new group/route.
// title and icon columns are only rewritten when still carrying the seeded
// default, so admin customization survives.
type menuMigration struct {
	oldCode      string
	newCode      string
	groupCode    string
	route        string
	defaultTitle string
	oldTitle     string
}

var workspaceMenuMigrations = []menuMigration{
	{oldCode: "ops_processes", newCode: "system_processes", groupCode: "system_ops", route: "/system/processes", oldTitle: "进程", defaultTitle: "进程"},
	{oldCode: "ops_dev_environments", newCode: "system_dev_environments", groupCode: "system_ops", route: "/system/dev-environments", oldTitle: "开发环境", defaultTitle: "开发环境"},
	{oldCode: "resource_repositories", newCode: "system_repositories", groupCode: "system_resource", route: "/system/repositories", oldTitle: "代码仓库", defaultTitle: "代码仓库"},
	{oldCode: "resource_servers", newCode: "system_servers", groupCode: "system_resource", route: "/system/servers", oldTitle: "服务器", defaultTitle: "服务器"},
	{oldCode: "resource_credentials", newCode: "system_credentials", groupCode: "system_resource", route: "/system/credentials", oldTitle: "凭证", defaultTitle: "凭证"},
	{oldCode: "resource_tokens", newCode: "system_tokens", groupCode: "system_resource", route: "/system/tokens", oldTitle: "访问令牌", defaultTitle: "访问令牌"},
	{oldCode: "ai_providers", newCode: "system_ai_providers", groupCode: "system_ai", route: "/system/ai-providers", oldTitle: "服务商", defaultTitle: "服务商"},
	{oldCode: "ai_agents", newCode: "cicd_agents", groupCode: "cicd_ai", route: "/cicd/agents", oldTitle: "智能体", defaultTitle: "智能体"},
	{oldCode: "ai_runs", newCode: "cicd_agent_runs", groupCode: "cicd_ai", route: "/cicd/agent-runs", oldTitle: "运行记录", defaultTitle: "运行记录"},
	{oldCode: "ai_skills", newCode: "cicd_skills", groupCode: "cicd_ai", route: "/cicd/skills", oldTitle: "技能", defaultTitle: "技能库"},
}

// harnessChatMenu keeps its full_code (handlers enforce harness_chat:*) but
// belongs to the global section now that the chat lives in the shell.
const (
	harnessChatMenuCode  = "harness_chat"
	harnessChatGroupCode = "overview"
	harnessChatMenuRoute = "/"
)

// upWorkspaceRefactor rebuilds the RBAC information architecture for the
// three-section console (global / project / cicd / system):
//   - menu_groups gains the workspace column and the builtin groups split into
//     the global section plus per-section second-level groups;
//   - builtin menus move to their new code / full_code / group / route, while
//     admin edits of title and icons are preserved;
//   - role_permissions rebinds the renamed prefixes to the new full_codes and
//     dedupes, keeping each role's original grant scope.
func upWorkspaceRefactor(ctx context.Context, db *gorm.DB, driver migration.Driver) error {
	_ = ctx
	_ = driver

	return db.Transaction(func(tx *gorm.DB) error {
		if err := ensureMenuGroupWorkspaceColumn(tx); err != nil {
			return err
		}
		if err := migrateMenuGroupWorkspaces(tx); err != nil {
			return err
		}
		if err := migrateMenuWorkspaces(tx); err != nil {
			return err
		}
		return migrateRolePermissionPrefixes(tx)
	})
}

type menuGroupWorkspaceModel struct {
	ID          uint      `gorm:"primaryKey"`
	Name        string    `gorm:"size:100;not null"`
	Code        string    `gorm:"size:100;uniqueIndex;not null"`
	Workspace   string    `gorm:"size:32;not null;default:system"`
	RoutePrefix string    `gorm:"size:200"`
	SortKey     int       `gorm:"not null;default:0"`
	Enabled     bool      `gorm:"not null;default:true"`
	CreatedAt   time.Time `gorm:""`
	UpdatedAt   time.Time `gorm:""`
}

func (menuGroupWorkspaceModel) TableName() string { return "menu_groups" }

// menuResourceWorkspaceModel only names the columns this migration rewrites.
type menuResourceWorkspaceModel struct {
	ID       uint   `gorm:"primaryKey"`
	Code     string `gorm:"size:100;not null"`
	FullCode string `gorm:"size:200;not null"`
	Title    string `gorm:"size:100"`
}

func (menuResourceWorkspaceModel) TableName() string { return "rbac_resources" }

func ensureMenuGroupWorkspaceColumn(tx *gorm.DB) error {
	model := &menuGroupWorkspaceModel{}
	if tx.Migrator().HasColumn(model, "Workspace") {
		return nil
	}
	if err := tx.Migrator().AddColumn(model, "Workspace"); err != nil {
		return fmt.Errorf("add menu_groups.workspace: %w", err)
	}
	return nil
}

func migrateMenuGroupWorkspaces(tx *gorm.DB) error {
	now := time.Now().UTC()
	legacyAIGroup := false
	for _, g := range workspaceGroupMigrations {
		var row menuGroupWorkspaceModel
		err := tx.Where("code = ?", g.oldCode).First(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue // fresh install or already migrated
		}
		if err != nil {
			return fmt.Errorf("find menu group %s: %w", g.oldCode, err)
		}
		if g.oldCode == "ai" {
			legacyAIGroup = true
		}
		updates := map[string]any{
			"workspace":    g.workspace,
			"route_prefix": g.routePrefix,
			"sort_key":     g.sortKey,
			"updated_at":   now,
		}
		// Renamed groups are re-purposed sections: take the new name. Groups
		// that keep their code only drop a name still matching the seed.
		if g.oldCode != g.newCode || row.Name == g.oldName {
			updates["name"] = g.newName
		}
		if g.oldCode != g.newCode {
			if err := renameMenuGroupCode(tx, g, now); err != nil {
				return err
			}
		}
		if err := tx.Model(&menuGroupWorkspaceModel{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
			return fmt.Errorf("update menu group %s: %w", g.oldCode, err)
		}
	}

	// The AI provider page splits into its own system group; fresh installs get
	// the same group from the seed instead.
	if legacyAIGroup {
		if err := ensureWorkspaceMenuGroup(tx, workspaceSystemAIGroupCode, workspaceSystemAIGroupName, workspaceSystem, workspaceSystemAIGroupSort, now); err != nil {
			return err
		}
	}
	return backfillCustomGroupWorkspace(tx)
}

// renameMenuGroupCode moves the legacy code to the new one; a group already
// squatting the target code keeps both rows (the legacy one just gets
// re-sectioned) so the unique index stays valid.
func renameMenuGroupCode(tx *gorm.DB, g groupMigration, now time.Time) error {
	var squatting int64
	if err := tx.Model(&menuGroupWorkspaceModel{}).Where("code = ?", g.newCode).Count(&squatting).Error; err != nil {
		return fmt.Errorf("check menu group %s: %w", g.newCode, err)
	}
	if squatting > 0 {
		return nil
	}
	if err := tx.Model(&menuGroupWorkspaceModel{}).Where("code = ?", g.oldCode).
		Updates(map[string]any{"code": g.newCode, "updated_at": now}).Error; err != nil {
		return fmt.Errorf("rename menu group %s: %w", g.oldCode, err)
	}
	return nil
}

func ensureWorkspaceMenuGroup(tx *gorm.DB, code, name, workspace string, sortKey int, now time.Time) error {
	var count int64
	if err := tx.Model(&menuGroupWorkspaceModel{}).Where("code = ?", code).Count(&count).Error; err != nil {
		return fmt.Errorf("check menu group %s: %w", code, err)
	}
	if count > 0 {
		return nil
	}
	group := menuGroupWorkspaceModel{
		Name: name, Code: code, Workspace: workspace, RoutePrefix: "/system",
		SortKey: sortKey, Enabled: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Create(&group).Error; err != nil {
		return fmt.Errorf("create menu group %s: %w", code, err)
	}
	return nil
}

// backfillCustomGroupWorkspace derives the section of admin-created groups from
// their route prefix; unrecognized custom groups fall back to the global
// section. Builtin groups keep the section assigned above.
func backfillCustomGroupWorkspace(tx *gorm.DB) error {
	builtin := []string{
		"overview", "project", "cicd_delivery", "cicd_ai", "system_ops", "system_resource",
		workspaceSystemAIGroupCode, "system",
		// legacy codes, still present when a target code was occupied
		"ai", "ops", "resource", "cicd",
	}
	prefixes := []struct{ prefix, workspace string }{
		{"/project", workspaceProject},
		{"/cicd", workspaceCicd},
		{"/ai", workspaceCicd},
		{"/system", workspaceSystem},
		{"/ops", workspaceSystem},
		{"/resource", workspaceSystem},
	}
	// The column default already filled 'system'; reset custom groups first so
	// the ordering below is deterministic instead of relying on the default.
	if err := tx.Model(&menuGroupWorkspaceModel{}).
		Where("code NOT IN ?", builtin).Update("workspace", workspaceGlobal).Error; err != nil {
		return fmt.Errorf("reset custom menu group workspace: %w", err)
	}
	for _, p := range prefixes {
		if err := tx.Model(&menuGroupWorkspaceModel{}).
			Where("code NOT IN ? AND route_prefix LIKE ?", builtin, p.prefix+"%").
			Update("workspace", p.workspace).Error; err != nil {
			return fmt.Errorf("backfill menu group workspace %s: %w", p.prefix, err)
		}
	}
	return nil
}

func migrateMenuWorkspaces(tx *gorm.DB) error {
	now := time.Now().UTC()
	for _, m := range workspaceMenuMigrations {
		if err := renameWorkspaceMenu(tx, m, now); err != nil {
			return err
		}
	}
	return moveMenuToWorkspaceGroup(tx, harnessChatMenuCode, harnessChatGroupCode, harnessChatMenuRoute, now)
}

func renameWorkspaceMenu(tx *gorm.DB, m menuMigration, now time.Time) error {
	var menu menuResourceWorkspaceModel
	err := tx.Where("full_code = ? AND type = ?", m.oldCode, "menu").First(&menu).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("find menu %s: %w", m.oldCode, err)
	}

	if err == nil {
		updates := map[string]any{
			"code":       m.newCode,
			"full_code":  m.newCode,
			"route":      m.route,
			"updated_at": now,
		}
		if menu.Title == m.oldTitle {
			updates["title"] = m.defaultTitle
		}
		var group menuGroupWorkspaceModel
		switch groupErr := tx.Where("code = ?", m.groupCode).First(&group).Error; {
		case groupErr == nil:
			updates["group_id"] = group.ID
		case !errors.Is(groupErr, gorm.ErrRecordNotFound):
			return fmt.Errorf("find menu group %s: %w", m.groupCode, groupErr)
		}
		if err := tx.Model(&menuResourceWorkspaceModel{}).Where("id = ?", menu.ID).Updates(updates).Error; err != nil {
			return fmt.Errorf("rename menu %s: %w", m.oldCode, err)
		}
	}

	// Feature children follow the menu prefix (menu:action / menu:card).
	return tx.Exec(
		"UPDATE rbac_resources SET full_code = REPLACE(full_code, ?, ?) WHERE full_code LIKE ?",
		m.oldCode+":", m.newCode+":", m.oldCode+":%",
	).Error
}

func moveMenuToWorkspaceGroup(tx *gorm.DB, menuCode, groupCode, route string, now time.Time) error {
	var group menuGroupWorkspaceModel
	if err := tx.Where("code = ?", groupCode).First(&group).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return fmt.Errorf("find menu group %s: %w", groupCode, err)
	}
	return tx.Model(&menuResourceWorkspaceModel{}).
		Where("full_code = ? AND type = ?", menuCode, "menu").
		Updates(map[string]any{"group_id": group.ID, "route": route, "updated_at": now}).Error
}

// migrateRolePermissionPrefixes rebinds roles to the renamed permissions and
// drops duplicate (role_id, permission) rows created by the rename.
func migrateRolePermissionPrefixes(tx *gorm.DB) error {
	if !tx.Migrator().HasTable("role_permissions") {
		return nil
	}
	for _, m := range workspaceMenuMigrations {
		if err := tx.Exec(
			"UPDATE role_permissions SET permission = REPLACE(permission, ?, ?) WHERE permission LIKE ?",
			m.oldCode+":", m.newCode+":", m.oldCode+":%",
		).Error; err != nil {
			return fmt.Errorf("rebind role permission %s: %w", m.oldCode, err)
		}
	}
	return dedupeRolePermissions(tx)
}

func dedupeRolePermissions(tx *gorm.DB) error {
	var ids []uint
	if err := tx.Raw(`
		SELECT rp.id FROM role_permissions rp
		WHERE EXISTS (
			SELECT 1 FROM role_permissions keep
			WHERE keep.role_id = rp.role_id AND keep.permission = rp.permission AND keep.id < rp.id
		)`).Scan(&ids).Error; err != nil {
		return fmt.Errorf("find duplicate role permissions: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Exec("DELETE FROM role_permissions WHERE id IN ?", ids).Error; err != nil {
		return fmt.Errorf("delete duplicate role permissions: %w", err)
	}
	return nil
}
