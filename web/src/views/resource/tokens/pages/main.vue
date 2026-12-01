<script setup lang="ts">
defineOptions({ name: "ResourceTokens" });

import { date, type Dater } from "@cat-kit/core";
import { clipboard } from "@cat-kit/fe";
import {
  message,
  UAction,
  UActionGroup,
  UButton,
  UCheckbox,
  UDatePicker,
  UFormItem,
  UInput,
  URadioGroup,
  USelect,
  USwitch,
  UTag,
} from "@veltra/desktop";
import { computed, reactive, ref, useTemplateRef } from "vue";

import { createToken, deleteToken, revealToken, updateToken } from "@/api/resource";
import type { PersonalAccessToken } from "@/api/types";
import FormDialog from "@/components/form-dialog";
import ProTable, { defineProTableColumns } from "@/components/pro-table";
import { useBusyKey } from "@/composables/use-busy";
import { usePermission } from "@/composables/use-permission";
import { formatDateTime } from "@/lib/datetime";

const { hasPermission } = usePermission();
const { busyKey, bind } = useBusyKey();
const table = useTemplateRef("table");
const dialogOpen = ref(false);
const plaintext = ref("");
const editingId = ref<number>();

type ExpireMode = "days" | "date" | "never";

const EXPIRE_MODE_OPTIONS = [
  { value: "days", label: "天数" },
  { value: "date", label: "自定义日期" },
  { value: "never", label: "永不过期" },
];

const EXPIRE_DAYS_OPTIONS = [
  { value: 30, label: "30 天" },
  { value: 90, label: "90 天" },
  { value: 180, label: "180 天" },
  { value: 365, label: "365 天" },
];

const form = reactive({
  name: "",
  scopeSkills: true,
  scopeAgents: false,
  scopeDocsRead: false,
  scopeDocsWrite: false,
  scopeDevDocsRead: false,
  scopeDevDocsWrite: false,
  scopeBuilds: false,
  scopePipelines: false,
  scopeScripts: false,
  scopeBugsRead: false,
  scopeBugsWrite: false,
  expireMode: "days" as ExpireMode,
  expireDays: 30,
  expires_at: "",
  enabled: true,
});

const formGroups = [
  { key: "basic", title: "基本信息" },
  { key: "expire", title: "过期设置" },
];

const created = computed(() => Boolean(plaintext.value));
const dialogTitle = computed(() => (editingId.value ? "编辑 PAT" : "创建 PAT"));
const confirmText = computed(() => {
  if (created.value) return "完成";
  return editingId.value ? "保存" : "创建";
});

type TokenStatus = "valid" | "expired" | "revoked";

const STATUS_LABEL: Record<TokenStatus, string> = {
  valid: "有效",
  expired: "已过期",
  revoked: "已吊销",
};

const STATUS_TAG: Record<TokenStatus, "success" | "warning" | "danger"> = {
  valid: "success",
  expired: "warning",
  revoked: "danger",
};

const columns = defineProTableColumns([
  { key: "name", name: "名称" },
  { key: "token_prefix", name: "前缀" },
  { key: "scopes", name: "Scope" },
  { key: "status", name: "状态", width: 100, align: "center" },
  {
    key: "expires_at",
    name: "过期时间",
    width: 170,
    align: "center",
    render: ({ val }) => formatDateTime(val) || "永不过期",
  },
  {
    key: "last_used_at",
    name: "最近使用",
    width: 170,
    align: "center",
    render: ({ val }) => formatDateTime(val) || "—",
  },
  {
    key: "created_at",
    name: "创建时间",
    width: 170,
    align: "center",
    render: ({ val }) => formatDateTime(val),
  },
  { key: "action", name: "操作", width: 200, align: "center", fixed: "right" },
]);

function tokenStatus(row: PersonalAccessToken): TokenStatus {
  if (row.revoked_at) return "revoked";
  if (row.expires_at && new Date(row.expires_at).getTime() <= Date.now()) return "expired";
  return "valid";
}

function disabledExpiresAt(d: Dater) {
  return d.startOf("day").timestamp < date().startOf("day").timestamp;
}

function openCreate() {
  plaintext.value = "";
  editingId.value = undefined;
  Object.assign(form, {
    name: "",
    scopeSkills: true,
    scopeAgents: false,
    scopeDocsRead: false,
    scopeDocsWrite: false,
    scopeDevDocsRead: false,
    scopeDevDocsWrite: false,
    scopeBuilds: false,
    scopePipelines: false,
    scopeScripts: false,
    scopeBugsRead: false,
    scopeBugsWrite: false,
    expireMode: "days",
    expireDays: 30,
    expires_at: "",
    enabled: true,
  });
  dialogOpen.value = true;
}

