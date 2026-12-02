import type { NavItem } from "@veltra/desktop";
import {
  Agent,
  Books,
  Brain,
  Build,
  Checklist,
  Database,
  Folder,
  GitBranch,
  House,
  Key,
  List,
  Message,
  Process,
  Role,
  Secured,
  Server,
  Share,
  Skill,
  Terminal,
  Token,
  TriangleAlert,
  User,
} from "@veltra/icons/normal";
import type { Component } from "vue";

/** Falls back by path when the backend icon is empty; display-only preset, menus still follow the backend */
const MENU_DEFAULT_ICONS: Record<string, Component> = {
  "/": House,
  "/handbook": Books,
  "/profile": User,
  "/project/projects": Folder,
  "/project/bugs": TriangleAlert,
  "/project/requirements": Checklist,
  "/project/docs": Books,
  "/project/dev-docs": Books,
  "/cicd/build-jobs": Build,
  "/cicd/script-jobs": Terminal,
  "/cicd/pipelines": Share,
  "/cicd/agents": Agent,
  "/cicd/skills": Skill,
  "/system/processes": Process,
  "/system/dev-environments": Terminal,
  "/system/repositories": GitBranch,
  "/system/servers": Server,
  "/system/credentials": Key,
  "/system/tokens": Token,
  "/system/ai-providers": Brain,
  "/system/users": User,
  "/system/roles": Role,
  "/system/resources": Secured,
  "/system/dictionaries": Books,
  "/system/operation-logs": Checklist,
  "/system/backup": Database,
  "/system/mail-settings": Message,
};

export function resolveMenuIcon(path: string, icon?: string): NonNullable<NavItem["icon"]> {
  if (icon) return icon;
  return (MENU_DEFAULT_ICONS[path] ?? List) as NonNullable<NavItem["icon"]>;
}
