<script setup lang="ts">
defineOptions({ name: "CicdBuildRunDetail" });

import { computed, onMounted, ref, shallowRef, useTemplateRef } from "vue";
import { useRoute, useRouter } from "vue-router";
import { message, UButton, UEmpty, UScroll, USteps, UTag } from "@veltra/desktop";
import type { ColorType } from "@veltra/utils";

import {
  buildRunArtifactURL,
  cancelBuildRun,
  getBuildJob,
  getBuildRun,
  redeployBuildRun,
  retryBuildRun,
} from "@/api/cicd";
import type { BuildDeployAttempt, BuildRun, DeployTarget } from "@/api/types";
import BuildLogViewer, { resolveBuildLogStatus } from "@/components/build-log-viewer";
import RedeployDialog, {
  type RedeployTarget,
} from "@/views/cicd/build-runs/components/redeploy-dialog.vue";
import { usePermission } from "@/composables/use-permission";
import { formatDateTime, formatDurationBetween, formatDurationMs } from "@/lib/datetime";
import { triggerNativeDownload } from "@/lib/native-download";
import {
  BUILD_DISTRIBUTION_TAG,
  BUILD_STAGE_TAG,
  JOB_STATUS_TAG,
  TRIGGER_TYPE_TAG,
  jobStatusLabel,
  tagType,
} from "@/lib/tag";
import { useTabsStore } from "@/stores/tabs";

/** Aligned with BuildRun.stage (terminal idle excluded) */
const PIPELINE_STEPS: { key: string; label: string }[] = [
  { key: "pending", label: "排队" },
  { key: "cloning", label: "克隆" },
  { key: "building", label: "构建" },
  { key: "archiving", label: "归档" },
  { key: "distributing", label: "分发" },
];

const route = useRoute();
const router = useRouter();
const tabsStore = useTabsStore();
const { hasPermission } = usePermission();

const run = ref<BuildRun | null>(null);
const loading = ref(true);
const acting = ref(false);
const preparingRedeploy = ref(false);
const redeployOpen = ref(false);
const redeployTargets = shallowRef<RedeployTarget[]>([]);
const logViewerRef = useTemplateRef("logViewerRef");

function parseRouteId(raw: unknown): number | null {
  const value = Array.isArray(raw) ? raw[0] : raw;
  const id = typeof value === "number" ? value : Number(value);
  return Number.isSafeInteger(id) && id > 0 ? id : null;
}

const canExecute = computed(() => hasPermission("cicd_build_jobs:execute"));
// Pages are keyed by route.path, so path/id are fixed for this instance.
const detailPath = route.path;
const runId = parseRouteId(route.params.id);

const isLive = computed(() => {
  const s = run.value?.status;
  return s === "queued" || s === "running" || run.value?.distribution_summary === "running";
});

const logViewerStatus = computed(() =>
  resolveBuildLogStatus(run.value?.status, run.value?.distribution_summary),
);

const canCancel = computed(() => {
  if (!canExecute.value || !run.value) return false;
  return (
    run.value.status === "queued" ||
    run.value.status === "running" ||
    (run.value.status === "success" && run.value.distribution_summary === "running")
  );
});

const canRetry = computed(
  () =>
    canExecute.value &&
    !!run.value &&
    ["failed", "cancelled", "interrupted", "success"].includes(run.value.status),
);

const canRedeploy = computed(
  () => canExecute.value && run.value?.status === "success" && !!run.value.artifact_path,
);

const shortCommit = computed(() => {
  const hash = run.value?.commit_hash?.trim();
  if (!hash) return "—";
  return hash.length > 12 ? hash.slice(0, 12) : hash;
});

function parseTargetSnapshot(raw?: string): Partial<DeployTarget> {
  if (!raw) return {};
  try {
    return JSON.parse(raw) as Partial<DeployTarget>;
  } catch {
    return {};
  }
}