function openEdit(row: PersonalAccessToken) {
  plaintext.value = "";
  editingId.value = row.id;
  const scopes = new Set(row.scopes || []);
  Object.assign(form, {
    name: row.name,
    scopeSkills: scopes.has("skills:read"),
    scopeAgents: scopes.has("agents:run"),
    scopeDocsRead: scopes.has("docs:read"),
    scopeDocsWrite: scopes.has("docs:write"),
    scopeDevDocsRead: scopes.has("dev_docs:read"),
    scopeDevDocsWrite: scopes.has("dev_docs:write"),
    scopeBuilds: scopes.has("builds:run"),
    scopePipelines: scopes.has("pipelines:run"),
    scopeScripts: scopes.has("scripts:run"),
    scopeBugsRead: scopes.has("bugs:read"),
    scopeBugsWrite: scopes.has("bugs:write"),
    expireMode: row.expires_at ? "date" : "never",
    expireDays: 30,
    expires_at: row.expires_at ? date(row.expires_at).format("YYYY-MM-DD") : "",
    enabled: !row.revoked_at,
  });
  dialogOpen.value = true;
}

function collectScopes(): string[] {
  const scopes: string[] = [];
  if (form.scopeSkills) scopes.push("skills:read");
  if (form.scopeAgents) scopes.push("agents:run");
  if (form.scopeDocsRead) scopes.push("docs:read");
  if (form.scopeDocsWrite) scopes.push("docs:write");
  if (form.scopeDevDocsRead) scopes.push("dev_docs:read");
  if (form.scopeDevDocsWrite) scopes.push("dev_docs:write");
  if (form.scopeBuilds) scopes.push("builds:run");
  if (form.scopePipelines) scopes.push("pipelines:run");
  if (form.scopeScripts) scopes.push("scripts:run");
  if (form.scopeBugsRead) scopes.push("bugs:read");
  if (form.scopeBugsWrite) scopes.push("bugs:write");
  return scopes;
}

async function save() {
  if (created.value) {
    dialogOpen.value = false;
    return;
  }
  const scopes = collectScopes();
  if (!scopes.length) {
    message.error("至少选择一个 scope");
    return;
  }
  if (form.expireMode === "date" && !form.expires_at) {
    message.error("请选择过期日期");
    return;
  }
  try {
    const payload: {
      name: string;
      scopes: string[];
      expires_at?: string;
      expires_in_days?: number;
      revoked?: boolean;
    } = {
      name: form.name,
      scopes,
    };
    if (form.expireMode === "days") {
      payload.expires_in_days = form.expireDays;
    } else if (form.expireMode === "date") {
      payload.expires_at = date(form.expires_at).endOf("day").raw.toISOString();
    }
    if (editingId.value) {
      payload.revoked = !form.enabled;
      await updateToken(editingId.value, payload);
      message.success("已保存");
      table.value?.reload();
      dialogOpen.value = false;
      return;
    }
    const result = await createToken(payload);
    plaintext.value = result.token;
    table.value?.reload();
    try {
      await clipboard.copy(result.token);
      message.success("令牌已创建并复制到剪贴板");
    } catch {
      message.success("令牌已创建，请复制明文");
    }
  } catch (error) {
    message.error(error instanceof Error ? error.message : "保存失败");
  }
}

async function copyPlaintext() {
  if (!plaintext.value) return;
  try {
    await clipboard.copy(plaintext.value);
    message.success("已复制");
  } catch {
    message.error("复制失败");
  }
}

const copyRow = bind(async (row: PersonalAccessToken) => {
  if (!row.copyable) {
    message.warn("该令牌创建于加密存储启用前，无法复制，请删除后重建");
    return;
  }
  try {
    const token = await revealToken(row.id);
    await clipboard.copy(token);
    message.success("已复制");
  } catch (error) {
    message.error(error instanceof Error ? error.message : "复制失败");
  }
});

const remove = bind(async (row: PersonalAccessToken) => {
  try {
    await deleteToken(row.id);
    message.success("已删除");
    table.value?.reload();
  } catch (error) {
    message.error(error instanceof Error ? error.message : "删除失败");
  }
});

function onDialogClosed() {
  plaintext.value = "";
  editingId.value = undefined;
}
</script>

