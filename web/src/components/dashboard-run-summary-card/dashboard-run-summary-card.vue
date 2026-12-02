<script setup lang="ts">
import type { Component } from "vue";
import { date } from "@cat-kit/core";
import { UCard, UCardContent, UCardHeader, UIcon } from "@veltra/desktop";
import { ArrowRight } from "@veltra/icons/normal";

import { formatDateTime } from "@/lib/datetime";
import { jobStatusLabel } from "@/lib/tag";

import type { DashboardCardAccent, DashboardRunItem } from "./index";

defineOptions({ name: "DashboardRunSummaryCard" });

const {
  title,
  icon,
  accent = "primary",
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
  accent?: DashboardCardAccent;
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

function rateTone(): "success" | "warning" | "none" {
  if (!hasData || (successRate ?? 0) <= 0) return "none";
  return (successRate ?? 0) >= 80 ? "success" : "warning";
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
        <span class="tile__icon" :class="`tile__icon--${accent}`" aria-hidden="true">
          <u-icon :size="15">
            <component :is="icon" />
          </u-icon>
        </span>
        <h3 class="tile__title">{{ title }}</h3>
        <button type="button" class="tile__link-btn" :title="manageTitle" @click="emit('openJobs')">
          <span>{{ manageLabel }}</span>
          <u-icon :size="12"><ArrowRight /></u-icon>
        </button>
      </div>
    </u-card-header>

    <u-card-content class="tile__body">
      <div class="kpi-band">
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
          <strong
            class="kpi-cell__val"
            :class="{
              'kpi-cell__val--primary': (running ?? 0) > 0,
              'kpi-cell__val--muted': !hasData || (running ?? 0) === 0,
            }"
          >
            {{ metricValue(running) }}
          </strong>
        </div>

        <div class="kpi-cell">
          <span class="kpi-cell__label">排队</span>
          <strong
            class="kpi-cell__val"
            :class="{
              'kpi-cell__val--warning': (queued ?? 0) > 0,
              'kpi-cell__val--muted': !hasData || (queued ?? 0) === 0,
            }"
          >
            {{ metricValue(queued) }}
          </strong>
        </div>

        <div class="kpi-cell kpi-cell--rate">
          <span class="kpi-cell__label">成功率</span>
          <strong
            class="kpi-cell__val"
            :class="{
              'kpi-cell__val--success': rateTone() === 'success',
              'kpi-cell__val--warning': rateTone() === 'warning',
              'kpi-cell__val--muted': rateTone() === 'none',
            }"
          >
            {{ formattedRate() }}
          </strong>
          <span class="kpi-cell__track" aria-hidden="true">
            <span
              class="kpi-cell__fill"
              :class="`is-${rateTone()}`"
              :style="{ width: rateWidth() }"
            />
          </span>
        </div>
      </div>

      <div class="activity-area">
        <template v-if="items.length > 0">
          <div class="activity-head">
            <span class="activity-head__title">最近运行</span>
            <span class="activity-head__count">{{ items.length }} 条</span>
          </div>
          <ul class="run-list">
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
                    {{ item.secondary }}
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
        </template>
        <div v-else class="activity-empty">
          <span class="activity-empty__icon" aria-hidden="true">
            <u-icon :size="15">
              <component :is="icon" />
            </u-icon>
          </span>
          <span class="activity-empty__text">暂无近期运行记录</span>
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

  &--primary {
    background: rgba(var(--u-color-primary-rgb), var(--u-alpha-subtle));
    color: fn.use-var(color, primary-text);
  }

  &--info {
    background: rgba(var(--u-color-info-rgb), var(--u-alpha-subtle));
    color: fn.use-var(color, info);
  }

  &--warning {
    background: rgba(var(--u-color-warning-rgb), var(--u-alpha-subtle));
    color: fn.use-var(color, warning);
  }

  &--success {
    background: rgba(var(--u-color-success-rgb), var(--u-alpha-subtle));
    color: fn.use-var(color, success);
  }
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
  line-height: 1.3;
}

.tile__link-btn {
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
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 0 16px 14px;
  overflow: hidden;
}

.kpi-band {
  flex-shrink: 0;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  padding: 9px 4px;
  border-radius: fn.use-var(radius, default);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 68%, transparent);
}

.kpi-cell {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  gap: 3px;
  min-width: 0;
  padding: 2px 12px;
  border: 0;
  border-radius: fn.use-var(radius, small);
  background: transparent;
  color: inherit;
  text-align: left;

  & + &::before {
    content: "";
    position: absolute;
    left: 0;
    top: 50%;
    transform: translateY(-50%);
    width: 1px;
    height: 26px;
    background: fn.use-var(border, color);
  }

  &--btn {
    cursor: pointer;
    transition: background 0.15s ease;

    &:hover,
    &:focus-visible {
      background: fn.use-var(bg-color, hover);
      outline: none;
    }
  }
}

.kpi-cell__label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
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
  font-size: 20px;
  font-weight: 700;
  line-height: 1.15;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;

  &--primary {
    color: fn.use-var(color, primary-text);
  }

  &--warning {
    color: fn.use-var(color, warning);
  }

  &--success {
    color: fn.use-var(color, success);
  }

  &--muted {
    color: fn.use-var(text-color, main);
  }
}

.kpi-cell__track {
  display: block;
  width: 100%;
  height: 4px;
  margin-top: 4px;
  border-radius: 999px;
  background: color-mix(in srgb, fn.use-var(border, color) 85%, transparent);
  overflow: hidden;
}

.kpi-cell__fill {
  display: block;
  height: 100%;
  border-radius: 999px;
  transition: width 0.25s ease;

  &.is-success {
    background: fn.use-var(color, success);
  }

  &.is-warning {
    background: fn.use-var(color, warning);
  }
}

.activity-area {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.activity-head {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 2px 4px;
}

.activity-head__title {
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
  font-weight: 500;
}

.activity-head__count {
  color: fn.use-var(text-color, placeholder);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.run-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.run-list__item {
  min-width: 0;
}

.run-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 6px 8px;
  border: 0;
  border-radius: fn.use-var(radius, small);
  background: transparent;
  color: inherit;
  font-size: 12.5px;
  text-align: left;
  cursor: pointer;
  transition: background 0.14s ease;

  &:hover,
  &:focus-visible {
    background: fn.use-var(bg-color, hover);
    outline: none;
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
    background: fn.use-var(text-color, placeholder);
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
  gap: 6px;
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
  color: fn.use-var(text-color, second);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
}

.run-row__status {
  flex-shrink: 0;
  font-size: 11.5px;
  font-weight: 500;
  white-space: nowrap;

  &.is-primary {
    color: fn.use-var(color, primary-text);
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
    color: fn.use-var(text-color, second);
  }
}

.run-row__time {
  flex-shrink: 0;
  color: fn.use-var(text-color, second);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.activity-empty {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 10px 12px;
  border-radius: fn.use-var(radius, default);
  border: 1px dashed fn.use-var(border, color);
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 28%, transparent);
}

.activity-empty__icon {
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: color-mix(in srgb, fn.use-var(bg-color, bottom) 85%, transparent);
  color: fn.use-var(text-color, second);
}

.activity-empty__text {
  color: fn.use-var(text-color, second);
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
  .tile__body.u-card__content {
    padding: 0 12px 12px;
  }

  .kpi-cell {
    padding: 2px 8px;
  }

  .kpi-cell__val {
    font-size: 17px;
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
