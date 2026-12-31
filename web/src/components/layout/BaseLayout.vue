<template>
  <div class="layout-shell">
    <Sidebar
      :collapse="isCollapse"
      :mobile-open="mobileMenuOpen"
      @navigate="mobileMenuOpen = false"
    />
    <button
      v-if="isMobile && mobileMenuOpen"
      class="sidebar-scrim"
      type="button"
      :aria-label="t('layout.closeNavigation')"
      @click="mobileMenuOpen = false"
    />

    <div class="layout-main">
      <Header
        :collapse="isCollapse"
        :mobile="isMobile"
        @toggle-collapse="toggleNavigation"
      />
      <Tabs />
      <main class="layout-content" id="main-content" tabindex="-1">
        <AppMain />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Sidebar from './Sidebar.vue'
import Header from './Header.vue'
import Tabs from './Tabs.vue'
import AppMain from './AppMain.vue'

const { t } = useI18n({ useScope: 'global' })
const isCollapse = ref(false)
const mobileMenuOpen = ref(false)
const isMobile = ref(false)
let mediaQuery: MediaQueryList | undefined

function updateViewport() {
  isMobile.value = mediaQuery?.matches ?? false
  if (!isMobile.value) mobileMenuOpen.value = false
}

function toggleNavigation() {
  if (isMobile.value) mobileMenuOpen.value = !mobileMenuOpen.value
  else isCollapse.value = !isCollapse.value
}

onMounted(() => {
  mediaQuery = window.matchMedia('(max-width: 767px)')
  updateViewport()
  mediaQuery.addEventListener('change', updateViewport)
})

onUnmounted(() => mediaQuery?.removeEventListener('change', updateViewport))
</script>

<style scoped>
.layout-shell {
  display: flex;
  width: 100%;
  height: 100vh;
  height: 100dvh;
  min-width: 0;
  overflow: hidden;
  background: var(--sui-bg-canvas);
}

.layout-main {
  display: flex;
  min-width: 0;
  min-height: 0;
  flex: 1;
  flex-direction: column;
  overflow: hidden;
}

.layout-content {
  min-width: 0;
  min-height: 0;
  flex: 1;
  overflow: auto;
  padding: 24px;
  background: var(--sui-bg-canvas);
  scrollbar-gutter: stable;
}

.sidebar-scrim {
  position: fixed;
  z-index: 1190;
  inset: 0;
  width: 100%;
  border: 0;
  background: rgb(16 24 40 / 48%);
  cursor: pointer;
}

@media (max-width: 767px) {
  .layout-content {
    padding: 16px;
    scrollbar-gutter: auto;
  }
}

@media (prefers-reduced-motion: reduce) {
  .layout-content {
    scroll-behavior: auto;
  }
}
</style>
