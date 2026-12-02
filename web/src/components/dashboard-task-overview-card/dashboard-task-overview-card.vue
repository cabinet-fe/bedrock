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
  flex: 1;
  min-width: 0;
  margin: 0;
  color: fn.use-var(text-color, title);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.3;
}

.tile__meta {
  flex-shrink: 0;
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
}

.tile__body.u-card__content {
  padding: 2px 16px 14px;
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
}

.stats {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  min-height: 0;
}

.stat {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
  height: 100%;
  padding: 11px 13px;
  border: 1px solid transparent;
  border-radius: fn.use-var(radius, default);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 68%, transparent);
  color: inherit;
  cursor: pointer;
  text-align: left;
  transition:
    background 0.15s ease,
    border-color 0.15s ease;

  &:hover:not(:disabled),
  &:focus-visible:not(:disabled) {
    background: fn.use-var(bg-color, hover);
    border-color: color-mix(in srgb, fn.use-var(color, primary) 35%, fn.use-var(border, color));
    outline: none;

    .stat__arrow {
      opacity: 1;
      color: fn.use-var(color, primary-text);
    }

    .stat__hint {
      color: fn.use-var(color, primary-text);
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
  color: fn.use-var(text-color, second);
  opacity: 0.45;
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
  font-size: 24px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
  letter-spacing: -0.02em;
}

.stat__hint {
  flex-shrink: 0;
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
  transition: color 0.15s ease;
}

@container (max-width: 300px) {
  .tile__body.u-card__content {
    padding: 2px 12px 12px;
  }

  .stats {
    gap: 6px;
  }

  .stat {
    padding: 9px 10px;
  }

  .stat__value {
    font-size: 19px;
  }

  .stat__hint {
    display: none;
  }
}
</style>
