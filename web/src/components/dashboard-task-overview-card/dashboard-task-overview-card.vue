<script setup lang="ts">
defineOptions({ name: "DashboardTaskOverviewCard" });

import { Build, Layers, Terminal } from "@veltra/icons/normal";
import { UCard, UCardContent, UCardHeader, UIcon } from "@veltra/desktop";

import type { TaskOverview } from "@/api/types";

const props = defineProps<{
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
    icon: Build,
    event: "openBuildJobs" as const,
  },
  {
    key: "script_jobs" as const,
    label: "脚本任务",
    icon: Terminal,
    event: "openScriptJobs" as const,
  },
  {
    key: "pipelines" as const,
    label: "流水线",
    icon: Layers,
    event: "openPipelines" as const,
  },
];

function count(key: "build_jobs" | "script_jobs" | "pipelines"): string {
  if (!props.data) return "—";
  const value = props.data[key];
  return value == null ? "—" : String(value);
}

function isVisible(key: "build_jobs" | "script_jobs" | "pipelines"): boolean {
  return props.data?.[key] != null;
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
          <u-icon :size="16" color="primary"><Layers /></u-icon>
        </span>
        <div class="tile__titles">
          <h3 class="tile__title">任务概览</h3>
        </div>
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
          <div class="stat__header">
            <span class="stat__icon" aria-hidden="true">
              <u-icon :size="16"><component :is="item.icon" /></u-icon>
            </span>
            <span class="stat__label">{{ item.label }}</span>
          </div>
          <strong class="stat__value">{{ count(item.key) }}</strong>
          <span class="stat__hint">管理配置 →</span>
        </button>
      </div>
    </u-card-content>
  </u-card>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;

.tile {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  container-type: inline-size;
  background: color-mix(in srgb, fn.use-var(bg-color, top) 88%, fn.use-var(color, primary) 4%);
}

.tile__header {
  padding: 10px 14px 0;
}

.tile__title-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tile__icon {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border-radius: fn.use-var(radius, default);
  background: color-mix(in srgb, fn.use-var(color, primary) 18%, transparent);
}

.tile__titles {
  min-width: 0;
}

.tile__title {
  margin: 0;
  color: fn.use-var(text-color, title);
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.tile__body {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 8px 14px 12px;
  min-height: 0;
  overflow: hidden;
}

.stats {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  min-height: 0;
}

.stat {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
  height: 100%;
  padding: 12px 14px;
  border: 1px solid color-mix(in srgb, fn.use-var(border, muted) 60%, transparent);
  border-radius: fn.use-var(radius, small);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 60%, transparent);
  color: inherit;
  cursor: pointer;
  text-align: left;
  transition: all 0.15s ease;

  &:hover:not(:disabled) {
    background: fn.use-var(bg-color, hover);
    border-color: color-mix(in srgb, fn.use-var(color, primary) 40%, transparent);
    transform: translateY(-1px);

    .stat__hint {
      color: fn.use-var(color, primary);
    }
  }

  &--disabled {
    cursor: default;
    opacity: 0.55;
  }
}

.stat__header {
  display: flex;
  align-items: center;
  gap: 6px;
}

.stat__icon {
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  border-radius: 4px;
  background: color-mix(in srgb, fn.use-var(color, primary) 12%, transparent);
  color: fn.use-var(color, primary);
}

.stat__label {
  color: fn.use-var(text-color, second);
  font-size: 12px;
  font-weight: 500;
  letter-spacing: 0.04em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.stat__value {
  color: fn.use-var(text-color, title);
  font-size: 26px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
  letter-spacing: -0.02em;
}

.stat__hint {
  color: fn.use-var(text-color, assist);
  font-size: 11px;
  transition: color 0.15s ease;
}
</style>
