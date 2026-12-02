<script setup lang="ts">
defineOptions({ name: "GlobalLayout" });

import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { UButton, UDropdown, UIcon } from "@veltra/desktop";
import { AiChat, Books, Logout, Setting } from "@veltra/icons/normal";

import AiChatWorkspace from "@/components/ai-chat/ai-chat-workspace.vue";
import BrandLogo from "@/components/brand-logo";
import MenuSearch from "@/components/menu-search";
import NotificationBell from "@/components/notification-bell";
import ThemeSwitcher from "@/components/theme-switcher";
import { usePermission } from "@/composables/use-permission";
import {
  visibleWorkspaces,
  workspaceLandingPath,
  workspaceOfPath,
  type WorkspaceMeta,
} from "@/lib/workspace";
import { useAiChatStore } from "@/stores/ai-chat";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const aiChat = useAiChatStore();
const router = useRouter();
const route = useRoute();
const { hasPermission } = usePermission();

const workspaces = computed(() => visibleWorkspaces(auth.menus));
const currentWorkspace = computed(() => workspaceOfPath(route.path)?.key ?? "");
const canViewHandbook = computed(() => hasPermission("handbook:view"));
const userMenuOpen = ref(false);

const displayName = computed(() => auth.user?.display_name || auth.user?.username || "");
const nameInitial = computed(() => displayName.value.trim().charAt(0).toUpperCase() || "?");

/** Leaving the current section (or the portal) always drops AI mode first. */
async function leaveAiMode() {
  if (aiChat.aiModeActive) await aiChat.toggleAiMode(false);
}

async function navigate(path: string) {
  await leaveAiMode();
  if (route.path !== path) await router.push(path);
}

async function goWorkspace(ws: WorkspaceMeta) {
  const target = workspaceLandingPath(auth.menus, ws.key);
  if (target) await navigate(target);
}

async function goProfile() {
  userMenuOpen.value = false;
  await navigate("/profile");
}

async function openHandbook() {
  await navigate("/handbook");
}

async function handleLogout() {
  userMenuOpen.value = false;
  await auth.logout();
  await router.replace({ name: "login" });
}

function onVisibility() {
  if (document.visibilityState === "visible") void auth.refreshMe();
}

// AI mode replaces the page area, so any navigation out of it must drop the mode first.
watch(
  () => route.fullPath,
  () => {
    if (aiChat.aiModeActive) void aiChat.toggleAiMode(false);
  },
);

onMounted(() => {
  document.addEventListener("visibilitychange", onVisibility);
});

onUnmounted(() => {
  document.removeEventListener("visibilitychange", onVisibility);
});
</script>

<template>
  <div class="app-shell">
    <header class="app-topbar">
      <div class="app-topbar__left">
        <button type="button" class="app-topbar__brand" title="返回门户首页" @click="navigate('/')">
          <BrandLogo />
        </button>

        <nav v-if="workspaces.length" class="app-topbar__switcher" aria-label="板块切换">
          <button
            v-for="ws in workspaces"
            :key="ws.key"
            type="button"
            class="app-topbar__section"
            :class="{ 'is-active': currentWorkspace === ws.key }"
            :style="{ '--section-accent': ws.accent }"
            @click="goWorkspace(ws)"
          >
            <u-icon :size="14">
              <component :is="ws.icon" />
            </u-icon>
            <span>{{ ws.title }}</span>
          </button>
        </nav>
      </div>

      <div class="app-topbar__right" role="group" aria-label="操作区">
        <u-button
          :type="aiChat.aiModeActive ? 'primary' : undefined"
          :text="!aiChat.aiModeActive"
          class="app-topbar__ai-btn"
          :title="aiChat.aiModeActive ? '切换到经典模式' : '切换到全局 AI 模式'"
          @click="aiChat.toggleAiMode()"
        >
          <u-icon :size="14">
            <AiChat />
          </u-icon>
          {{ aiChat.aiModeActive ? "经典模式" : "AI 模式" }}
        </u-button>
        <MenuSearch />
        <NotificationBell />
        <u-button
          v-if="canViewHandbook"
          text
          class="app-topbar__icon-btn"
          title="操作手册"
          aria-label="操作手册"
          @click="openHandbook"
        >
          <u-icon :size="16">
            <Books />
          </u-icon>
        </u-button>
        <ThemeSwitcher />

        <u-dropdown v-model:visible="userMenuOpen" trigger="click" width="200px">
          <template #trigger>
            <button type="button" class="app-topbar__user" aria-label="用户菜单">
              <span class="app-topbar__avatar" aria-hidden="true">{{ nameInitial }}</span>
              <span class="app-topbar__user-name">{{ displayName }}</span>
            </button>
          </template>
          <template #content>
            <div class="user-menu">
              <div class="user-menu__head">
                <span class="user-menu__name">{{ displayName || "未登录" }}</span>
                <span v-if="auth.user?.username" class="user-menu__account">
                  @{{ auth.user.username }}
                </span>
              </div>
              <button type="button" class="user-menu__item" @click="goProfile">
                <u-icon :size="14">
                  <Setting />
                </u-icon>
                个人设置
              </button>
              <button type="button" class="user-menu__item is-danger" @click="handleLogout">
                <u-icon :size="14">
                  <Logout />
                </u-icon>
                退出登录
              </button>
            </div>
          </template>
        </u-dropdown>
      </div>
    </header>

    <main class="app-main" :class="{ 'is-ai-mode': aiChat.aiModeActive }">
      <AiChatWorkspace v-if="aiChat.aiModeActive" />
      <router-view v-else v-slot="{ Component, route: viewRoute }">
        <Transition name="fade" mode="out-in">
          <component :is="Component" :key="viewRoute.path" class="app-page" />
        </Transition>
      </router-view>
    </main>
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;
@use "pkg:@veltra/styles/mixins" as m;

