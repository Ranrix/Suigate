<template>
  <div class="tenant-page list-page">
    <div class="page-header">
      <!-- <div>
        <div class="title">
          租户管理
        </div>
        <div class="desc">
          管理租户信息、RPS、Burst、每日额度等
        </div>
      </div> -->
      <el-button v-permission="'system:tenant:add'" type="primary" :icon="Plus" @click="openAddDialog">
        {{ t('tenant.add') }}
      </el-button>
    </div>

    <!-- 搜索栏 -->
    <div class="search-panel list-page-panel">
      <div class="search-left">
        <div class="query-item">
          <span class="query-label">
            {{ t('tenant.search.name') }}
          </span>
          <el-input v-model="queryParams.name" :placeholder="t('tenant.search.namePlaceholder')" clearable style="width: 200px" />
        </div>
        <div class="query-item">
          <span class="query-label">
            {{ t('tenant.search.status') }}
          </span>
          <el-select v-model="queryParams.status" :placeholder="t('status.all')" clearable style="width: 200px">
            <el-option :label="t('status.active')" value="active" />
            <el-option :label="t('status.suspended')" value="suspended" />
          </el-select>
        </div>
      </div>
      <div class="search-right">
        <el-button type="primary" :icon="Search" @click="handleSearch">{{ t('actions.query') }}</el-button>
        <el-button :icon="Refresh" @click="handleReset">{{ t('actions.reset') }}</el-button>
      </div>


      <!-- <el-form :inline="true" :model="queryParams" @keyup.enter="handleSearch">
        <el-form-item label="租户名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入租户名称"
            clearable
            @clear="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 140px" @change="handleSearch">
            <el-option :label="t('status.active')" value="active" />
            <el-option :label="t('status.suspended')" value="suspended" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="handleSearch">{{ t('actions.query') }}</el-button>
          <el-button :icon="Refresh" @click="handleReset">{{ t('actions.reset') }}</el-button>
        </el-form-item>
      </el-form> -->
    </div>

    <div class="table-wrapper  list-page-panel">
      <div class="table-content">

        <!-- 表格 -->
        <el-table v-loading="loading" :data="tableData" style="width: 100%"
          @sort-change="handleSortChange">
          <el-table-column prop="id" :label="t('tenant.table.id')" min-width="140" show-overflow-tooltip />
          <el-table-column prop="name" :label="t('tenant.table.name')" min-width="160" show-overflow-tooltip sortable="custom" />
          <el-table-column prop="rps" label="RPS" width="100" sortable="custom" align="right" />
          <el-table-column prop="burst" label="Burst" width="100" align="right" />
          <el-table-column prop="dailyCap" :label="t('tenant.table.dailyCap')" width="120" sortable="custom" align="right">
            <template #default="{ row }">
              {{ formatInteger(row.dailyCap) }}
            </template>
          </el-table-column>
          <el-table-column prop="status" :label="t('tenant.table.status')" width="100" align="center">
            <template #default="{ row }">
              <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
                {{ row.status === 'active' ? t('status.active') : t('status.suspended') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="createdAt" :label="t('tenant.table.createdAt')" width="180" sortable="custom">
            <template #default="{ row }">
              {{ formatDate(row.createdAt) }}
            </template>
          </el-table-column>
          <el-table-column prop="updatedAt" :label="t('tenant.table.updatedAt')" width="180" sortable="custom">
            <template #default="{ row }">
              {{ formatDate(row.updatedAt) }}
            </template>
          </el-table-column>
          <el-table-column :label="t('tenant.table.actions')" width="260" fixed="right" align="center">
            <template #default="{ row }">
              <el-button v-permission="'system:tenant:edit'" link :icon="Edit" type="primary" size="small" @click="openEditDialog(row)">{{ t('actions.edit') }}</el-button>
              <el-button v-permission="row.status === 'active' ? 'system:tenant:suspend' : 'system:tenant:activate'" link :type="row.status === 'active' ? 'warning' : 'success'" size="small"
                @click="handleToggleStatus(row)" >
                {{ row.status === 'active' ? t('status.suspended') : t('status.active') }}
              </el-button>
              <el-button v-permission="'system:tenant:delete'" link :icon="Delete" type="danger" size="small" @click="handleDelete(row)">{{ t('actions.delete') }}</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <!-- 分页 -->
      <div class="pagination  list-page-panel">
        <!-- <el-pagination class="pagination" v-model:current-page="queryParams.page"
            v-model:page-size="queryParams.pageSize" :total="total" :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper" @size-change="fetchList" @current-change="fetchList" /> -->

        <el-pagination v-model:current-page="queryParams.page" v-model:page-size="queryParams.pageSize" background
          layout="total, sizes, prev, pager, next" :page-sizes="[12, 20, 50]" :total="total" />
      </div>

    </div>
    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="dialogMode === 'add' ? t('tenant.dialog.addTitle') : t('tenant.dialog.editTitle')" width="500px"
      :close-on-click-modal="false" @closed="handleDialogClosed">
      <el-form ref="formRef" :model="form" :rules="formRules" label-width="90px">
        <el-form-item :label="t('tenant.dialog.id')" prop="id">
          <el-input v-model="form.id" :placeholder="t('tenant.dialog.idPlaceholder')" :disabled="dialogMode === 'edit'" />
        </el-form-item>
        <el-form-item :label="t('tenant.dialog.name')" prop="name">
          <el-input v-model="form.name" :placeholder="t('tenant.dialog.namePlaceholder')" />
        </el-form-item>
        <el-form-item label="RPS" prop="rps">
          <el-input-number v-model="form.rps" :min="0.01" :max="100000" :precision="2" :step="1" style="width: 100%" />
        </el-form-item>
        <el-form-item label="Burst" prop="burst">
          <el-input-number v-model="form.burst" :min="1" :max="1000000" :step="1" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="t('tenant.dialog.dailyCap')" prop="dailyCap">
          <el-input-number v-model="form.dailyCap" :min="0" :max="100000000" :step="100" style="width: 100%" />
          <span class="field-hint">{{ t('tenant.dialog.unlimitedHint') }}</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('actions.cancel') }}</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">{{ t('actions.confirm') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Search, Refresh, Plus, Edit, Delete } from '@element-plus/icons-vue'