const attemptBatches = computed(() => {
  const items = run.value?.deploy_attempts ?? [];
  const map = new Map<
    number,
    Array<{ attempt: (typeof items)[number]; snapshot: Partial<DeployTarget> }>
  >();
  for (const attempt of items) {
    const batch = map.get(attempt.batch_no) ?? [];
    batch.push({ attempt, snapshot: parseTargetSnapshot(attempt.target_snapshot_json) });
    map.set(attempt.batch_no, batch);
  }
  return [...map.entries()]
    .sort(([a], [b]) => a - b)
    .map(([no, batchItems]) => ({
      no,
      items: batchItems,
      success: batchItems.filter((x) => x.attempt.status === "success").length,
    }));
});

function attemptDuration(attempt: { started_at?: string; finished_at?: string }): string {
  return formatDurationBetween(attempt.started_at, attempt.finished_at);
}

function attemptTargetTitle(
  attempt: { deploy_target_id?: number | null },
  snapshot: Partial<DeployTarget>,
): string {
  if (snapshot.remote_path) return snapshot.remote_path;
  if (attempt.deploy_target_id) return `目标 #${attempt.deploy_target_id}`;
  return "未命名目标";
}

function stageStepIndex(stage: string): number {
  const idx = PIPELINE_STEPS.findIndex((s) => s.key === stage);
  return idx >= 0 ? idx : 0;
}

/** u-steps: undefined = all done; otherwise the active step index */
const stepCurrent = computed<number | undefined>(() => {
  const r = run.value;
  if (!r) return undefined;
  const { stage, status, distribution_summary: dist } = r;

  if (stage === "idle") {
    if (status === "success") {
      if (dist === "all_failed" || dist === "partial" || dist === "cancelled") {
        return PIPELINE_STEPS.length - 1;
      }
      return undefined;
    }
    // Cancelling while queued falls straight to idle
    if (status === "cancelled" || status === "interrupted") return 0;
    return undefined;
  }

  return stageStepIndex(stage);
});

const currentStepType = computed<ColorType | undefined>(() => {
  const r = run.value;
  if (!r || stepCurrent.value === undefined) return undefined;
  const { status, distribution_summary: dist } = r;

  if (status === "failed") return "danger";
  if (status === "cancelled" || status === "interrupted") return "warning";
  if (dist === "all_failed") return "danger";
  if (dist === "partial" || dist === "cancelled") return "warning";
  if (status === "queued") return "info";
  return "primary";
});

async function syncTabTitle(r: BuildRun) {
  let title = `构建 #${r.build_number}`;
  try {
    const job = await getBuildJob(r.build_job_id);
    if (job.name) title = `${job.name} #${r.build_number}`;
  } catch {
    /* keep fallback title */
  }
  tabsStore.updateTitle(detailPath, title);
}

async function load() {
  if (runId == null) {
    message.error("无效 ID");
    loading.value = false;
    return;
  }
  try {
    run.value = await getBuildRun(runId);
    await syncTabTitle(run.value);
  } catch (err) {
    message.error(err instanceof Error ? err.message : "加载失败");
  } finally {
    loading.value = false;
  }
}

async function onLogRefresh() {
  if (runId == null) return;
  try {
    run.value = await getBuildRun(runId);
  } catch {
    /* ignore */
  }
}

async function onCancel() {
  if (!run.value || acting.value) return;
  acting.value = true;
  try {
    run.value = await cancelBuildRun(run.value.id);
    message.success("已取消");
  } catch (err) {
    message.error(err instanceof Error ? err.message : "取消失败");
  } finally {
    acting.value = false;
  }
}

async function onRetry() {
  if (!run.value || acting.value) return;
  acting.value = true;
  try {
    const next = await retryBuildRun(run.value.id);
    message.success(`已创建重试 #${next.build_number}`);
    await router.push({ name: "cicd-build-run-detail", params: { id: String(next.id) } });
  } catch (err) {
    message.error(err instanceof Error ? err.message : "重试失败");
  } finally {
    acting.value = false;
  }
}

function lastAttemptStatus(targetId: number): string | undefined {
  const attempts = run.value?.deploy_attempts;
  if (!attempts?.length) return undefined;
  let match: BuildDeployAttempt | undefined;
  for (const attempt of attempts) {
    if (attempt.deploy_target_id !== targetId) continue;
    if (!match || attempt.batch_no > match.batch_no) match = attempt;
  }
  return match?.status;
}

