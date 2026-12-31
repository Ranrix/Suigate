<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { Plus, Edit, Search, Refresh, Delete, DocumentChecked, Close, Lock, ArrowDown, ArrowUp } from '@element-plus/icons-vue'
import { getMenuTree, createMenu, updateMenu, deleteMenu, updateMenuStatus } from '@/composables/api/menu'
import type { MenuItem, MenuForm } from '@/composables/types/menu'
import { translateMenuTitle } from '@/composables/utils/menuI18n'
defineOptions({
  name: 'Menu',
})
const { t } = useI18n({ useScope: 'global' })
const loading = ref(false)
const tableData = ref<MenuItem[]>([])
const tableRef = ref()
const allExpanded = ref(false) // 是否处于"全部展开"状态

const dialogVisible = ref(false)
const isEdit = ref(false)
const formRef = ref<FormInstance>()

const typeOptions = computed(() => [
    { label: t('menu.type.directory'), value: 1 },
    { label: t('menu.type.menu'), value: 2 },
    { label: t('menu.type.button'), value: 3 }
])
const dialogTitle = computed(() => isEdit.value ? t('menu.dialog.editTitle') : t('menu.dialog.addTitle'))

const defaultForm = (): MenuForm => ({
    parent_id: 0,
    title: '',
    path: '',
    component: '',
    icon: '',
    permission: '',
    type: 1,
    status: 1,
    sort: 0
})

const form = reactive<MenuForm>(defaultForm())
const editingId = ref<number>()

const rules = computed<FormRules>(() => ({
    title: [{ required: true, message: t('menu.validation.titleRequired'), trigger: 'blur' }],
    type: [{ required: true, message: t('menu.validation.typeRequired'), trigger: 'change' }]
}))

// Flat list for the parent-menu selector (directories + menus only, buttons can't have children)
const parentOptions = ref<{ id: number; title: string; path?: string; permission?: string }[]>([])

function flattenForParentOptions(nodes: MenuItem[], excludeId?: number) {
    const result: { id: number; title: string; path?: string; permission?: string }[] = []
    const walk = (list: MenuItem[]) => {
        for (const item of list) {
            if (item.type !== 3 && item.id !== excludeId) {
                result.push({ id: item.id, title: item.title, path: item.path, permission: item.permission })
            }
            if (item.children?.length) walk(item.children)
        }
    }
    walk(nodes)
    return result
}

// 递归收集所有带子节点的行，用于"全部展开/全部闭合"
function collectExpandableRows(nodes: MenuItem[]): MenuItem[] {
    const rows: MenuItem[] = []
    const walk = (list: MenuItem[]) => {
        for (const item of list) {
            if (item.children?.length) {
                rows.push(item)
                walk(item.children)
            }
        }
    }
    walk(nodes)
    return rows
}

function toggleExpandAll() {
    const next = !allExpanded.value
    collectExpandableRows(tableData.value).forEach(row => {
        tableRef.value?.toggleRowExpansion(row, next)
    })
    allExpanded.value = next
}

async function loadData() {
    loading.value = true
    try {
        const res = await getMenuTree()
        tableData.value = res.data || []
        parentOptions.value = flattenForParentOptions(tableData.value)
        allExpanded.value = false // 重新加载后恢复为"未展开"状态，和按钮文案保持一致
    } catch (err) {
        ElMessage.error(t('menu.messages.listFailed'))
    } finally {
        loading.value = false
    }
}

function openCreate(parentId = 0) {
    isEdit.value = false
    Object.assign(form, defaultForm())
    form.parent_id = parentId
    parentOptions.value = flattenForParentOptions(tableData.value)
    dialogVisible.value = true
}

function openEdit(row: MenuItem) {
    isEdit.value = true
    editingId.value = row.id
    Object.assign(form, {
        parent_id: row.parent_id,
        title: row.title,
        path: row.path,
        component: row.component,
        icon: row.icon,
        permission: row.permission,
        type: row.type,
        status: row.status,
        sort: row.sort
    })
    parentOptions.value = flattenForParentOptions(tableData.value, row.id)
    dialogVisible.value = true
}

