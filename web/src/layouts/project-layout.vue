<script setup lang="ts">
defineOptions({ name: "ProjectLayout" });
</script>

<template>
  <!-- Project section shell: dual-state (hall / single project) navigation lands in P3. -->
  <div class="section-shell">
    <router-view v-slot="{ Component, route: viewRoute }">
      <component :is="Component" :key="viewRoute.path" class="section-page" />
    </router-view>
  </div>
</template>

<style scoped lang="scss">
.section-shell {
  height: 100%;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* The global shell already insets the page area, so section pages only fill it. */
.section-page {
  flex: 1;
  min-height: 0;
  height: 100%;
}
</style>
