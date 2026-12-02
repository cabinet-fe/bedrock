<script setup lang="ts">
defineOptions({ name: "DashboardSystemStatusCard" });

import { computed } from "vue";
import type { ColorType } from "@veltra/utils";
import { Monitor } from "@veltra/icons/normal";
import { UCard, UCardContent, UCardHeader, UIcon } from "@veltra/desktop";

import type { SystemStatus } from "@/api/types";
import { formatDateTime } from "@/lib/datetime";

const { data } = defineProps<{
  data: SystemStatus | null;
}>();

const HEALTH_META: Record<string, { label: string; type: ColorType }> = {
  ok: { label: "正常", type: "success" },
  degraded: { label: "降级", type: "warning" },
};

const DIR_LABELS: Record<string, string> = {
  workspaces: "工作空间",
  artifacts: "构建制品",
  logs: "运行日志",
  caches: "构建缓存",
};

const DIR_TONES = ["primary", "info", "warning", "success"] as const;

const healthMeta = computed(() => {
  const key = data?.health ?? "";
  return HEALTH_META[key] ?? { label: key || "—", type: "info" as ColorType };
});

const cpuPercent = computed(() => data?.cpu_usage_percent ?? 0);
const memPercent = computed(() => data?.memory_usage_percent ?? 0);
const diskPercent = computed(() => data?.disk_usage_percent ?? 0);

const totalDirsBytes = computed(() => {
  if (!data?.directories) return 0;
  return data.directories.reduce((acc, dir) => acc + (dir.used_bytes || 0), 0);
});

const meters = computed(() => [
  {
    key: "cpu",
    label: "CPU",
    subtext: cpuPercent.value >= 80 ? "高负载" : cpuPercent.value >= 50 ? "中等负载" : "运行良好",
    percent: cpuPercent.value,
    tone: loadType(cpuPercent.value),
  },
  {
    key: "memory",
    label: "内存",
    subtext: `${formatBytes(data?.memory_used_bytes)} / ${formatBytes(data?.memory_total_bytes)}`,
    percent: memPercent.value,
    tone: loadType(memPercent.value),
  },
  {
    key: "disk",
    label: "磁盘",
    subtext: `${formatBytes(data?.disk_used_bytes)} / ${formatBytes(data?.disk_total_bytes)}`,
    percent: diskPercent.value,
    tone: loadType(diskPercent.value),
  },
]);

function loadType(percentage: number): ColorType {
  if (percentage >= 90) return "danger";
  if (percentage >= 70) return "warning";
  return "primary";
}

function formatBytes(value: number | undefined): string {
  if (value == null || !Number.isFinite(value)) return "—";
  if (value === 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  const index = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1);
  return `${(value / 1024 ** index).toFixed(index ? 1 : 0)} ${units[index]}`;
}

function cleanDataDirName(fullPath: string): string {
  const match = fullPath.match(/[/\\]data[/\\]([^/\\]+)$/);
  if (match) return match[1];
  const relMatch = fullPath.match(/(?:^|[/\\])data[/\\]([^/\\]+)$/);
  if (relMatch) return relMatch[1];
  const dataIdx = fullPath.lastIndexOf("data/");
  if (dataIdx !== -1) return fullPath.slice(dataIdx + 5);
  return fullPath.split(/[/\\]/).filter(Boolean).pop() || fullPath;
}

function getDirLabel(name: string): string {
  return DIR_LABELS[name] || "数据目录";
}

function dirPercent(usedBytes: number | undefined): number {
  if (!usedBytes || !totalDirsBytes.value) return 0;
  return Math.min(100, Math.round((usedBytes * 100) / totalDirsBytes.value));
}

function dirTone(index: number): string {
  return DIR_TONES[index % DIR_TONES.length];
}
</script>

<template>
  <u-card class="tile">
    <u-card-header class="tile__header">
      <div class="tile__title-row">
        <span class="tile__icon" aria-hidden="true">
          <u-icon :size="15"><Monitor /></u-icon>
        </span>
        <div class="tile__titles">
          <h3 class="tile__title">系统状态</h3>
          <span class="tile__subtitle">
            {{
              data?.collected_at ? `采集于 ${formatDateTime(data.collected_at)}` : "实时资源占用"
            }}
          </span>
        </div>
        <span class="tile__health" :class="`tile__health--${healthMeta.type}`">
          <span class="tile__health-dot" aria-hidden="true" />
          <span>{{ healthMeta.label }}</span>
        </span>
      </div>
    </u-card-header>

    <u-card-content class="tile__body">
      <div class="status-split">
        <div class="meters">
          <div v-for="meter in meters" :key="meter.key" class="meter">
            <div class="meter__head">
              <div class="meter__left">
                <span class="meter__label">{{ meter.label }}</span>
                <span class="meter__subtext">{{ meter.subtext }}</span>
              </div>
              <span class="meter__pct" :class="`tone--${meter.tone}`">
                {{ meter.percent.toFixed(0) }}%
              </span>
            </div>
            <div class="meter__track">
              <div
                class="meter__fill"
                :class="`tone--${meter.tone}`"
                :style="{ width: `${Math.min(100, Math.max(0, meter.percent))}%` }"
              />
            </div>
          </div>
        </div>

        <div class="dirs">
          <div class="dirs__head">
            <span class="dirs__title">数据目录 (data/)</span>
            <span class="dirs__total">总计 {{ formatBytes(totalDirsBytes) }}</span>
          </div>
          <template v-if="data?.directories?.length">
            <div class="dirs__bar">
              <template v-for="(dir, idx) in data.directories" :key="dir.path">
                <span
                  v-if="dir.used_bytes > 0"
                  class="dirs__seg"
                  :class="`tone--${dirTone(idx)}`"
                  :style="{ flex: `${dir.used_bytes} 0 0%` }"
                  :title="`${getDirLabel(cleanDataDirName(dir.path))} (${cleanDataDirName(dir.path)}): ${formatBytes(dir.used_bytes)} (${dirPercent(dir.used_bytes)}%)`"
                />
              </template>
            </div>
            <div class="dir-legend">
              <div
                v-for="(dir, idx) in data.directories"
                :key="dir.path"
                class="dir-legend__item"
                :title="dir.path"
              >
                <span class="dir-legend__left">
                  <span
                    class="dir-legend__dot"
                    :class="`tone--${dirTone(idx)}`"
                    aria-hidden="true"
                  />
                  <span class="dir-legend__names">
                    <span class="dir-legend__label">{{
                      getDirLabel(cleanDataDirName(dir.path))
                    }}</span>
                    <span class="dir-legend__name">{{ cleanDataDirName(dir.path) }}</span>
                  </span>
                </span>
                <span class="dir-legend__right">
                  <span class="dir-legend__size">{{ formatBytes(dir.used_bytes) }}</span>
                  <span v-if="totalDirsBytes > 0" class="dir-legend__pct">
                    {{ dirPercent(dir.used_bytes) }}%
                  </span>
                </span>
              </div>
            </div>
          </template>
          <p v-else class="dirs__empty">暂无目录采样</p>
        </div>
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
  background: rgba(var(--u-color-success-rgb), var(--u-alpha-subtle));
  color: fn.use-var(color, success);
}

