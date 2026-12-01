<script setup lang="ts">
import { computed } from "vue";
import { Build } from "@veltra/icons/normal";

import type { BuildSummary } from "@/api/types";
import {
  DashboardRunSummaryCard,
  type DashboardRunItem,
} from "@/components/dashboard-run-summary-card";

defineOptions({ name: "DashboardBuildCard" });

const { data } = defineProps<{
  data: BuildSummary | null;
}>();

const emit = defineEmits<{
  openRun: [id: number];
  showRunning: [];
  openJobs: [];
}>();

const items = computed<DashboardRunItem[]>(() =>
  (data?.recent ?? []).map((run) => ({
    id: run.id,
    primary: `#${run.build_number}`,
    secondary: run.branch || "默认分支",
    status: run.status,
    createdAt: run.created_at,
  })),
);
</script>

<template>
  <DashboardRunSummaryCard
    title="构建摘要"
    :icon="Build"
    manage-label="管理任务"
    manage-title="查看构建任务"
    :running="data?.running"
    :queued="data?.queued"
    :success-rate="data?.success_rate"
    :has-data="data != null"
    clickable-running
    :items="items"
    @open-run="emit('openRun', $event)"
    @show-running="emit('showRunning')"
    @open-jobs="emit('openJobs')"
  />
</template>
