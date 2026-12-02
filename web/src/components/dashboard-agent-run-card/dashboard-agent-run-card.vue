<script setup lang="ts">
import { computed } from "vue";
import { Agent } from "@veltra/icons/normal";

import type { AgentRunSummary } from "@/api/types";
import {
  DashboardRunSummaryCard,
  type DashboardRunItem,
} from "@/components/dashboard-run-summary-card";
import { triggerTypeLabel } from "@/lib/tag";

defineOptions({ name: "DashboardAgentRunCard" });

const { data } = defineProps<{
  data: AgentRunSummary | null;
}>();

const emit = defineEmits<{
  openRun: [id: number];
  openJobs: [];
}>();

const items = computed<DashboardRunItem[]>(() =>
  (data?.recent ?? []).map((run) => ({
    id: run.id,
    primary: run.agent_name || `#${run.id}`,
    secondary: triggerTypeLabel(run.trigger_type),
    status: run.status,
    createdAt: run.created_at,
  })),
);
</script>

<template>
  <DashboardRunSummaryCard
    title="智能体运行摘要"
    :icon="Agent"
    accent="success"
    manage-label="管理智能体"
    manage-title="查看智能体"
    :running="data?.running"
    :queued="data?.queued"
    :success-rate="data?.success_rate"
    :has-data="data != null"
    :clickable-running="false"
    :items="items"
    @open-run="emit('openRun', $event)"
    @open-jobs="emit('openJobs')"
  />
</template>
