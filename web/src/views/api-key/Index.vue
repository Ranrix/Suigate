<template>
    <div class="apikey-page list-page">
        <div class="page-header">
            <!-- <div>
                <div class="title">
                    API Key 管理
                </div>
            </div> -->
            <el-button v-permission="'system:api-key:add'" type="primary" :icon="Plus" @click="openAddDialog">
                {{ t('apiKey.add') }}
            </el-button>
        </div>

        <!-- 搜索栏 -->
        <div class="search-panel list-page-panel">
            <div class="search-left">
                <div class="query-item">
                    <span class="query-label">
                        {{ t('apiKey.search.tenant') }}
                    </span>
                    <el-select v-model="queryParams.tenantId" :placeholder="t('apiKey.search.tenantPlaceholder')" clearable filterable
                        style="width: 200px" @change="handleSearch">
                        <el-option v-for="t in tenantOptions" :key="t.id" :label="t.name" :value="t.id" />
                    </el-select>
                </div>
                <div class="query-item">
                    <span class="query-label">
                        {{ t('apiKey.search.label') }}
                    </span>
                    <el-input v-model="queryParams.label" :placeholder="t('apiKey.search.labelPlaceholder')" clearable @clear="handleSearch" />
                </div>
                <div class="query-item">
                    <span class="query-label">
                        {{ t('apiKey.search.status') }}
                    </span>
                    <el-select v-model="queryParams.status" :placeholder="t('status.all')" clearable style="width: 140px"
                        @change="handleSearch">
                        <el-option :label="t('status.active')" value="active" />
                        <el-option :label="t('status.revoked')" value="revoked" />
                    </el-select>
                </div>
            </div>
            <div class="search-right">
                <el-button type="primary" :icon="Search" @click="handleSearch">{{ t('actions.query') }}</el-button>
                <el-button :icon="Refresh" @click="handleReset">{{ t('actions.reset') }}</el-button>
            </div>
        </div>

        <!-- 操作栏 -->
        <div class="table-wrapper  list-page-panel">
            <div class="table-content">
                <!-- 表格 -->
                <el-table v-loading="loading" :data="tableData" style="width: 100%"
                    @sort-change="handleSortChange">
                    <el-table-column :label="t('apiKey.table.key')" min-width="180">
                        <template #default="{ row }">
                            <el-tooltip :content="t('apiKey.table.keyHint')" placement="top">
                                <span class="key-hash-tag">{{ formatKeyHash(row.keyHash) }}</span>
                            </el-tooltip>
                        </template>
                    </el-table-column>
                    <el-table-column prop="tenantName" :label="t('apiKey.table.tenant')" min-width="150" show-overflow-tooltip />
                    <el-table-column prop="label" :label="t('apiKey.table.label')" min-width="140" show-overflow-tooltip>
                        <template #default="{ row }">
                            {{ row.label || '-' }}
                        </template>
                    </el-table-column>
                    <el-table-column :label="t('apiKey.table.status')" width="110" align="center">
                        <template #default="{ row }">
                            <el-tag :type="row.revokedAt ? 'info' : 'success'" size="small">
                                {{ row.revokedAt ? t('status.revoked') : t('status.active') }}
                            </el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column prop="createdAt" :label="t('apiKey.table.createdAt')" width="190" sortable="custom">
                        <template #default="{ row }">
                            {{ formatDate(row.createdAt) }}
                        </template>
                    </el-table-column>
                    <el-table-column :label="t('apiKey.table.revokedAt')" width="190" sortable="custom">
                        <template #default="{ row }">
                            {{ row.revokedAt ? formatDate(row.revokedAt) : '-' }}
                        </template>
                    </el-table-column>
                    <el-table-column :label="t('apiKey.table.actions')" width="120" fixed="right" align="center">
                        <template #default="{ row }">
                            <el-button v-if="!row.revokedAt" :icon="Warning" size="small" v-permission="'system:api-key:revoke'" link type="warning"
                                @click="handleRevoke(row)">
                                {{ t('apiKey.table.revoke') }}
                            </el-button>
                            <el-button :icon="Delete" size="small" v-else v-permission="'system:api-key:delete'" link type="danger"  @click="handleDelete(row)">
                                {{ t('actions.delete') }}
                            </el-button>
                        </template>
                    </el-table-column>
                </el-table>
            </div>
            <!-- 分页 -->
            <!-- <el-pagination class="pagination" v-model:current-page="queryParams.page"
                v-model:page-size="queryParams.pageSize" :total="total" :page-sizes="[10, 20, 50, 100]"
                layout="total, sizes, prev, pager, next, jumper" @size-change="fetchList" @current-change="fetchList" /> -->
            <div class="pagination  list-page-panel"> 
                <el-pagination v-model:current-page="queryParams.page" v-model:page-size="queryParams.pageSize"
                    background layout="total, sizes, prev, pager, next" :page-sizes="[12, 20, 50]" :total="total" />
            </div>
        </div>

        <!-- 创建弹窗 -->
        <el-dialog v-model="addDialogVisible" :title="t('apiKey.dialog.createTitle')" width="500px" :close-on-click-modal="false"
            @closed="handleAddDialogClosed">
            <el-form ref="formRef" :model="form" :rules="formRules" label-width="110px">
                <el-form-item :label="t('apiKey.dialog.tenant')" prop="tenantId">
                    <el-select v-model="form.tenantId" :placeholder="t('apiKey.dialog.tenantPlaceholder')" filterable style="width: 100%">
                        <el-option v-for="t in tenantOptions" :key="t.id" :label="t.name" :value="t.id" />
                    </el-select>
                </el-form-item>
                <el-form-item :label="t('apiKey.dialog.label')" prop="label">
                    <el-input v-model="form.label" :placeholder="t('apiKey.dialog.labelPlaceholder')" maxlength="128" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="addDialogVisible = false">{{ t('actions.cancel') }}</el-button>
                <el-button type="primary" :loading="submitLoading" @click="handleSubmit">{{ t('actions.create') }}</el-button>
            </template>
        </el-dialog>

        <!-- 明文Key仅展示一次弹窗 -->
        <el-dialog v-model="revealDialogVisible" :title="t('apiKey.reveal.title')" width="560px" :close-on-click-modal="false"
            :show-close="false">
            <el-alert type="warning" :closable="false" show-icon :title="t('apiKey.reveal.warning')"
                style="margin-bottom: 16px" />
            <div class="plain-key-box">
                <span class="plain-key-text">{{ plainKey }}</span>
                <el-button :icon="CopyDocument" @click="handleCopyKey">{{ t('actions.copy') }}</el-button>
            </div>
            <template #footer>
                <el-button type="primary" @click="handleRevealClose">{{ t('apiKey.reveal.saved') }}</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Search, Refresh, Plus, CopyDocument,Delete,Warning } from '@element-plus/icons-vue'
