<script setup lang="ts">
defineOptions({ name: "ProjectDetail" });

import { computed, onMounted, ref } from "vue";
import { message, UEmpty } from "@veltra/desktop";
import { useRoute } from "vue-router";

import { getProject } from "@/api/projects";
import type { ProductProject } from "@/api/types";
import { usePermission } from "@/composables/use-permission";
import { projectTabsFor, resolveProjectTabKey } from "../../composables/project-tabs";

import BugsPanel from "../../components/bugs-panel.vue";
import DocsPanel from "../../components/docs-panel.vue";
import IterationsPanel from "../../components/iterations-panel.vue";
import OverviewPanel from "../../components/overview-panel.vue";
import RequirementsPanel from "../../components/requirements-panel.vue";

const route = useRoute();
const { hasPermission } = usePermission();
const project = ref<ProductProject | null>(null);

function parseRouteId(raw: unknown): number | null {
  const value = Array.isArray(raw) ? raw[0] : raw;
  const id = typeof value === "number" ? value : Number(value);
  return Number.isSafeInteger(id) && id > 0 ? id : null;
}

// Pages are keyed by route.path, so path/id are fixed for this instance.
const projectID = parseRouteId(route.params.id);

const projectRole = computed(() => project.value?.my_role);
const canManageAll = computed(() => hasPermission("project_projects:manage_all"));
const tabs = computed(() => projectTabsFor(hasPermission));
const tab = computed(() => resolveProjectTabKey(route.query.tab, tabs.value));

async function load() {
  if (projectID == null) {
    project.value = null;
    return;
  }
  try {
    project.value = await getProject(projectID);
  } catch (error) {
    project.value = null;
    message.error(error instanceof Error ? error.message : "读取项目失败");
  }
}

onMounted(() => {
  void load();
});
</script>

<template>
  <div class="project-detail">
    <template v-if="project">
      <OverviewPanel v-if="tab === 'overview'" class="project-detail__panel" :project="project" />
      <RequirementsPanel
        v-else-if="tab === 'requirements'"
        class="project-detail__panel"
        :project="project"
        :project-role="projectRole"
        :manage-all="canManageAll"
      />
      <BugsPanel
        v-else-if="tab === 'bugs'"
        class="project-detail__panel"
        :project="project"
        :project-role="projectRole"
        :manage-all="canManageAll"
      />
      <IterationsPanel
        v-else-if="tab === 'iterations'"
        class="project-detail__panel"
        :project="project"
        :project-role="projectRole"
        :manage-all="canManageAll"
      />
      <DocsPanel
        v-else-if="tab === 'dev-docs'"
        class="project-detail__panel"
        doc-kind="dev"
        :project="project"
        :project-role="projectRole"
        :manage-all="canManageAll"
      />
      <DocsPanel
        v-else-if="tab === 'docs'"
        class="project-detail__panel"
        doc-kind="api"
        :project="project"
        :project-role="projectRole"
        :manage-all="canManageAll"
      />
    </template>
    <div v-else class="project-detail__empty">
      <u-empty text="项目不存在或无权访问" />
    </div>
  </div>
</template>

<style scoped lang="scss">
@use "@/lib/empty-center.scss" as empty;

.project-detail {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  gap: 12px;
}

.project-detail__panel {
  flex: 1;
  min-height: 0;
}

.project-detail__empty {
  @include empty.center(320px);
}
</style>
