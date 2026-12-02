import type { Component } from "vue";
import { Build, Folder, Setting } from "@veltra/icons/normal";

import type { MenuGroupNode, MenuWorkspace } from "@/api/types";

/** Top-level console sections; `global` holds portal-only menus and is not switchable. */
export type WorkspaceKey = Exclude<MenuWorkspace, "global">;

/** Display order and labels for every workspace, reused by the group editor and the role tree. */
export const WORKSPACE_ORDER: MenuWorkspace[] = ["global", "project", "cicd", "system"];

export const WORKSPACE_LABELS: Record<MenuWorkspace, string> = {
  global: "门户/全局",
  project: "项目管理",
  cicd: "CI/CD",
  system: "系统管理（运维）",
};

export const WORKSPACE_OPTIONS = WORKSPACE_ORDER.map((value) => ({
  label: WORKSPACE_LABELS[value],
  value,
}));

export interface WorkspaceMeta {
  key: WorkspaceKey;
  title: string;
  /** Portal entry card subtitle. */
  description: string;
  /** Route prefix of the section. */
  base: string;
  icon: Component;
  /** Top-bar identity accent; only used for the switch hint, the rest follows the theme. */
  accent: string;
}

export const WORKSPACES: WorkspaceMeta[] = [
  {
    key: "project",
    title: "项目管理",
    description: "产品项目、需求、缺陷、迭代与文档",
    base: "/project",
    icon: Folder,
    accent: "var(--u-color-primary)",
  },
  {
    key: "cicd",
    title: "CI/CD",
    description: "构建、脚本、流水线与 AI 自动化",
    base: "/cicd",
    icon: Build,
    accent: "#b08a4a",
  },
  {
    key: "system",
    title: "系统管理",
    description: "宿主机运维、资源、AI 配置与权限",
    base: "/system",
    icon: Setting,
    accent: "#5b7c8d",
  },
];

/** Menu groups of one section; the backend already dropped the ones the user cannot see. */
export function workspaceGroups(
  menus: MenuGroupNode[] | undefined | null,
  key: WorkspaceKey,
): MenuGroupNode[] {
  return (menus ?? []).filter(
    (group) => group.workspace === key && (group.children?.length ?? 0) > 0,
  );
}

/** Sections the current user may enter — the single source for switcher and portal cards. */
export function visibleWorkspaces(menus: MenuGroupNode[] | undefined | null): WorkspaceMeta[] {
  return WORKSPACES.filter((ws) => workspaceGroups(menus, ws.key).length > 0);
}

/** Section that owns `path`, used to highlight the top-bar switcher. */
export function workspaceOfPath(path: string): WorkspaceMeta | undefined {
  return WORKSPACES.find((ws) => path === ws.base || path.startsWith(`${ws.base}/`));
}

/** First menu the user may open inside a section; empty when the section is fully trimmed. */
export function workspaceLandingPath(
  menus: MenuGroupNode[] | undefined | null,
  key: WorkspaceKey,
): string {
  for (const group of workspaceGroups(menus, key)) {
    const first = (group.children ?? []).find((child) => child.path);
    if (first) return first.path;
  }
  return "";
}
