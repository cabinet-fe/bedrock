package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	authmodel "bedrock/internal/auth/model"
	authrepo "bedrock/internal/auth/repository"
	"bedrock/internal/platform/config"
	"bedrock/internal/platform/db"
	"bedrock/internal/platform/migration"
	_ "bedrock/internal/platform/migration/migrations"
	"bedrock/internal/platform/seed"
	projectmodel "bedrock/internal/project/model"
	projectrepo "bedrock/internal/project/repository"
	projectservice "bedrock/internal/project/service"
	rbacmodel "bedrock/internal/rbac/model"
	rbacrepo "bedrock/internal/rbac/repository"
	rbacservice "bedrock/internal/rbac/service"
	storagerepo "bedrock/internal/storage/repository"
	storageservice "bedrock/internal/storage/service"

	"gorm.io/gorm"
)

// setupIssueHandlerTest wires the issue routes with a real RBAC service so the
// permission + project ACL chain is exercised end to end.
func setupIssueHandlerTest(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gdb, err := db.Open(&config.DatabaseConfig{Driver: "sqlite", Path: t.TempDir() + "/issue-handler.sqlite"})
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
	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatal(err)
	}

	storage, err := storageservice.NewStorageService(
		storagerepo.NewStorageRepository(gdb), t.TempDir(), storageservice.Limits{},
	)
	if err != nil {
		t.Fatal(err)
	}
	projectRepo := projectrepo.NewProjectRepository(gdb)
	issueRepo := projectrepo.NewIssueRepository(gdb)
	roleRepo := rbacrepo.NewRoleRepository(gdb)
	permSvc := rbacservice.NewPermissionService(
		roleRepo, rbacrepo.NewResourceRepository(gdb), rbacrepo.NewMenuGroupRepository(gdb),
	)

	issueSvc := projectservice.NewIssueService(issueRepo, projectRepo, storage)
	iterationSvc := projectservice.NewIterationService(issueRepo, projectRepo)

	userRepo := authrepo.NewUserRepository(gdb)
	for uid := uint(1); uid <= 3; uid++ {
		if err := userRepo.Create(&authmodel.User{
			ID: uid, Username: "issue-user-" + strconv.FormatUint(uint64(uid), 10),
			DisplayName: "Issue User", PasswordHash: "hashed", IsActive: true,
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Users 1 and 2 hold the work-item permissions; user 3 is a project
	// outsider with the same global grants (fails the project ACL).
	readerRole := &rbacmodel.Role{Name: "IssueReader", Code: "issue_reader", DataScope: rbacmodel.DataScopeSelf}
	if err := roleRepo.Create(readerRole); err != nil {
		t.Fatal(err)
	}
	if err := roleRepo.ReplacePermissions(readerRole.ID, []string{
		"project_projects:view", "project_projects:create", "project_projects:update",
		"project_bugs:view", "project_bugs:create", "project_bugs:update",
		"project_requirements:view", "project_requirements:create", "project_requirements:update",
	}); err != nil {
		t.Fatal(err)
	}
	for uid := uint(1); uid <= 3; uid++ {
		if err := roleRepo.ReplaceUserRoles(uid, []uint{readerRole.ID}); err != nil {
			t.Fatal(err)
		}
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	authMW := func(c *gin.Context) {
		uidStr := c.GetHeader("X-User-ID")
		if uidStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
			return
		}
		uid, _ := strconv.ParseUint(uidStr, 10, 64)
		c.Set("user_id", uint(uid))
		c.Set("is_super_admin", c.GetHeader("X-Super-Admin") == "true")
		c.Set("is_pat", false)
		c.Next()
	}
	api := r.Group("/api/v1")
	NewIssueHandler(issueSvc, iterationSvc, permSvc).RegisterRoutes(api, authMW)
	return r, gdb
}

func issueGet(t *testing.T, r *gin.Engine, issueID, userID uint) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/issues/"+strconv.FormatUint(uint64(issueID), 10), nil)
	req.Header.Set("X-User-ID", strconv.FormatUint(uint64(userID), 10))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func createIssueProject(t *testing.T, gdb *gorm.DB) (projectID, issueID uint) {
	t.Helper()
	projectSvc := projectservice.NewProjectService(projectrepo.NewProjectRepository(gdb), nil)
	owner := projectservice.NewAccessContext(1, false, []string{
		"project_projects:view", "project_projects:create", "project_projects:update",
		"project_bugs:view", "project_bugs:create", "project_bugs:update",
	})
	project, err := projectSvc.CreateProject(owner, projectservice.CreateProjectInput{Name: "通知跳转", Slug: "notify-jump"})
	if err != nil {
		t.Fatal(err)
	}
	issue := &projectmodel.ProjectIssue{
		ProjectID: project.ID, Type: "bug", Title: "通知跳转缺陷", Status: "open",
		CreatedBy: 1, UpdatedBy: 1,
	}
	if err := projectrepo.NewIssueRepository(gdb).Create(issue); err != nil {
		t.Fatal(err)
	}
	return project.ID, issue.ID
}

func TestGetIssueByID_Allowed(t *testing.T) {
	r, gdb := setupIssueHandlerTest(t)
	projectID, issueID := createIssueProject(t, gdb)

	w := issueGet(t, r, issueID, 1)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Code int `json:"code"`
		Data struct {
			ID        uint   `json:"id"`
			ProjectID uint   `json:"project_id"`
			Type      string `json:"type"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Data.ID != issueID || resp.Data.ProjectID != projectID || resp.Data.Type != "bug" {
		t.Fatalf("unexpected issue payload: %s", w.Body.String())
	}
}

func TestGetIssueByID_Forbidden(t *testing.T) {
	r, gdb := setupIssueHandlerTest(t)
	_, issueID := createIssueProject(t, gdb)

	// User 3 has the global work-item permission but is not part of the
	// project, so the project ACL must reject the read.
	if w := issueGet(t, r, issueID, 3); w.Code != http.StatusForbidden {
		t.Fatalf("outsider status = %d, want 403 body=%s", w.Code, w.Body.String())
	}

	// A user without any work-item permission is rejected by the type domain.
	gdb.Exec("DELETE FROM role_permissions WHERE role_id = (SELECT id FROM roles WHERE code = 'issue_reader')")
	if w := issueGet(t, r, issueID, 1); w.Code != http.StatusForbidden {
		t.Fatalf("permission-less status = %d, want 403 body=%s", w.Code, w.Body.String())
	}
}

func TestGetIssueByID_NotFound(t *testing.T) {
	r, _ := setupIssueHandlerTest(t)

	if w := issueGet(t, r, 999999, 1); w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 body=%s", w.Code, w.Body.String())
	}
}