.tile__titles {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.tile__title {
  margin: 0;
  color: fn.use-var(text-color, title);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.3;
  flex-shrink: 0;
}

.tile__subtitle {
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tile__health {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 500;

  &--success {
    background: rgba(var(--u-color-success-rgb), var(--u-alpha-subtle));
    color: fn.use-var(color, success);
  }

  &--warning {
    background: rgba(var(--u-color-warning-rgb), var(--u-alpha-subtle));
    color: fn.use-var(color, warning);
  }

  &--info {
    background: rgba(var(--u-color-info-rgb), var(--u-alpha-subtle));
    color: fn.use-var(color, info);
  }
}

.tile__health-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.tile__body.u-card__content {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 4px 16px 14px;
}

.status-split {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}

.meters {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

.meter {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}

.meter__head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
}

.meter__left {
  display: flex;
  align-items: baseline;
  gap: 6px;
  min-width: 0;
}

.meter__label {
  flex-shrink: 0;
  color: fn.use-var(text-color, title);
  font-size: 12.5px;
  font-weight: 600;
}

.meter__subtext {
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.meter__pct {
  flex-shrink: 0;
  font-size: 13px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.meter__track {
  width: 100%;
  height: 6px;
  border-radius: 999px;
  overflow: hidden;
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 85%, fn.use-var(border, color));
}

.meter__fill {
  height: 100%;
  border-radius: 999px;
  background: currentColor;
  transition: width 0.3s ease;
}

.dirs {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
  border-left: 1px solid fn.use-var(border, color);
  padding-left: 20px;
}

.dirs__head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.dirs__title {
  color: fn.use-var(text-color, title);
  font-size: 12.5px;
  font-weight: 600;
}

.dirs__total {
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}

.dirs__bar {
  display: flex;
  gap: 2px;
  height: 8px;
  border-radius: 999px;
  overflow: hidden;
  padding: 1px;
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 85%, fn.use-var(border, color));
}

.dirs__seg {
  height: 100%;
  min-width: 3px;
  border-radius: 999px;
  background: currentColor;
}

.dir-legend {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 12px;
}

.dir-legend__item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  min-width: 0;
  padding: 5px 8px;
  border-radius: fn.use-var(radius, small);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 50%, transparent);
}

.dir-legend__left {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.dir-legend__dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
  background: currentColor;
}

.dir-legend__names {
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.25;
}

.dir-legend__label {
  color: fn.use-var(text-color, main);
  font-size: 11.5px;
  font-weight: 500;
  white-space: nowrap;
}

.dir-legend__name {
  color: fn.use-var(text-color, second);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 10.5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dir-legend__right {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  line-height: 1.25;
  font-variant-numeric: tabular-nums;
}

.dir-legend__size {
  color: fn.use-var(text-color, title);
  font-size: 12px;
  font-weight: 600;
}

.dir-legend__pct {
  color: fn.use-var(text-color, second);
  font-size: 10.5px;
}

.dirs__empty {
  margin: 0;
  padding: 12px 0;
  color: fn.use-var(text-color, second);
  font-size: 12px;
  text-align: center;
}

.tone--primary {
  color: fn.use-var(color, primary-text);
}

.tone--info {
  color: fn.use-var(color, info);
}

.tone--warning {
  color: fn.use-var(color, warning);
}

.tone--success {
  color: fn.use-var(color, success);
}

.tone--danger {
  color: fn.use-var(color, danger);
}

@container (max-width: 480px) {
  .status-split {
    grid-template-columns: 1fr;
    gap: 14px;
  }

  .dirs {
    border-left: 0;
    border-top: 1px solid fn.use-var(border, color);
    padding-left: 0;
    padding-top: 12px;
  }
}

@container (max-width: 280px) {
  .dir-legend {
    grid-template-columns: 1fr;
  }
}
</style>
