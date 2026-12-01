package service

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"testing"

	authmodel "bedrock/internal/auth/model"
	authrepo "bedrock/internal/auth/repository"
	"bedrock/internal/pkg"
	"bedrock/internal/platform/config"
	"bedrock/internal/platform/db"
	"bedrock/internal/platform/migration"
	_ "bedrock/internal/platform/migration/migrations"
	"bedrock/internal/platform/seed"
	projectmodel "bedrock/internal/project/model"
	projectrepo "bedrock/internal/project/repository"
	rbacmodel "bedrock/internal/rbac/model"
	rbacrepo "bedrock/internal/rbac/repository"
	rbacservice "bedrock/internal/rbac/service"
	storagemodel "bedrock/internal/storage/model"
	storagerepo "bedrock/internal/storage/repository"
	storageservice "bedrock/internal/storage/service"

	"gorm.io/gorm"
)

func TestProjectACLListAndGlobalBypass(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1,
		"project_projects:create", "project_projects:view", "project_projects:update",
		"project_requirements:create", "project_requirements:view", "project_requirements:update",
		"project_docs:create", "project_docs:view", "project_docs:update",
	)
	project := createProject(t, svc, owner, "alpha")
	if _, err := svc.AddMember(owner, project.ID, MemberInput{UserID: 2, Role: projectmodel.ProjectRoleReadonly}); err != nil {
		t.Fatal(err)
	}

	member := actor(2, "project_projects:view")
	items, total, err := svc.ListProjects(member, ProjectListFilter{ListQuery: pkg.ListQuery{Page: 1, PageSize: 20}})
	if err != nil || total != 1 || len(items) != 1 || items[0].ID != project.ID {
		t.Fatalf("joined list = %#v total=%d err=%v", items, total, err)
	}

	// Non-members are invisible with data_scope=self
	nonMember := actor(3, "project_projects:view")
	items, total, err = svc.ListProjects(nonMember, ProjectListFilter{ListQuery: pkg.ListQuery{Page: 1, PageSize: 20}})
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("non-member list = %#v total=%d err=%v", items, total, err)
	}

	manager := actor(4, "project_projects:update", "project_projects:manage_all")
	if _, err := svc.AddMember(manager, project.ID, MemberInput{UserID: 5, Role: projectmodel.ProjectRoleMember}); err != nil {
		t.Fatalf("manage_all must manage without joining: %v", err)
	}
	ordinary := actor(6, "project_projects:update")
	if _, err := svc.AddMember(ordinary, project.ID, MemberInput{UserID: 7, Role: projectmodel.ProjectRoleMember}); !IsForbidden(err) {
		t.Fatalf("ordinary update must not bypass membership, got %v", err)
	}
}

func TestProjectNonMemberCannotReadOrWrite(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1, "project_projects:create", "project_projects:view", "project_projects:update")
	project := createProject(t, svc, owner, "private-for-non-member")

	viewer := actor(9, "project_projects:view", "project_projects:update", "project_projects:delete",
		"project_requirements:view", "project_requirements:create")
	items, total, err := svc.ListProjects(viewer, ProjectListFilter{ListQuery: pkg.ListQuery{Page: 1, PageSize: 20}})
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("non-member list = %#v total=%d err=%v", items, total, err)
	}

	if _, err := svc.GetProject(viewer, project.ID); !IsForbidden(err) {
		t.Fatalf("non-member get = %v, want forbidden", err)
	}
	if _, err := svc.ListMembers(viewer, project.ID); !IsForbidden(err) {
		t.Fatalf("non-member list members = %v, want forbidden", err)
	}
	if _, err := svc.UpdateProject(viewer, project.ID, UpdateProjectInput{}); !IsForbidden(err) {
		t.Fatalf("non-member update = %v, want forbidden", err)
	}
	if _, err := svc.ArchiveProject(viewer, project.ID); !IsForbidden(err) {
		t.Fatalf("non-member archive = %v, want forbidden", err)
	}
	if err := svc.DeleteProject(viewer, project.ID); !IsForbidden(err) {
		t.Fatalf("non-member delete = %v, want forbidden", err)
	}
	if _, err := svc.AddMember(viewer, project.ID, MemberInput{UserID: 10, Role: projectmodel.ProjectRoleMember}); !IsForbidden(err) {
		t.Fatalf("non-member add member = %v, want forbidden", err)
	}
	if _, err := svc.CreateRequirement(viewer, project.ID, RequirementInput{Title: "blocked"}); !IsForbidden(err) {
		t.Fatalf("non-member create requirement = %v, want forbidden", err)
	}
}