<template>
  <div>
    <ProTable ref="table" url="/resource/tokens" pagination :columns="columns">
      <template #toolbar>
        <u-button
          v-if="hasPermission('resource_tokens:create')"
          type="primary"
          @click.prevent="openCreate"
        >
          创建令牌
        </u-button>
      </template>
      <template #column:scopes="{ rowData }">
        <span class="tag-cell">
          <u-tag
            v-for="scope in (rowData as PersonalAccessToken).scopes || []"
            :key="scope"
            size="small"
            type="info"
          >
            {{ scope }}
          </u-tag>
        </span>
      </template>
      <template #column:status="{ rowData }">
        <u-tag size="small" :type="STATUS_TAG[tokenStatus(rowData as PersonalAccessToken)]">
          {{ STATUS_LABEL[tokenStatus(rowData as PersonalAccessToken)] }}
        </u-tag>
      </template>
      <template #column:action="{ rowData }">
        <u-action-group :max="3" :loading="busyKey === (rowData as PersonalAccessToken).id">
          <u-action
            v-if="hasPermission('resource_tokens:view')"
            @run="copyRow(rowData as PersonalAccessToken)"
          >
            复制
          </u-action>
          <u-action
            v-if="hasPermission('resource_tokens:update')"
            @run="openEdit(rowData as PersonalAccessToken)"
          >
            编辑
          </u-action>
          <u-action
            v-if="hasPermission('resource_tokens:delete')"
            need-confirm
            type="danger"
            @run="remove(rowData as PersonalAccessToken)"
          >
            删除
          </u-action>
        </u-action-group>
      </template>
    </ProTable>

    <FormDialog
      v-model="dialogOpen"
      :title="dialogTitle"
      :model="form"
      :groups="created ? undefined : formGroups"
      :confirm-text="confirmText"
      label-width="90px"
      style="width: 520px"
      @submit="save"
      @closed="onDialogClosed"
    >
      <template v-if="!created" #prepend>
        <p class="create-tip">
          {{
            editingId
              ? "明文令牌不可修改或轮换；改名称、权限或过期后原令牌仍有效。"
              : "创建后可随时在列表中复制明文；请妥善保管令牌。"
          }}
        </p>
      </template>
      <template v-if="!created" #group:basic>
        <u-input label="名称" field="name" :rules="{ required: '必填' }" />
        <u-switch v-if="editingId" label="启用" field="enabled" />
        <u-form-item
          label="Scope"
          tips="skills:read 读技能；agents:run 触发 Agent；docs:* 接口文档；dev_docs:* 开发文档；builds:run 构建执行；pipelines:run 流水线执行；scripts:run 脚本执行；bugs:* 缺陷读写"
        >
          <div class="scope-row">
            <u-checkbox v-model="form.scopeSkills">skills:read</u-checkbox>
            <u-checkbox v-model="form.scopeAgents">agents:run</u-checkbox>
            <u-checkbox v-model="form.scopeDocsRead">docs:read</u-checkbox>
            <u-checkbox v-model="form.scopeDocsWrite">docs:write</u-checkbox>
            <u-checkbox v-model="form.scopeDevDocsRead">dev_docs:read</u-checkbox>
            <u-checkbox v-model="form.scopeDevDocsWrite">dev_docs:write</u-checkbox>
            <u-checkbox v-model="form.scopeBuilds">builds:run 构建执行</u-checkbox>
            <u-checkbox v-model="form.scopePipelines">pipelines:run 流水线执行</u-checkbox>
            <u-checkbox v-model="form.scopeScripts">scripts:run 脚本执行</u-checkbox>
            <u-checkbox v-model="form.scopeBugsRead">bugs:read 缺陷读取</u-checkbox>
            <u-checkbox v-model="form.scopeBugsWrite">bugs:write 缺陷写入</u-checkbox>
          </div>
        </u-form-item>
      </template>
      <template v-if="!created" #group:expire>
        <u-radio-group
          label="过期时间"
          field="expireMode"
          :items="EXPIRE_MODE_OPTIONS"
          tips="到期后令牌自动失效；永不过期需自行妥善保管"
        />
        <u-select
          v-if="form.expireMode === 'days'"
          label="有效天数"
          field="expireDays"
          :options="EXPIRE_DAYS_OPTIONS"
          :rules="{ required: '必填' }"
        />
        <u-date-picker
          v-if="form.expireMode === 'date'"
          label="过期日期"
          field="expires_at"
          placeholder="选择日期"
          :disabled-date="disabledExpiresAt"
          :rules="{ required: '必填' }"
        />
      </template>
      <template #append>
        <div v-if="plaintext" class="once">
          <div class="once-head">
            <strong>明文：</strong>
            <u-button size="small" type="primary" @click="copyPlaintext">复制</u-button>
          </div>
          <code>{{ plaintext }}</code>
        </div>
      </template>
    </FormDialog>
  </div>
</template>

<style scoped lang="scss">
.create-tip {
  margin: 0 0 4px;
  font-size: 13px;
  color: var(--u-text-color-second);
  line-height: 1.5;
}
.scope-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.tag-cell {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px;
}
.once {
  margin-top: 12px;
  padding: 10px;
  background: rgba(var(--u-color-warning-rgb), var(--u-alpha-subtle));
  border-radius: 6px;
  word-break: break-all;
}
.once-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}
</style>
