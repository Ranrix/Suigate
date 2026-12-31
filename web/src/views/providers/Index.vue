<template>
  <div class="provider-page list-page-bg">
    <!-- 顶部 -->
    <div class="page-header">
      <!-- <div>
        <div class="title">
          模型供应商
        </div>
        <div class="desc">
          管理模型 API 接入、凭证与连接状态
        </div>
      </div> -->
      <div class="actions">
        <el-button :icon="Refresh" @click="load">
          {{ t('actions.refresh') }}
        </el-button>
        <el-button v-if="canAdd" :icon="Plus" type="primary" @click="openCreate">
          {{ t('provider.add') }}
        </el-button>
      </div>
    </div>

    <!-- 表格 -->
    <div class="table-wrapper list-page-panel">
      <div class="table-content">
        <el-table v-loading="loading" :data="providers" height="100%">
          <el-table-column prop="name" :label="t('provider.table.name')" min-width="160" />
          <el-table-column :label="t('provider.table.protocol')" width="190">
            <template #default="{ row }">
              {{ row.protocol === 'ollama' ? t('provider.protocol.ollama') : t('provider.protocol.openai') }}
            </template>
          </el-table-column>
          <el-table-column prop="endpoint" :label="t('provider.table.endpoint')" min-width="260" show-overflow-tooltip>
            <template #default="{ row }"><code>{{ row.endpoint }}</code></template>
          </el-table-column>
          <el-table-column :label="t('provider.table.credential')" width="130">
            <template #default="{ row }">
              <el-tag size="small" :type="row.credentialConfigured ? 'success' : 'info'">
                {{ row.credentialConfigured ? t('status.configured') : t('status.unconfigured') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('provider.table.status')" width="105">
            <template #default="{ row }">
              <el-tag size="small" :type="row.enabled ? 'success' : 'info'">
                {{ row.enabled ? t('status.enabled') : t('status.disabled') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('provider.table.actions')" width="390" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" :icon="Connection"  size="small" :loading="testingId === row.id" @click="runTest(row)">
                {{ t('provider.table.test') }}
              </el-button>
              <el-button v-if="canEdit" link type="primary"  size="small" :icon="Edit" @click="openEdit(row)">
                {{ t('actions.edit') }}
              </el-button>
              <el-button v-if="canEdit"  size="small" link :type="row.enabled ? 'warning' : 'success'" @click="toggle(row)">
                {{ row.enabled ? t('status.disabled') : t('status.enabled') }}
              </el-button>
              <el-button v-if="canDelete" link  size="small" :icon="Delete" type="danger" @click="remove(row)">
                {{ t('actions.delete') }}
              </el-button>
            </template>
          </el-table-column>
          <template #empty>
            <el-empty :description="t('provider.empty')" />
          </template>
        </el-table>
      </div>

      <!-- 说明文字，替代原分页区域位置 -->
      <div class="pagination list-page-panel">
        <span class="hint-text">{{ t('provider.hint') }}</span>
      </div>
    </div>

    <!-- 新增/编辑 Provider -->
    <el-dialog v-model="dialogVisible" :title="editing ? t('provider.dialog.editTitle') : t('provider.dialog.addTitle')" width="560px"
      destroy-on-close :close-on-click-modal="false">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item :label="t('provider.dialog.name')" prop="name">
          <el-input v-model="form.name" maxlength="100" :placeholder="t('provider.dialog.namePlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('provider.dialog.protocol')" prop="protocol">
          <el-select v-model="form.protocol" style="width: 100%">
            <el-option :label="t('provider.protocol.openai')" value="openai-compatible" />
            <el-option label="Ollama" value="ollama" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('provider.table.endpoint')" prop="endpoint">
          <el-input v-model="form.endpoint" placeholder="https://api.example.com/v1" />
        </el-form-item>
        <el-form-item :label="t('provider.dialog.apiKey')" prop="credential">
          <el-input v-model="form.credential" type="password" show-password autocomplete="new-password"
            :placeholder="editing ? t('provider.dialog.credentialPlaceholderEdit') : t('provider.dialog.credentialPlaceholderAdd')" />
        </el-form-item>
        <el-form-item :label="t('provider.dialog.enabled')">
          <el-switch v-model="form.enabled" />
        </el-form-item>
        <div class="secret-note">
          {{ t('provider.dialog.secretNote') }}
        </div>
      </el-form>
      <template #footer>
        <el-button :icon="Close" @click="dialogVisible = false">
          {{ t('actions.cancel') }}
        </el-button>
        <el-button :icon="DocumentChecked" type="primary" :loading="saving" @click="save">
          {{ t('actions.save') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Refresh, Close, DocumentChecked, Plus, Edit, Delete, Connection } from '@element-plus/icons-vue'
import { createProvider, deleteProvider, getProviders, testProvider, updateProvider } from '@/composables/api/provider'
import type { Provider, ProviderPayload } from '@/composables/types/provider'
import { useAuthStore } from '@/stores/auth'
import { formatNumber } from '@/composables/utils/format'

const { t } = useI18n({ useScope: 'global' })

defineOptions({
  name: 'Providers',
})

const auth = useAuthStore()
const canAdd = computed(() => auth.permissions.includes('system:provider:add'))
const canEdit = computed(() => auth.permissions.includes('system:provider:edit'))
const canDelete = computed(() => auth.permissions.includes('system:provider:delete'))
const providers = ref<Provider[]>([])
const loading = ref(false)
const saving = ref(false)
const testingId = ref('')
const dialogVisible = ref(false)
const editing = ref<Provider | null>(null)
const formRef = ref<FormInstance>()
const blankForm = (): ProviderPayload => ({ name: '', protocol: 'openai-compatible', endpoint: '', enabled: true, credential: '' })
const form = reactive<ProviderPayload>(blankForm())
const rules = computed<FormRules>(() => ({
  name: [{ required: true, message: t('provider.validation.nameRequired'), trigger: 'blur' }],
  protocol: [{ required: true, message: t('provider.validation.protocolRequired'), trigger: 'change' }],
  endpoint: [{ required: true, message: t('provider.validation.endpointRequired'), trigger: 'blur' }, { type: 'url', message: t('provider.validation.endpointUrl'), trigger: 'blur' }],
}))

async function load() {
  loading.value = true
  try { const res = await getProviders(); providers.value = res.data.list || [] }
  catch { /* request interceptor reports the error */ }
  finally { loading.value = false }
}
function openCreate() { editing.value = null; Object.assign(form, blankForm()); dialogVisible.value = true }
function openEdit(row: Provider) {
  editing.value = row
  Object.assign(form, { name: row.name, protocol: row.protocol, endpoint: row.endpoint, enabled: row.enabled, credential: '' })
  dialogVisible.value = true
}
async function save() {
  if (!await formRef.value?.validate().catch(() => false)) return
  saving.value = true
  try {
    const payload = { ...form }
    if (!payload.credential?.trim()) delete payload.credential
    if (editing.value) await updateProvider(editing.value.id, payload)
    else await createProvider(payload)
    ElMessage.success(editing.value ? t('provider.messages.updated') : t('provider.messages.created'))
    dialogVisible.value = false
    await load()
  } catch { /* request interceptor reports the error */ }
  finally { saving.value = false }
}
async function toggle(row: Provider) {
  try { await updateProvider(row.id, { enabled: !row.enabled }); ElMessage.success(row.enabled ? t('provider.messages.disabled') : t('provider.messages.enabled')); await load() }
  catch { /* request interceptor reports the error */ }
}
async function runTest(row: Provider) {
  testingId.value = row.id
  try {
    const res = await testProvider(row.id)
    const models = res.data.discoveredModels?.length
      ? t('provider.test.discovered', { models: res.data.discoveredModels.join(t('provider.test.listSeparator')) })
      : t('provider.test.empty')
    await ElMessageBox.alert(t('provider.test.success', { latency: formatNumber(res.data.latencyMs), models }), t('provider.test.title'), { confirmButtonText: t('provider.test.confirm') })
  } catch { /* request interceptor reports the error */ }
  finally { testingId.value = '' }
}
async function remove(row: Provider) {
  try {
    await ElMessageBox.confirm(t('provider.messages.deleteConfirm', { name: row.name }), t('provider.messages.deleteTitle'), { type: 'warning', confirmButtonText: t('actions.confirmDelete'), cancelButtonText: t('actions.cancel') })
    await deleteProvider(row.id); ElMessage.success(t('provider.messages.deleted')); await load()
  } catch { /* dismissed or request interceptor reported the error */ }
}
onMounted(load)
</script>

<style scoped>
.provider-page {
  height: 100%;
  display: flex;
  flex-direction: column;
  gap: 6px;
  box-sizing: border-box;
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
  color: var(--el-text-color-primary);
}

.actions {
  display: flex;
  gap: 8px;
}

.pagination {
  margin-top: 4px;
  height: 56px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 0 14px;
}

.hint-text {
  font-size: 12px;
  color: var(--el-text-color-secondary);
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

.table-wrapper {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 12px;
  box-sizing: border-box;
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

.secret-note {
  margin: -4px 0 8px 100px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.5;
}
</style>