func TestProjectListCapabilitiesReflectProjectACL(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1, "project_projects:create", "project_projects:update", "project_projects:delete")
	project := createProject(t, svc, owner, "capabilities")

	viewAll := actorWithScope(2, rbacmodel.DataScopeAll,
		"project_projects:view",
		"project_projects:view_all",
		"project_projects:update",
		"project_projects:delete",
	)
	items, _, err := svc.ListProjects(viewAll, ProjectListFilter{ListQuery: pkg.ListQuery{Page: 1, PageSize: 20}})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("view_all items = %#v", items)
	}
	if items[0].MyRole != "" {
		t.Fatalf("view_all user must not gain a project role: %#v", items[0])
	}
	if items[0].Permissions.Update || items[0].Permissions.Archive || items[0].Permissions.Delete {
		t.Fatalf("view_all without manage_all must not expose project mutations: %#v", items[0].Permissions)
	}
	if _, err := svc.UpdateProject(viewAll, project.ID, UpdateProjectInput{}); !IsForbidden(err) {
		t.Fatalf("view_all update must not bypass membership, got %v", err)
	}

	manager := actor(3,
		"project_projects:view",
		"project_projects:update",
		"project_projects:delete",
		"project_projects:manage_all",
	)
	items, _, err = svc.ListProjects(manager, ProjectListFilter{ListQuery: pkg.ListQuery{Page: 1, PageSize: 20}})
	if err != nil {
		t.Fatal(err)
	}
	if !items[0].Permissions.Update || !items[0].Permissions.Archive || !items[0].Permissions.Delete {
		t.Fatalf("manage_all must expose project mutations: %#v", items[0].Permissions)
	}
}

func TestRequirementStatusMetadataAllowsMemberWithoutDictionaryPermission(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1, "project_projects:create", "project_projects:update")
	project := createProject(t, svc, owner, "requirement-statuses")
	if _, err := svc.AddMember(owner, project.ID, MemberInput{UserID: 2, Role: projectmodel.ProjectRoleReadonly}); err != nil {
		t.Fatal(err)
	}

	member := actor(2, "project_requirements:view")
	statuses, err := svc.ListRequirementStatuses(member)
	if err != nil {
		t.Fatalf("member without system_dictionaries:view must read requirement statuses: %v", err)
	}
	values := make([]string, len(statuses))
	for index, status := range statuses {
		values[index] = status.Value
	}
	want := []string{"backlog", "todo", "doing", "done", "cancelled"}
	if !slices.Equal(values, want) {
		t.Fatalf("requirement status values = %v, want %v", values, want)
	}

	// D2: non-members with project_requirements:view can also read status metadata
	statuses, err = svc.ListRequirementStatuses(actor(3, "project_requirements:view"))
	if err != nil {
		t.Fatalf("non-member requirement reader must read metadata: %v", err)
	}
	if len(statuses) != len(want) {
		t.Fatalf("non-member status count = %d, want %d", len(statuses), len(want))
	}
	if _, err := svc.ListRequirementStatuses(actor(4)); !IsForbidden(err) {
		t.Fatalf("missing permission must be forbidden, got %v", err)
	}
}