import { getApiKeyList, addApiKey, revokeApiKey, deleteApiKey } from '@/composables/api/apiKey'
import { getTenantList } from '@/composables/api/tenant'
import type { ApiKeyListItem, ApiKeyListParams } from '@/composables/types/apiKey'
import type { Tenant } from '@/composables/types/tenant'
import { formatDateTime } from '@/composables/utils/format'

const { t } = useI18n({ useScope: 'global' })

defineOptions({
  name: 'ApiKeys'
})

// ---------------- 租户下拉选项 ----------------
const tenantOptions = ref<Pick<Tenant, 'id' | 'name'>[]>([])

const fetchTenantOptions = async () => {
    try {
        const res = await getTenantList({ page: 1, pageSize: 200, status: 'active' })
        if (res.code === 200) {
            tenantOptions.value = res.data.list.map((t) => ({ id: t.id, name: t.name }))
        }
    } catch (err) {
        // 下拉选项加载失败不阻塞主流程，静默失败即可
    }
}

// ---------------- 列表 ----------------
const loading = ref(false)
const tableData = ref<ApiKeyListItem[]>([])
const total = ref(0)

const defaultQueryParams = (): ApiKeyListParams => ({
    page: 1,
    pageSize: 20,
    tenantId: '',
    label: '',
    status: '',
    sortBy: '',
    sortDesc: false
})