async function handleSubmit() {
    if (!formRef.value) return
    await formRef.value.validate(async (valid) => {
        if (!valid) return
        try {
            if (isEdit.value && editingId.value) {
                await updateMenu(editingId.value, form)
                ElMessage.success(t('actions.updated'))
            } else {
                await createMenu(form)
                ElMessage.success(t('actions.created'))
            }
            dialogVisible.value = false
            loadData()
        } catch (err: any) {
            ElMessage.error(err?.response?.data?.msg || t('actions.operationFailed'))
        }
    })
}

async function handleDelete(row: MenuItem) {
    try {
        await ElMessageBox.confirm(t('menu.messages.deleteConfirm', { title: translateMenuTitle(t, row) }), t('actions.confirm'), { type: 'warning', confirmButtonText: t('actions.confirmDelete'), cancelButtonText: t('actions.cancel') })
    } catch {
        return
    }
    try {
        await deleteMenu(row.id)
        ElMessage.success(t('actions.deleted'))
        loadData()
    } catch (err: any) {
        ElMessage.error(err?.response?.data?.msg || t('menu.messages.deleteFailed'))
    }
}

async function handleStatusChange(row: MenuItem) {
    const newStatus = row.status === 1 ? 0 : 1
    try {
        await updateMenuStatus(row.id, newStatus)
        row.status = newStatus
        ElMessage.success(t('menu.messages.statusUpdated'))
    } catch (err: any) {
        ElMessage.error(err?.response?.data?.msg || t('menu.messages.statusFailed'))
    }
}

function handleFormReset() {
    formRef.value?.resetFields()
}

onMounted(() => {
    loadData()
})
</script>

