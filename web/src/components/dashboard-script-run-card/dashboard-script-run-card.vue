<script setup lang="ts">
import { computed } from "vue";
import { Terminal } from "@veltra/icons/normal";

import type { ScriptRunSummary } from "@/api/types";
import {
  DashboardRunSummaryCard,
  type DashboardRunItem,
} from "@/components/dashboard-run-summary-card";

defineOptions({ name: "DashboardScriptRunCard" });

const { data } = defineProps<{
  data: ScriptRunSummary | null;
}>();

const emit = defineEmits<{
  openRun: [id: number];
  showRunning: [];
  openJobs: [];
}>();

const items = computed<DashboardRunItem[]>(() =>
  (data?.recent ?? []).map((run) => ({
    id: run.id,
    primary: run.job_name || `#${run.run_number}`,
    secondary: `#${run.run_number}`,
    status: run.status,
    createdAt: run.created_at,
  })),
);
</script>

<template>
  <DashboardRunSummaryCard
    title="脚本运行摘要"
    :icon="Terminal"
    accent="warning"
    manage-label="管理任务"
    manage-title="查看脚本任务"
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
