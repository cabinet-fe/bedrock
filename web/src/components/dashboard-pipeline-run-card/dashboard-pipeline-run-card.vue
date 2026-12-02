<script setup lang="ts">
import { computed } from "vue";
import { GitBranch } from "@veltra/icons/normal";

import type { PipelineRunSummary } from "@/api/types";
import {
  DashboardRunSummaryCard,
  type DashboardRunItem,
} from "@/components/dashboard-run-summary-card";

defineOptions({ name: "DashboardPipelineRunCard" });

const { data } = defineProps<{
  data: PipelineRunSummary | null;
}>();

const emit = defineEmits<{
  openRun: [id: number];
  showRunning: [];
  openJobs: [];
}>();

const items = computed<DashboardRunItem[]>(() =>
  (data?.recent ?? []).map((run) => ({
    id: run.id,
    primary: run.pipeline_name || `#${run.run_number}`,
    secondary: `#${run.run_number}`,
    status: run.status,
    createdAt: run.created_at,
  })),
);
</script>

<template>
  <DashboardRunSummaryCard
    title="流水线运行摘要"
    :icon="GitBranch"
    accent="info"
    manage-label="管理流水线"
    manage-title="查看流水线"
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
