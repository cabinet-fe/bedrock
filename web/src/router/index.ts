import { createRouter, createWebHistory } from "vue-router";
import type { RouteRecordRaw } from "vue-router";

import { getAccessToken } from "@/api/http";
import { WORKSPACES, workspaceLandingPath, type WorkspaceKey } from "@/lib/workspace";
import { useAuthStore } from "@/stores/auth";

/** `/project` and friends open the first menu the user may enter in that section. */
function sectionKeyOf(path: string): WorkspaceKey | undefined {
  const normalized = path.replace(/\/+$/, "") || "/";
  return WORKSPACES.find((ws) => normalized === ws.base)?.key;
}

const projectRoutes: RouteRecordRaw = {
  path: "project",
  component: () => import("@/layouts/project-layout.vue"),
  children: [
    {
      path: "projects",
      name: "project-projects",
      component: () => import("@/views/projects/projects/pages/main.vue"),
      meta: { permission: "project_projects:view", title: "项目列表" },
    },
    {
      path: "projects/:id",
      name: "project-detail",
      component: () => import("@/views/projects/projects/pages/detail.vue"),
      meta: { permission: "project_projects:view", title: "项目详情" },
    },
    {
      path: "bugs",
      name: "project-bugs",
      component: () => import("@/views/projects/bugs/pages/main.vue"),
      meta: { permission: "project_bugs:view", title: "缺陷管理" },
    },
    {
      // Requirements/docs live inside a project; these entries pick one first.
      path: "requirements",
      name: "project-requirements",
      component: () => import("@/views/projects/requirements/pages/main.vue"),
      meta: { permission: "project_requirements:view", projectTab: "requirements", title: "需求" },
    },
    {
      path: "docs",
      name: "project-docs",
      component: () => import("@/views/projects/docs/pages/main.vue"),
      meta: { permission: "project_docs:view", projectTab: "docs", title: "接口文档" },
    },
    {
      path: "dev-docs",
      name: "project-dev-docs",
      component: () => import("@/views/projects/dev-docs/pages/main.vue"),
      meta: { permission: "project_dev_docs:view", projectTab: "dev-docs", title: "开发文档" },
    },
  ],
};

const cicdRoutes: RouteRecordRaw = {
  path: "cicd",
  component: () => import("@/layouts/cicd-layout.vue"),
  children: [
    {
      path: "build-jobs",
      name: "cicd-build-jobs",
      component: () => import("@/views/cicd/build-jobs/pages/main.vue"),
      meta: { permission: "cicd_build_jobs:view", title: "构建任务" },
    },
    {
      path: "build-runs/:id",
      name: "cicd-build-run-detail",
      component: () => import("@/views/cicd/build-runs/pages/detail.vue"),
      meta: { permission: "cicd_build_runs:view", title: "构建详情" },
    },
    {
      path: "script-jobs",
      name: "cicd-script-jobs",
      component: () => import("@/views/cicd/script-jobs/pages/main.vue"),
      meta: { permission: "cicd_script_jobs:view", title: "脚本任务" },
    },
    {
      path: "script-runs/:id",
      name: "cicd-script-run-detail",
      component: () => import("@/views/cicd/script-runs/pages/detail.vue"),
      meta: { permission: "cicd_script_runs:view", title: "脚本详情" },
    },
    {
      path: "pipelines",
      name: "cicd-pipelines",
      component: () => import("@/views/cicd/pipelines/pages/main.vue"),
      meta: { permission: "cicd_pipelines:view", title: "构建流水线" },
    },
    {
      path: "pipelines/:id/editor",
      name: "cicd-pipeline-editor",
      component: () => import("@/views/cicd/pipelines/pages/editor.vue"),
      meta: { permission: "cicd_pipelines:view", title: "流水线编排" },
    },
    {
      path: "pipeline-runs/:id",
      name: "cicd-pipeline-run-detail",
      component: () => import("@/views/cicd/pipeline-runs/pages/detail.vue"),
      meta: { permission: "cicd_pipeline_runs:view", title: "流水线运行详情" },
    },
    {
      path: "agents",
      name: "cicd-agents",
      component: () => import("@/views/ai/agents/pages/main.vue"),
      meta: { permission: "cicd_agents:view", title: "智能体" },
    },
    {
      path: "agent-runs/:id",
      name: "cicd-agent-run-detail",
      component: () => import("@/views/ai/runs/pages/detail.vue"),
      meta: { permission: "cicd_agent_runs:view", title: "运行详情" },
    },
    {
      path: "skills",
      name: "cicd-skills",
      component: () => import("@/views/ai/skills/pages/main.vue"),
      meta: { permission: "cicd_skills:view", title: "技能库" },
    },
    {
      path: "skills/:id",
      name: "cicd-skill-detail",
      component: () => import("@/views/ai/skills/pages/detail.vue"),
      meta: { permission: "cicd_skills:view", title: "技能详情" },
    },
  ],
};

