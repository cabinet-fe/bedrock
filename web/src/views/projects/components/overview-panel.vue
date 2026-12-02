<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { Calendar, Checklist, TriangleAlert } from "@veltra/icons/normal";
import { UEmpty, UIcon, UTag } from "@veltra/desktop";

import {
  listProjectBugs,
  listProjectIterations,
  listMembers,
  listRequirements,
} from "@/api/projects";
import type { ProductProject } from "@/api/types";
import { usePermission } from "@/composables/use-permission";
import { formatDateTime } from "@/lib/datetime";

type StatKey = "requirements" | "bugs" | "iterations";

type StatCard = {
  key: StatKey;
  label: string;
  total: number | null;
  error: boolean;
};

const STAT_ICON = {
  requirements: Checklist,
  bugs: TriangleAlert,
  iterations: Calendar,
};

const VISIBILITY_LABEL: Record<ProductProject["status"] | string, string> = {
  active: "运行中",
  archived: "已归档",
};

const props = defineProps<{ project: ProductProject }>();

const router = useRouter();
const { hasPermission } = usePermission();

const loading = ref(true);
const stats = ref<StatCard[]>([]);
const memberCount = ref<number | null>(null);

const projectTags = computed(() =>
  props.project.tags
    .split(",")
    .map((t) => t.trim())
    .filter(Boolean),
);

const headerMeta = computed(() => {
  const items: string[] = [];
  if (props.project.slug) items.push(props.project.slug);
  items.push(props.project.is_public ? "公开" : "私有");
  items.push(VISIBILITY_LABEL[props.project.status] ?? props.project.status);
  if (memberCount.value != null) items.push(`${memberCount.value} 名成员`);
  items.push(`创建于 ${formatDateTime(props.project.created_at) || "—"}`);
  return items;
});

async function settleTotal(
  key: StatKey,
  label: string,
  loader: () => Promise<number>,
): Promise<StatCard> {
  try {
    return { key, label, total: await loader(), error: false };
  } catch {
    return { key, label, total: null, error: true };
  }
}

async function loadStats() {
  const tasks: Promise<StatCard>[] = [];
  if (hasPermission("project_requirements:view")) {
    tasks.push(
      settleTotal(
        "requirements",
        "需求",
        async () =>
          (await listRequirements(props.project.id, { page: 1, page_size: 1 })).total ?? 0,
      ),
    );
  }
  if (hasPermission("project_bugs:view")) {
    tasks.push(
      settleTotal(
        "bugs",
        "缺陷",
        async () => (await listProjectBugs(props.project.id, { page: 1, page_size: 1 })).total ?? 0,
      ),
    );
  }
  if (hasPermission("project_projects:view")) {
    tasks.push(
      settleTotal(
        "iterations",
        "迭代",
        async () => (await listProjectIterations(props.project.id)).length,
      ),
    );
  }
  stats.value = await Promise.all(tasks);
}

async function loadMembers() {
  if (!hasPermission("project_projects:view")) return;
  try {
    const members = await listMembers(props.project.id);
    memberCount.value = members.length;
  } catch {
    memberCount.value = null;
  }
}

onMounted(async () => {
  loading.value = true;
  await Promise.all([loadStats(), loadMembers()]);
  loading.value = false;
});

/** Stats open the matching view of this project, never a cross-module path. */
function openStat(card: StatCard) {
  void router.replace({ query: { tab: card.key } });
}
</script>

<template>
  <div v-loading="loading" class="overview-panel">
    <!-- 项目头部：名称 / 描述 / 关键元信息 -->
    <header class="overview-panel__header">
      <div class="overview-panel__title-row">
        <h2 class="overview-panel__title">{{ project.name }}</h2>
        <u-tag v-if="project.status === 'archived'" size="small" type="warning">已归档</u-tag>
      </div>
      <p v-if="project.description" class="overview-panel__desc">{{ project.description }}</p>
      <div class="overview-panel__meta">
        <span v-for="(m, i) in headerMeta" :key="i" class="overview-panel__meta-item">{{ m }}</span>
        <template v-if="projectTags.length">
          <u-tag v-for="t in projectTags" :key="t" size="small" type="info">{{ t }}</u-tag>
        </template>
      </div>
    </header>

    <!-- 协作概览：项目自身的工作项统计 -->
    <section class="overview-panel__section">
      <h3 class="overview-panel__section-title">协作概览</h3>
      <div v-if="stats.length" class="overview-panel__stats">
        <button
          v-for="card in stats"
          :key="card.key"
          type="button"
          class="overview-panel__stat"
          @click="openStat(card)"
        >
          <span class="overview-panel__stat-icon" aria-hidden="true">
            <u-icon :size="16"><component :is="STAT_ICON[card.key]" /></u-icon>
          </span>
          <span class="overview-panel__stat-body">
            <span class="overview-panel__stat-label">{{ card.label }}</span>
            <span class="overview-panel__stat-value">
              <template v-if="card.error">—</template>
              <template v-else>{{ card.total ?? 0 }}</template>
            </span>
          </span>
        </button>
      </div>
      <div v-else class="overview-panel__empty">
        <u-empty text="暂无可展示的工作项" />
      </div>
    </section>
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;
@use "@/lib/surface";
@use "@/lib/empty-center.scss" as empty;

.overview-panel {
  display: flex;
  flex-direction: column;
  gap: 24px;
  min-height: 0;
  height: 100%;
  overflow: auto;
  padding: 4px 4px 16px;
}

.overview-panel__header {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.overview-panel__title-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.overview-panel__title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: fn.use-var(text-color, title);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.overview-panel__desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: fn.use-var(text-color, second);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.overview-panel__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 14px;
  font-size: 12px;
  color: fn.use-var(text-color, assist);
}

.overview-panel__meta-item {
  white-space: nowrap;
}

.overview-panel__section {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-height: 0;
}

.overview-panel__section-title {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
  color: fn.use-var(text-color, title);
}

.overview-panel__stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 10px;
}

.overview-panel__stat {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 12px 14px;
  border: fn.use-var(border, muted);
  border-radius: fn.use-var(radius, default);
  @include surface.glass(top, 70%);
  color: inherit;
  cursor: pointer;
  text-align: left;
  transition: background 0.15s ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
  }
}

.overview-panel__stat-icon {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: fn.use-var(radius, default);
  background: color-mix(in srgb, fn.use-var(color, primary) 14%, transparent);
  color: fn.use-var(color, primary);
}

.overview-panel__stat-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.overview-panel__stat-label {
  font-size: 12px;
  color: fn.use-var(text-color, assist);
}

.overview-panel__stat-value {
  font-size: 22px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  line-height: 1.15;
  color: fn.use-var(text-color, title);
}

.overview-panel__empty {
  @include empty.center(120px);
}
</style>
