<script setup lang="ts">
import { computed, nextTick, reactive, useTemplateRef, watch } from "vue";
import { useRouter } from "vue-router";
import { UAction, UButton, UDialog, UTag } from "@veltra/desktop";

import ProTable, { defineProTableColumns } from "@/components/pro-table";
import type { BuildRun, PipelineRun, ScriptRun } from "@/api/types";
import { formatDateTime, formatDurationBetween, formatDurationMs } from "@/lib/datetime";
import {
  BUILD_STAGE_TAG,
  JOB_STATUS_TAG,
  TRIGGER_TYPE_TAG,
  buildStageLabel,
  jobStatusLabel,
  tagType,
  triggerTypeLabel,
} from "@/lib/tag";

export type RunHistoryKind = "build" | "script" | "pipeline";

const buildColumns = defineProTableColumns([
  { key: "build_number", name: "#" },
  { key: "status", name: "状态", width: 100, align: "center" },
  { key: "stage", name: "阶段", width: 100, align: "center" },
  { key: "branch", name: "分支" },
  { key: "trigger_type", name: "触发", width: 100, align: "center" },
  {
    key: "duration_ms",
    name: "运行时间",
    width: 110,
    align: "center",
    render: ({ val }) => formatDurationMs(val as number) || "—",
  },
  {
    key: "created_at",
    name: "创建时间",
    width: 170,
    align: "center",
    sortable: true,
    render: ({ val }) => formatDateTime(val),
  },
  { key: "action", name: "操作", width: 120, align: "center", fixed: "right" },
]);

const scriptColumns = defineProTableColumns([
  { key: "run_number", name: "#" },
  { key: "status", name: "状态", width: 100, align: "center" },
  { key: "trigger_type", name: "触发", width: 100, align: "center" },
  {
    key: "duration_ms",
    name: "运行时间",
    width: 110,
    align: "center",
    render: ({ val }) => formatDurationMs(val as number) || "—",
  },
  {
    key: "created_at",
    name: "创建时间",
    width: 170,
    align: "center",
    sortable: true,
    render: ({ val }) => formatDateTime(val),
  },
  { key: "action", name: "操作", width: 120, align: "center", fixed: "right" },
]);

const pipelineColumns = defineProTableColumns([
  { key: "run_number", name: "#" },
  { key: "status", name: "状态", width: 100, align: "center" },
  { key: "trigger_type", name: "触发", width: 100, align: "center" },
  {
    key: "duration",
    name: "运行时间",
    width: 110,
    align: "center",
    render: ({ rowData }) =>
      formatDurationBetween(
        (rowData as PipelineRun).started_at,
        (rowData as PipelineRun).finished_at,
      ) || "—",
  },
  {
    key: "created_at",
    name: "创建时间",
    width: 170,
    align: "center",
    sortable: true,
    render: ({ val }) => formatDateTime(val),
  },
  { key: "action", name: "操作", width: 120, align: "center", fixed: "right" },
]);

const props = defineProps<{
  kind: RunHistoryKind;
  entityId: number;
  entityName: string;
  projectId?: number;
}>();

const open = defineModel<boolean>({ required: true });

const router = useRouter();
const tableRef = useTemplateRef("table");

const query = reactive({
  build_job_id: undefined as number | undefined,
  script_job_id: undefined as number | undefined,
  build_pipeline_id: undefined as number | undefined,
  project_id: undefined as number | undefined,
});

const title = computed(() => {
  const prefix =
    props.kind === "build" ? "构建历史" : props.kind === "script" ? "执行记录" : "运行记录";
  return `${prefix} · ${props.entityName}`;
});

const url = computed(() => {
  if (props.kind === "build") return "/build-runs";
  if (props.kind === "script") return "/script-runs";
  return "/pipeline-runs";
});

const autoQueryFields = computed(() => {
  if (props.kind === "build") return ["build_job_id"];
  if (props.kind === "script") return ["script_job_id"];
  return ["build_pipeline_id"];
});

const columns = computed(() => {
  if (props.kind === "build") return buildColumns;
  if (props.kind === "script") return scriptColumns;
  return pipelineColumns;
});

function syncQuery() {
  query.build_job_id = props.kind === "build" ? props.entityId : undefined;
  query.script_job_id = props.kind === "script" ? props.entityId : undefined;
  query.build_pipeline_id = props.kind === "pipeline" ? props.entityId : undefined;
  query.project_id = props.projectId;
}

function openDetail(row: BuildRun | ScriptRun | PipelineRun) {
  open.value = false;
  if (props.kind === "build") {
    void router.push({ name: "cicd-build-run-detail", params: { id: String(row.id) } });
    return;
  }
  if (props.kind === "script") {
    void router.push({ name: "cicd-script-run-detail", params: { id: String(row.id) } });
    return;
  }
  void router.push({ name: "cicd-pipeline-run-detail", params: { id: String(row.id) } });
}

watch(open, async (visible) => {
  if (!visible || !props.entityId) return;
  syncQuery();
  await nextTick();
  void tableRef.value?.reload();
});
</script>

<template>
  <u-dialog v-model="open" :title="title" style="width: 960px">
    <ProTable
      ref="table"
      :url="url"
      :query="query"
      :columns="columns"
      :auto-query-fields="autoQueryFields"
      :immediate="false"
      pagination
      height="420px"
    >
      <template v-if="kind === 'build'" #column:stage="{ rowData }">
        <u-tag size="small" :type="tagType((rowData as BuildRun).stage, BUILD_STAGE_TAG)">
          {{ buildStageLabel((rowData as BuildRun).stage) || "—" }}
        </u-tag>
      </template>
      <template #column:status="{ rowData }">
        <u-tag
          size="small"
          :type="tagType((rowData as BuildRun | ScriptRun | PipelineRun).status, JOB_STATUS_TAG)"
        >
          {{ jobStatusLabel((rowData as BuildRun | ScriptRun | PipelineRun).status) }}
        </u-tag>
      </template>
      <template #column:trigger_type="{ rowData }">
        <u-tag
          size="small"
          :type="
            tagType((rowData as BuildRun | ScriptRun | PipelineRun).trigger_type, TRIGGER_TYPE_TAG)
          "
        >
          {{ triggerTypeLabel((rowData as BuildRun | ScriptRun | PipelineRun).trigger_type) }}
        </u-tag>
      </template>
      <template #column:action="{ rowData }">
        <u-action @run="openDetail(rowData as BuildRun | ScriptRun | PipelineRun)"
          >查看详情</u-action
        >
      </template>
    </ProTable>
    <template #footer="{ close }">
      <u-button text @click="close()">关闭</u-button>
    </template>
  </u-dialog>
</template>
