<script setup lang="ts">
defineOptions({ name: "CicdLayout" });

import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { UIcon, UTip } from "@veltra/desktop";

import { resolveMenuIcon } from "@/lib/menu-nav";
import { workspaceGroups } from "@/lib/workspace";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const route = useRoute();
const router = useRouter();

/** Backend groups in seed order (交付, then AI 自动化); empty groups never reach the rail. */
const groups = computed(() => workspaceGroups(auth.menus, "cicd"));
const items = computed(() => groups.value.flatMap((group) => group.children ?? []));

/** Detail / orchestration routes own no rail entry, so they highlight the entry leading to them. */
const DETAIL_ENTRY_PATHS: [RegExp, string][] = [
  [/^\/cicd\/build-runs\/[^/]+$/, "/cicd/build-jobs"],
  [/^\/cicd\/script-runs\/[^/]+$/, "/cicd/script-jobs"],
  [/^\/cicd\/pipelines\/[^/]+\/editor$/, "/cicd/pipelines"],
  [/^\/cicd\/pipeline-runs\/[^/]+$/, "/cicd/pipelines"],
  [/^\/cicd\/agent-runs\/[^/]+$/, "/cicd/agents"],
  [/^\/cicd\/skills\/[^/]+$/, "/cicd/skills"],
];

const activePath = computed(() => {
  const path = route.path;
  const exact = items.value.find((item) => item.path === path);
  if (exact) return exact.path;
  const detail = DETAIL_ENTRY_PATHS.find(([pattern]) => pattern.test(path));
  if (detail) return detail[1];
  // Fallback: the deepest rail entry the route nests under.
  return (
    items.value
      .filter((item) => path.startsWith(`${item.path}/`))
      .sort((a, b) => b.path.length - a.path.length)[0]?.path ?? ""
  );
});

function open(path: string) {
  if (activePath.value !== path) void router.push(path);
}
</script>

<template>
  <div class="cicd-shell">
    <aside class="cicd-rail" aria-label="CI/CD 导航">
      <section
        v-for="(group, index) in groups"
        :key="group.code"
        class="cicd-group"
        :class="{ 'cicd-group--divided': index > 0 }"
        :aria-label="group.title"
      >
        <span class="cicd-group__title" aria-hidden="true">{{ group.title }}</span>
        <u-tip
          v-for="item in group.children"
          :key="item.path"
          :content="item.title"
          direction="right"
          :show-delay="120"
        >
          <button
            type="button"
            class="cicd-item"
            :class="{ 'is-active': activePath === item.path }"
            :aria-label="item.title"
            :aria-current="activePath === item.path ? 'page' : undefined"
            @click="open(item.path)"
          >
            <img v-if="item.icon" class="cicd-item__icon" :src="item.icon" alt="" />
            <u-icon v-else class="cicd-item__icon" :size="18">
              <component :is="resolveMenuIcon(item.path)" />
            </u-icon>
          </button>
        </u-tip>
      </section>
    </aside>

    <div class="cicd-content">
      <router-view v-slot="{ Component, route: viewRoute }">
        <component :is="Component" :key="viewRoute.path" class="cicd-page" />
      </router-view>
    </div>
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;
@use "pkg:@veltra/styles/mixins" as m;

/* The global shell already insets the page area, so only the rail + content split lives here. */
.cicd-shell {
  box-sizing: border-box;
  height: 100%;
  min-height: 0;
  min-width: 0;
  display: flex;
  gap: fn.use-var(gap, large);
  overflow: hidden;
}

/* Icon-only rail: no labels to steal canvas width, tooltips carry the names. */
.cicd-rail {
  flex: 0 0 60px;
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 12px 0;
  border-radius: var(--u-card-radius, #{fn.use-var(radius, large)});
  @include m.glass-surface;
  box-shadow: inset 0 0 0 1px fn.use-var(border, muted-color);
  overflow-y: auto;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
  }
}

.cicd-group {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 0 0 12px;

  &:last-child {
    padding-bottom: 0;
  }

  /* Hairline between 交付 and AI 自动化: the two groups read as one stacked rail */
  &--divided {
    padding-top: 12px;
    margin-top: 2px;
    border-top: 1px solid fn.use-var(border, muted-color);
  }
}

/* Upright vertical label keeps the grouping legible inside 60px */
.cicd-group__title {
  writing-mode: vertical-rl;
  text-orientation: upright;
  font-size: 10px;
  line-height: 1;
  letter-spacing: 0.18em;
  color: fn.use-var(text-color, assist);
  user-select: none;
}

.cicd-item__icon {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  object-fit: contain;
  color: inherit;
}

.cicd-item {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  padding: 0;
  border: 0;
  border-radius: calc(#{fn.use-var(radius, default)} + 2px);
  background: transparent;
  color: fn.use-var(text-color, second);
  cursor: pointer;
  transition:
    background-color var(--u-transition-fast) ease,
    color var(--u-transition-fast) ease;

  &:hover {
    background: fn.use-var(bg-color, hover);
    color: fn.use-var(text-color, title);
  }

  &:active {
    transform: scale(0.96);
  }

  &:focus-visible {
    outline: 2px solid fn.use-var(color, primary);
    outline-offset: 1px;
  }

  /* Active plate: tinted surface plus the accent icon, no extra chrome */
  &.is-active {
    background: color-mix(in srgb, #{fn.use-var(color, primary)} 14%, transparent);
    color: fn.use-var(color, primary);
  }
}

/* Content owns the full viewport height so canvas pages (pipeline editor) can fill it. */
.cicd-content {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.cicd-page {
  flex: 1;
  min-height: 0;
  height: 100%;
}
</style>