const queryParams = reactive<ApiKeyListParams>(defaultQueryParams())

const formatDate = formatDateTime
const formatKeyHash = (hash: string) => `${hash.slice(0, 12)}...${hash.slice(-4)}`

const fetchList = async () => {
    loading.value = true
    try {
        const res = await getApiKeyList(queryParams)
        if (res.code === 200) {
            tableData.value = res.data.list
            total.value = res.data.total
        } else {
            ElMessage.error(res.msg)
        }
    } catch (err) {
        ElMessage.error(t('apiKey.messages.listFailed'))
    } finally {
        loading.value = false
    }
}

const handleSearch = () => {
    queryParams.page = 1
    fetchList()
}

const handleReset = () => {
    Object.assign(queryParams, defaultQueryParams())
    fetchList()
}

const handleSortChange = ({ prop, order }: { prop: string; order: string | null }) => {
    if (!order) {
        queryParams.sortBy = ''
        queryParams.sortDesc = false
    } else {
        queryParams.sortBy = prop
        queryParams.sortDesc = order === 'descending'
    }
    fetchList()
}

// ---------------- 创建 ----------------
const addDialogVisible = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()

const defaultForm = () => ({
    tenantId: '',
    label: ''
})

const form = reactive(defaultForm())

const formRules = computed<FormRules>(() => ({
    tenantId: [{ required: true, message: t('apiKey.validation.tenantRequired'), trigger: 'change' }]
}))

const openAddDialog = async () => {
    Object.assign(form, defaultForm())
    addDialogVisible.value = true
    await nextTick()
    formRef.value?.clearValidate()
}

const handleAddDialogClosed = () => {
    formRef.value?.resetFields()
}

// ---------------- 明文展示（仅一次） ----------------
const revealDialogVisible = ref(false)
const plainKey = ref('')

const handleCopyKey = async () => {
    try {
        await navigator.clipboard.writeText(plainKey.value)
        ElMessage.success(t('actions.copySuccess'))
    } catch (err) {
        ElMessage.error(t('actions.copyFailed'))
    }
}

const handleRevealClose = () => {
    revealDialogVisible.value = false
    plainKey.value = ''
    fetchList()
}

const handleSubmit = async () => {
    if (!formRef.value) return
    const valid = await formRef.value.validate().catch(() => false)
    if (!valid) return

    submitLoading.value = true
    try {
        const res = await addApiKey({ tenantId: form.tenantId, label: form.label })
        if (res.code === 200) {
            addDialogVisible.value = false
            plainKey.value = res.data.plainKey
            revealDialogVisible.value = true
        } else if (res.code === 404) {
            ElMessage.error(t('apiKey.messages.tenantNotFound'))
        } else {
            ElMessage.error(res.msg)
        }
    } catch (err) {
        ElMessage.error(t('apiKey.messages.createFailed'))
    } finally {
        submitLoading.value = false
    }
}

// ---------------- 吊销 ----------------
const handleRevoke = async (row: ApiKeyListItem) => {
    try {
        await ElMessageBox.confirm(
            t('apiKey.messages.revokeConfirm', { label: row.label || t('status.unnamed') }),
            t('actions.confirm'),
            { type: 'warning', confirmButtonText: t('apiKey.table.revoke'), cancelButtonText: t('actions.cancel') }
        )
    } catch {
        return
    }

    try {
        const res = await revokeApiKey(row.keyHash)
        if (res.code === 200) {
            ElMessage.success(t('apiKey.messages.revokeSuccess'))
            fetchList()
        } else if (res.code === 409) {
            ElMessage.warning(t('apiKey.messages.alreadyRevoked'))
            fetchList()
        } else if (res.code === 404) {
            ElMessage.warning(t('apiKey.messages.keyNotFound'))
            fetchList()
        } else {
            ElMessage.error(res.msg)
        }
    } catch (err) {
        ElMessage.error(t('apiKey.messages.revokeFailed'))
    }
}

