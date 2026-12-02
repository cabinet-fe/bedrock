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

const meters = computed(() => {
  const memFree = (data?.memory_total_bytes ?? 0) - (data?.memory_used_bytes ?? 0);
  const memFreePercent = 100 - memPercent.value;
  const diskFreePercent = 100 - diskPercent.value;
  return [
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
      key: "memory-free",
      label: "可用内存",
      subtext: `空闲 ${formatBytes(memFree)}`,
      percent: memFreePercent,
      // Reverse metric: the tone follows the used ratio, not the free one.
      tone: loadType(memPercent.value),
    },
    {
      key: "disk",
      label: "磁盘",
      subtext: `${formatBytes(data?.disk_used_bytes)} / ${formatBytes(data?.disk_total_bytes)}`,
      percent: diskPercent.value,
      tone: loadType(diskPercent.value),
    },
    {
      key: "disk-free",
      label: "磁盘剩余",
      subtext: `空闲 ${formatBytes(data?.disk_free_bytes)}`,
      percent: diskFreePercent,
      tone: loadType(diskPercent.value),
    },
  ];
});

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
      <!-- One equal cell per figure: five resource meters, the directory total, then one
           cell per directory. Ten cells fill a 4x3 grid with the total spanning its row. -->
      <div class="metric-grid">
        <div v-for="meter in meters" :key="meter.key" class="cell">
          <div class="cell__head">
            <span class="cell__label">{{ meter.label }}</span>
            <span class="cell__value" :class="`tone--${meter.tone}`">
              {{ meter.percent.toFixed(0) }}<small>%</small>
            </span>
          </div>
          <span class="cell__subtext">{{ meter.subtext }}</span>
          <span class="cell__track">
            <span
              class="cell__fill"
              :class="`tone--${meter.tone}`"
              :style="{ width: `${Math.min(100, Math.max(0, meter.percent))}%` }"
            />
          </span>
        </div>

        <div class="cell cell--total">
          <div class="cell__head">
            <span class="cell__label">数据目录</span>
            <span class="cell__value">{{ formatBytes(totalDirsBytes) }}</span>
          </div>
          <span class="cell__subtext">
            {{
              data?.directories?.length ? `共 ${data.directories.length} 个子目录` : "暂无目录采样"
            }}
          </span>
          <span v-if="data?.directories?.length" class="cell__track cell__track--split">
            <span
              v-for="(dir, idx) in data.directories"
              :key="dir.path"
              v-show="dir.used_bytes > 0"
              class="cell__seg"
              :class="`tone--${dirTone(idx)}`"
              :style="{ flex: `${dir.used_bytes} 0 0%` }"
              :title="`${getDirLabel(cleanDataDirName(dir.path))}: ${formatBytes(dir.used_bytes)} (${dirPercent(dir.used_bytes)}%)`"
            />
          </span>
        </div>
        <div
          v-for="(dir, idx) in data?.directories ?? []"
          :key="dir.path"
          class="cell"
          :title="dir.path"
        >
          <div class="cell__head">
            <span class="cell__label cell__label--dot" :class="`tone--${dirTone(idx)}`">
              <span class="cell__dot" aria-hidden="true" />
              {{ getDirLabel(cleanDataDirName(dir.path)) }}
            </span>
            <span class="cell__value">{{ dirPercent(dir.used_bytes) }}<small>%</small></span>
          </div>
          <span class="cell__subtext cell__subtext--mono">
            {{ cleanDataDirName(dir.path) }} · {{ formatBytes(dir.used_bytes) }}
          </span>
          <span class="cell__track">
            <span
              class="cell__fill"
              :class="`tone--${dirTone(idx)}`"
              :style="{ width: `${dirPercent(dir.used_bytes)}%` }"
            />
          </span>
        </div>
      </div>
    </u-card-content>
  </u-card>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;
@use "@/lib/surface";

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
  padding: 2px 16px 14px;
}

/* Equal cells in a 4-column grid; rows divide the available height so the card is filled
   by information rather than by stretched whitespace. */
.metric-grid {
  height: 100%;
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  grid-auto-rows: minmax(0, 1fr);
  gap: 8px;
}

.cell {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 6px;
  min-width: 0;
  min-height: 0;
  padding: 12px 14px;
  border-radius: fn.use-var(radius, small);
  @include surface.glass(middle, 55%);

  &--total {
    /* Spans the rest of its row so the 12-slot grid fills exactly: 5 meters + this + 4 directories. */
    grid-column: span 3;
    background: color-mix(in srgb, fn.use-var(color, primary) 7%, transparent);
  }
}

.cell__head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
}

.cell__label {
  min-width: 0;
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
  font-weight: 600;
  line-height: 1.2;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;

  &--dot {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }
}

.cell__dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
  background: currentColor;
}

.cell__value {
  flex-shrink: 0;
  color: fn.use-var(text-color, title);
  font-size: 24px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 1;

  small {
    margin-left: 1px;
    font-size: 12px;
    font-weight: 600;
    opacity: 0.7;
  }
}

.cell__subtext {
  min-width: 0;
  color: fn.use-var(text-color, second);
  font-size: 10.5px;
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;

  &--mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  }
}

.cell__track {
  display: flex;
  gap: 2px;
  width: 100%;
  height: 6px;
  border-radius: 999px;
  overflow: hidden;
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 85%, fn.use-var(border, color));

  &--split {
    padding: 1px;
  }
}

.cell__fill {
  display: block;
  height: 100%;
  border-radius: 999px;
  background: currentColor;
  transition: width 0.3s ease;
}

.cell__seg {
  height: 100%;
  min-width: 3px;
  border-radius: 999px;
  background: currentColor;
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

@container (max-width: 560px) {
  .metric-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    grid-auto-rows: minmax(0, 1fr);
    gap: 6px;
  }

  .cell--total {
    grid-column: 1 / -1;
  }

  /* Compact cells keep the 2-column layout inside a card that is only ~510px tall in design. */
  .cell {
    padding: 6px 9px;
    gap: 3px;
  }

  /* The sub-line is decoration only; dropping it keeps five rows inside the card height. */
  .cell__subtext {
    display: none;
  }

  .cell__value {
    font-size: 16px;

    small {
      font-size: 9.5px;
    }
  }

  .cell__track {
    height: 5px;
  }
}

@container (max-width: 300px) {
  .metric-grid {
    grid-template-columns: 1fr;
  }
}
</style>
