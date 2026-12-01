package handler

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	aimodel "bedrock/internal/ai/model"
	airepository "bedrock/internal/ai/repository"
	aiservice "bedrock/internal/ai/service"
	authmodel "bedrock/internal/auth/model"
	authrepo "bedrock/internal/auth/repository"
	"bedrock/internal/harness/harnesstest"
	harnessservice "bedrock/internal/harness/service"
	"bedrock/internal/platform/config"
	"bedrock/internal/platform/db"
	"bedrock/internal/platform/migration"
	_ "bedrock/internal/platform/migration/migrations"
	"bedrock/internal/platform/seed"
	projectrepo "bedrock/internal/project/repository"
	projectservice "bedrock/internal/project/service"
	rbacrepo "bedrock/internal/rbac/repository"
	rbacservice "bedrock/internal/rbac/service"
	storagerepo "bedrock/internal/storage/repository"
	storageservice "bedrock/internal/storage/service"
)

func TestPushAndPullPathPATScope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, service := newProjectHandlerForTest(t)
	owner := projectservice.NewAccessContext(1, true, nil)
	project, err := service.CreateProject(owner, projectservice.CreateProjectInput{Name: "PAT Docs", Slug: "pat-docs"})
	if err != nil {
		t.Fatal(err)
	}
	projectID := strconv.FormatUint(uint64(project.ID), 10)

	pushBody := `{"api_dir":"a/b","api_doc_name":"Doc","api_doc":"# hi"}`
	if got := docsPathRequest(t, handler, http.MethodPost, "/docs/push", projectID, pushBody, true, nil); got != http.StatusForbidden {
		t.Fatalf("PAT without docs:write = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodPost, "/docs/push", projectID, pushBody, true, []string{"skills:read"}); got != http.StatusForbidden {
		t.Fatalf("PAT wrong scope = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodPost, "/docs/push", projectID, pushBody, true, []string{"docs:write"}); got != http.StatusCreated {
		t.Fatalf("PAT docs:write push = %d, want 201", got)
	}
	if got := docsPathRequest(t, handler, http.MethodPost, "/docs/push", projectID, pushBody, true, []string{"docs:write"}); got != http.StatusOK {
		t.Fatalf("PAT docs:write upsert = %d, want 200", got)
	}

	if got := docsPathRequest(t, handler, http.MethodGet, "/docs/pull?api_dir=a/b&api_doc_name=Doc", projectID, "", true, []string{"docs:write"}); got != http.StatusForbidden {
		t.Fatalf("PAT without docs:read = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodGet, "/docs/pull?api_dir=a/b&api_doc_name=Doc", projectID, "", true, []string{"docs:read"}); got != http.StatusOK {
		t.Fatalf("PAT docs:read pull = %d, want 200", got)
	}

	if got := docsPathRequest(t, handler, http.MethodGet, "/docs/export", projectID, "", true, []string{"docs:write"}); got != http.StatusForbidden {
		t.Fatalf("PAT without docs:read export = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodGet, "/docs/export", projectID, "", true, []string{"docs:read"}); got != http.StatusOK {
		t.Fatalf("PAT docs:read export = %d, want 200", got)
	}
}

func TestPushDocByPathAcceptsSlug(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, service := newProjectHandlerForTest(t)
	owner := projectservice.NewAccessContext(1, true, nil)
	project, err := service.CreateProject(owner, projectservice.CreateProjectInput{Name: "Slug Docs", Slug: "slug-docs"})
	if err != nil {
		t.Fatal(err)
	}

	pushBody := `{"api_dir":"svc","api_doc_name":"api","api_doc":"# slug push"}`
	if got := docsPathRequest(t, handler, http.MethodPost, "/docs/push", project.Slug, pushBody, true, []string{"docs:write"}); got != http.StatusCreated {
		t.Fatalf("slug push = %d, want 201", got)
	}
	if got := docsPathRequest(t, handler, http.MethodPost, "/docs/push", "missing-slug", pushBody, true, []string{"docs:write"}); got != http.StatusNotFound {
		t.Fatalf("missing slug = %d, want 404", got)
	}
}

func TestExportDocsPATScopeAndSlug(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, service := newProjectHandlerForTest(t)
	owner := projectservice.NewAccessContext(1, true, nil)
	project, err := service.CreateProject(owner, projectservice.CreateProjectInput{Name: "Export Docs", Slug: "export-docs"})
	if err != nil {
		t.Fatal(err)
	}
	pushBody := `{"api_dir":"openapi/controllers","api_doc_name":"User","api_doc":"# User"}`
	if got := docsPathRequest(t, handler, http.MethodPost, "/docs/push", project.Slug, pushBody, true, []string{"docs:write"}); got != http.StatusCreated {
		t.Fatalf("seed push = %d, want 201", got)
	}

	code, body := docsPathRequestBody(t, handler, http.MethodGet, "/docs/export?api_dir=openapi", project.Slug, "", true, []string{"docs:read"})
	if code != http.StatusOK {
		t.Fatalf("slug export = %d, want 200 body=%s", code, body)
	}
	if !strings.Contains(body, `"path":"controllers/User.md"`) || !strings.Contains(body, `"content":"# User"`) {
		t.Fatalf("export items missing expected path/content: %s", body)
	}

	if got := docsPathRequest(t, handler, http.MethodGet, "/docs/export?api_dir=..", project.Slug, "", true, []string{"docs:read"}); got != http.StatusBadRequest {
		t.Fatalf("illegal api_dir = %d, want 400", got)
	}
	code, body = docsPathRequestBody(t, handler, http.MethodGet, "/docs/export?api_dir=missing", project.Slug, "", true, []string{"docs:read"})
	if code != http.StatusOK {
		t.Fatalf("missing api_dir = %d, want 200", code)
	}
	if !strings.Contains(body, `"items":[]`) && !strings.Contains(body, `"items": []`) {
		t.Fatalf("missing api_dir should return empty items: %s", body)
	}
}

func TestPushAndPullDevDocPathPATScope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, service := newProjectHandlerForTest(t)
	owner := projectservice.NewAccessContext(1, true, nil)
	project, err := service.CreateProject(owner, projectservice.CreateProjectInput{Name: "PAT Dev Docs", Slug: "pat-dev-docs"})
	if err != nil {
		t.Fatal(err)
	}
	projectID := strconv.FormatUint(uint64(project.ID), 10)

	pushBody := `{"doc_dir":"a/b","doc_name":"Doc","content":"# hi"}`
	if got := docsPathRequest(t, handler, http.MethodPost, "/dev-docs/push", projectID, pushBody, true, nil); got != http.StatusForbidden {
		t.Fatalf("PAT without dev_docs:write = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodPost, "/dev-docs/push", projectID, pushBody, true, []string{"docs:write"}); got != http.StatusForbidden {
		t.Fatalf("PAT wrong scope = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodPost, "/dev-docs/push", projectID, pushBody, true, []string{"dev_docs:write"}); got != http.StatusCreated {
		t.Fatalf("PAT dev_docs:write push = %d, want 201", got)
	}
	if got := docsPathRequest(t, handler, http.MethodPost, "/dev-docs/push", projectID, pushBody, true, []string{"dev_docs:write"}); got != http.StatusOK {
		t.Fatalf("PAT dev_docs:write upsert = %d, want 200", got)
	}

	if got := docsPathRequest(t, handler, http.MethodGet, "/dev-docs/pull?doc_dir=a/b&doc_name=Doc", projectID, "", true, []string{"dev_docs:write"}); got != http.StatusForbidden {
		t.Fatalf("PAT without dev_docs:read = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodGet, "/dev-docs/pull?doc_dir=a/b&doc_name=Doc", projectID, "", true, []string{"dev_docs:read"}); got != http.StatusOK {
		t.Fatalf("PAT dev_docs:read pull = %d, want 200", got)
	}

	if got := docsPathRequest(t, handler, http.MethodGet, "/dev-docs/export", projectID, "", true, []string{"dev_docs:write"}); got != http.StatusForbidden {
		t.Fatalf("PAT without dev_docs:read export = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodGet, "/dev-docs/export", projectID, "", true, []string{"dev_docs:read"}); got != http.StatusOK {
		t.Fatalf("PAT dev_docs:read export = %d, want 200", got)
	}
}

func docsPathRequest(t *testing.T, handler *ProjectHandler, method, suffix, projectID, body string, isPAT bool, scopes []string) int {
	t.Helper()
	code, _ := docsPathRequestBody(t, handler, method, suffix, projectID, body, isPAT, scopes)
	return code
}

func docsPathRequestBody(t *testing.T, handler *ProjectHandler, method, suffix, projectID, body string, isPAT bool, scopes []string) (int, string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	path := "/api/v1/projects/" + projectID + suffix
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: projectID}}
	c.Set("user_id", uint(1))
	c.Set("is_super_admin", !isPAT)
	c.Set("is_pat", isPAT)
	if scopes != nil {
		c.Set("pat_scopes", scopes)
	}
	switch {
	case strings.HasPrefix(suffix, "/docs/push"):
		handler.PushDocByPath(c)
	case strings.HasPrefix(suffix, "/docs/pull"):
		handler.PullDocByPath(c)
	case strings.HasPrefix(suffix, "/docs/export-zip"):
		handler.ExportDocsZIP(c)
	case strings.HasPrefix(suffix, "/docs/export"):
		handler.ExportDocs(c)
	case strings.HasPrefix(suffix, "/dev-docs/push"):
		handler.PushDevDocByPath(c)
	case strings.HasPrefix(suffix, "/dev-docs/pull"):
		handler.PullDevDocByPath(c)
	case strings.HasPrefix(suffix, "/dev-docs/export-zip"):
		handler.ExportDevDocsZIP(c)
	case strings.HasPrefix(suffix, "/dev-docs/export"):
		handler.ExportDevDocs(c)
	default:
		t.Fatalf("unknown suffix %s", suffix)
	}
	return recorder.Code, recorder.Body.String()
}

func TestListRequirementStatusesAllowsLeastPrivilegeMember(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, service, gdb := newProjectHandlerForTestWithDB(t)
	if err := seed.EnsureRBACResources(gdb); err != nil {
		t.Fatal(err)
	}

	users := authrepo.NewUserRepository(gdb)
	roles := rbacrepo.NewRoleRepository(gdb)
	resources := rbacrepo.NewResourceRepository(gdb)
	roleService := rbacservice.NewRoleService(roles, resources)
	member := &authmodel.User{Username: "requirement_reader", PasswordHash: "hash", IsActive: true}
	if err := users.Create(member); err != nil {
		t.Fatal(err)
	}
	role, err := roleService.Create("需求只读", "requirement_reader", "", "",
		[]string{"project_requirements:view"})
	if err != nil {
		t.Fatal(err)
	}
	if err := roleService.SetUserRoles(member.ID, []uint{role.ID}); err != nil {
		t.Fatal(err)
	}

	owner := projectservice.NewAccessContext(999, true, nil)
	project, err := service.CreateProject(owner, projectservice.CreateProjectInput{Name: "Requirements", Slug: "requirements"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddMember(owner, project.ID, projectservice.MemberInput{
		UserID: member.ID,
		Role:   "readonly",
	}); err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/projects/meta/requirement-statuses", nil)
	c.Set("user_id", member.ID)
	c.Set("is_super_admin", false)
	handler.ListRequirementStatuses(c)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", recorder.Code, recorder.Body.String())
	}
	if !bytes.Contains(recorder.Body.Bytes(), []byte(`"backlog"`)) {
		t.Fatalf("response must include baseline requirement statuses: %s", recorder.Body.String())
	}
}

func TestGenerateDocsUnwiredReturnsNotImplemented(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, service := newProjectHandlerForTest(t)
	owner := projectservice.NewAccessContext(1, true, nil)
	project, err := service.CreateProject(owner, projectservice.CreateProjectInput{Name: "Docs", Slug: "generate-docs"})
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/projects/1/docs/generate",
		bytes.NewBufferString(`{"agent_id":1}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: strconv.FormatUint(uint64(project.ID), 10)}}
	c.Set("user_id", uint(1))
	c.Set("is_super_admin", true)
	handler.GenerateDocs(c)

	if recorder.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestGenerateDocsWiredReturnsAccepted(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, projectSvc, gdb := newProjectHandlerForTestWithDB(t)
	owner := projectservice.NewAccessContext(1, true, nil)
	project, err := projectSvc.CreateProject(owner, projectservice.CreateProjectInput{Name: "Docs Wired", Slug: "generate-docs-wired"})
	if err != nil {
		t.Fatal(err)
	}

	aiRepo := airepository.NewAIRepository(gdb)
	work := t.TempDir()
	agents := aiservice.NewAgentService(aiRepo, nil, nil, zap.NewNop(), work, t.TempDir(), t.TempDir())
	fake := harnesstest.New()
	harnessSessions := harnessservice.NewSessionService(fake, harnessservice.SessionConfig{WorkspaceRoot: work}, nil)
	harnessStreams := harnessservice.NewStreamService(fake, harnessservice.StreamConfig{ApprovalMode: harnessservice.ApprovalManual}, nil)
	streamCtx, cancelStreams := context.WithCancel(context.Background())
	t.Cleanup(cancelStreams)
	go harnessStreams.Run(streamCtx)
	agents.SetHarnessBackend(harnessSessions, harnessStreams, fake)
	agents.SetHarnessTimers(200*time.Millisecond, 2*time.Second)
	agents.SetSyncWorkspaceInit(true)
	agents.SetInlineExec(true)
	agents.Start()
	t.Cleanup(agents.Shutdown)
	agents.SetDocDraftWriter(projectSvc)
	projectSvc.SetDocsAIBridge(aiservice.NewDocsBridge(agents))

	agent, err := agents.CreateAgent(1, aiservice.AgentInput{
		Name: "docs", SystemPrompt: "generate", TimeoutSec: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := agents.GetAgent(agent.ID, aiservice.AgentActor{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got.WorkspaceStatus != aimodel.WorkspaceReady {
		t.Fatalf("workspace_status=%q err=%q", got.WorkspaceStatus, got.WorkspaceError)
	}

	body := fmt.Sprintf(`{"agent_id":%d}`, agent.ID)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/projects/1/docs/generate", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: strconv.FormatUint(uint64(project.ID), 10)}}
	c.Set("user_id", uint(1))
	c.Set("is_super_admin", true)
	handler.GenerateDocs(c)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body=%s", recorder.Code, recorder.Body.String())
	}
	if !bytes.Contains(recorder.Body.Bytes(), []byte(`"agent_run_id"`)) {
		t.Fatalf("expected agent_run_id in response: %s", recorder.Body.String())
	}
}

func TestExportDocsZIPHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, service := newProjectHandlerForTest(t)
	owner := projectservice.NewAccessContext(1, true, nil)
	project, err := service.CreateProject(owner, projectservice.CreateProjectInput{Name: "Export ZIP", Slug: "export-zip"})
	if err != nil {
		t.Fatal(err)
	}

	if got := docsPathRequest(t, handler, http.MethodPost, "/docs/push", project.Slug,
		`{"api_dir":"guide","api_doc_name":"Auth","api_doc":"# Auth"}`, true, []string{"docs:write"}); got != http.StatusCreated {
		t.Fatalf("seed api doc = %d, want 201", got)
	}
	if got := docsPathRequest(t, handler, http.MethodPost, "/dev-docs/push", project.Slug,
		`{"doc_dir":"arch","doc_name":"Intro","content":"# Intro"}`, true, []string{"dev_docs:write"}); got != http.StatusCreated {
		t.Fatalf("seed dev doc = %d, want 201", got)
	}

	if got := docsPathRequest(t, handler, http.MethodGet, "/docs/export-zip", project.Slug, "", true, []string{"docs:write"}); got != http.StatusForbidden {
		t.Fatalf("docs export-zip without docs:read = %d, want 403", got)
	}
	if got := docsPathRequest(t, handler, http.MethodGet, "/dev-docs/export-zip", project.Slug, "", true, []string{"docs:read"}); got != http.StatusForbidden {
		t.Fatalf("dev-docs export-zip without dev_docs:read = %d, want 403", got)
	}

	assertZIPResponse := func(suffix, scope, wantFilename, wantPath, wantContent string) {
		t.Helper()
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+project.Slug+suffix, nil)
		c.Params = gin.Params{{Key: "id", Value: project.Slug}}
		c.Set("user_id", uint(1))
		c.Set("is_super_admin", false)
		c.Set("is_pat", true)
		c.Set("pat_scopes", []string{scope})
		if strings.HasPrefix(suffix, "/dev-docs/") {
			handler.ExportDevDocsZIP(c)
		} else {
			handler.ExportDocsZIP(c)
		}
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200 body=%s", suffix, recorder.Code, recorder.Body.String())
		}
		if ct := recorder.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/zip") {
			t.Fatalf("%s content-type = %q, want application/zip", suffix, ct)
		}
		if cd := recorder.Header().Get("Content-Disposition"); !strings.Contains(cd, wantFilename) {
			t.Fatalf("%s content-disposition = %q, want %s", suffix, cd, wantFilename)
		}
		zr, err := zip.NewReader(bytes.NewReader(recorder.Body.Bytes()), int64(recorder.Body.Len()))
		if err != nil {
			t.Fatalf("%s invalid zip: %v", suffix, err)
		}
		var found string
		for _, f := range zr.File {
			if f.Name == wantPath {
				rc, err := f.Open()
				if err != nil {
					t.Fatal(err)
				}
				raw, err := io.ReadAll(rc)
				_ = rc.Close()
				if err != nil {
					t.Fatal(err)
				}
				found = string(raw)
			}
		}
		if found != wantContent {
			t.Fatalf("%s entry %q = %q, want %q", suffix, wantPath, found, wantContent)
		}
	}

	assertZIPResponse("/docs/export-zip", "docs:read", "export-zip-docs.zip", "guide/Auth.md", "# Auth")
	assertZIPResponse("/dev-docs/export-zip", "dev_docs:read", "export-zip-dev-docs.zip", "arch/Intro.md", "# Intro")
}

func newProjectHandlerForTest(t *testing.T) (*ProjectHandler, *projectservice.ProjectService) {
	handler, service, _ := newProjectHandlerForTestWithDB(t)
	return handler, service
}

func newProjectHandlerForTestWithDB(t *testing.T) (*ProjectHandler, *projectservice.ProjectService, *gorm.DB) {
	t.Helper()
	gdb, err := db.Open(&config.DatabaseConfig{Driver: "sqlite", Path: t.TempDir() + "/project-handler.sqlite"})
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
	service := projectservice.NewProjectService(projectrepo.NewProjectRepository(gdb), storage)
	permissions := rbacservice.NewPermissionService(
		rbacrepo.NewRoleRepository(gdb),
		rbacrepo.NewResourceRepository(gdb),
		rbacrepo.NewMenuGroupRepository(gdb),
	)
	return NewProjectHandler(service, permissions), service, gdb
}
