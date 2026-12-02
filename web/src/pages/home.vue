<script setup lang="ts">
defineOptions({ name: "HomePage" });

import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { message, UButton, UDialog, UEmpty, UIcon, UScroll, USwitch } from "@veltra/desktop";
import { Edit, Setting } from "@veltra/icons/normal";

import {
  getAgentRunSummary,
  getBuildSummary,
  getDashboardLayout,
  getMyProjects,
  getPipelineRunSummary,
  getScriptRunSummary,
  getSystemInfo,
  getSystemStatus,
  getTaskOverview,
  saveDashboardLayout,
} from "@/api/dashboard";
import type {
  AgentRunSummary,
  BuildSummary,
  DashboardCardID,
  DashboardCardLayout,
  MyProject,
  PipelineRunSummary,
  ScriptRunSummary,
  SystemInfo,
  SystemStatus,
  TaskOverview,
} from "@/api/types";
import DashboardGrid, { ensureCardGeometry, resetCardGeometry } from "@/components/dashboard-grid";
import DashboardRunningDialog, {
  type RunningDialogKind,
} from "@/components/dashboard-running-dialog";
import { useDashboardWs, type DashboardRunType } from "@/composables/use-dashboard-ws";
import { visibleWorkspaces } from "@/lib/workspace";
import { useAuthStore } from "@/stores/auth";

const router = useRouter();
const auth = useAuthStore();

const layout = ref<DashboardCardLayout[]>([]);
const editSnapshot = ref<DashboardCardLayout[]>([]);
const manageDraft = ref<DashboardCardLayout[]>([]);
const editing = ref(false);
const manageOpen = ref(false);
const saving = ref(false);
const loading = ref(true);
const buildSummary = ref<BuildSummary | null>(null);
const agentRunSummary = ref<AgentRunSummary | null>(null);
const scriptRunSummary = ref<ScriptRunSummary | null>(null);
const pipelineRunSummary = ref<PipelineRunSummary | null>(null);
const taskOverview = ref<TaskOverview | null>(null);
const myProjects = ref<MyProject[] | null>(null);
const systemInfo = ref<SystemInfo | null>(null);
const systemStatus = ref<SystemStatus | null>(null);
const runningDialogOpen = ref(false);
const runningDialogKind = ref<RunningDialogKind>("build");

const workspaces = computed(() => visibleWorkspaces(auth.menus));
const visibleCards = computed(() => layout.value.filter((card) => card.visible));

const cardTitles: Record<DashboardCardID, string> = {
  build_summary: "构建摘要",
  agent_run_summary: "智能体运行摘要",
  system_info: "系统信息",
  system_status: "系统状态",
  script_run_summary: "脚本运行摘要",
  pipeline_run_summary: "流水线运行摘要",
  cicd_task_overview: "任务概览",
  my_projects: "我的项目",
};

function cloneCards(cards: DashboardCardLayout[]): DashboardCardLayout[] {
  return cards.map((card) => ({ ...card }));
}

function isVisible(id: DashboardCardID): boolean {
  return layout.value.some((card) => card.id === id && card.visible);
}

function showLoadError(error: unknown) {
  message.error(error instanceof Error ? error.message : "加载失败");
}

async function refreshBuildSummary() {
  if (!isVisible("build_summary")) return;
  try {
    buildSummary.value = await getBuildSummary();
  } catch (error) {
    showLoadError(error);
  }
}

async function refreshScriptRunSummary() {
  if (!isVisible("script_run_summary")) return;
  try {
    scriptRunSummary.value = await getScriptRunSummary();
  } catch (error) {
    showLoadError(error);
  }
}

async function refreshPipelineRunSummary() {
  if (!isVisible("pipeline_run_summary")) return;
  try {
    pipelineRunSummary.value = await getPipelineRunSummary();
  } catch (error) {
    showLoadError(error);
  }
}

function onRunChanged(runType: DashboardRunType) {
  if (runType === "build") void refreshBuildSummary();
  if (runType === "script") void refreshScriptRunSummary();
  if (runType === "pipeline") void refreshPipelineRunSummary();
}

async function refreshStatus() {
  if (!isVisible("system_status")) return;
  try {
    systemStatus.value = await getSystemStatus();
  } catch (error) {
    showLoadError(error);
  }
}