func TestProjectACLUsesResolvedRolePermissions(t *testing.T) {
	svc, gdb := newProjectServiceWithDB(t)
	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatal(err)
	}

	users := authrepo.NewUserRepository(gdb)
	roles := rbacrepo.NewRoleRepository(gdb)
	resources := rbacrepo.NewResourceRepository(gdb)
	groups := rbacrepo.NewMenuGroupRepository(gdb)
	permissions := rbacservice.NewPermissionService(roles, resources, groups)
	roleService := rbacservice.NewRoleService(roles, resources)

	user := &authmodel.User{Username: "project_scope", PasswordHash: "hash", IsActive: true}
	if err := users.Create(user); err != nil {
		t.Fatal(err)
	}
	role, err := roleService.Create("项目范围管理员", "project_scope_admin", "", "",
		[]string{"project_projects:view", "project_projects:view_all", "project_projects:manage_all", "project_projects:update"})
	if err != nil {
		t.Fatal(err)
	}
	if err := roleService.SetUserRoles(user.ID, []uint{role.ID}); err != nil {
		t.Fatal(err)
	}

	owner := actor(99, "project_projects:create", "project_projects:update")
	project := createProject(t, svc, owner, "resolved-permissions")
	resolved, err := permissions.ResolvePermissions(user.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	actorFromRole := NewAccessContext(user.ID, false, resolved)
	items, total, err := svc.ListProjects(actorFromRole, ProjectListFilter{ListQuery: pkg.ListQuery{Page: 1, PageSize: 20}})
	if err != nil || total != 1 || len(items) != 1 || items[0].ID != project.ID {
		t.Fatalf("view_all via resolved role = %#v total=%d err=%v", items, total, err)
	}
	if _, err := svc.AddMember(actorFromRole, project.ID, MemberInput{UserID: 100, Role: projectmodel.ProjectRoleMember}); err != nil {
		t.Fatalf("manage_all via resolved role must manage without joining: %v", err)
	}
}

