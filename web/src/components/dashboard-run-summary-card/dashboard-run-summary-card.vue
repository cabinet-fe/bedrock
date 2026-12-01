<script setup lang="ts">
import type { Component } from "vue";
import { date } from "@cat-kit/core";
import { UCard, UCardContent, UCardHeader, UIcon } from "@veltra/desktop";
import { ArrowRight } from "@veltra/icons/normal";

import { formatDateTime } from "@/lib/datetime";
import { jobStatusLabel } from "@/lib/tag";

import type { DashboardRunItem } from "./index";

defineOptions({ name: "DashboardRunSummaryCard" });

const {
  title,
  icon,
  manageLabel,
  manageTitle,
  running,
  queued,
  successRate,
  hasData,
  clickableRunning = false,
  items,
} = defineProps<{
  title: string;
  icon: Component;
  manageLabel: string;
  manageTitle?: string;
  running?: number;
  queued?: number;
  successRate?: number;
  hasData: boolean;
  clickableRunning?: boolean;
  items: DashboardRunItem[];
}>();

const emit = defineEmits<{
  openRun: [id: number];
  showRunning: [];
  openJobs: [];
}>();

type StatusTone = "primary" | "success" | "danger" | "warning" | "muted";

function metricValue(value: number | undefined): string {
  return hasData && value != null ? String(value) : "—";
}

function formattedRate(): string {
  if (!hasData || successRate == null) return "—";
  return `${successRate.toFixed(1)}%`;
}

function rateWidth(): string {
  if (!hasData || (successRate ?? 0) <= 0) return "0%";
  return `${Math.min(100, Math.max(0, successRate ?? 0))}%`;
}

function statusTone(status: string): StatusTone {
  switch (status) {
    case "running":
      return "primary";
    case "success":
      return "success";
    case "failed":
      return "danger";
    case "queued":
    case "pending":
    case "cancelled":
    case "interrupted":
      return "warning";
    default:
      return "muted";
  }
}

function formatCompactTime(raw: string): string {
  if (!raw) return "—";
  const d = date(raw);
  if (Number.isNaN(d.timestamp)) return "—";
  const now = date();
  if (d.year === now.year && d.month === now.month && d.day === now.day) {
    return d.format("HH:mm");
  }
  if (d.year === now.year) {
    return d.format("MM-dd HH:mm");
  }
  return d.format("yyyy-MM-dd");
}
</script>

<template>
  <u-card class="tile">
    <u-card-header class="tile__header">
      <div class="tile__title-row">
        <u-icon class="tile__icon" :size="15" aria-hidden="true">
          <component :is="icon" />
        </u-icon>
        <h3 class="tile__title">{{ title }}</h3>
        <button type="button" class="tile__link-btn" :title="manageTitle" @click="emit('openJobs')">
          <span>{{ manageLabel }}</span>
          <u-icon :size="12"><ArrowRight /></u-icon>
        </button>
      </div>
    </u-card-header>

    <u-card-content class="tile__body">
      <div class="kpi-strip">
        <button
          v-if="clickableRunning && (running ?? 0) > 0"
          type="button"
          class="kpi-cell kpi-cell--btn"
          @click="emit('showRunning')"
        >
          <span class="kpi-cell__label">
            <span class="kpi-cell__pulse" aria-hidden="true" />
            运行中
          </span>
          <strong class="kpi-cell__val kpi-cell__val--primary">{{ metricValue(running) }}</strong>
        </button>
        <div v-else class="kpi-cell">
          <span class="kpi-cell__label">
            <span v-if="(running ?? 0) > 0" class="kpi-cell__pulse" aria-hidden="true" />
            运行中
          </span>
          <strong class="kpi-cell__val" :class="{ 'kpi-cell__val--primary': (running ?? 0) > 0 }">
            {{ metricValue(running) }}
          </strong>
        </div>

        <div class="kpi-cell">
          <span class="kpi-cell__label">排队</span>
          <strong class="kpi-cell__val" :class="{ 'kpi-cell__val--warning': (queued ?? 0) > 0 }">
            {{ metricValue(queued) }}
          </strong>
        </div>

        <div class="kpi-cell kpi-cell--rate">
          <span class="kpi-cell__label">成功率</span>
          <strong class="kpi-cell__val">{{ formattedRate() }}</strong>
          <span class="kpi-cell__bar" aria-hidden="true">
            <span
              class="kpi-cell__bar-fill"
              :class="{ 'is-active': hasData && (successRate ?? 0) > 0 }"
              :style="{ width: rateWidth() }"
            />
          </span>
        </div>
      </div>

      <div class="activity-area">
        <ul v-if="items.length > 0" class="run-list">
          <li v-for="item in items" :key="item.id" class="run-list__item">
            <button type="button" class="run-row" @click="emit('openRun', item.id)">
              <span
                class="run-row__dot"
                :class="[
                  `is-${statusTone(item.status)}`,
                  { 'is-pulsing': item.status === 'running' },
                ]"
                aria-hidden="true"
              />
              <span class="run-row__main">
                <span class="run-row__primary" :title="item.primary">{{ item.primary }}</span>
                <span v-if="item.secondary" class="run-row__secondary" :title="item.secondary">
                  · {{ item.secondary }}
                </span>
              </span>
              <span class="run-row__status" :class="`is-${statusTone(item.status)}`">
                {{ jobStatusLabel(item.status) }}
              </span>
              <span class="run-row__time" :title="formatDateTime(item.createdAt) || undefined">
                {{ formatCompactTime(item.createdAt) }}
              </span>
            </button>
          </li>
        </ul>
        <div v-else class="activity-empty">暂无活跃或近期运行</div>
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
}

