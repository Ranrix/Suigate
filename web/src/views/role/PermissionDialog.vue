<template>
  <el-dialog v-model="permissionVisible" title="" width="700px" :show-close="false">
    <template #header>
      <div class="perm-dialog-header">
        <span class="perm-dialog-title">
          <el-icon>
            <Lock />
          </el-icon>
          {{ t('role.permission.title', { role: currentRole?.name ?? '' }) }}
        </span>
        <el-button text circle :aria-label="t('actions.close')" @click="permissionVisible = false">
          <el-icon>
            <Close />
          </el-icon>
        </el-button>
      </div>
    </template>

    <div class="perm-toolbar">
      <div class="perm-toolbar-left">
        <el-button size="small" @click="checkAll">
          <el-icon><Select /></el-icon>{{ t('role.permission.selectAll') }}
        </el-button>
        <el-button size="small" @click="clearAll">
          <el-icon>
            <CloseBold />
          </el-icon>{{ t('role.permission.clearAll') }}
        </el-button>
        <el-button size="small" @click="expandAll">{{ t('role.permission.expandAll') }}</el-button>
        <el-button size="small" @click="collapseAll">{{ t('role.permission.collapseAll') }}</el-button>
      </div>
      <span class="perm-stats">
        {{ t('role.permission.selected', { count: selectedCount }) }}
      </span>
    </div>

    <div class="perm-tree-wrap">
      <div v-for="dir in menuTree" :key="dir.id" class="perm-dir-block">

        <!-- 目录行 (type=1) -->
        <div class="perm-dir-header" @click="toggleExpand(dir.id)">
          <el-checkbox :model-value="isDirAllChecked(dir)" :indeterminate="isDirPartial(dir)" @change="toggleDir(dir)"
            @click.stop />
          <el-icon class="perm-dir-icon">
            <Folder />
          </el-icon>
          <span class="perm-dir-label">{{ translateMenuTitle(t, dir) }}</span>
          <span class="perm-dir-count">{{ t('role.permission.menuCount', { count: dir.children?.length ?? 0 }) }}</span>
          <el-icon class="perm-expand-icon" :class="{ open: expandedIds.has(dir.id) }">
            <ArrowDown />
          </el-icon>
        </div>

        <!-- 菜单列表 -->
        <Transition name="perm-slide">
          <div v-show="expandedIds.has(dir.id)" class="perm-dir-body">
            <div v-for="menu in dir.children" :key="menu.id" class="perm-menu-row">

              <!-- 菜单页行 -->
              <div class="perm-menu-item">
                <el-checkbox :model-value="checkedIds.has(menu.id)" :indeterminate="isMenuPartial(menu)"
                  @change="toggleMenu(menu, dir.id)" />
                <el-icon class="perm-menu-icon">
                  <Menu />
                </el-icon>
                <span class="perm-menu-label">{{ translateMenuTitle(t, menu) }}</span>
                <span class="perm-perm-code">{{ menu.permission }}</span>
              </div>

              <!-- 功能按钮行 (type=3) -->
              <div v-if="menu.children?.length" class="perm-btn-row">
                <el-tag v-for="btn in menu.children" :key="btn.id" :type="checkedIds.has(btn.id) ? 'primary' : 'info'"
                  class="perm-btn-tag" :effect="checkedIds.has(btn.id) ? 'light' : 'plain'"
                  @click="toggleButton(menu.id, btn, dir.id)">
                  <el-icon v-if="checkedIds.has(btn.id)">
                    <Check />
                  </el-icon>
                  {{ translateMenuTitle(t, btn) }}
                </el-tag>
              </div>
            </div>
          </div>
        </Transition>
      </div>
    </div>

    <template #footer>
      <el-button :disabled="saving" :icon="Close"  @click="permissionVisible = false">{{ t('actions.cancel') }}</el-button>
      <!-- <el-button type="primary" @click="savePermission">
        <el-icon><DocumentChecked /></el-icon>保存权限
      </el-button> -->
      
      <el-button type="primary" :loading="saving" @click="savePermission">
        <el-icon v-if="!saving">
          <DocumentChecked />
        </el-icon>
        {{ saving ? t('role.permission.saving') : t('role.permission.save') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, computed,nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { translateMenuTitle } from '@/composables/utils/menuI18n'
import {
  Check, Close, CloseBold, DocumentChecked, Folder, Menu, Select, ArrowDown,  Lock
} from '@element-plus/icons-vue'

const { t } = useI18n({ useScope: 'global' })
const props = defineProps({
  menuTree: { type: Array, default: () => [] },
  currentRole: { type: Object, default: null },
})
const emit = defineEmits(['save'])

const permissionVisible = ref(false)
const checkedIds = ref(new Set())
const expandedIds = ref(new Set())
const saving = ref(false)
// ── 打开弹窗，回显已有权限 ───────────────────────────────────
function open(role, menuIds) {
  checkedIds.value = new Set(menuIds ?? [])
  expandedIds.value = new Set(props.menuTree.map(d => d.id))
  saving.value = false
  permissionVisible.value = true
}
defineExpose({ open })

// ── 状态判断 ────────────────────────────────────────────────
const selectedCount = computed(() => checkedIds.value.size)

function isMenuPartial(menu) {
  if (!menu.children?.length) return false
  const checked = menu.children.filter(b => checkedIds.value.has(b.id)).length
  return checked > 0 && checked < menu.children.length
}

function isDirAllChecked(dir) {
  if (!dir.children?.length) return false
  return dir.children.every(m => checkedIds.value.has(m.id))
}

function isDirPartial(dir) {
  if (!dir.children?.length) return false
  const any = dir.children.some(m =>
    checkedIds.value.has(m.id) ||
    m.children?.some(b => checkedIds.value.has(b.id))
  )
  return any && !isDirAllChecked(dir)
}

// ── 判断目录下是否还有任何选中项 ────────────────────────────
function hasDirAnyChecked(dir, ids) {
  return dir.children?.some(m =>
    ids.has(m.id) || m.children?.some(b => ids.has(b.id))
  )
}

// ── 交互操作 ────────────────────────────────────────────────
function toggleExpand(id) {
  expandedIds.value.has(id) ? expandedIds.value.delete(id) : expandedIds.value.add(id)
  expandedIds.value = new Set(expandedIds.value)
}

/** 点击目录 checkbox */
function toggleDir(dir) {
  const all = isDirAllChecked(dir)
  const ids = new Set(checkedIds.value)
  if (all) {
    // 取消：移除目录本身 + 所有菜单 + 所有按钮
    ids.delete(dir.id)
    dir.children?.forEach(m => {
      ids.delete(m.id)
      m.children?.forEach(b => ids.delete(b.id))
    })
  } else {
    // 全选：选中目录本身 + 所有菜单（不强制选按钮）
    ids.add(dir.id)
    dir.children?.forEach(m => ids.add(m.id))
  }
  checkedIds.value = ids
}

/** 点击菜单 checkbox */
function toggleMenu(menu, dirId) {
  const ids = new Set(checkedIds.value)
  if (ids.has(menu.id)) {
    // 取消菜单：同步取消其所有按钮
    ids.delete(menu.id)
    menu.children?.forEach(b => ids.delete(b.id))
    // 如果目录下没有任何选中项了，同步取消目录
    const dir = props.menuTree.find(d => d.id === dirId)
    if (dir && !hasDirAnyChecked(dir, ids)) {
      ids.delete(dirId)
    }
  } else {
    // 选中菜单：自动选中父目录
    ids.add(menu.id)
    ids.add(dirId)
  }
  checkedIds.value = ids
}

/** 点击功能按钮 tag */
function toggleButton(menuId, btn, dirId) {
  const ids = new Set(checkedIds.value)
  if (ids.has(btn.id)) {
    ids.delete(btn.id)
    // 如果该菜单下没有任何按钮选中了，取消菜单
    const menu = props.menuTree
      .flatMap(d => d.children ?? [])
      .find(m => m.id === menuId)
    const anyBtnChecked = menu?.children?.some(b => b.id !== btn.id && ids.has(b.id))
    if (!anyBtnChecked) {
      ids.delete(menuId)
      // 如果目录下没有任何选中项了，取消目录
      const dir = props.menuTree.find(d => d.id === dirId)
      if (dir && !hasDirAnyChecked(dir, ids)) {
        ids.delete(dirId)
      }
    }
  } else {
    // 选中按钮：自动选中父菜单和父目录
    ids.add(btn.id)
    ids.add(menuId)
    ids.add(dirId)
  }
  checkedIds.value = ids
}

function checkAll() {
  const ids = new Set()
  props.menuTree.forEach(dir => {
    ids.add(dir.id)
    dir.children?.forEach(m => {
      ids.add(m.id)
      m.children?.forEach(b => ids.add(b.id))
    })
  })
  checkedIds.value = ids
}

function clearAll() {
  checkedIds.value = new Set()
}

function expandAll() {
  expandedIds.value = new Set(props.menuTree.map(d => d.id))
}

function collapseAll() {
  expandedIds.value = new Set()
}

// ── 保存 ────────────────────────────────────────────────────
async function savePermission() {
  const permissions = []
  const menuIds = []

  props.menuTree.forEach(dir => {
    if (checkedIds.value.has(dir.id)) {
      menuIds.push(dir.id)  // 目录只存 id，无 permission
    }
    dir.children?.forEach(m => {
      if (checkedIds.value.has(m.id)) {
        menuIds.push(m.id)
        if (m.permission) permissions.push(m.permission)
      }
      m.children?.forEach(b => {
        if (checkedIds.value.has(b.id)) {
          menuIds.push(b.id)
          if (b.permission) permissions.push(b.permission)
        }
      })
    })
  })

  saving.value = true
  await nextTick()
  emit('save', {
    roleId: props.currentRole.id,
    menuIds,
    permissions,
    done(success = true) {
      saving.value = false
      if (success) permissionVisible.value = false
    },
  })
  // emit('save', {
  //   roleId: props.currentRole.id,
  //   menuIds,
  //   permissions,
  // })
  // permissionVisible.value = false
}
</script>

<style scoped>
.perm-dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 15px;
  font-weight: 500;
}

.perm-dialog-title {
  display: flex;
  align-items: center;
  gap: 6px;
}

.perm-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 0 12px;
  border-bottom: 1px solid var(--el-border-color-light);
  margin-bottom: 4px;
}