const systemRoutes: RouteRecordRaw = {
  path: "system",
  component: () => import("@/layouts/system-layout.vue"),
  children: [
    {
      path: "processes",
      name: "system-processes",
      component: () => import("@/views/ops/processes/pages/main.vue"),
      meta: { permission: "system_processes:view", title: "进程管理" },
    },
    {
      path: "dev-environments",
      name: "system-dev-environments",
      component: () => import("@/views/ops/dev-environments/pages/main.vue"),
      meta: { permission: "system_dev_environments:view", title: "开发环境" },
    },
    {
      path: "repositories",
      name: "system-repositories",
      component: () => import("@/views/resource/repositories/pages/main.vue"),
      meta: { permission: "system_repositories:view", title: "代码仓库" },
    },
    {
      path: "servers",
      name: "system-servers",
      component: () => import("@/views/resource/servers/pages/main.vue"),
      meta: { permission: "system_servers:view", title: "服务器" },
    },
    {
      path: "credentials",
      name: "system-credentials",
      component: () => import("@/views/resource/credentials/pages/main.vue"),
      meta: { permission: "system_credentials:view", title: "凭证管理" },
    },
    {
      path: "tokens",
      name: "system-tokens",
      component: () => import("@/views/resource/tokens/pages/main.vue"),
      meta: { permission: "system_tokens:view", title: "访问令牌" },
    },
    {
      path: "ai-providers",
      name: "system-ai-providers",
      component: () => import("@/views/ai/providers/pages/main.vue"),
      meta: { permission: "system_ai_providers:view", title: "服务商" },
    },
    {
      path: "users",
      name: "system-users",
      component: () => import("@/views/system/users/pages/main.vue"),
      meta: { permission: "system_users:view", title: "用户管理" },
    },
    {
      path: "roles",
      name: "system-roles",
      component: () => import("@/views/system/roles/pages/main.vue"),
      meta: { permission: "system_roles:view", title: "角色管理" },
    },
    {
      path: "resources",
      name: "system-resources",
      component: () => import("@/views/system/resources/pages/main.vue"),
      meta: { permission: "system_resources:view", title: "权限资源" },
    },
    {
      path: "dictionaries",
      name: "system-dictionaries",
      component: () => import("@/views/system/dictionaries/pages/main.vue"),
      meta: { permission: "system_dictionaries:view", title: "数据字典" },
    },
    {
      path: "operation-logs",
      name: "system-operation-logs",
      component: () => import("@/views/system/operation-logs/pages/main.vue"),
      meta: { permission: "system_operation_logs:view", title: "操作日志" },
    },
    {
      path: "backup",
      name: "system-backup",
      component: () => import("@/views/system/backup/pages/main.vue"),
      meta: { permission: "system_backup:view", title: "系统备份" },
    },
    {
      path: "mail-settings",
      name: "system-mail-settings",
      component: () => import("@/views/system/mail-settings/pages/main.vue"),
      meta: { permission: "system_settings:view", title: "邮件设置" },
    },
  ],
};

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/login",
      name: "login",
      component: () => import("@/pages/login/login.vue"),
      meta: { public: true },
    },
    {
      path: "/",
      component: () => import("@/layouts/global-layout.vue"),
      children: [
        {
          path: "",
          name: "home",
          component: () => import("@/pages/home.vue"),
          meta: { title: "首页" },
        },
        {
          path: "handbook",
          name: "handbook",
          component: () => import("@/views/help/handbook/pages/main.vue"),
          meta: { permission: "handbook:view", title: "操作手册" },
        },
        {
          path: "profile",
          name: "profile",
          component: () => import("@/views/profile/pages/main.vue"),
          meta: { title: "个人设置" },
        },
        projectRoutes,
        cicdRoutes,
        systemRoutes,
      ],
    },
    { path: "/:pathMatch(.*)*", name: "not-found", redirect: "/" },
  ],
});

router.beforeEach(async (to) => {
  const isPublic = to.meta.public === true;
  const hasToken = !!getAccessToken();

  if (!isPublic && !hasToken) {
    return { name: "login" };
  }
  // Signing in always lands on the portal, never on the last visited page.
  if (to.name === "login" && hasToken) {
    return { name: "home" };
  }

  if (!isPublic && hasToken) {
    const auth = useAuthStore();
    await auth.refreshMe();
    if (!auth.user) {
      return { name: "login" };
    }
    const section = sectionKeyOf(to.path);
    if (section) {
      return workspaceLandingPath(auth.menus, section) || { name: "home" };
    }
    const needed = typeof to.meta.permission === "string" ? to.meta.permission : "";
    if (needed && !auth.hasPermission(needed)) {
      return { name: "home" };
    }
  }
  return true;
});

router.afterEach((to) => {
  const title = typeof to.meta.title === "string" ? to.meta.title : "";
  document.title = title ? `${title} · 磐石 Bedrock` : "磐石 Bedrock";
});

router.onError((error, to) => {
  console.error(`[Router Navigation Error] Navigating to ${to?.fullPath || "unknown"}:`, error);
});

export default router;