async function onRedeploy() {
  if (!run.value || acting.value || preparingRedeploy.value) return;
  preparingRedeploy.value = true;
  try {
    const job = await getBuildJob(run.value.build_job_id);
    const targets = (job.deploy_targets ?? []).filter(
      (t): t is DeployTarget & { id: number } => typeof t.id === "number" && t.id > 0,
    );
    if (targets.length > 1) {
      redeployTargets.value = targets.map((t) => ({
        id: t.id,
        method: t.method,
        remote_path: t.remote_path,
        server_id: t.server_id,
        last_status: lastAttemptStatus(t.id),
      }));
      redeployOpen.value = true;
      return;
    }
    await submitRedeploy();
  } catch (err) {
    message.error(err instanceof Error ? err.message : "加载分发目标失败");
  } finally {
    preparingRedeploy.value = false;
  }
}

async function submitRedeploy(targetIds?: number[]) {
  if (!run.value || acting.value) return;
  if (targetIds && targetIds.length === 0) return;
  acting.value = true;
  try {
    run.value = await redeployBuildRun(
      run.value.id,
      targetIds?.length ? { target_ids: targetIds } : undefined,
    );
    message.success("已开始重新分发");
    logViewerRef.value?.appendLine("=== Redeploy requested ===");
    logViewerRef.value?.reconnect();
    redeployOpen.value = false;
  } catch (err) {
    message.error(err instanceof Error ? err.message : "重新分发失败");
  } finally {
    acting.value = false;
  }
}

async function onDownloadArtifact() {
  if (!run.value) return;
  try {
    await triggerNativeDownload(buildRunArtifactURL(run.value.id));
  } catch (err) {
    message.error(err instanceof Error ? err.message : "下载失败");
  }
}

onMounted(async () => {
  await load();
});
</script>