<template>

    <div class="menu-page list-page-bg">
        <div class="page-header">
            <!-- <div>
                <div class="title">
                    菜单管理
                </div> 
            </div> -->
            <div class="header-actions">
                <el-button :icon="allExpanded ? ArrowUp : ArrowDown" @click="toggleExpandAll">
                    {{ allExpanded ? t('menu.collapseAll') : t('menu.expandAll') }}
                </el-button>
                <el-button type="primary" :icon="Plus" @click="openCreate(0)">
                    {{ t('menu.addRoot') }}
                </el-button>
            </div>
        </div>
        <!-- <div class="toolbar">
      <el-button type="primary" @click="openCreate(0)">新增顶级菜单</el-button>
    </div> -->

        <el-table ref="tableRef" v-loading="loading" :data="tableData" row-key="id" :tree-props="{ children: 'children' }"
            >
            <el-table-column prop="title" :label="t('menu.table.title')" min-width="200" />
            <el-table-column prop="icon" :label="t('menu.table.icon')" width="100" />
            <el-table-column prop="path" :label="t('menu.table.path')" min-width="170">
                <template #default="{ row }"><code>{{ row.path || '—' }}</code></template>
            </el-table-column>
            <el-table-column prop="component" :label="t('menu.table.component')" min-width="180">
                <template #default="{ row }"><code>{{ row.component || '—' }}</code></template>
            </el-table-column>
            <el-table-column prop="permission" :label="t('menu.table.permission')" min-width="190">
                <template #default="{ row }"><code>{{ row.permission || '—' }}</code></template>
            </el-table-column>
            <el-table-column :label="t('menu.table.type')" width="110">
                <template #default="{ row }">
                    <el-tag :type="row.type === 1 ? 'primary' : row.type === 2 ? 'success' : 'info'">
                        {{ typeOptions.find(option => option.value === row.type)?.label }}
                    </el-tag>
                </template>
            </el-table-column>
            <el-table-column prop="sort" :label="t('menu.table.sort')" width="80" />
            <el-table-column :label="t('menu.table.status')" width="90">
                <template #default="{ row }">
                    <el-switch :model-value="row.status === 1" @change="handleStatusChange(row)" />
                </template>
            </el-table-column>
            <el-table-column :label="t('menu.table.actions')" width="300" fixed="right">
                <template #default="{ row }">
                    <el-button link type="primary" size="small"  @click="openCreate(row.id)">{{ t('menu.addChild') }}</el-button>
                    <el-button link type="primary" :icon="Edit" size="small" @click="openEdit(row)">{{ t('actions.edit') }}</el-button>
                    <el-button link type="danger" :icon="Delete" size="small" @click="handleDelete(row)">{{ t('actions.delete') }}</el-button>
                </template>
            </el-table-column>
        </el-table>

        <el-dialog v-model="dialogVisible" :title="dialogTitle" width="500px" @close="handleFormReset">
            <el-form ref="formRef" :model="form" :rules="rules" label-width="130px">
                <el-form-item :label="t('menu.dialog.parent')" prop="parent_id">
                    <el-select v-model="form.parent_id" :placeholder="t('menu.dialog.parentPlaceholder')" style="width: 100%">
                        <el-option :label="t('menu.dialog.parentPlaceholder')" :value="0" />
                        <el-option v-for="opt in parentOptions" :key="opt.id" :label="translateMenuTitle(t, opt)" :value="opt.id" />
                    </el-select>
                </el-form-item>
                <el-form-item :label="t('menu.dialog.title')" prop="title">
                    <el-input v-model="form.title" :placeholder="t('menu.dialog.titlePlaceholder')" />
                </el-form-item>
                <el-form-item :label="t('menu.dialog.type')" prop="type">
                    <el-radio-group v-model="form.type">
                        <el-radio v-for="opt in typeOptions" :key="opt.value" :value="opt.value">
                            {{ opt.label }}
                        </el-radio>
                    </el-radio-group>
                </el-form-item>
                <el-form-item :label="t('menu.dialog.path')" prop="path">
                    <el-input v-model="form.path" :placeholder="t('menu.dialog.pathPlaceholder')" />
                </el-form-item>
                <el-form-item :label="t('menu.dialog.component')" prop="component">
                    <el-input v-model="form.component" :placeholder="t('menu.dialog.componentPlaceholder')" />
                </el-form-item>
                <el-form-item :label="t('menu.dialog.icon')" prop="icon">
                    <el-input v-model="form.icon" :placeholder="t('menu.dialog.iconPlaceholder')" />
                </el-form-item>
                <el-form-item :label="t('menu.dialog.permission')" prop="permission">
                    <el-input v-model="form.permission" :placeholder="t('menu.dialog.permissionPlaceholder')" />
                </el-form-item>
                <el-form-item :label="t('menu.dialog.sort')" prop="sort">
                    <el-input-number v-model="form.sort" :min="0" />
                </el-form-item>
                <el-form-item :label="t('menu.dialog.status')" prop="status">
                    <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">{{ t('actions.cancel') }}</el-button>
                <el-button type="primary" @click="handleSubmit">{{ t('actions.confirm') }}</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<style scoped>
.menu-page {
    display: flex;
    flex-direction: column;
    gap: 14px;
    height: 100%;
    min-height: 0;
}

.menu-page .page-header {
    flex: 0 0 auto;
}

.menu-page :deep(.el-table) {
    overflow: hidden;
}

.toolbar {
    margin-bottom: 16px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 2px 14px 0;
  min-height: 32px;
}

.header-actions {
    display: flex;
    align-items: center;
    gap: 8px;
}

.title {
    font-size: 22px;
    font-weight: 650;
    color: var(--sui-text-primary);
}

:deep(.el-table th.el-table__cell) {
    background: var(--el-fill-color-light);
    color: var(--el-text-color-regular);
    font-weight: 600;
}
</style>
