<script setup lang="ts">
import { computed, onMounted, onUnmounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { UButton, UGroupNav, UIcon } from "@veltra/desktop";
import type { NavItem } from "@veltra/desktop";
import { AiChat, ArrowLeft, Logout } from "@veltra/icons/normal";

import AiChatWorkspace from "@/components/ai-chat/ai-chat-workspace.vue";
import AppBreadcrumb from "@/components/app-breadcrumb";
import AppWorkspaceTabs from "@/components/app-workspace-tabs";
import BrandLogo from "@/components/brand-logo";
import MenuSearch from "@/components/menu-search";
import NotificationBell from "@/components/notification-bell";
import ThemeSwitcher from "@/components/theme-switcher";
import { resolveRouteTitle } from "@/composables/use-breadcrumb";
import { menuGroupsToGroupNav } from "@/lib/menu-nav";
import { useAiChatStore } from "@/stores/ai-chat";
import { useAuthStore } from "@/stores/auth";
import { useTabsStore } from "@/stores/tabs";

const auth = useAuthStore();
const tabsStore = useTabsStore();
const aiChat = useAiChatStore();
const router = useRouter();
const route = useRoute();

/** Embed mode: strip shell UI for iframe embedding (dashboard dialogs). */
const embed = computed(() => route.query._embed === "1");

function historyString(key: string): string {
  const value = window.history.state?.[key];
  return typeof value === "string" ? value : "";
}

function locationPath(full: string): string {
  return (full.split("?")[0] ?? "").split("#")[0] ?? "";
}

/** Where the embed dialog can return. Empty on the page that opened the dialog. */
const embedBack = computed(() => {
  if (route.query._embed !== "1") return "";
  const projectReturn = historyString("projectReturn");
  if (projectReturn) {
    return locationPath(projectReturn) === route.path ? "" : "返回项目";
  }
  const back = historyString("back");
  if (!back || back === route.fullPath) return "";
  return "返回";
});

function goEmbedBack() {
  const projectReturn = historyString("projectReturn");
  if (projectReturn && locationPath(projectReturn) !== route.path) {
    if (projectReturn === historyString("back")) {
      router.back();
      return;
    }
    const url = new URL(projectReturn, window.location.origin);
    const query: Record<string, string> = {};
    url.searchParams.forEach((value, key) => {
      query[key] = value;
    });
    void router.push({
      path: url.pathname,
      query,
      hash: url.hash,
      state: { projectReturn },
    });
    return;
  }
  router.back();
}

const displayName = computed(() => auth.user?.display_name || auth.user?.username || "");
const nameInitial = computed(() => {
  const name = displayName.value.trim();
  return name ? name.charAt(0).toUpperCase() : "?";
});

const navGroups = computed(() => menuGroupsToGroupNav(auth.menus));
const currentPath = computed(() => route.path);

watch(
  () => [route.fullPath, auth.menus] as const,
  () => {
    if (embed.value) return;
    tabsStore.syncFromRoute(route, resolveRouteTitle(route, auth.menus));
  },
  { immediate: true },
);

function onVisibility() {
  if (document.visibilityState === "visible") {
    void auth.refreshMe();
  }
}

onMounted(() => {
  document.addEventListener("visibilitychange", onVisibility);
});

onUnmounted(() => {
  document.removeEventListener("visibilitychange", onVisibility);
});

async function handleLogout() {
  await auth.logout();
  await router.replace({ name: "login" });
}

function onNavClick(item: NavItem) {
  if (item.path && !item.disabled) {
    void router.push(item.path);
  }
}
</script>

<template>
  <!-- Embed mode: bare page content for iframe embedding -->
  <main v-if="embed" class="app-embed">
    <div v-if="embedBack" class="app-embed__back">
      <u-button text size="small" @click="goEmbedBack">
        <u-icon :size="14"><ArrowLeft /></u-icon>
        {{ embedBack }}
      </u-button>
    </div>
    <router-view v-slot="{ Component, route: viewRoute }">
      <component :is="Component" :key="viewRoute.path" class="app-page" />
    </router-view>
  </main>

  <div v-else class="app-shell">
    <aside v-if="!aiChat.aiModeActive" class="app-sidebar">
      <div class="app-sidebar__brand">
        <BrandLogo />
      </div>
      <u-group-nav
        class="app-nav"
        :groups="navGroups"
        :current-path="currentPath"
        @item-click="onNavClick"
      />
    </aside>

    <div class="app-body">
      <!-- Thin continuous rail: crumb + quiet utilities on one height; tabs as whisper ledge -->
      <header class="app-rail">
        <div class="app-rail__bar">
          <AppBreadcrumb v-if="!aiChat.aiModeActive" />
          <div v-else class="app-rail__brand-title">
            <svg
              class="brand-logo__mark"
              viewBox="0 0 40 40"
              width="24"
              height="24"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
              aria-hidden="true"
            >
              <path
                d="M6 28 L20 34 L34 28 L34 22 L20 28 L6 22 Z"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linejoin="round"
                class="brand-logo__verdigris"
              />
              <path
                d="M6 20 L20 26 L34 20 L34 14 L20 20 L6 14 Z"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linejoin="round"
                class="brand-logo__verdigris"
              />
              <path
                d="M6 12 L20 18 L34 12 L28 8 L20 11 L12 8 Z"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linejoin="round"
                class="brand-logo__verdigris"
              />
              <path
                d="M12 8 L20 11 L28 8"
                stroke="currentColor"
                stroke-width="1.2"
                stroke-linecap="round"
                class="brand-logo__brass"
              />
              <path
                d="M20 11 V34"
                stroke="currentColor"
                stroke-width="1"
                stroke-linecap="round"
                opacity="0.55"
                class="brand-logo__brass"
              />
            </svg>
            <span class="brand-title__text">磐石开发平台</span>
          </div>
          <div class="app-rail__utils" role="group" aria-label="操作区">
            <u-button
              :type="aiChat.aiModeActive ? 'primary' : 'text'"
              class="app-rail__ai-btn"
              :title="aiChat.aiModeActive ? '切换到经典模式' : '切换到全局 AI 模式'"
              @click="aiChat.toggleAiMode()"
            >
              <u-icon :size="14">
                <AiChat />
              </u-icon>
              {{ aiChat.aiModeActive ? "经典模式" : "AI 模式" }}
            </u-button>
            <MenuSearch v-if="!aiChat.aiModeActive" />
            <ThemeSwitcher />
            <NotificationBell v-if="!aiChat.aiModeActive" />
            <span class="app-rail__identity">
              <span class="app-rail__avatar" aria-hidden="true">{{ nameInitial }}</span>
              <span class="user-name">{{ displayName }}</span>
            </span>
            <u-button text type="primary" class="app-rail__logout" @click="handleLogout">
              <u-icon :size="14">
                <Logout />
              </u-icon>
              退出
            </u-button>
          </div>
        </div>
        <div v-if="!aiChat.aiModeActive" class="app-rail__tabs">
          <AppWorkspaceTabs />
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
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;

.app-embed {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: fn.use-var(bg-color, bottom);
  color: fn.use-var(text-color, main);
}

.app-embed__back {
  flex: none;
  padding: fn.use-var(gap, large) fn.use-var(gap, large) 0;
}

.app-embed > .app-page {
  flex: 1;
  min-height: 0;
  height: auto;
}

.app-shell {
  height: 100%;
  display: flex;
  overflow: hidden;
  background: fn.use-var(bg-color, bottom);
  color: fn.use-var(text-color, main);
}

.app-sidebar {
  --sidebar-width: 240px;

  flex-shrink: 0;
  width: var(--sidebar-width);
  min-width: var(--sidebar-width);
  max-width: var(--sidebar-width);
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: none;
  outline: none;
  /* Sidebar bg follows the theme nav config (--u-nav-bg-color), reproducible across dark/light switches */
  background: var(--u-nav-bg-color);
  box-shadow: 4px 0 24px rgb(0 0 0 / 28%);

  /* Brand text follows the sidebar foreground (--u-nav-*), same source as group-nav, readable on both */
  :deep(.brand-logo__name) {
    color: var(--u-nav-second-color);
  }

  :deep(.brand-logo__sub) {
    color: var(--u-nav-strong-color);
  }
}

.app-sidebar__brand {
  position: relative;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  min-height: 68px;
  padding: 0 16px;
  border: none;
  /* A very light silk gradient over the brand area, fading downward, layering it from nav without a card;
     以侧栏前景色淡调出，深浅侧栏下均有层次且不打架 */
  background: linear-gradient(
    180deg,
    color-mix(in srgb, var(--u-nav-strong-color) 7%, transparent) 0%,
    transparent 100%
  );

  /* Shares the nav's base color, separated only by a soft hairline, avoiding a disjointed feel */
  &::after {
    content: "";
    position: absolute;
    right: 0;
    bottom: 0;
    left: 0;
    height: 1px;
    background: color-mix(in srgb, fn.use-var(border, muted-color) 70%, transparent);
  }
}

.app-nav {
  flex: 1;
  min-height: 0;
  width: 100%;
  overflow: hidden;
  border: none;
  /* Cancels u-group-nav's built-in card styling so it blends into the sidebar bg */
  border-radius: 0;
  background: transparent;
  box-shadow: none;

  :deep(*) {
    border: none;
  }
}

.app-body {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: fn.use-var(bg-color, middle);
}

/* ── Thin continuous rail ──
   Single-height bar: breadcrumb left, quiet utils right; tabs whisper below */
.app-rail {
  --rail-pad-x: #{fn.use-var(gap, large)};

  position: relative;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: fn.use-var(bg-color, top);
  z-index: 2;
}

.app-rail__bar {
  display: flex;
  align-items: center;
  gap: 16px;
  min-height: 44px;
  padding: 0 var(--rail-pad-x);
}

.app-rail__utils {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
}

.app-rail__identity {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  margin: 0;
  padding: 0 2px;
}

.app-rail__avatar {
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

.user-name {
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: fn.use-var(text-color, second);
  font-size: fn.use-var(font-size-main, default);
  font-weight: 400;
}

.app-rail__logout {
  gap: 4px;
}

.app-rail__brand-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: fn.use-var(text-color, title);

  .brand-logo__mark {
    flex-shrink: 0;
  }

  .brand-logo__verdigris {
    color: fn.use-var(color, primary);
  }

  .brand-logo__brass {
    color: #b08a4a;
  }
}

.app-rail__ai-btn {
  gap: 4px;
}

.app-rail__tabs {
  min-width: 0;
  padding: 0 var(--rail-pad-x) 0;
}

.app-main {
  /* Cannot use height: 100%: it would fill .app-body's full height and push out the rail,
     导致页面底部被 overflow:hidden 裁掉一截 */
  flex: 1;
  min-height: 0;

  &.is-ai-mode {
    display: flex;
    overflow: hidden;
  }
}

.app-page {
  gap: fn.use-var(gap, large);
  padding: fn.use-var(gap, large);
  height: 100%;
}
</style>
