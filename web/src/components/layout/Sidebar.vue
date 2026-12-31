<template>
  <aside
    class="sidebar"
    :class="{ 'sidebar--collapsed': collapse && !mobileOpen, 'sidebar--mobile-open': mobileOpen }"
    :style="{ width: collapse ? '64px' : '240px' }"
    :aria-label="t('layout.mainNavigation')"
  >
    <div class="brand" :class="{ 'brand--collapsed': collapse && !mobileOpen }">
      <img class="brand-logo" src="/icons.png" :alt="t('layout.logoAlt', { appName })" />
      <div v-if="!collapse || mobileOpen" class="brand-copy">
        <span class="brand-name">{{ appName }}</span>
        <span class="brand-caption">AI GATEWAY</span>
      </div>
    </div>

    <nav class="sidebar-navigation" :aria-label="t('layout.productNavigation')">
      <el-menu
        :default-active="route.path"
        class="menu"
        :collapse="collapse && !mobileOpen"
        :collapse-transition="false"
        :unique-opened="false"
        router
        @select="emit('navigate')"
      >
        <el-menu-item index="/dashboard" :aria-label="t('nav.dashboard')">
          <el-icon><Odometer /></el-icon>
          <template #title><span>{{ t('nav.dashboard') }}</span></template>
        </el-menu-item>

        <template v-for="menu in auth.menus" :key="menu.id">
          <el-sub-menu v-if="menu.children?.length" :index="menu.path || String(menu.id)">
            <template #title>
              <el-icon><component :is="iconMap[menu.icon] ?? Setting" /></el-icon>
              <span>{{ translateMenuTitle(t, menu) }}</span>
            </template>
            <el-menu-item v-for="child in menu.children" :key="child.id" :index="child.path">
              <el-icon><component :is="iconMap[child.icon] ?? Grid" /></el-icon>
              <template #title><span>{{ translateMenuTitle(t, child) }}</span></template>
            </el-menu-item>
          </el-sub-menu>

          <el-menu-item v-else :index="menu.path">
            <el-icon><component :is="iconMap[menu.icon] ?? Grid" /></el-icon>
            <template #title><span>{{ translateMenuTitle(t, menu) }}</span></template>
          </el-menu-item>
        </template>
      </el-menu>
    </nav>
  </aside>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'
import {
  Avatar,
  Box,
  Coin,
  Collection,
  Connection,
  CreditCard,
  Document,
  EditPen,
  Files,
  Finished,
  FolderChecked,
  Grid,
  House,
  Key,
  Menu,
  Money,
  Odometer,
  Paperclip,
  PriceTag,
  Setting,
  Tickets,
  Upload,
  User,
  Wallet,
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import { translateMenuTitle } from '@/composables/utils/menuI18n'

defineProps<{ collapse: boolean; mobileOpen?: boolean }>()
const emit = defineEmits<{ navigate: [] }>()

const route = useRoute()
const { t } = useI18n({ useScope: 'global' })
const auth = useAuthStore()
const appName = __APP_NAME__

const iconMap: Record<string, unknown> = {
  Avatar,
  Box,
  Coin,
  Collection,
  Connection,
  CreditCard,
  Document,
  EditPen,
  Files,
  Finished,
  FolderChecked,
  Grid,
  House,
  Key,
  Menu,
  Money,
  Odometer,
  Paperclip,
  PriceTag,
  Setting,
  Tickets,
  Upload,
  User,
  Wallet,
}
</script>

<style scoped>
.sidebar {
  display: flex;
  flex: 0 0 auto;
  flex-direction: column;
  height: 100vh;
  height: 100dvh;
  overflow: hidden;
  background: var(--sui-bg-surface);
  border-right: 1px solid var(--sui-border);
  transition: width var(--sui-motion-base) var(--sui-ease-standard);
}

.brand {
  display: flex;
  flex: 0 0 56px;
  align-items: center;
  gap: 10px;
  min-width: 0;
  padding: 0 20px;
  border-bottom: 1px solid var(--sui-border);
}

.brand--collapsed {
  justify-content: center;
  padding: 0;
}

.brand-logo {
  width: 38px;
  height: 38px;
  flex: 0 0 38px;
  object-fit: contain;
}

.brand-copy {
  display: flex;
  min-width: 0;
  flex-direction: column;
  line-height: 1.15;
}

.brand-name {
  overflow: hidden;
  color: var(--sui-text-primary);
  font-size: 15px;
  font-weight: 650;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.brand-caption {
  margin-top: 4px;
  color: var(--sui-text-muted);
  font-size: 9px;
  font-weight: 600;
  letter-spacing: 1.1px;
}

.sidebar-navigation {
  min-height: 0;
  flex: 1;
  overflow-x: hidden;
  overflow-y: auto;
  padding: 12px 10px;
}

.sidebar--collapsed .sidebar-navigation {
  padding-right: 0;
  padding-left: 0;
}

.menu {
  border-right: 0;
  background: transparent;
}

.menu :deep(.el-menu-item),
.menu :deep(.el-sub-menu__title) {
  height: 40px;
  margin: 2px 0;
  padding-right: 12px;
  padding-left: 12px;
  border-radius: 7px;
  color: var(--sui-text-secondary);
  line-height: 40px;
  transition: color var(--sui-motion-fast) var(--sui-ease-standard),
    background-color var(--sui-motion-fast) var(--sui-ease-standard);
}

.menu :deep(.el-menu-item .el-icon),
.menu :deep(.el-sub-menu__title .el-icon) {
  color: var(--sui-text-muted);
  font-size: 17px;
}

.sidebar--collapsed .menu :deep(.el-menu-item),
.sidebar--collapsed .menu :deep(.el-sub-menu__title) {
  justify-content: center;
  padding-right: 0 !important;
  padding-left: 0 !important;
}

.sidebar--collapsed .menu :deep(.el-menu-item .el-icon),
.sidebar--collapsed .menu :deep(.el-sub-menu__title .el-icon) {
  margin-right: 0;
}

.menu :deep(.el-menu-item:hover),
.menu :deep(.el-sub-menu__title:hover) {
  color: var(--sui-text-primary);
  background: var(--sui-bg-subtle);
}

.menu :deep(.el-menu-item.is-active) {
  color: var(--sui-primary-hover);
  background: var(--sui-bg-selected);
  font-weight: 600;
}

.menu :deep(.el-menu-item.is-active .el-icon) {
  color: var(--sui-primary);
}

.menu :deep(.el-sub-menu .el-menu-item) {
  min-width: 0;
  padding-left: 42px !important;
}

.menu :deep(.el-menu--inline) {
  padding: 2px 0 4px;
  background: transparent;
}

.menu :deep(.el-menu-item:focus-visible),
.menu :deep(.el-sub-menu__title:focus-visible) {
  outline: 2px solid var(--sui-primary);
  outline-offset: 1px;
}

@media (max-width: 767px) {
  .sidebar {
    position: fixed;
    z-index: 1200;
    top: 0;
    bottom: 0;
    left: 0;
    width: 240px !important;
    box-shadow: var(--sui-shadow-menu);
    transform: translateX(-102%);
    transition: transform var(--sui-motion-base) var(--sui-ease-standard);
  }

  .sidebar--mobile-open {
    transform: translateX(0);
  }

  .brand {
    padding: 0 20px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .sidebar,
  .menu :deep(.el-menu-item),
  .menu :deep(.el-sub-menu__title) {
    transition: none;
  }
}
</style>
