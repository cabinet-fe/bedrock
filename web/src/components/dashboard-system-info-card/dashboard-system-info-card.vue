<script setup lang="ts">
defineOptions({ name: "DashboardSystemInfoCard" });

import { computed } from "vue";
import { clipboard } from "@cat-kit/fe";
import { message, UCard, UCardContent, UCardHeader, UIcon } from "@veltra/desktop";
import { Copy, Server } from "@veltra/icons/normal";

import type { SystemInfo } from "@/api/types";
import { formatDateTime } from "@/lib/datetime";

const { data } = defineProps<{
  data: SystemInfo | null;
}>();

const platform = computed(() => {
  if (!data) return "—";
  return `${data.os} / ${data.arch}`;
});

const uptime = computed(() => {
  const start = data?.start_time;
  if (!start) return "—";
  const ms = Date.now() - new Date(start).getTime();
  if (!Number.isFinite(ms) || ms < 0) return "—";
  const totalHours = Math.floor(ms / 3_600_000);
  const days = Math.floor(totalHours / 24);
  const hours = totalHours % 24;
  const mins = Math.floor((ms % 3_600_000) / 60_000);
  if (days > 0) return `${days} 天 ${hours} 小时`;
  if (totalHours > 0) return `${totalHours} 小时 ${mins} 分`;
  return `${mins} 分钟`;
});

async function copyHostname() {
  if (!data?.hostname) return;
  try {
    await clipboard.copy(data.hostname);
    message.success("已复制主机名");
  } catch {
    message.info(data.hostname);
  }
}
</script>

<template>
  <u-card class="tile">
    <u-card-header class="tile__header">
      <div class="tile__title-row">
        <span class="tile__icon" aria-hidden="true">
          <u-icon :size="15"><Server /></u-icon>
        </span>
        <h3 class="tile__title">系统信息</h3>
        <span class="tile__version">{{ data?.version || "—" }}</span>
      </div>
    </u-card-header>

    <u-card-content class="tile__body">
      <dl class="spec-list">
        <div class="spec-row">
          <dt class="spec-row__key">主机名</dt>
          <dd class="spec-row__val">
            <button
              v-if="data?.hostname"
              type="button"
              class="spec-copy-btn"
              title="点击复制主机名"
              @click="copyHostname"
            >
              <span class="spec-copy-btn__text">{{ data.hostname }}</span>
              <u-icon :size="12" class="spec-copy-btn__icon"><Copy /></u-icon>
            </button>
            <span v-else>—</span>
          </dd>
        </div>
        <div class="spec-row">
          <dt class="spec-row__key">平台系统</dt>
          <dd class="spec-row__val spec-row__val--mono">{{ platform }}</dd>
        </div>
        <div class="spec-row">
          <dt class="spec-row__key">运行时</dt>
          <dd class="spec-row__val spec-row__val--mono">{{ data?.runtime || "—" }}</dd>
        </div>
        <div class="spec-row">
          <dt class="spec-row__key">已运行</dt>
          <dd class="spec-row__val spec-row__val--num">{{ uptime }}</dd>
        </div>
        <div class="spec-row">
          <dt class="spec-row__key">启动时间</dt>
          <dd class="spec-row__val spec-row__val--num">
            {{ formatDateTime(data?.start_time) || "—" }}
          </dd>
        </div>
      </dl>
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

.tile__version {
  flex-shrink: 0;
  padding: 1px 6px;
  border-radius: fn.use-var(radius, small);
  background: color-mix(in srgb, fn.use-var(border, muted-color) 45%, transparent);
  color: fn.use-var(text-color, second);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
  font-weight: 500;
}

.tile__body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 0 14px;
}

.spec-list {
  margin: 0;
  padding: 0;
}

.spec-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 0;
  border-bottom: 1px solid color-mix(in srgb, fn.use-var(border, muted-color) 60%, transparent);

  &:last-child {
    border-bottom: 0;
  }
}

.spec-row__key {
  flex-shrink: 0;
  color: fn.use-var(text-color, assist);
  font-size: 12px;
}

.spec-row__val {
  margin: 0;
  min-width: 0;
  color: fn.use-var(text-color, title);
  font-size: 12.5px;
  font-weight: 500;
  text-align: right;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;

  &--mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 12px;
  }

  &--num {
    font-variant-numeric: tabular-nums;
  }
}

.spec-copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  padding: 2px 4px;
  margin: -2px -4px;
  border: 0;
  border-radius: fn.use-var(radius, small);
  background: transparent;
  color: fn.use-var(text-color, title);
  font: inherit;
  cursor: pointer;
  transition:
    color 0.15s ease,
    background 0.15s ease;

  &:hover,
  &:focus-visible {
    color: fn.use-var(color, primary);
    background: color-mix(in srgb, fn.use-var(color, primary) 6%, transparent);
    outline: none;

    .spec-copy-btn__icon {
      color: fn.use-var(color, primary);
    }
  }
}

.spec-copy-btn__text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.spec-copy-btn__icon {
  flex-shrink: 0;
  color: fn.use-var(text-color, assist);
  transition: color 0.15s ease;
}
</style>