// ---------------- 删除 ----------------
const handleDelete = async (row: ApiKeyListItem) => {
    try {
        await ElMessageBox.confirm(
            t('apiKey.messages.deleteConfirm', { label: row.label || t('status.unnamed') }),
            t('actions.confirm'),
            { type: 'warning', confirmButtonText: t('actions.confirmDelete'), cancelButtonText: t('actions.cancel') }
        )
    } catch {
        return
    }

    try {
        const res = await deleteApiKey(row.keyHash)
        if (res.code === 200) {
            ElMessage.success(t('actions.deleted'))
            if (tableData.value.length === 1 && queryParams.page > 1) {
                queryParams.page -= 1
            }
            fetchList()
        } else {
            ElMessage.error(res.msg)
        }
    } catch (err) {
        ElMessage.error(t('apiKey.messages.deleteFailed'))
    }
}

onMounted(() => {
    fetchTenantOptions()
    fetchList()
})
</script>

<style scoped>
.apikey-page {
    display: flex;
    flex-direction: column;
    gap: 6px;
    height: 100%;
}

/* .page-header {
    display: flex;
    align-items: center;
    justify-content: space-between; 
    padding: 0 14px;
} */
.page-header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 2px 14px 0;
  min-height: 32px;
}

.title {
    font-size: 16px;
    font-weight: 700;
    /* font-weight: 600; */
    color: var(--el-text-color-primary);
}


/* .search-card {
    margin-bottom: 16px;
}

.table-toolbar {
    margin-bottom: 16px;
    display: flex;
    justify-content: flex-start;
}

.pagination {
    margin-top: 16px;
    display: flex;
    justify-content: flex-end;
} */

.key-hash-tag {
    font-family: 'Consolas', 'Monaco', monospace;
    font-size: 13px;
    color: var(--el-text-color-secondary);
}

.plain-key-box {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px;
    background: var(--el-fill-color-light);
    border-radius: 4px;
    border: 1px dashed var(--el-border-color);
}

.plain-key-text {
    flex: 1;
    font-family: 'Consolas', 'Monaco', monospace;
    font-size: 14px;
    word-break: break-all;
    color: var(--el-text-color-primary);
    user-select: all;
}



/* search panel */
.search-panel {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 16px;
    /* background: #fff; */
    border-radius: 8px;
    box-sizing: border-box;
}

.search-left {
    display: flex;
    align-items: center;
    gap: 20px;
}

.panel-title {
    font-size: 15px;
    font-weight: 600;
    /* color: #303133; */
    white-space: nowrap;
}

.query-item {
    display: flex;
    align-items: center;
    gap: 10px;
}

.query-label {
    font-size: 14px;
    color: var(--el-text-color-regular);
    white-space: nowrap;
}

.search-right {
    display: flex;
    align-items: center;
    gap: 10px;
}


.table-wrapper {
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    /* padding: 12px; */
    box-sizing: border-box;
    /* background-color: #fff; */
}

.table-content {
    flex: 1;
    min-height: 0;
    overflow: hidden;
    height: 100%;
}

.table-content :deep(.el-table) {
    height: 100%;
}

.pagination {
    /* margin-top: 4px; */
    height: 56px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    padding: 0 14px; 
}

:deep(.el-table th.el-table__cell) {
    background: var(--el-fill-color-light);
    color: var(--el-text-color-regular);
    font-weight: 600;
}

:deep(.el-table td.el-table__cell) {
    padding: 8px 0;
}

:deep(.el-input__wrapper),
:deep(.el-select__wrapper) {
    border-radius: 6px;
}
</style>
