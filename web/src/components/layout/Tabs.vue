<template>
  <div class="tabs-container">
    <nav ref="tabsRef" class="tabs" :aria-label="t('layout.openedPages')">
      <div v-for="item in tabs" :key="item.path" class="tab-entry">
        <button
          class="tab-item"
          :class="{ active: activeTabName === item.name }"
          type="button"
          :aria-current="activeTabName === item.name ? 'page' : undefined"
          @click="handleClick(item)"
          @keydown.enter.prevent="handleClick(item)"
          @keydown.space.prevent="handleClick(item)"
        >
          <span class="tab-title">{{ tabTitle(item) }}</span>
        </button>
        <button
          v-if="item.path !== '/dashboard'"
          class="close-btn"
          type="button"
          :aria-label="t('layout.closeTab', { title: tabTitle(item) })"
          @click="handleRemove(item.name)"
        >
          <span aria-hidden="true">×</span>
        </button>
      </div>
    </nav>
    <div class="tabs-action">
      <el-dropdown trigger="click" @command="handleCommand">
        <el-button class="tabs-menu-button" text size="small" :aria-label="t('layout.manageTabs')">
          {{ t('layout.tabsLabel') }}
          <el-icon class="tabs-menu-icon" aria-hidden="true"><ArrowDown /></el-icon>
        </el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="current">
              {{ t('layout.closeCurrentTab') }}
            </el-dropdown-item>
            <el-dropdown-item command="other">
              {{ t('layout.closeOtherTabs') }}
            </el-dropdown-item>
            <el-dropdown-item command="all">
              {{ t('layout.closeAllTabs') }}
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
</template>

<script setup lang="ts">
import { watch, onMounted, computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowDown } from '@element-plus/icons-vue'

import {
  useRoute,
  useRouter
} from 'vue-router'
import type { TabItem } from '../../composables/utils/useTabs'
import { useTabs } from '../../composables/utils/useTabs'

import { getMenuByPath, getActiveMenuName, getTabStorageKey } from '../../composables/utils/menu'
import { translateMenuTitle, translateTabTitle } from '../../composables/utils/menuI18n'

const route = useRoute()
const router = useRouter()
const { t } = useI18n({ useScope: 'global' })
const tabTitle = (item: TabItem) => translateTabTitle(t, item)
const {
  tabs,
  addTab,
  removeTab,
  setTabs,
  updateTabLastPath,
  closeOthers,
  closeAll
} = useTabs()
let inited = false

const activeTabName = computed(() => getActiveMenuName(route.path))
/**
 * 初始化恢复 tabs
 */
onMounted(() => {
  //const cache = localStorage.getItem('admin-tabs')
  const cache = localStorage.getItem(getTabStorageKey())
  if (cache) {
    try {
      setTabs(JSON.parse(cache))
    } catch (err) {
      console.error(err)
    }
  }
  inited = true
  setTimeout(() => {
    scrollActiveTabIntoView()
  }, 100)
})

watch(
  () => route.fullPath,
  async (path) => {
    const menu = getMenuByPath(path)
    if (!menu) {
      return
    }
    if (menu.activeMenu) {
      // 详情页：更新父 tab 的 lastPath
      updateTabLastPath(menu.activeMenu, route.fullPath)
      return
    }
    updateTabLastPath(menu.name, route.fullPath)
    addTab({
      title: translateMenuTitle(t, menu),
      name: menu.name,
      path: route.fullPath,
      fixed: path === '/dashboard'
    })

    // 自动滚动到当前Tab
    await nextTick()
    scrollActiveTabIntoView()
  },
  {
    immediate: true
  }
)
/**
 * tabs 持久化
 */
watch(
  tabs,
  (val) => {
    if (!inited) return
    localStorage.setItem(
      getTabStorageKey(),//'admin-tabs',
      JSON.stringify(val)
    )
  },
  {
    deep: true
  }
)
const handleClick = (item: TabItem) => {
  const target = item.lastPath ?? item.path
  if (route.fullPath === target) return
  router.push(target)
}

const handleRemove = (name: string) => {
  const currentIndex = tabs.value.findIndex(
    item => item.name === name
  )
  removeTab(name)
  if (route.name === name) {
    // const lastTab = tabs.value[tabs.value.length - 1]
    // if (lastTab) {
    //   router.push(lastTab.path)
    // }
    const nextTab =
      tabs.value[currentIndex] ||
      tabs.value[currentIndex - 1]
    if (nextTab) {
      router.push(nextTab.path)
    } else {
      router.push('/dashboard')
    }
  }

  nextTick(() => {
    scrollActiveTabIntoView()
  })
}