async function loadCardData() {
  const requests: Promise<void>[] = [];
  if (isVisible("build_summary")) {
    requests.push(
      getBuildSummary()
        .then((result) => {
          buildSummary.value = result;
        })
        .catch(showLoadError),
    );
  }
  if (isVisible("agent_run_summary")) {
    requests.push(
      getAgentRunSummary()
        .then((result) => {
          agentRunSummary.value = result;
        })
        .catch(showLoadError),
    );
  }
  if (isVisible("script_run_summary")) {
    requests.push(
      getScriptRunSummary()
        .then((result) => {
          scriptRunSummary.value = result;
        })
        .catch(showLoadError),
    );
  }
  if (isVisible("pipeline_run_summary")) {
    requests.push(
      getPipelineRunSummary()
        .then((result) => {
          pipelineRunSummary.value = result;
        })
        .catch(showLoadError),
    );
  }
  if (isVisible("cicd_task_overview")) {
    requests.push(
      getTaskOverview()
        .then((result) => {
          taskOverview.value = result;
        })
        .catch(showLoadError),
    );
  }
  if (isVisible("my_projects")) {
    requests.push(
      getMyProjects()
        .then((result) => {
          myProjects.value = result;
        })
        .catch(showLoadError),
    );
  }
  if (isVisible("system_info")) {
    requests.push(
      getSystemInfo()
        .then((result) => {
          systemInfo.value = result;
        })
        .catch(showLoadError),
    );
  }
  await Promise.all(requests);
}

async function loadDashboard() {
  loading.value = true;
  try {
    const result = await getDashboardLayout();
    layout.value = ensureCardGeometry(result.cards);
    await loadCardData();
    window.setTimeout(() => void refreshStatus(), 0);
  } catch (error) {
    showLoadError(error);
  } finally {
    loading.value = false;
  }
}

function enterEdit() {
  editSnapshot.value = cloneCards(layout.value);
  editing.value = true;
}

function cancelEdit() {
  layout.value = cloneCards(editSnapshot.value);
  editing.value = false;
}

function resetToDefault() {
  layout.value = resetCardGeometry(layout.value);
  message.info("已重置为默认紧凑布局（点击保存后生效）");
}

async function saveEdit() {
  saving.value = true;
  try {
    const saved = await saveDashboardLayout({ cards: ensureCardGeometry(layout.value) });
    layout.value = ensureCardGeometry(saved.cards);
    editing.value = false;
    await loadCardData();
    void refreshStatus();
    message.success("仪表盘布局已保存");
  } catch (error) {
    showLoadError(error);
  } finally {
    saving.value = false;
  }
}

function openManage() {
  manageDraft.value = cloneCards(layout.value);
  manageOpen.value = true;
}

async function persistManage() {
  const next = ensureCardGeometry(
    layout.value.map((card) => {
      const draft = manageDraft.value.find((item) => item.id === card.id);
      return draft ? { ...card, visible: draft.visible } : card;
    }),
  );

  if (editing.value) {
    layout.value = next;
    manageOpen.value = false;
    await loadCardData();
    void refreshStatus();
    return;
  }

  saving.value = true;
  try {
    const saved = await saveDashboardLayout({ cards: next });
    layout.value = ensureCardGeometry(saved.cards);
    manageOpen.value = false;
    await loadCardData();
    void refreshStatus();
    message.success("卡片可见性已保存");
  } catch (error) {
    showLoadError(error);
  } finally {
    saving.value = false;
  }
}

function onGridChange(cards: DashboardCardLayout[]) {
  layout.value = ensureCardGeometry(cards);
}

/** Cards and the running dialog both navigate straight into the section routes. */
function go(path: string) {
  void router.push(path);
}

function goWorkspace(base: string) {
  void router.push(base);
}

function openBuildRun(id: number) {
  go(`/cicd/build-runs/${id}`);
}

function openAgentRun(id: number) {
  go(`/cicd/agent-runs/${id}`);
}

function openScriptRun(id: number) {
  go(`/cicd/script-runs/${id}`);
}

function openPipelineRun(id: number) {
  go(`/cicd/pipeline-runs/${id}`);
}

function openProject(id: number) {
  go(`/project/projects/${id}`);
}

function openProjects() {
  go("/project/projects");
}

function openBuildJobs() {
  go("/cicd/build-jobs");
}

function openScriptJobs() {
  go("/cicd/script-jobs");
}

function openPipelines() {
  go("/cicd/pipelines");
}

function openAgentJobs() {
  go("/cicd/agents");
}

function showRunning(kind: RunningDialogKind) {
  runningDialogKind.value = kind;
  runningDialogOpen.value = true;
}

function openRunningDetail(id: number) {
  if (runningDialogKind.value === "build") openBuildRun(id);
  else if (runningDialogKind.value === "script") openScriptRun(id);
  else openPipelineRun(id);
}

useDashboardWs({
  systemStatus,
  onRunChanged,
});

void loadDashboard();
</script>