<template>
  <u-scroll>
    <div class="page">
      <header class="page-header">
        <div class="page-header__lead">
          <div v-if="run" class="page-header__title">
            <h2>构建 #{{ run.build_number }}</h2>
            <u-tag size="small" :type="tagType(run.status, JOB_STATUS_TAG)">{{ run.status }}</u-tag>
          </div>
        </div>
        <div v-if="run" class="page-header__actions">
          <u-button v-if="canCancel" plain type="danger" :disabled="acting" @click="onCancel">
            取消
          </u-button>
          <u-button
            v-if="run.status === 'success' && run.artifact_path"
            plain
            type="primary"
            :disabled="acting"
            @click="onDownloadArtifact"
          >
            下载制品
          </u-button>
          <u-button v-if="canRetry" type="primary" :disabled="acting" @click="onRetry"
            >重试</u-button
          >
          <u-button
            v-if="canRedeploy"
            type="primary"
            :disabled="acting || preparingRedeploy || redeployOpen"
            @click="onRedeploy"
          >
            重新分发
          </u-button>
        </div>
      </header>

      <div v-if="loading" class="state">加载中…</div>
      <template v-else-if="run">
        <section class="panel steps-panel">
          <u-steps
            align-center
            :items="PIPELINE_STEPS"
            :current="stepCurrent"
            :current-step-type="currentStepType"
            finished-step-type="success"
          />
        </section>

        <section class="panel meta-panel">
          <div class="meta-grid">
            <div class="meta-item">
              <span class="meta-label">阶段</span>
              <u-tag size="small" :type="tagType(run.stage, BUILD_STAGE_TAG)">
                {{ run.stage || "—" }}
              </u-tag>
            </div>
            <div class="meta-item">
              <span class="meta-label">分发汇总</span>
              <u-tag size="small" :type="tagType(run.distribution_summary, BUILD_DISTRIBUTION_TAG)">
                {{ run.distribution_summary || "—" }}
              </u-tag>
            </div>
            <div class="meta-item">
              <span class="meta-label">触发</span>
              <u-tag size="small" :type="tagType(run.trigger_type, TRIGGER_TYPE_TAG)">
                {{ run.trigger_type }}
              </u-tag>
            </div>
            <div class="meta-item">
              <span class="meta-label">任务 ID</span>
              <span class="meta-value">{{ run.build_job_id }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">分支</span>
              <span class="meta-value mono">{{ run.branch || "—" }}</span>
            </div>
            <div class="meta-item meta-item--wide">
              <span class="meta-label">Commit</span>
              <span class="meta-value mono" :title="run.commit_hash || undefined">
                {{ shortCommit }}
              </span>
            </div>
            <div class="meta-item">
              <span class="meta-label">运行时间</span>
              <span class="meta-value">{{ formatDurationMs(run.duration_ms) || "—" }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">开始时间</span>
              <span class="meta-value">{{ formatDateTime(run.started_at) || "—" }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">结束时间</span>
              <span class="meta-value">{{ formatDateTime(run.finished_at) || "—" }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">创建时间</span>
              <span class="meta-value">{{ formatDateTime(run.created_at) || "—" }}</span>
            </div>
          </div>
          <p v-if="run.commit_message" class="commit-msg">{{ run.commit_message }}</p>
          <p v-if="run.error_message" class="error-msg">{{ run.error_message }}</p>
        </section>

        <section class="section">
          <h3 class="section__title">构建日志</h3>
          <BuildLogViewer
            ref="logViewerRef"
            :run-id="run.id"
            :live="isLive"
            :status="logViewerStatus"
            @refresh="onLogRefresh"
          />
        </section>

        <section class="section">
          <div class="section__head">
            <h3 class="section__title">部署尝试</h3>
            <span v-if="run.deploy_attempts?.length" class="section__hint">
              {{ run.deploy_attempts.length }} 条记录
            </span>
          </div>
          <div class="panel deploy-panel" :class="{ 'panel--empty': !run.deploy_attempts?.length }">
            <u-empty v-if="!run.deploy_attempts?.length" text="暂无部署尝试" />
            <div v-else class="attempt-batches">
              <section v-for="batch in attemptBatches" :key="batch.no" class="attempt-batch">
                <header class="attempt-batch__head">
                  <span class="attempt-batch__title">
                    第 {{ batch.no }} 次分发
                    <span class="attempt-batch__count">{{ batch.items.length }} 个目标</span>
                  </span>
                  <span class="attempt-batch__summary">
                    {{ batch.success }}/{{ batch.items.length }} 成功
                  </span>
                </header>
                <ul class="attempt-list">
                  <li
                    v-for="(item, idx) in batch.items"
                    :key="item.attempt.id"
                    class="attempt-card"
                    :class="`attempt-card--${item.attempt.status}`"
                  >
                    <span class="attempt-card__index">{{ idx + 1 }}</span>
                    <div class="attempt-card__body">
                      <div class="attempt-card__row">
                        <div class="attempt-card__target">
                          <u-tag v-if="item.snapshot.method" size="small">{{
                            item.snapshot.method
                          }}</u-tag>
                          <span
                            class="attempt-card__path mono"
                            :title="attemptTargetTitle(item.attempt, item.snapshot)"
                          >
                            {{ attemptTargetTitle(item.attempt, item.snapshot) }}
                          </span>
                        </div>
                        <u-tag size="small" :type="tagType(item.attempt.status, JOB_STATUS_TAG)">
                          {{ jobStatusLabel(item.attempt.status) }}
                        </u-tag>
                      </div>
                      <div class="attempt-card__meta">
                        <span v-if="item.snapshot.server_id"
                          >服务器 #{{ item.snapshot.server_id }}</span
                        >
                        <span v-if="attemptDuration(item.attempt)">
                          耗时 {{ attemptDuration(item.attempt) }}
                        </span>
                        <span v-if="item.attempt.finished_at">
                          {{ formatDateTime(item.attempt.finished_at) }}
                        </span>
                        <span v-else-if="item.attempt.started_at">
                          开始 {{ formatDateTime(item.attempt.started_at) }}
                        </span>
                      </div>
                      <p v-if="item.attempt.error_message" class="attempt-card__error">
                        {{ item.attempt.error_message }}
                      </p>
                    </div>
                  </li>
                </ul>
              </section>
            </div>
          </div>
        </section>

        <RedeployDialog
          v-model="redeployOpen"
          :targets="redeployTargets"
          :loading="acting"
          @confirm="submitRedeploy"
        />
      </template>
      <div v-else class="page-empty">
        <u-empty text="执行记录不存在或无权访问" />
      </div>
    </div>
  </u-scroll>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;
@use "@/lib/empty-center.scss" as empty;

.page {
  display: flex;
  flex-direction: column;
  gap: fn.use-var(gap, large);
  min-width: 0;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.page-header__lead {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  min-width: 0;
}

.page-header__title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.page-header__title h2 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  line-height: 1.3;
  color: fn.use-var(text-color, title);
}

.page-header__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  margin-left: auto;
}

.section {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

.section__title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  color: fn.use-var(text-color, title);
}

.section__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.section__hint {
  font-size: 12px;
  color: fn.use-var(text-color, assist);
  white-space: nowrap;
}

.panel {
  min-width: 0;
  padding: fn.use-var(gap, default);
  border-radius: fn.use-var(radius, default);
  background: fn.use-var(bg-color, top);
}

.steps-panel {
  overflow-x: auto;
}

.panel--empty {
  @include empty.center(120px);
}

.meta-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 14px 20px;
}

.meta-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  min-width: 0;
}

@media (min-width: 640px) {
  .meta-item--wide {
    grid-column: span 2;
  }
}

.meta-label {
  font-size: 12px;
  color: fn.use-var(text-color, assist);
}

.meta-value {
  font-size: 13px;
  font-weight: 500;
  color: fn.use-var(text-color, main);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}

.commit-msg {
  margin: 0;
  padding-top: 12px;
  border-top: fn.use-var(border, muted);
  font-size: 13px;
  line-height: 1.5;
  color: fn.use-var(text-color, second);
  overflow-wrap: anywhere;
}

.error-msg {
  margin: 0;
  font-size: 13px;
  line-height: 1.5;
  color: fn.use-var(color, danger);
  overflow-wrap: anywhere;
}

.deploy-panel:not(.panel--empty) {
  padding: fn.use-var(gap, small);
}

.attempt-batches {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

.attempt-batch {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}

.attempt-batch__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 0 4px;
  min-width: 0;
}

.attempt-batch__title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
  color: fn.use-var(text-color, title);
  min-width: 0;
}

