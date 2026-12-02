<script setup lang="ts">
defineOptions({ name: "SystemLayout" });

import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { UIcon } from "@veltra/desktop";

import { resolveMenuIcon } from "@/lib/menu-nav";
import { workspaceGroups } from "@/lib/workspace";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const route = useRoute();
const router = useRouter();

/** Grouped catalog straight from the backend; empty groups never reach the sidebar. */
const groups = computed(() => workspaceGroups(auth.menus, "system"));

/** Exact match keeps parent paths from highlighting detail routes they do not own. */
function isActive(path: string): boolean {
  return route.path === path;
}

function open(path: string) {
  if (!isActive(path)) void router.push(path);
}
</script>

<template>
  <div class="system-shell">
    <aside class="system-rail" aria-label="系统管理导航">
      <div class="system-rail__head">
        <span class="system-rail__title">系统管理</span>
        <span class="system-rail__subtitle">运维与权限</span>
      </div>

      <nav class="system-rail__nav">
        <section v-for="group in groups" :key="group.code" class="system-group">
          <h2 class="system-group__title">{{ group.title }}</h2>
          <ul class="system-group__list">
            <li v-for="item in group.children" :key="item.path">
              <button
                type="button"
                class="system-item"
                :class="{ 'is-active': isActive(item.path) }"
                :aria-current="isActive(item.path) ? 'page' : undefined"
                @click="open(item.path)"
              >
                <img v-if="item.icon" class="system-item__icon" :src="item.icon" alt="" />
                <u-icon v-else class="system-item__icon" :size="15">
                  <component :is="resolveMenuIcon(item.path)" />
                </u-icon>
                <span class="system-item__label">{{ item.title }}</span>
              </button>
            </li>
          </ul>
        </section>
      </nav>
    </aside>

    <div class="system-content">
      <router-view v-slot="{ Component, route: viewRoute }">
        <component :is="Component" :key="viewRoute.path" class="system-content__page" />
      </router-view>
    </div>
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;
@use "pkg:@veltra/styles/mixins" as m;

/* The global shell already insets the page area, so only the column split lives here. */
.system-shell {
  box-sizing: border-box;
  height: 100%;
  min-height: 0;
  min-width: 0;
  display: flex;
  gap: fn.use-var(gap, large);
  overflow: hidden;
}

/* Settings-style category column: quiet surface, only the active row gets weight. */
.system-rail {
  flex: 0 0 208px;
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 14px 10px;
  border-radius: var(--u-card-radius, #{fn.use-var(radius, large)});
  @include m.glass-surface;
  box-shadow: inset 0 0 0 1px fn.use-var(border, muted-color);
}

.system-rail__head {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 2px 10px 12px;
  margin-bottom: 4px;
  border-bottom: fn.use-var(border);
}

.system-rail__title {
  font-size: fn.use-var(font-size-main, large);
  font-weight: 600;
  color: fn.use-var(text-color, title);
}

.system-rail__subtitle {
  font-size: fn.use-var(font-size-assist, small);
  color: fn.use-var(text-color, assist);
  letter-spacing: 0.02em;
}

.system-rail__nav {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding-top: 10px;
}

.system-group + .system-group {
  margin-top: 14px;
}

.system-group__title {
  margin: 0 0 6px;
  padding: 0 10px;
  font-size: fn.use-var(font-size-assist, small);
  font-weight: 500;
  letter-spacing: 0.04em;
  color: fn.use-var(text-color, assist);
}

.system-group__list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.system-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 32px;
  padding: 0 10px;
  border: 0;
  border-radius: calc(#{fn.use-var(radius, default)} + 2px);
  background: transparent;
  color: fn.use-var(text-color, second);
  font-size: fn.use-var(font-size-main, default);
  text-align: left;
  cursor: pointer;
  transition:
    background-color var(--u-transition-fast) ease,
    color var(--u-transition-fast) ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
    color: fn.use-var(text-color, title);
  }

  &:active {
    transform: scale(0.985);
  }

  /* Active row: tinted plate plus a hairline of the section accent */
  &.is-active {
    background: color-mix(in srgb, #{fn.use-var(color, primary)} 12%, transparent);
    color: fn.use-var(color, primary);
    font-weight: 500;
  }
}

.system-item__icon {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 15px;
  height: 15px;
  object-fit: contain;
  color: inherit;
}

.system-item__label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Content area owns its scrolling so each management page keeps its own layout. */
.system-content {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow-x: hidden;
  overflow-y: auto;
}

.system-content__page {
  flex: 1;
  min-height: 0;
  height: 100%;
}
</style>