.app-shell {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: fn.use-var(bg-color, bottom);
  color: fn.use-var(text-color, main);
}

/* ── Unified minimal top bar: portal + section switcher left, utilities right ── */
.app-topbar {
  --topbar-pad-x: #{fn.use-var(gap, large)};

  position: relative;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 16px;
  min-height: 52px;
  padding: 0 var(--topbar-pad-x);
  @include m.glass-surface;
  border-bottom: fn.use-var(border);
  z-index: 2;
}

.app-topbar__left {
  display: flex;
  align-items: center;
  gap: 18px;
  min-width: 0;
}

.app-topbar__brand {
  display: flex;
  align-items: center;
  padding: 0;
  border: 0;
  background: transparent;
  cursor: pointer;
  border-radius: fn.use-var(radius, default);
  transition: opacity var(--u-transition-fast) ease;

  &:hover {
    opacity: 0.82;
  }
}

.app-topbar__switcher {
  display: flex;
  align-items: center;
  gap: 2px;
  min-width: 0;
  overflow: hidden;
}

.app-topbar__section {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 10px;
  border: 0;
  border-radius: fn.use-var(radius, default);
  background: transparent;
  color: fn.use-var(text-color, second);
  font-size: fn.use-var(font-size-main, default);
  cursor: pointer;
  white-space: nowrap;
  transition:
    background-color var(--u-transition-fast) ease,
    color var(--u-transition-fast) ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
    color: fn.use-var(text-color, title);
  }

  /* Current section only gets a tinted plate and a hairline accent */
  &.is-active {
    color: var(--section-accent, #{fn.use-var(color, primary)});
    background: color-mix(
      in srgb,
      var(--section-accent, #{fn.use-var(color, primary)}) 12%,
      transparent
    );

    &::after {
      content: "";
      position: absolute;
      right: 10px;
      bottom: 3px;
      left: 10px;
      height: 2px;
      border-radius: 2px;
      background: var(--section-accent, #{fn.use-var(color, primary)});
      opacity: 0.7;
    }
  }
}

.app-topbar__right {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
}

.app-topbar__ai-btn {
  gap: 4px;
}

.app-topbar__icon-btn {
  min-width: 32px;
  min-height: 32px;
  padding: 0 6px;
}

.app-topbar__user {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  max-width: 180px;
  height: 32px;
  padding: 0 8px;
  border: 0;
  border-radius: fn.use-var(radius, default);
  background: transparent;
  color: inherit;
  cursor: pointer;
  transition: background-color var(--u-transition-fast) ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
  }
}

.app-topbar__avatar {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: color-mix(in srgb, fn.use-var(color, primary) 28%, fn.use-var(bg-color, bottom));
  color: fn.use-var(text-color, title);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.02em;
  line-height: 1;
}

.app-topbar__user-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: fn.use-var(text-color, second);
  font-size: fn.use-var(font-size-main, default);
}

.user-menu {
  display: flex;
  flex-direction: column;
  padding: 6px;
}

.user-menu__head {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px 10px 10px;
  border-bottom: 1px solid color-mix(in srgb, fn.use-var(border, muted-color) 55%, transparent);
  margin-bottom: 4px;
}

.user-menu__name {
  font-size: fn.use-var(font-size-main, default);
  font-weight: 600;
  color: fn.use-var(text-color, title);
}

.user-menu__account {
  font-size: fn.use-var(font-size-assist, small);
  color: fn.use-var(text-color, assist);
}

.user-menu__item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 8px 10px;
  border: 0;
  border-radius: fn.use-var(radius, default);
  background: transparent;
  color: fn.use-var(text-color, main);
  font-size: fn.use-var(font-size-main, default);
  text-align: left;
  cursor: pointer;

  &:hover {
    background: fn.use-var(bg-color, hover);
  }

  &.is-danger {
    color: #b3452e;
  }
}

.app-main {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: fn.use-var(bg-color, middle);
  /* Ambient wash: frosted surfaces blur what sits behind them, so the page
     needs some tonal variation. Both stops stay near the base tone to keep
     text contrast intact, and the tints follow the theme accent. */
  background-image:
    radial-gradient(120% 80% at 0% 0%, rgba(var(--u-color-primary-rgb), 0.06), transparent 55%),
    radial-gradient(100% 70% at 100% 100%, rgba(var(--u-color-primary-rgb), 0.04), transparent 60%);

  &.is-ai-mode {
    display: flex;
    overflow: hidden;
  }
}

.app-page {
  flex: 1;
  min-height: 0;
  gap: fn.use-var(gap, large);
  padding: fn.use-var(gap, large);
  height: 100%;
}
</style>
