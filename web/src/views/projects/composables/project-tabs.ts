import type { Component } from "vue";
import { Books, Calendar, Checklist, Code, House, TriangleAlert } from "@veltra/icons/normal";

/** Views of one project space, in left-nav order; each is gated by its global permission. */
export interface ProjectTab {
  key: string;
  label: string;
  permission: string;
  icon: Component;
}

export const PROJECT_TABS: ProjectTab[] = [
  { key: "overview", label: "概览", permission: "project_projects:view", icon: House },
  { key: "requirements", label: "需求", permission: "project_requirements:view", icon: Checklist },
  { key: "bugs", label: "缺陷", permission: "project_bugs:view", icon: TriangleAlert },
  { key: "iterations", label: "迭代", permission: "project_projects:view", icon: Calendar },
  { key: "dev-docs", label: "开发文档", permission: "project_dev_docs:view", icon: Books },
  { key: "docs", label: "接口文档", permission: "project_docs:view", icon: Code },
];

export function projectTabsFor(hasPermission: (code: string) => boolean): ProjectTab[] {
  return PROJECT_TABS.filter((tab) => hasPermission(tab.permission));
}

/** `?tab=` when the user may open it, otherwise that user's first visible view. */
export function resolveProjectTabKey(requested: unknown, tabs: ProjectTab[]): string {
  const key = typeof requested === "string" ? requested : "";
  if (tabs.some((tab) => tab.key === key)) return key;
  return tabs[0]?.key ?? "overview";
}