import {
  getTenantList,
  addTenant,
  updateTenant,
  suspendTenant,
  activateTenant,
  deleteTenant
} from '@/composables/api/tenant'
import type { Tenant, TenantListParams } from '@/composables/types/tenant'
import { formatDateTime, formatInteger } from '@/composables/utils/format'
const { t } = useI18n({ useScope: 'global' })

defineOptions({
  name: 'Tenants',
})
// ---------------- 列表 ----------------
const loading = ref(false)
const tableData = ref<Tenant[]>([])
const total = ref(0)

const defaultQueryParams = (): TenantListParams => ({
  page: 1,
  pageSize: 20,
  name: '',
  status: '',
  sortBy: '',
  sortDesc: false
})

const queryParams = reactive<TenantListParams>(defaultQueryParams())

const formatDate = formatDateTime

const fetchList = async () => {
  loading.value = true
  try {
    const res = await getTenantList(queryParams)
    if (res.code === 200) {
      tableData.value = res.data.list
      total.value = res.data.total
    } else {
      ElMessage.error(res.msg)
    }
  } catch (err) {
    ElMessage.error(t('tenant.messages.listFailed'))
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

// ---------------- 新增/编辑 ----------------
const dialogVisible = ref(false)
const dialogMode = ref<'add' | 'edit'>('add')
const submitLoading = ref(false)
const formRef = ref<FormInstance>()

const defaultForm = () => ({
  id: '',
  name: '',
  rps: 10,
  burst: 20,
  dailyCap: 10000
})

const form = reactive(defaultForm())

const formRules = computed<FormRules>(() => ({
  id: [
    { required: true, message: t('tenant.validation.idRequired'), trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_-]+$/, message: t('tenant.validation.idPattern'), trigger: 'blur' }
  ],
  name: [
    { required: true, message: t('tenant.validation.nameRequired'), trigger: 'blur' },
    { max: 128, message: t('tenant.validation.nameMax'), trigger: 'blur' }
  ],
  rps: [{ required: true, message: t('tenant.validation.rpsRequired'), trigger: 'blur' }],
  burst: [{ required: true, message: t('tenant.validation.burstRequired'), trigger: 'blur' }],
  dailyCap: [{ required: true, message: t('tenant.validation.dailyCapRequired'), trigger: 'blur' }]
}))

const openAddDialog = async () => {
  dialogMode.value = 'add'
  Object.assign(form, defaultForm())
  dialogVisible.value = true
  await nextTick()
  formRef.value?.clearValidate()
}

const openEditDialog = async (row: Tenant) => {
  dialogMode.value = 'edit'
  Object.assign(form, {
    id: row.id,
    name: row.name,
    rps: row.rps,
    burst: row.burst,
    dailyCap: row.dailyCap
  })
  dialogVisible.value = true
  await nextTick()
  formRef.value?.clearValidate()
}

const handleDialogClosed = () => {
  formRef.value?.resetFields()
}

const handleSubmit = async () => {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  submitLoading.value = true
  try {
    const res =
      dialogMode.value === 'add'
        ? await addTenant({
          id: form.id,
          name: form.name,
          rps: form.rps,
          burst: form.burst,
          dailyCap: form.dailyCap
        })
        : await updateTenant(form.id, {
          name: form.name,
          rps: form.rps,
          burst: form.burst,
          dailyCap: form.dailyCap
        })

    if (res.code === 200) {
      ElMessage.success(dialogMode.value === 'add' ? t('tenant.messages.addSuccess') : t('tenant.messages.updateSuccess'))
      dialogVisible.value = false
      fetchList()
    } else if (res.code === 409) {
      ElMessage.error(t('tenant.messages.idExists'))
    } else {
      ElMessage.error(res.msg)
    }
  } catch (err) {
    ElMessage.error(dialogMode.value === 'add' ? t('tenant.messages.addFailed') : t('tenant.messages.updateFailed'))
  } finally {
    submitLoading.value = false
  }
}

// ---------------- 状态切换 ----------------
const handleToggleStatus = async (row: Tenant) => {
  const suspend = row.status === 'active'
  const action = suspend ? t('tenant.messages.actionSuspend') : t('tenant.messages.actionActivate')
  const actionLower = suspend ? t('tenant.messages.actionSuspendLower') : t('tenant.messages.actionActivateLower')

  try {
    await ElMessageBox.confirm(t('tenant.messages.toggleConfirm', { action, name: row.name }), t('actions.confirm'), {
      type: 'warning',
      confirmButtonText: t('actions.confirm'),
      cancelButtonText: t('actions.cancel')
    })
  } catch {
    // 用户取消，单独 catch，不与下面的接口错误处理混在一起
    return
  }

  try {
    const res = row.status === 'active' ? await suspendTenant(row.id) : await activateTenant(row.id)

    if (res.code === 200) {
      ElMessage.success(t('tenant.messages.toggleSuccess', { action }))
      fetchList()
    } else if (res.code === 409) {
      ElMessage.warning(t('tenant.messages.statusChanged'))
      fetchList()
    } else if (res.code === 404) {
      ElMessage.warning(t('tenant.messages.notFound'))
      fetchList()
    } else {
      ElMessage.error(res.msg)
    }
  } catch (err) {
    ElMessage.error(t('tenant.messages.toggleFailed', { actionLower }))
  }
}

// ---------------- 删除 ----------------
const handleDelete = async (row: Tenant) => {
  try {
    await ElMessageBox.confirm(t('tenant.messages.deleteConfirm', { name: row.name }), t('actions.confirm'), {
      type: 'warning',
      confirmButtonText: t('actions.confirmDelete'),
      cancelButtonText: t('actions.cancel')
    })
  } catch {
    return
  }

  try {
    const res = await deleteTenant(row.id)
    if (res.code === 200) {
      ElMessage.success(t('actions.deleted'))
      // 若当前页删空且不是第一页，回退一页，避免出现空白页
      if (tableData.value.length === 1 && queryParams.page > 1) {
        queryParams.page -= 1
      }
      fetchList()
    } else {
      ElMessage.error(res.msg)
    }
  } catch (err) {
    ElMessage.error(t('tenant.messages.deleteFailed'))
  }
}

onMounted(fetchList)
</script>

<style scoped>
.tenant-page {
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
}
:deep(.el-table th.el-table__cell) {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-weight: 600;
} */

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
  /* border-top: 1px solid #ebeef5; */
  /* background: #fff; */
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
