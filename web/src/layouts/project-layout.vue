<script setup lang="ts">
defineOptions({ name: "ProjectLayout" });

import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { UIcon, USelect } from "@veltra/desktop";
import { ArrowLeft, Folder } from "@veltra/icons/normal";

import { listProjects } from "@/api/projects";
import type { ProductProject } from "@/api/types";
import { usePermission } from "@/composables/use-permission";
import { projectTabsFor, resolveProjectTabKey } from "@/views/projects/composables/project-tabs";

const route = useRoute();
const router = useRouter();
const { hasPermission } = usePermission();

function parseRouteId(raw: unknown): number | null {
  const value = Array.isArray(raw) ? raw[0] : raw;
  const id = typeof value === "number" ? value : Number(value);
  return Number.isSafeInteger(id) && id > 0 ? id : null;
}

/** Hall = project list / cross-project bugs / the pick-one-project entries. */
const projectID = computed(() =>
  route.name === "project-detail" ? parseRouteId(route.params.id) : null,
);
const inProjectSpace = computed(() => projectID.value != null);

const hallViews = computed(() =>
  [
    {
      key: "projects",
      label: "全部项目",
      path: "/project/projects",
      permission: "project_projects:view",
    },
    { key: "bugs", label: "跨项目缺陷", path: "/project/bugs", permission: "project_bugs:view" },
  ].filter((view) => hasPermission(view.permission)),
);
const hallActivePath = computed(() =>
  route.path === "/project/bugs" ? "/project/bugs" : "/project/projects",
);

const tabs = computed(() => projectTabsFor(hasPermission));
const activeTab = computed(() => resolveProjectTabKey(route.query.tab, tabs.value));

const projects = ref<ProductProject[]>([]);
const projectOptions = computed(() => projects.value.map((p) => ({ label: p.name, value: p.id })));
const currentProjectName = computed(
  () => projects.value.find((p) => p.id === projectID.value)?.name,
);

async function loadProjects() {
  try {
    const res = await listProjects({ page: 1, page_size: 100 });
    projects.value = res.items ?? [];
  } catch {
    // Switcher stays empty; the space itself still renders its own view
    projects.value = [];
  }
}

function goHall() {
  void router.push("/project/projects");
}

/** Switching projects keeps the current view when the target user-level permission set allows it. */
function switchProject(next: unknown) {
  const id = Number(next);
  if (!Number.isSafeInteger(id) || id <= 0 || id === projectID.value) return;
  const query: Record<string, string> = { tab: activeTab.value };
  void router.push({ name: "project-detail", params: { id }, query });
}

function goTab(key: string) {
  if (key === route.query.tab) return;
  // Work-item deep links belong to one view only; drop them when the view changes
  const { issue_id: _issue, bug_id: _bug, ...rest } = route.query;
  void router.replace({ query: { ...rest, tab: key } });
}

// Keep `?tab=` canonical so the left nav, the panel and the URL never disagree.
watch(
  () => [inProjectSpace.value, route.query.tab, activeTab.value] as const,
  () => {
    if (!inProjectSpace.value || route.query.tab === activeTab.value) return;
    void router.replace({ query: { ...route.query, tab: activeTab.value } });
  },
  { immediate: true },
);

watch(
  inProjectSpace,
  (active) => {
    if (active && projects.value.length === 0) void loadProjects();
  },
  { immediate: true },
);
</script>