.perm-toolbar-left {
  display: flex;
  gap: 6px;
}

.perm-stats {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.perm-tree-wrap {
  max-height: 400px;
  overflow-y: auto;
  padding-right: 4px;
}

.perm-dir-block {
  border: 1px solid var(--el-border-color-light);
  border-radius: 8px;
  margin-bottom: 8px;
  overflow: hidden;
}

.perm-dir-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 14px;
  background: var(--el-fill-color-light);
  cursor: pointer;
  user-select: none;
}

.perm-dir-header:hover {
  background: var(--el-fill-color);
}

.perm-dir-icon {
  color: var(--el-text-color-secondary);
}

.perm-dir-label {
  flex: 1;
  font-size: 13px;
  font-weight: 500;
}

.perm-dir-count {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.perm-expand-icon {
  font-size: 13px;
  color: var(--el-text-color-placeholder);
  transition: transform .2s;
}

.perm-expand-icon.open {
  transform: rotate(180deg);
}

.perm-dir-body {
  padding: 6px 0;
}

.perm-menu-row {
  padding: 4px 14px;
  border-bottom: 1px solid var(--el-border-color-extra-light);
}

.perm-menu-row:last-child {
  border-bottom: none;
}

.perm-menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 0;
}

.perm-menu-icon {
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.perm-menu-label {
  flex: 1;
  font-size: 13px;
}

.perm-perm-code {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
  font-family: monospace;
}

.perm-btn-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 4px 0 8px 24px;
}

.perm-btn-tag {
  cursor: pointer;
  user-select: none;
  display: inline-flex;
  align-items: center;
  gap: 3px;
}

.perm-slide-enter-active,
.perm-slide-leave-active {
  transition: all .2s ease;
  overflow: hidden;
}

.perm-slide-enter-from,
.perm-slide-leave-to {
  max-height: 0;
  opacity: 0;
}

.perm-slide-enter-to,
.perm-slide-leave-from {
  max-height: 600px;
  opacity: 1;
}
</style>