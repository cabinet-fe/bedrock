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
      <dl class="spec-grid">
        <div class="spec-item spec-item--wide">
          <dt class="spec-item__key">主机名</dt>
          <dd class="spec-item__val">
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
        <div class="spec-item">
          <dt class="spec-item__key">平台系统</dt>
          <dd class="spec-item__val spec-item__val--mono">{{ platform }}</dd>
        </div>
        <div class="spec-item">
          <dt class="spec-item__key">运行时</dt>
          <dd class="spec-item__val spec-item__val--mono">{{ data?.runtime || "—" }}</dd>
        </div>
        <div class="spec-item">
          <dt class="spec-item__key">已运行</dt>
          <dd class="spec-item__val spec-item__val--num">{{ uptime }}</dd>
        </div>
        <div class="spec-item">
          <dt class="spec-item__key">启动时间</dt>
          <dd class="spec-item__val spec-item__val--num">
            {{ formatDateTime(data?.start_time) || "—" }}
          </dd>
        </div>
      </dl>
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
  padding: 13px 16px 8px;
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
  background: rgba(var(--u-color-info-rgb), var(--u-alpha-subtle));
  color: fn.use-var(color, info);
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

.tile__version {
  flex-shrink: 0;
  padding: 2px 7px;
  border-radius: fn.use-var(radius, small);
  border: 1px solid fn.use-var(border, color);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 75%, transparent);
  color: fn.use-var(text-color, main);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11.5px;
  font-weight: 500;
}

.tile__body.u-card__content {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  padding: 2px 16px 14px;
}

.spec-grid {
  flex: 1;
  min-height: 0;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-auto-rows: minmax(0, 1fr);
  gap: 8px;
}

.spec-item {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  min-width: 0;
  min-height: 0;
  padding: 12px 14px;
  border-radius: fn.use-var(radius, small);
  @include surface.glass(middle, 55%);

  /* Hostname spans the row so the pair layout never leaves a hole. */
  &--wide {
    grid-column: 1 / -1;
  }
}

.spec-item__key {
  flex-shrink: 0;
  color: fn.use-var(text-color, second);
  font-size: 11px;
  line-height: 1.2;
}

.spec-item__val {
  margin: 0;
  min-width: 0;
  color: fn.use-var(text-color, title);
  font-size: 19px;
  font-weight: 600;
  line-height: 1.2;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;

  &--mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 16px;
    font-weight: 500;
  }

  &--num {
    font-variant-numeric: tabular-nums;
  }
}

.spec-copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  padding: 1px 6px;
  margin: -1px -6px -1px 0;
  border: 1px solid transparent;
  border-radius: fn.use-var(radius, small);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 75%, transparent);
  color: fn.use-var(text-color, title);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  transition:
    color 0.15s ease,
    border-color 0.15s ease,
    background 0.15s ease;

  &:hover,
  &:focus-visible {
    color: fn.use-var(color, primary-text);
    border-color: color-mix(in srgb, fn.use-var(color, primary) 35%, fn.use-var(border, color));
    background: fn.use-var(bg-color, hover);
    outline: none;

    .spec-copy-btn__icon {
      color: fn.use-var(color, primary-text);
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
  color: fn.use-var(text-color, second);
  transition: color 0.15s ease;
}

@container (max-width: 560px) {
  .spec-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    grid-auto-rows: minmax(56px, auto);
  }
}

@container (max-width: 300px) {
  .spec-grid {
    grid-template-columns: 1fr;
  }
}
</style>