.attempt-batch__count {
  font-size: 12px;
  font-weight: 400;
  color: fn.use-var(text-color, assist);
}

.attempt-batch__summary {
  font-size: 12px;
  color: fn.use-var(text-color, assist);
  white-space: nowrap;
}

.attempt-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.attempt-card {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
  padding: 12px 14px;
  border-radius: fn.use-var(radius, default);
  background: fn.use-var(bg-color, middle);
  border: fn.use-var(border, muted);
  border-left: 3px solid fn.use-var(border-color, default);
}

.attempt-card--success {
  border-left-color: fn.use-var(color, success);
}

.attempt-card--failed {
  border-left-color: fn.use-var(color, danger);
}

.attempt-card--running {
  border-left-color: fn.use-var(color, primary);
}

.attempt-card--cancelled,
.attempt-card--interrupted {
  border-left-color: fn.use-var(color, warning);
}

.attempt-card--queued,
.attempt-card--pending {
  border-left-color: fn.use-var(color, info);
}

.attempt-card__index {
  flex-shrink: 0;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: fn.use-var(bg-color, top);
  color: fn.use-var(text-color, assist);
  font-size: 12px;
  line-height: 22px;
  text-align: center;
}

.attempt-card__body {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.attempt-card__row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.attempt-card__target {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  min-width: 0;
}

.attempt-card__path {
  font-size: 13px;
  font-weight: 500;
  color: fn.use-var(text-color, main);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.attempt-card__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 14px;
  font-size: 12px;
  color: fn.use-var(text-color, assist);
}

.attempt-card__error {
  margin: 0;
  padding: 8px 10px;
  border-radius: fn.use-var(radius, small);
  background: fn.use-var(bg-color, top);
  border: fn.use-var(border, muted);
  font-size: 12px;
  line-height: 1.5;
  color: fn.use-var(color, danger);
  overflow-wrap: anywhere;
}

.state {
  opacity: 0.7;
}

.page-empty {
  @include empty.center(320px);
}
</style>