.tile__icon {
  flex-shrink: 0;
  color: fn.use-var(text-color, assist);
}

.tile__title {
  flex: 1;
  min-width: 0;
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: fn.use-var(text-color, title);
  font-size: 14px;
  font-weight: 600;
}

.tile__link-btn {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 2px 6px;
  border: 0;
  border-radius: fn.use-var(radius, small);
  background: transparent;
  color: fn.use-var(text-color, assist);
  font-size: 11px;
  cursor: pointer;
  transition:
    color 0.15s ease,
    background 0.15s ease;

  &:hover {
    color: fn.use-var(color, primary);
    background: color-mix(in srgb, fn.use-var(color, primary) 10%, transparent);
  }
}

.tile__body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  padding: 0;
  overflow: hidden;
}

.kpi-strip {
  flex-shrink: 0;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  border-bottom: 1px solid color-mix(in srgb, fn.use-var(border, muted-color) 70%, transparent);
}

.kpi-cell {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 10px 14px;
  border: 0;
  background: transparent;
  color: inherit;
  text-align: left;

  &:not(:last-child) {
    border-right: 1px solid color-mix(in srgb, fn.use-var(border, muted-color) 70%, transparent);
  }

  &--btn {
    cursor: pointer;
    transition: background 0.15s ease;

    &:hover {
      background: fn.use-var(bg-color, hover);
    }
  }
}

.kpi-cell__label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: fn.use-var(text-color, second);
  font-size: 11px;
  line-height: 1.3;
}

.kpi-cell__pulse {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: fn.use-var(color, primary);
  animation: kpi-pulse 1.6s infinite ease-in-out;
}

.kpi-cell__val {
  color: fn.use-var(text-color, title);
  font-size: 22px;
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;

  &--primary {
    color: fn.use-var(color, primary);
  }

  &--warning {
    color: fn.use-var(color, warning);
  }
}

.kpi-cell__bar {
  position: absolute;
  inset-inline: 0;
  bottom: 0;
  height: 2px;
  background: color-mix(in srgb, fn.use-var(border, muted-color) 40%, transparent);
  overflow: hidden;
}

.kpi-cell__bar-fill {
  display: block;
  height: 100%;
  transition: width 0.2s ease;

  &.is-active {
    background: fn.use-var(color, success);
  }
}

.activity-area {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.run-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.run-list__item {
  border-bottom: 1px solid color-mix(in srgb, fn.use-var(border, muted-color) 55%, transparent);

  &:last-child {
    border-bottom: 0;
  }
}

.run-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 8px 14px;
  border: 0;
  background: transparent;
  color: inherit;
  font-size: 12px;
  text-align: left;
  cursor: pointer;
  transition: background 0.12s ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
  }
}

.run-row__dot {
  flex-shrink: 0;
  width: 7px;
  height: 7px;
  border-radius: 50%;

  &.is-primary {
    background: fn.use-var(color, primary);
  }

  &.is-success {
    background: fn.use-var(color, success);
  }

  &.is-danger {
    background: fn.use-var(color, danger);
  }

  &.is-warning {
    background: fn.use-var(color, warning);
  }

  &.is-muted {
    background: fn.use-var(text-color, assist);
  }

  &.is-pulsing {
    animation: kpi-pulse 1.6s infinite ease-in-out;
  }
}

.run-row__main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: 4px;
  overflow: hidden;
}

.run-row__primary {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: fn.use-var(text-color, title);
  font-weight: 500;
}

.run-row__secondary {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: fn.use-var(text-color, assist);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
}

.run-row__status {
  flex-shrink: 0;
  font-size: 11px;
  font-weight: 500;
  white-space: nowrap;

  &.is-primary {
    color: fn.use-var(color, primary);
  }

  &.is-success {
    color: fn.use-var(color, success);
  }

  &.is-danger {
    color: fn.use-var(color, danger);
  }

  &.is-warning {
    color: fn.use-var(color, warning);
  }

  &.is-muted {
    color: fn.use-var(text-color, assist);
  }
}

.run-row__time {
  flex-shrink: 0;
  color: fn.use-var(text-color, assist);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.activity-empty {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  color: fn.use-var(text-color, assist);
  font-size: 12px;
}

@keyframes kpi-pulse {
  0%,
  100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.4;
    transform: scale(0.8);
  }
}

@container (max-width: 340px) {
  .kpi-cell {
    padding: 8px 10px;
  }

  .kpi-cell__val {
    font-size: 18px;
  }

  .run-row__secondary {
    display: none;
  }
}

@container (max-width: 260px) {
  .run-row__status {
    display: none;
  }
}
</style>
