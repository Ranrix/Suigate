<template>
  <div class="app-main">
    <router-view v-slot="{ Component }">
      <keep-alive :include="cacheViews">
        <component :is="Component" />
      </keep-alive>
    </router-view>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useTabs } from '../../composables/utils/useTabs'

const { tabs } = useTabs()
const cacheViews = computed(() => tabs.value.map(item => item.name))
</script>

<style scoped>
.app-main {
  width: 100%;
  height: 100%;
  min-width: 0;
  min-height: 0;
}
</style>