// 右键菜单操作
const handleCommand = (command: string) => {
  switch (command) {
    // 关闭当前
    case 'current':
      if (route.name !== 'Dashboard') {
        handleRemove(route.name as string)
      }
      break
    // 关闭其他
    case 'other':
      if (!activeTabName.value) {
        return
      }
      closeOthers(activeTabName.value)
      const currentTab = tabs.value.find(
        item => item.name === activeTabName.value
      )
      if (currentTab) {
        router.push(currentTab.path)
      }
      break
    // 关闭全部
    case 'all':
      closeAll()
      router.push('/dashboard')
      break
  }
}

const tabsRef = ref<HTMLElement>()
// const scrollActiveTabIntoView = async () => {
//   await nextTick()
//   const active = document.querySelector(
//     '.tab-item.active'
//   ) as HTMLElement
//   const container = tabsRef.value
//   if (!active || !container) return
//   const left =
//     active.offsetLeft -
//     container.clientWidth / 2 +
//     active.clientWidth / 2
//   container.scrollTo({
//     left,
//     behavior: 'smooth'
//   })
// }
const scrollActiveTabIntoView = () => {
  const container = tabsRef.value
  const active = document.querySelector(
    '.tab-item.active'
  ) as HTMLElement
  if (!container || !active) {
    return
  }
  const left =
    active.offsetLeft -
    container.clientWidth / 2 +
    active.clientWidth / 2
  container.scrollTo({
    left: Math.max(0, left),
    behavior: 'smooth'
  })
}

</script>

<style scoped>
.tabs-container {
  display: flex;
  flex: 0 0 40px;
  align-items: stretch;
  min-width: 0;
  border-bottom: 1px solid var(--sui-border);
  background: var(--sui-bg-surface);
}

.tabs {
  display: flex;
  min-width: 0;
  flex: 1;
  align-items: center;
  gap: 4px;
  overflow-x: auto;
  overflow-y: hidden;
  padding: 0 16px;
  scrollbar-width: none;
  scroll-behavior: smooth;
}

.tabs::-webkit-scrollbar {
  display: none;
}

.tab-entry {
  display: inline-flex;
  height: 30px;
  flex: 0 0 auto;
  align-items: center;
  border: 1px solid transparent;
  border-radius: var(--sui-radius-control);
  color: var(--sui-text-muted);
  background: transparent;
  transition: color var(--sui-motion-fast) var(--sui-ease-standard),
    background-color var(--sui-motion-fast) var(--sui-ease-standard),
    border-color var(--sui-motion-fast) var(--sui-ease-standard);
}

.tab-entry:hover {
  color: var(--sui-text-primary);
  background: var(--sui-bg-subtle);
}

.tab-item {
  display: inline-flex;
  min-width: 0;
  height: 28px;
  align-items: center;
  padding: 0 10px;
  border: 0;
  border-radius: inherit;
  color: inherit;
  background: transparent;
  cursor: pointer;
  font: inherit;
}

.tab-item.active {
  color: var(--sui-primary-hover);
  font-weight: 600;
}

.tab-title {
  max-width: 180px;
  overflow: hidden;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.close-btn {
  display: grid;
  width: 24px;
  height: 26px;
  flex: 0 0 24px;
  place-items: center;
  margin-right: 2px;
  border: 0;
  border-radius: 4px;
  color: currentColor;
  background: transparent;
  cursor: pointer;
  font-size: 14px;
  opacity: 0.72;
  transition: background-color var(--sui-motion-fast) var(--sui-ease-standard), opacity var(--sui-motion-fast) var(--sui-ease-standard);
}

.close-btn:hover {
  background: var(--sui-border);
  opacity: 1;
}

.tabs-menu-button {
  display: inline-flex;
  min-height: 30px;
  align-items: center;
  gap: 5px;
  padding: 0 12px;
  color: var(--sui-text-muted);
  font-size: 12px;
}

.tabs-menu-icon {
  display: inline-flex;
  width: 12px;
  height: 12px;
  align-items: center;
  justify-content: center;
  font-size: 11px;
}

.tabs-menu-button:hover {
  color: var(--sui-text-primary);
  background: var(--sui-bg-subtle);
}

.tabs-action {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  padding: 0 4px;
  border-left: 1px solid var(--sui-border);
}

.tab-item:focus-visible,
.close-btn:focus-visible {
  position: relative;
  z-index: 1;
  outline: 2px solid var(--sui-primary);
  outline-offset: 1px;
}

@media (max-width: 767px) {
  .tabs {
    padding: 0 8px;
  }

  .tab-title {
    max-width: 132px;
  }

  .tabs-menu-button {
    padding: 0 8px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .tabs,
  .tab-entry,
  .close-btn {
    scroll-behavior: auto;
    transition: none;
  }
}
</style>