<template>
  <div class="project-shell">
    <!-- Hall: no sidebar, only a quiet section sub-nav above the page -->
    <template v-if="!inProjectSpace">
      <nav v-if="hallViews.length" class="hall-nav" aria-label="项目管理视图">
        <button
          v-for="view in hallViews"
          :key="view.key"
          type="button"
          class="hall-nav__item"
          :class="{ 'is-active': hallActivePath === view.path }"
          @click="router.push(view.path)"
        >
          {{ view.label }}
        </button>
      </nav>
      <router-view v-slot="{ Component, route: viewRoute }">
        <component :is="Component" :key="viewRoute.path" class="hall-page" />
      </router-view>
    </template>

    <!-- Single project space: dedicated left nav + project switcher -->
    <div v-else class="project-space">
      <aside class="project-space__side">
        <button type="button" class="project-space__back" @click="goHall">
          <u-icon :size="14">
            <ArrowLeft />
          </u-icon>
          返回项目大厅
        </button>

        <div class="project-space__switcher">
          <span class="project-space__switcher-label">
            当前项目
            <u-icon :size="12"><Folder /></u-icon>
          </span>
          <u-select
            :model-value="projectID"
            :options="projectOptions"
            :text="currentProjectName ?? ''"
            placeholder="选择项目"
            filterable
            @update:model-value="switchProject"
          />
        </div>

        <nav class="space-nav" aria-label="项目内视图">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            class="space-nav__item"
            :class="{ 'is-active': tab.key === activeTab }"
            @click="goTab(tab.key)"
          >
            <u-icon :size="15">
              <component :is="tab.icon" />
            </u-icon>
            <span>{{ tab.label }}</span>
          </button>
        </nav>
      </aside>

      <div class="project-space__main">
        <router-view v-slot="{ Component, route: viewRoute }">
          <component :is="Component" :key="viewRoute.path" class="space-page" />
        </router-view>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;
@use "@/lib/surface";

.project-shell {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  min-width: 0;
  gap: 12px;
}

/* ── Hall state ── */
.hall-nav {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 4px;
}

.hall-nav__item {
  position: relative;
  height: 30px;
  padding: 0 12px;
  border: 0;
  border-radius: fn.use-var(radius, default);
  background: transparent;
  color: fn.use-var(text-color, second);
  font-size: fn.use-var(font-size-main, default);
  cursor: pointer;
  transition:
    background-color var(--u-transition-fast) ease,
    color var(--u-transition-fast) ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
    color: fn.use-var(text-color, title);
  }

  &.is-active {
    color: fn.use-var(color, primary);
    background: color-mix(in srgb, fn.use-var(color, primary) 12%, transparent);
  }
}

.hall-page {
  flex: 1;
  min-height: 0;
  min-width: 0;
}

/* ── Single project space ── */
.project-space {
  display: flex;
  gap: 14px;
  flex: 1;
  min-height: 0;
  min-width: 0;
}

.project-space__side {
  --side-width: 208px;

  flex-shrink: 0;
  width: var(--side-width);
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: 0;
  padding: 12px;
  border: fn.use-var(border, muted);
  border-radius: fn.use-var(radius, large);
  @include surface.glass(top, 62%);
  overflow: auto;
}

.project-space__back {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  padding: 4px 6px;
  border: 0;
  border-radius: fn.use-var(radius, small);
  background: transparent;
  color: fn.use-var(text-color, second);
  font-size: fn.use-var(font-size-assist, small);
  cursor: pointer;
  transition: all var(--u-transition-fast) ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
    color: fn.use-var(text-color, title);
  }
}

.project-space__switcher {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.project-space__switcher-label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: fn.use-var(font-size-assist, small);
  color: fn.use-var(text-color, assist);
  letter-spacing: 0.02em;
}

.space-nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-top: 6px;
  border-top: 1px solid color-mix(in srgb, fn.use-var(border, muted-color) 55%, transparent);
}

.space-nav__item {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  height: 34px;
  padding: 0 10px;
  border: 0;
  border-radius: fn.use-var(radius, default);
  background: transparent;
  color: fn.use-var(text-color, second);
  font-size: fn.use-var(font-size-main, default);
  text-align: left;
  cursor: pointer;
  transition:
    background-color var(--u-transition-fast) ease,
    color var(--u-transition-fast) ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
    color: fn.use-var(text-color, title);
  }

  &.is-active {
    color: fn.use-var(color, primary);
    background: color-mix(in srgb, fn.use-var(color, primary) 12%, transparent);
    font-weight: 500;
  }
}

.project-space__main {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.space-page {
  flex: 1;
  min-height: 0;
  min-width: 0;
}
</style>
