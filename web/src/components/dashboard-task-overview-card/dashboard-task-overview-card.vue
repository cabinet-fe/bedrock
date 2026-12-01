<script setup lang="ts">
defineOptions({ name: "DashboardTaskOverviewCard" });

import { ArrowRight, Layers } from "@veltra/icons/normal";
import { UCard, UCardContent, UCardHeader, UIcon } from "@veltra/desktop";

import type { TaskOverview } from "@/api/types";

const { data } = defineProps<{
  data: TaskOverview | null;
}>();

const emit = defineEmits<{
  openBuildJobs: [];
  openScriptJobs: [];
  openPipelines: [];
}>();

const ITEMS = [
  {
    key: "build_jobs" as const,
    label: "构建任务",
    event: "openBuildJobs" as const,
  },
  {
    key: "script_jobs" as const,
    label: "脚本任务",
    event: "openScriptJobs" as const,
  },
  {
    key: "pipelines" as const,
    label: "流水线",
    event: "openPipelines" as const,
  },
];

function count(key: "build_jobs" | "script_jobs" | "pipelines"): string {
  if (!data) return "—";
  const value = data[key];
  return value == null ? "—" : String(value);
}

function isVisible(key: "build_jobs" | "script_jobs" | "pipelines"): boolean {
  return data?.[key] != null;
}

function onClick(event: "openBuildJobs" | "openScriptJobs" | "openPipelines") {
  emit(event);
}
</script>

<template>
  <u-card class="tile">
    <u-card-header class="tile__header">
      <div class="tile__title-row">
        <span class="tile__icon" aria-hidden="true">
          <u-icon :size="15"><Layers /></u-icon>
        </span>
        <h3 class="tile__title">任务概览</h3>
        <span class="tile__meta">CI/CD 资产</span>
      </div>
    </u-card-header>

    <u-card-content class="tile__body">
      <div class="stats">
        <button
          v-for="item in ITEMS"
          :key="item.key"
          type="button"
          class="stat"
          :class="{ 'stat--disabled': !isVisible(item.key) }"
          :disabled="!isVisible(item.key)"
          @click="onClick(item.event)"
        >
          <div class="stat__top">
            <span class="stat__label">{{ item.label }}</span>
            <u-icon v-if="isVisible(item.key)" :size="12" class="stat__arrow">
              <ArrowRight />
            </u-icon>
          </div>
          <div class="stat__bottom">
            <strong class="stat__value">{{ count(item.key) }}</strong>
            <span class="stat__hint">配置</span>
          </div>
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
  border: 1px solid color-mix(in srgb, fn.use-var(border, color) 70%, transparent);
}

.tile__header {
  flex-shrink: 0;
  padding: 10px 14px;
  border-bottom: 1px solid color-mix(in srgb, fn.use-var(border, muted-color) 75%, transparent);
}

.tile__title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.tile__icon {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  color: fn.use-var(text-color, assist);
}

.tile__title {
  flex: 1;
  min-width: 0;
  margin: 0;
  color: fn.use-var(text-color, title);
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.tile__meta {
  flex-shrink: 0;
  color: fn.use-var(text-color, assist);
  font-size: 11px;
}

.tile__body {
  padding: 0;
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
}

.stats {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  min-height: 0;
}

.stat {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
  height: 100%;
  padding: 14px;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  text-align: left;
  transition: background 0.15s ease;

  &:not(:last-child) {
    border-right: 1px solid color-mix(in srgb, fn.use-var(border, muted-color) 70%, transparent);
  }

  &:hover:not(:disabled),
  &:focus-visible:not(:disabled) {
    background: color-mix(in srgb, fn.use-var(color, primary) 6%, transparent);
    outline: none;

    .stat__arrow {
      opacity: 1;
      color: fn.use-var(color, primary);
    }
  }

  &--disabled {
    cursor: default;
    opacity: 0.55;
  }
}

.stat__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  min-width: 0;
}

.stat__label {
  color: fn.use-var(text-color, second);
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.stat__arrow {
  flex-shrink: 0;
  color: fn.use-var(text-color, assist);
  opacity: 0;
  transition:
    opacity 0.15s ease,
    color 0.15s ease;
}

.stat__bottom {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 6px;
  min-width: 0;
}

.stat__value {
  color: fn.use-var(text-color, title);
  font-size: 26px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
  letter-spacing: -0.02em;
}

.stat__hint {
  flex-shrink: 0;
  color: fn.use-var(text-color, assist);
  font-size: 11px;
}

@container (max-width: 280px) {
  .stat {
    padding: 10px;
  }

  .stat__value {
    font-size: 20px;
  }

  .stat__hint {
    display: none;
  }
}
</style>
