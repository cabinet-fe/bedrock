<script setup lang="ts">
defineOptions({ name: "DashboardMyProjectsCard" });

import { ArrowRight, Folder } from "@veltra/icons/normal";
import { UCard, UCardContent, UCardHeader, UIcon, UTag } from "@veltra/desktop";

import type { MyProject, ProjectRole } from "@/api/types";
import { type TagType } from "@/lib/tag";

const { data } = defineProps<{
  data: MyProject[] | null;
}>();

const emit = defineEmits<{
  openProject: [id: number];
  openProjects: [];
}>();

const ROLE_TAG: Record<ProjectRole, TagType> = {
  owner: "primary",
  admin: "info",
  member: undefined,
  readonly: "warning",
};

const ROLE_LABEL: Record<ProjectRole, string> = {
  owner: "Owner",
  admin: "Admin",
  member: "Member",
  readonly: "Readonly",
};

function openProject(project: MyProject) {
  emit("openProject", project.id);
}
</script>

<template>
  <u-card class="tile">
    <u-card-header class="tile__header">
      <div class="tile__title-row">
        <span class="tile__icon" aria-hidden="true">
          <u-icon :size="15"><Folder /></u-icon>
        </span>
        <h3 class="tile__title">我的项目</h3>
        <span class="tile__count">{{ data?.length || 0 }}</span>
        <button
          type="button"
          class="tile__link-btn"
          title="查看全部项目"
          @click="emit('openProjects')"
        >
          <span>全部项目</span>
          <u-icon :size="12"><ArrowRight /></u-icon>
        </button>
      </div>
    </u-card-header>

    <u-card-content class="tile__body">
      <div v-if="data?.length" class="project-grid">
        <button
          v-for="project in data"
          :key="project.id"
          type="button"
          class="project-row"
          @click="openProject(project)"
        >
          <span
            class="project-row__dot"
            :class="{ 'project-row__dot--archived': project.status === 'archived' }"
            :title="project.status === 'archived' ? '已归档' : '活跃'"
          />
          <span class="project-row__info">
            <span class="project-row__name" :title="project.name">{{ project.name }}</span>
            <span class="project-row__slug" :title="project.slug">{{ project.slug }}</span>
          </span>
          <u-tag
            v-if="project.my_role"
            size="small"
            :type="ROLE_TAG[project.my_role]"
            class="project-row__role"
          >
            {{ ROLE_LABEL[project.my_role] }}
          </u-tag>
        </button>
      </div>
      <div v-else class="tile__empty">
        <span class="tile__empty-text">暂无关联项目</span>
        <button type="button" class="tile__empty-btn" @click="emit('openProjects')">
          <span>前往项目中心</span>
          <u-icon :size="12"><ArrowRight /></u-icon>
        </button>
      </div>
    </u-card-content>
  </u-card>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;

.tile {
  --u-card-header-bg: transparent;
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  container-type: inline-size;
  border: 1px solid fn.use-var(border, color);
  transition:
    border-color 0.18s ease,
    box-shadow 0.18s ease;

  &:hover {
    border-color: color-mix(in srgb, fn.use-var(color, primary) 28%, fn.use-var(border, color));
  }
}

.tile__header.u-card__header {
  flex-shrink: 0;
  padding: 13px 16px 10px;
}

.tile__title-row {
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 0;
}

.tile__icon {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border-radius: fn.use-var(radius, small);
  background: rgba(var(--u-color-primary-rgb), var(--u-alpha-subtle));
  color: fn.use-var(color, primary-text);
}

.tile__title {
  margin: 0;
  color: fn.use-var(text-color, title);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.3;
}

.tile__count {
  padding: 1px 7px;
  border-radius: 999px;
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 85%, transparent);
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.tile__link-btn {
  margin-left: auto;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 3px 7px;
  border: 0;
  border-radius: fn.use-var(radius, small);
  background: transparent;
  color: fn.use-var(text-color, second);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition:
    color 0.15s ease,
    background 0.15s ease;

  &:hover,
  &:focus-visible {
    color: fn.use-var(color, primary-text);
    background: fn.use-var(bg-color, hover);
    outline: none;
  }
}

.tile__body.u-card__content {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 2px 16px 14px;
}

.project-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.project-row {
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 0;
  padding: 8px 10px;
  border: 1px solid transparent;
  border-radius: fn.use-var(radius, default);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 55%, transparent);
  color: inherit;
  cursor: pointer;
  text-align: left;
  transition:
    background 0.15s ease,
    border-color 0.15s ease;

  &:hover,
  &:focus-visible {
    background: fn.use-var(bg-color, hover);
    border-color: color-mix(in srgb, fn.use-var(color, primary) 32%, fn.use-var(border, color));
    outline: none;
  }
}

.project-row__dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
  background: fn.use-var(color, success);

  &--archived {
    background: fn.use-var(text-color, placeholder);
  }
}

.project-row__info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.project-row__name {
  color: fn.use-var(text-color, title);
  font-size: 13px;
  font-weight: 600;
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.project-row__slug {
  color: fn.use-var(text-color, second);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
  line-height: 1.25;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.project-row__role {
  flex-shrink: 0;
}

.tile__empty {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  height: 100%;
  border-radius: fn.use-var(radius, default);
  border: 1px dashed fn.use-var(border, color);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 28%, transparent);
  color: fn.use-var(text-color, second);
  font-size: 12.5px;
}

.tile__empty-btn {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 4px 8px;
  border: 0;
  border-radius: fn.use-var(radius, small);
  background: transparent;
  color: fn.use-var(color, primary-text);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s ease;

  &:hover,
  &:focus-visible {
    background: rgba(var(--u-color-primary-rgb), var(--u-alpha-subtle));
    outline: none;
  }
}

@container (max-width: 360px) {
  .tile__body.u-card__content {
    padding: 2px 12px 12px;
  }

  .project-grid {
    grid-template-columns: 1fr;
  }
}
</style>
