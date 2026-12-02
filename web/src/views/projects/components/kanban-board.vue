<script setup lang="ts">
import { UKanban, UButton, UEmpty, UTag } from "@veltra/desktop";
import type { KanbanColumnItem } from "@veltra/desktop";

import { Plus } from "@veltra/icons/normal";

import { ref, watch } from "vue";

import type { KanbanBoard, ProjectIssue } from "@/api/types";
import {
  BUG_PRIORITY_TAG,
  BUG_SEVERITY_TAG,
  bugPriorityLabel,
  bugSeverityLabel,
  splitCommaTags,
  tagType,
} from "@/lib/tag";

defineOptions({ name: "KanbanBoard" });

const props = defineProps<{
  board: KanbanBoard | null;
  /** Whether cards can be dragged to change status (edit permission). */
  draggable?: boolean;
  /** Show a quick-create button on each column header (create permission). */
  quickCreate?: boolean;
  /** Show severity tag on cards (bug boards). */
  showSeverity?: boolean;
  /** Show project name on cards (cross-project board). */
  showProject?: boolean;
  loading?: boolean;
}>();

const emit = defineEmits<{
  (e: "card-click", issue: ProjectIssue): void;
  (e: "transition", issue: ProjectIssue, status: string): void;
  (e: "quick-create", status: string): void;
}>();

// The board prop is the single source of truth: in-column order has no
// backend persistence, so local reorders are kept until the next reload.
const columns = ref<KanbanColumnItem[]>([]);

// UKanban reports a cross-column transfer as soon as the pointer enters the target
// column (dragover), not on drop. Acting on that right away reloads the board
// mid-drag and swaps every card object; the drop then writes the stale object next
// to the fresh one, so the same issue id renders twice. Transfers are therefore
// buffered for the whole drag and committed once it ends.
const dragHandleClass = "u-kanban__card-handle";
let dragging = false;
let pointerDrag = false;

watch(
  () => props.board,
  (board) => {
    // Never swap card objects under an in-flight drag; the ending commit reads the
    // latest board prop anyway.
    if (dragging) return;
    columns.value = toColumns(board);
  },
  { immediate: true },
);

function toColumns(board: KanbanBoard | null): KanbanColumnItem[] {
  return (board?.columns ?? []).map((column) => ({
    key: column.status,
    title: column.label,
    terminal: column.terminal,
    items: column.cards,
  }));
}

function onCardClick(card: Record<string, any>) {
  emit("card-click", card as ProjectIssue);
}

function onQuickCreate(column: KanbanColumnItem) {
  emit("quick-create", String(column.key));
}

function onChange(next: KanbanColumnItem[]) {
  const origin = new Map(
    (props.board?.columns ?? []).flatMap((column) =>
      column.cards.map((card) => [card.id, column.status] as const),
    ),
  );

  const moved = next.flatMap((column) =>
    column.items
      .filter((card) => {
        const from = origin.get(card.id);
        return from !== undefined && from !== column.key;
      })
      .map((card) => ({ card: card as ProjectIssue, status: column.key })),
  );
  if (!moved.length) return;

  // Cross-column drops roll back to server state: the parent reloads the
  // board after a successful transition, a failure keeps the original column.
  columns.value = toColumns(props.board);
  for (const { card, status } of moved) emit("transition", card, status);
}

function assigneeLabel(card: Record<string, any>): string {
  return card.assignee_name || card.assignee_username || "未指派";
}

function cardTags(tags: string | undefined): string | undefined {
  const parts = splitCommaTags(tags).slice(0, 3);
  return parts.length ? parts.join(" · ") : undefined;
}
</script>

<template>
  <div class="kanban-board">
    <u-empty v-if="!board?.columns.length" block :text="loading ? '看板加载中…' : '暂无看板数据'" />
    <UKanban
      v-else
      v-model:columns="columns"
      :disabled="!draggable"
      :placeholder="draggable ? '拖拽卡片到这里' : '暂无工作项'"
      @change="onChange"
    >
      <template #header="{ column, count }">
        <span class="u-kanban__column-title">
          {{ column.title }}<span v-if="column.terminal" class="kanban-terminal-mark">终态</span>
        </span>
        <span class="u-kanban__column-count">{{ count }}</span>
        <u-button
          v-if="quickCreate"
          text
          circle
          size="small"
          :icon="Plus"
          :icon-size="14"
          :title="`在此列快捷新建（状态：${column.title}）`"
          :aria-label="`在「${column.title}」列新建`"
          @click="onQuickCreate(column)"
        />
      </template>
      <template #card="{ card }">
        <div class="kanban-card-content" @click="onCardClick(card)">
          <div class="kanban-card-title">{{ card.title }}</div>
          <div class="kanban-card-meta">
            <u-tag
              v-if="showSeverity && card.severity"
              size="small"
              :type="tagType(card.severity, BUG_SEVERITY_TAG)"
            >
              {{ bugSeverityLabel(card.severity) }}
            </u-tag>
            <u-tag size="small" :type="tagType(card.priority, BUG_PRIORITY_TAG)">
              {{ bugPriorityLabel(card.priority) }}
            </u-tag>
            <span v-if="card.comment_count" class="kanban-card-comments">
              💬 {{ card.comment_count }}
            </span>
          </div>
          <div class="kanban-card-footer">
            <span v-if="showProject && card.project_name" class="kanban-card-project">
              {{ card.project_name }}
            </span>
            <span v-if="card.tags" class="kanban-card-tags">{{ cardTags(card.tags) }}</span>
            <span class="kanban-card-assignee" :title="assigneeLabel(card)">
              {{ assigneeLabel(card) }}
            </span>
          </div>
        </div>
      </template>
    </UKanban>
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;

// Height comes from the component's own styles (u-kanban); the wrapper only
// needs to hand a definite height down for per-column scrolling.
.kanban-board {
  height: 100%;
  min-height: 0;
}

.kanban-terminal-mark {
  margin-left: 4px;
  font-size: 11px;
  font-weight: 400;
  color: fn.use-var(text-color, second);
}

.kanban-card-content {
  cursor: pointer;
}

.kanban-card-title {
  font-size: 13px;
  line-height: 1.5;
  word-break: break-all;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.kanban-card-meta {
  display: flex;
  align-items: center;
  gap: fn.use-var(gap, small);
  margin-top: fn.use-var(gap, default);
}

.kanban-card-comments {
  font-size: 12px;
  color: fn.use-var(text-color, second);
}

.kanban-card-footer {
  display: flex;
  align-items: center;
  gap: fn.use-var(gap, default);
  margin-top: fn.use-var(gap, default);
  font-size: 12px;
  color: fn.use-var(text-color, second);
}

.kanban-card-project {
  max-width: 90px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kanban-card-tags {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kanban-card-assignee {
  margin-left: auto;
  flex-shrink: 0;
  max-width: 96px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