<template>
  <div class="dashboard">
    <section v-if="workspaces.length" class="portal-entries" aria-label="板块入口">
      <button
        v-for="ws in workspaces"
        :key="ws.key"
        type="button"
        class="portal-entry"
        :style="{ '--entry-accent': ws.accent }"
        @click="goWorkspace(ws.base)"
      >
        <span class="portal-entry__icon" aria-hidden="true">
          <u-icon :size="20">
            <component :is="ws.icon" />
          </u-icon>
        </span>
        <span class="portal-entry__body">
          <span class="portal-entry__title">{{ ws.title }}</span>
          <span class="portal-entry__desc">{{ ws.description }}</span>
        </span>
      </button>
    </section>

    <div class="dashboard__toolbar">
      <template v-if="editing">
        <u-button text @click="resetToDefault">恢复默认</u-button>
        <u-button text @click="cancelEdit">取消</u-button>
        <u-button type="primary" :loading="saving" @click="saveEdit">保存</u-button>
      </template>
      <template v-else>
        <u-button text type="primary" @click="enterEdit">
          <u-icon :size="14"><Edit /></u-icon>
          编辑布局
        </u-button>
      </template>
      <u-button text @click="openManage">
        <u-icon :size="14"><Setting /></u-icon>
        管理卡片
      </u-button>
    </div>

    <u-dialog v-model="manageOpen" title="管理卡片" style="width: 640px">
      <p class="dashboard__editor-hint">仅列出当前账号可用的卡片；关闭后可在此重新启用。</p>
      <div v-for="card in manageDraft" :key="card.id" class="dashboard__editor-row">
        <label class="dashboard__editor-label">
          <u-switch v-model="card.visible" />
          <span>{{ cardTitles[card.id] }}</span>
        </label>
      </div>
      <template #footer="{ close }">
        <u-button text @click="close()">取消</u-button>
        <u-button type="primary" :loading="saving" @click="persistManage">保存</u-button>
      </template>
    </u-dialog>

    <DashboardRunningDialog
      v-model="runningDialogOpen"
      :kind="runningDialogKind"
      @open-detail="openRunningDetail"
    />

    <div v-if="loading" v-loading="true" class="dashboard__loading" />
    <u-scroll v-else class="dashboard__content">
      <DashboardGrid
        v-if="visibleCards.length"
        :items="layout"
        :editing="editing"
        :build-summary="buildSummary"
        :agent-run-summary="agentRunSummary"
        :script-run-summary="scriptRunSummary"
        :pipeline-run-summary="pipelineRunSummary"
        :task-overview="taskOverview"
        :my-projects="myProjects"
        :system-info="systemInfo"
        :system-status="systemStatus"
        @change="onGridChange"
        @open-build-run="openBuildRun"
        @open-agent-run="openAgentRun"
        @open-script-run="openScriptRun"
        @open-pipeline-run="openPipelineRun"
        @open-project="openProject"
        @open-projects="openProjects"
        @open-build-jobs="openBuildJobs"
        @open-script-jobs="openScriptJobs"
        @open-pipelines="openPipelines"
        @open-agent-jobs="openAgentJobs"
        @show-running="showRunning"
      />
      <div v-else class="dashboard__empty">
        <u-empty text="当前没有可见卡片。请打开「管理卡片」启用。" />
      </div>
    </u-scroll>
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;
@use "@/lib/empty-center.scss" as empty;

.dashboard {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 100%;
  min-height: 0;
  overflow: hidden;
}

.dashboard__toolbar {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  min-height: 32px;
}

/* ── Section entry cards: the portal's only chrome, so they stay quiet ── */
.portal-entries {
  flex-shrink: 0;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: fn.use-var(gap, default);
}

.portal-entry {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border: none;
  border-radius: var(--u-card-radius, #{fn.use-var(radius, large)});
  background: color-mix(in srgb, fn.use-var(bg-color, top) 88%, transparent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--entry-accent) 16%, transparent);
  text-align: left;
  cursor: pointer;
  transition:
    box-shadow var(--u-transition-fast) ease,
    transform var(--u-transition-fast) ease;

  &:hover {
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--entry-accent) 42%, transparent);
    transform: translateY(-1px);

    .portal-entry__icon {
      color: var(--entry-accent);
      background: color-mix(in srgb, var(--entry-accent) 14%, transparent);
    }
  }
}

.portal-entry__icon {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: fn.use-var(radius, default);
  color: fn.use-var(text-color, second);
  background: color-mix(in srgb, fn.use-var(border, muted-color) 22%, transparent);
  transition:
    color var(--u-transition-fast) ease,
    background-color var(--u-transition-fast) ease;
}

.portal-entry__body {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.portal-entry__title {
  font-size: fn.use-var(font-size-main, large);
  font-weight: 600;
  color: fn.use-var(text-color, title);
}

.portal-entry__desc {
  font-size: fn.use-var(font-size-assist, small);
  color: fn.use-var(text-color, second);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dashboard__content {
  flex: 1;
  min-height: 0;
}

.dashboard__editor-hint {
  margin: 0 0 12px;
  color: fn.use-var(text-color, second);
  font-size: 13px;
}

.dashboard__editor-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 0;

  & + & {
    border-top: fn.use-var(border, muted);
  }
}

.dashboard__editor-label {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  color: fn.use-var(text-color, main);
  cursor: pointer;
}

.dashboard__loading {
  flex: 1;
  min-height: 240px;
}

.dashboard__empty {
  @include empty.center(320px);
}
</style>