func TestProjectRoleCapabilities(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1, "project_projects:create", "project_projects:update", "project_requirements:create")
	project := createProject(t, svc, owner, "roles")
	if _, err := svc.AddMember(owner, project.ID, MemberInput{UserID: 2, Role: projectmodel.ProjectRoleReadonly}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddMember(owner, project.ID, MemberInput{UserID: 3, Role: projectmodel.ProjectRoleMember}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddMember(owner, project.ID, MemberInput{UserID: 4, Role: projectmodel.ProjectRoleAdmin}); err != nil {
		t.Fatal(err)
	}

	readonly := actor(2, "project_requirements:create")
	if _, err := svc.CreateRequirement(readonly, project.ID, RequirementInput{Title: "blocked"}); !IsForbidden(err) {
		t.Fatalf("readonly create = %v, want forbidden", err)
	}
	member := actor(3, "project_requirements:create")
	if _, err := svc.CreateRequirement(member, project.ID, RequirementInput{Title: "allowed"}); err != nil {
		t.Fatalf("member create: %v", err)
	}
	admin := actor(4, "project_projects:update")
	if _, err := svc.AddMember(admin, project.ID, MemberInput{UserID: 5, Role: projectmodel.ProjectRoleMember}); err != nil {
		t.Fatalf("admin member management: %v", err)
	}
}

func TestOwnerTransferIsOwnerOrManageAllOnly(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1, "project_projects:create", "project_projects:update")
	project := createProject(t, svc, owner, "owner-transfer")
	if _, err := svc.AddMember(owner, project.ID, MemberInput{UserID: 2, Role: projectmodel.ProjectRoleAdmin}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddMember(owner, project.ID, MemberInput{UserID: 3, Role: projectmodel.ProjectRoleMember}); err != nil {
		t.Fatal(err)
	}
	admin := actor(2, "project_projects:update")
	if _, err := svc.TransferOwner(admin, project.ID, 3); !IsForbidden(err) {
		t.Fatalf("admin owner transfer = %v, want forbidden", err)
	}
	updated, err := svc.TransferOwner(owner, project.ID, 3)
	if err != nil || updated.OwnerID != 3 {
		t.Fatalf("owner transfer = %#v, err=%v", updated, err)
	}
}

func TestDocumentContentUpsertAndImport(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1,
		"project_projects:create", "project_projects:update",
		"project_docs:create", "project_docs:view", "project_docs:update",
	)
	project := createProject(t, svc, owner, "docs")
	content := "hello"
	node, err := svc.CreateDocNode(owner, project.ID, DocNodeInput{
		Kind: projectmodel.DocNodeDocument, Name: "doc.md", Content: &content,
	})
	if err != nil {
		t.Fatal(err)
	}
	if node.Content != "hello" {
		t.Fatalf("created content: %#v", node)
	}

	payload := makeZIP(t, map[string]string{"doc.md": "imported"})
	if _, err := svc.ImportZIP(owner, project.ID, nil, "docs.zip", "application/zip", bytes.NewReader(payload), int64(len(payload))); err != nil {
		t.Fatal(err)
	}
	updated, err := svc.GetDocNode(owner, node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Content != "imported" {
		t.Fatalf("import must overwrite content: %#v", updated)
	}
}

func TestUpsertAndPullDocByPath(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1,
		"project_projects:create",
		"project_docs:create", "project_docs:view", "project_docs:update",
	)
	project := createProject(t, svc, owner, "docs-path")

	if _, _, err := svc.UpsertDocByPath(owner, project.ID, "../escape", "UserController", "# bad"); err == nil {
		t.Fatal("path traversal must be rejected")
	}
	if _, _, err := svc.UpsertDocByPath(owner, project.ID, "/abs", "UserController", "# bad"); err == nil {
		t.Fatal("absolute api_dir must be rejected")
	}

	created, isNew, err := svc.UpsertDocByPath(owner, project.ID, "ic-common-resource/controllers", "UserController", "# v1")
	if err != nil || !isNew {
		t.Fatalf("create upsert = %#v new=%v err=%v", created, isNew, err)
	}
	if created.Name != "UserController.md" || created.Content != "# v1" {
		t.Fatalf("created: %#v", created)
	}
	tree, err := svc.ListDocTree(owner, project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree) != 1 || tree[0].Name != "ic-common-resource" || len(tree[0].Children) != 1 {
		t.Fatalf("dirs must be auto-created: %#v", tree)
	}
	controllers := tree[0].Children[0]
	if controllers.Name != "controllers" || len(controllers.Children) != 1 {
		t.Fatalf("controllers dir: %#v", controllers)
	}
	if controllers.Children[0].Content != "" {
		t.Fatalf("tree must omit content, got %q", controllers.Children[0].Content)
	}
	got, err := svc.GetDocNode(owner, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "# v1" {
		t.Fatalf("detail must include content: %#v", got)
	}

	updated, isNew, err := svc.UpsertDocByPath(owner, project.ID, "ic-common-resource/controllers", "UserController.md", "# v2")
	if err != nil || isNew || updated.ID != created.ID {
		t.Fatalf("update upsert = %#v new=%v err=%v", updated, isNew, err)
	}
	if updated.Content != "# v2" {
		t.Fatalf("upsert must overwrite content: %#v", updated)
	}

	if _, err := svc.GetDocByPath(owner, project.ID, "missing/dir", "UserController"); !IsNotFound(err) {
		t.Fatalf("missing path = %v", err)
	}
	pulled, err := svc.GetDocByPath(owner, project.ID, "ic-common-resource/controllers", "UserController")
	if err != nil {
		t.Fatal(err)
	}
	if pulled.Content != "# v2" || pulled.ID != created.ID {
		t.Fatalf("pull-path: %#v", pulled)
	}

	// Conflict: dir name occupied by a document.
	blocker, err := svc.CreateDocNode(owner, project.ID, DocNodeInput{
		Kind: projectmodel.DocNodeDocument, Name: "blocked-dir",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = blocker
	if _, _, err := svc.UpsertDocByPath(owner, project.ID, "blocked-dir/nested", "x", "#"); err == nil {
		t.Fatal("path conflict with document must fail")
	}
}

func TestExportDocs(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1,
		"project_projects:create",
		"project_docs:create", "project_docs:view",
	)
	project := createProject(t, svc, owner, "docs-export")

	seeds := []struct {
		dir, name, content string
	}{
		{"openapi/controllers", "User", "# User"},
		{"openapi/controllers", "Order", "# Order"},
		{"guides", "intro", "# Intro"},
		{"", "root-note", "# Root"},
	}
	for _, seed := range seeds {
		if _, _, err := svc.UpsertDocByPath(owner, project.ID, seed.dir, seed.name, seed.content); err != nil {
			t.Fatalf("seed %s/%s: %v", seed.dir, seed.name, err)
		}
	}

	if _, err := svc.ExportDocs(owner, project.ID, ".."); err == nil {
		t.Fatal("path traversal must be rejected")
	}

	all, err := svc.ExportDocs(owner, project.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	wantAll := []DocExportItem{
		{Path: "guides/intro.md", Content: "# Intro"},
		{Path: "openapi/controllers/Order.md", Content: "# Order"},
		{Path: "openapi/controllers/User.md", Content: "# User"},
		{Path: "root-note.md", Content: "# Root"},
	}
	if len(all) != len(wantAll) {
		t.Fatalf("full export len=%d want %d: %#v", len(all), len(wantAll), all)
	}
	for i, item := range all {
		if item.Path != wantAll[i].Path || item.Content != wantAll[i].Content {
			t.Fatalf("full export[%d]=%#v want %#v", i, item, wantAll[i])
		}
	}

	subtree, err := svc.ExportDocs(owner, project.ID, "openapi")
	if err != nil {
		t.Fatal(err)
	}
	wantSubtree := []DocExportItem{
		{Path: "controllers/Order.md", Content: "# Order"},
		{Path: "controllers/User.md", Content: "# User"},
	}
	if len(subtree) != len(wantSubtree) {
		t.Fatalf("subtree export len=%d want %d: %#v", len(subtree), len(wantSubtree), subtree)
	}
	for i, item := range subtree {
		if item.Path != wantSubtree[i].Path || item.Content != wantSubtree[i].Content {
			t.Fatalf("subtree[%d]=%#v want %#v", i, item, wantSubtree[i])
		}
	}

	empty, err := svc.ExportDocs(owner, project.ID, "missing/dir")
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("missing api_dir must be empty, got %#v", empty)
	}
}

func TestMarkdownUploadWritesContent(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1, "project_projects:create", "project_docs:create")
	project := createProject(t, svc, owner, "markdown-content")

	node, err := svc.UploadMarkdown(
		owner,
		project.ID,
		nil,
		"guide.md",
		"text/markdown",
		bytes.NewReader([]byte("# Guide")),
		int64(len("# Guide")),
	)
	if err != nil {
		t.Fatal(err)
	}
	if node.Content != "# Guide" {
		t.Fatalf("Markdown upload must write content: %#v", node)
	}
}

func TestUploadLimitsAndZIPSafety(t *testing.T) {
	svc := newProjectService(t)
	if _, err := svc.storage.Put(storagemodel.KindAttachment, "text/plain", bytes.NewReader([]byte("x")),
		storageservice.DefaultAttachmentMaxBytes+1, 1); !errors.Is(err, storageservice.ErrTooLarge) {
		t.Fatalf("attachment oversize = %v", err)
	}

	owner := actor(1, "project_projects:create", "project_docs:create")
	project := createProject(t, svc, owner, "zip")
	payload := makeZIP(t, map[string]string{"../outside.md": "escape"})
	if _, err := svc.ImportZIP(owner, project.ID, nil, "unsafe.zip", "application/zip", bytes.NewReader(payload), int64(len(payload))); err == nil {
		t.Fatal("ZIP traversal must be rejected")
	}

	bomb := makeZIPBomb(t)
	if _, err := svc.ImportZIP(owner, project.ID, nil, "bomb.zip", "application/zip", bytes.NewReader(bomb), int64(len(bomb))); err == nil {
		t.Fatal("ZIP with an excessive compression ratio must be rejected")
	}
}

func newProjectService(t *testing.T) *ProjectService {
	svc, _ := newProjectServiceWithDB(t)
	return svc
}

func newProjectServiceWithDB(t *testing.T) (*ProjectService, *gorm.DB) {
	t.Helper()
	gdb, err := db.Open(&config.DatabaseConfig{Driver: "sqlite", Path: t.TempDir() + "/bedrock.sqlite"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		sqlDB, _ := gdb.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	})
	if err := migration.Up(context.Background(), gdb, migration.Driver("sqlite")); err != nil {
		t.Fatal(err)
	}
	storage, err := storageservice.NewStorageService(
		storagerepo.NewStorageRepository(gdb),
		t.TempDir(),
		storageservice.Limits{},
	)
	if err != nil {
		t.Fatal(err)
	}
	return NewProjectService(projectrepo.NewProjectRepository(gdb), storage), gdb
}

func createProject(t *testing.T, svc *ProjectService, actor AccessContext, slug string) *projectmodel.ProductProject {
	t.Helper()
	project, err := svc.CreateProject(actor, CreateProjectInput{Name: slug, Slug: slug})
	if err != nil {
		t.Fatal(err)
	}
	return project
}

func actor(userID uint, permissions ...string) AccessContext {
	return NewAccessContext(userID, false, permissions)
}

func actorWithScope(userID uint, dataScope string, permissions ...string) AccessContext {
	return NewAccessContextWithDataScope(userID, false, permissions, dataScope)
}

func makeZIP(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, content := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeZIPBomb(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	entry, err := writer.Create("bomb.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(bytes.Repeat([]byte("A"), 128*1024)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProjectIsPublicNoLongerGatesRead(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1, "project_projects:create", "project_projects:view", "project_projects:update")
	project := createProject(t, svc, owner, "still-private")

	viewer := actor(9, "project_projects:view", "project_projects:update")
	items, total, err := svc.ListProjects(viewer, ProjectListFilter{ListQuery: pkg.ListQuery{Page: 1, PageSize: 20}})
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("non-member list private = %#v total=%d err=%v", items, total, err)
	}
	if _, err := svc.GetProject(viewer, project.ID); !IsForbidden(err) {
		t.Fatalf("non-member get private = %v, want forbidden", err)
	}
	if _, err := svc.UpdateProject(viewer, project.ID, UpdateProjectInput{}); !IsForbidden(err) {
		t.Fatalf("is_public=false must not grant write, got %v", err)
	}

	pub := true
	if _, err := svc.UpdateProject(owner, project.ID, UpdateProjectInput{IsPublic: &pub}); err != nil {
		t.Fatalf("mark public: %v", err)
	}
	if _, err := svc.UpdateProject(viewer, project.ID, UpdateProjectInput{}); !IsForbidden(err) {
		t.Fatalf("is_public=true must not grant write, got %v", err)
	}
}

func TestExportDocsZIPAndRoundTrip(t *testing.T) {
	svc := newProjectService(t)
	owner := actor(1,
		"project_projects:create",
		"project_docs:create", "project_docs:view",
		"project_dev_docs:create", "project_dev_docs:view",
	)
	project := createProject(t, svc, owner, "zip-export")

	// Empty project returns a valid empty ZIP with deterministic filename.
	emptyZIP, emptyName, err := svc.ExportDocsZIP(owner, project.ID)
	if err != nil {
		t.Fatalf("empty export = %v", err)
	}
	if emptyName != "zip-export-docs.zip" {
		t.Fatalf("empty filename = %q, want zip-export-docs.zip", emptyName)
	}
	zr, err := zip.NewReader(bytes.NewReader(emptyZIP), int64(len(emptyZIP)))
	if err != nil || len(zr.File) != 0 {
		t.Fatalf("empty zip files=%d err=%v", len(zr.File), err)
	}

	// Non-member forbidden, missing project 404 (even for superadmin).
	nonMember := actor(9, "project_docs:view")
	if _, _, err := svc.ExportDocsZIP(nonMember, project.ID); !IsForbidden(err) {
		t.Fatalf("non-member export = %v, want forbidden", err)
	}
	superAdmin := NewAccessContext(1, true, nil)
	if _, _, err := svc.ExportDocsZIP(superAdmin, 999999); !IsNotFound(err) {
		t.Fatalf("missing project export = %v, want not found", err)
	}

	// Build API docs: nested directory, root doc without .md suffix, duplicate sibling names, empty dir.
	dirAPI, err := svc.CreateDocNode(owner, project.ID, DocNodeInput{Kind: "dir", Name: "api"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateDocNode(owner, project.ID, DocNodeInput{Kind: "dir", Name: "empty-dir"}); err != nil {
		t.Fatal(err)
	}
	nestedContent := "# Users API"
	if _, err := svc.CreateDocNode(owner, project.ID, DocNodeInput{
		ParentID: &dirAPI.ID, Kind: "doc", Name: "users.md", Content: &nestedContent,
	}); err != nil {
		t.Fatal(err)
	}
	rootNoExtContent := "# Overview"
	if _, err := svc.CreateDocNode(owner, project.ID, DocNodeInput{
		Kind: "doc", Name: "readme", Content: &rootNoExtContent,
	}); err != nil {
		t.Fatal(err)
	}
	dup1 := "# First"
	dup2 := "# Second"
	if _, err := svc.CreateDocNode(owner, project.ID, DocNodeInput{
		ParentID: &dirAPI.ID, Kind: "doc", Name: "dup.md", Content: &dup1,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateDocNode(owner, project.ID, DocNodeInput{
		ParentID: &dirAPI.ID, Kind: "doc", Name: "dup", Content: &dup2,
	}); err != nil {
		t.Fatal(err)
	}

	data, filename, err := svc.ExportDocsZIP(owner, project.ID)
	if err != nil {
		t.Fatalf("export docs zip = %v", err)
	}
	if filename != "zip-export-docs.zip" {
		t.Fatalf("filename = %q, want zip-export-docs.zip", filename)
	}

	gotEntries := readZIPMap(t, data)
	wantEntries := map[string]string{
		"api/dup-2.md": dup2,
		"api/dup.md":   dup1,
		"api/users.md": nestedContent,
		"empty-dir/":   "",
		"readme.md":    rootNoExtContent,
	}
	if len(gotEntries) != len(wantEntries) {
		t.Fatalf("entries=%#v, want=%#v", gotEntries, wantEntries)
	}
	for k, want := range wantEntries {
		if got, ok := gotEntries[k]; !ok || got != want {
			t.Fatalf("entry %q = %q (ok=%v), want %q", k, got, ok, want)
		}
	}

	// Round-trip: exported ZIP can be imported cleanly into another project.
	target := createProject(t, svc, owner, "zip-roundtrip")
	imported, err := svc.ImportZIP(owner, target.ID, nil, filename, "application/zip", bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("round-trip import = %v", err)
	}
	if len(imported) != 4 {
		t.Fatalf("round-trip imported = %d, want 4", len(imported))
	}

	// Dev docs export-zip.
	devDir, err := svc.CreateDevDocNode(owner, project.ID, DevDocNodeInput{Kind: "dir", Name: "arch"})
	if err != nil {
		t.Fatal(err)
	}
	devContent := "# Design"
	if _, err := svc.CreateDevDocNode(owner, project.ID, DevDocNodeInput{
		ParentID: &devDir.ID, Kind: "doc", Name: "design", Content: &devContent,
	}); err != nil {
		t.Fatal(err)
	}
	devData, devFilename, err := svc.ExportDevDocsZIP(owner, project.ID)
	if err != nil {
		t.Fatalf("export dev docs zip = %v", err)
	}
	if devFilename != "zip-export-dev-docs.zip" {
		t.Fatalf("dev filename = %q, want zip-export-dev-docs.zip", devFilename)
	}
	devEntries := readZIPMap(t, devData)
	if devEntries["arch/design.md"] != devContent || len(devEntries) != 1 {
		t.Fatalf("dev zip entries = %#v", devEntries)
	}
}

func readZIPMap(t *testing.T, data []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("invalid zip: %v", err)
	}
	out := make(map[string]string, len(zr.File))
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			out[f.Name] = ""
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = string(raw)
	}
	return out
}
