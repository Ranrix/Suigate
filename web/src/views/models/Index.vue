<template>
  <div class="model-page list-page-bg">
    <!-- 顶部 -->
    <div class="page-header">
      <!-- <div>
        <div class="title">
          模型管理
        </div>
        <div class="desc">
          维护面向调用方的模型 ID，并映射到一个或多个 Provider
        </div>
      </div> -->
      <div class="actions">
        <el-button :icon="Refresh" @click="load">
          {{ t('actions.refresh') }}
        </el-button>
        <el-button v-if="canAdd" :icon="Plus" type="primary" @click="openModel()">
          {{ t('model.add') }}
        </el-button>
      </div>
    </div>

    <!-- 表格 -->
    <div class="table-wrapper list-page-panel">
      <div class="table-content">
        <el-table v-loading="loading" :data="items" row-key="id" height="100%">
          <el-table-column prop="modelId" :label="t('model.table.modelId')" min-width="180">
            <template #default="{ row }"><code>{{ row.modelId }}</code></template>
          </el-table-column>
          <el-table-column prop="displayName" :label="t('model.table.displayName')" min-width="160" />
          <el-table-column :label="t('model.table.mappings')" min-width="390">
            <template #default="{ row }">
              <div v-if="row.mappings.length" class="mapping-list">
                <div v-for="mapping in row.mappings" :key="mapping.id" class="mapping-row">
                  <span class="mapping-provider" :title="mapping.providerName">{{ mapping.providerName }}</span>
                  <code class="mapping-id" :title="mapping.providerModelId">{{ mapping.providerModelId }}</code>
                  <el-tag size="small" class="mapping-status" :type="mapping.enabled ? 'success' : 'info'">
                    {{ mapping.enabled ? t('status.enabled') : t('status.disabled') }}
                  </el-tag>
                  <span class="mapping-priority">P{{ mapping.priority }} · {{ t('model.table.weight', { weight: mapping.weight }) }}</span>
                  <!-- <span class="mapping-priority">权重 {{ mapping.weight }}</span> -->
                  <el-dropdown v-if="canEdit" trigger="click" @command="(cmd: string) => handleMappingCommand(cmd, row, mapping)">
                    <el-button link type="primary" :icon="MoreFilled" class="mapping-more" :aria-label="t('actions.more')" />
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item v-if="canListProviders" command="edit">
                          {{ t('actions.edit') }}
                        </el-dropdown-item>
                        <el-dropdown-item command="toggle">
                          {{ mapping.enabled ? t('status.disabled') : t('status.enabled') }}
                        </el-dropdown-item>
                        <el-dropdown-item command="remove" divided>
                          {{ t('actions.remove') }}
                        </el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>
              </div>
              <span v-else class="muted">{{ t('model.table.noMapping') }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('model.table.status')" width="110">
            <template #default="{ row }">
              <el-tag size="small" :type="row.enabled ? 'success' : 'info'">
                {{ row.enabled ? t('status.enabled') : t('status.disabled') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('model.table.actions')" width="320" fixed="right">
            <template #default="{ row }">
              <el-button v-if="canEdit && canListProviders" size="small" :icon="Plus" link type="primary" @click="openMapping(row)">
                {{ t('model.table.addMapping') }}
              </el-button>
              <el-button v-if="canEdit" size="small" :icon="Edit" link type="primary" @click="openModel(row)">
                {{ t('actions.edit') }}
              </el-button>
              <el-button v-if="canDelete" size="small" :icon="Delete" link type="danger" @click="removeModel(row)">
                {{ t('actions.delete') }}
              </el-button>
            </template>
          </el-table-column>
          <template #empty>
            <el-empty :description="t('model.empty')" />
          </template>
        </el-table>
      </div>

      <!-- 说明文字，替代原分页区域位置 -->
      <div class="pagination list-page-panel">
        <span class="hint-text">{{ t('model.hint') }}</span>
      </div>
    </div>

    <!-- 新增/编辑模型 -->
    <el-dialog v-model="modelDialog" :title="editingModel ? t('model.dialog.editTitle') : t('model.dialog.addTitle')" width="520px" destroy-on-close
      :close-on-click-modal="false">
      <el-form ref="modelFormRef" :model="modelForm" :rules="modelRules" label-width="140px">
        <el-form-item :label="t('model.dialog.modelId')" prop="modelId">
          <el-input v-model="modelForm.modelId" :placeholder="t('model.dialog.modelIdPlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('model.dialog.displayName')">
          <el-input v-model="modelForm.displayName" :placeholder="t('model.dialog.displayNamePlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('model.dialog.description')">
          <el-input v-model="modelForm.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item :label="t('model.dialog.enabled')">
          <el-switch v-model="modelForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button :icon="Close" @click="modelDialog = false">
          {{ t('actions.cancel') }}
        </el-button>
        <el-button :icon="DocumentChecked" type="primary" :loading="saving" @click="saveModel">
          {{ t('actions.save') }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 新增/编辑 Provider 映射 -->
    <el-dialog v-model="mappingDialog" :title="editingMapping ? t('model.mapping.editTitle') : t('model.mapping.addTitle')" width="520px"
      destroy-on-close :close-on-click-modal="false">
      <el-form ref="mappingFormRef" :model="mappingForm" :rules="mappingRules" label-width="150px">
        <el-form-item :label="t('model.mapping.provider')" prop="providerId">
          <el-select v-model="mappingForm.providerId" style="width: 100%" :placeholder="t('model.mapping.providerPlaceholder')">
            <el-option v-for="p in providers" :key="p.id" :label="t('model.mapping.providerOption', { name: p.name, protocol: p.protocol === 'ollama' ? t('provider.protocol.ollama') : t('provider.protocol.openai') })"
              :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('model.mapping.providerModelId')" prop="providerModelId">
          <el-input v-model="mappingForm.providerModelId" :placeholder="t('model.mapping.providerModelIdPlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('model.mapping.priority')">
          <el-input-number v-model="mappingForm.priority" :min="0" :max="99999" />
        </el-form-item>
        <el-form-item :label="t('model.mapping.weight')">
          <el-input-number v-model="mappingForm.weight" :min="1" :max="1000" />
        </el-form-item>
        <el-form-item :label="t('model.mapping.enabled')">
          <el-switch v-model="mappingForm.enabled" />
        </el-form-item>
        <div class="muted mapping-help">
          {{ t('model.mapping.help') }}
        </div>
      </el-form>
      <template #footer>
        <el-button :icon="Close" @click="mappingDialog = false">
          {{ t('actions.cancel') }}
        </el-button>
        <el-button :icon="DocumentChecked" type="primary" :loading="saving" @click="saveMapping">
          {{ t('model.mapping.save') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Refresh, Close, DocumentChecked, MoreFilled, Plus, Edit, Delete } from '@element-plus/icons-vue'
import { createModel, createModelMapping, deleteModel, deleteModelMapping, getModels, updateModel, updateModelMapping } from '@/composables/api/model'
import { getProviders } from '@/composables/api/provider'
import type { Provider } from '@/composables/types/provider'
import type { AIModel, ModelMapping } from '@/composables/types/model'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n({ useScope: 'global' })

defineOptions({
  name: 'Models',
})

const auth = useAuthStore()
const canAdd = computed(() => auth.permissions.includes('system:model:add'))
const canEdit = computed(() => auth.permissions.includes('system:model:edit'))
const canDelete = computed(() => auth.permissions.includes('system:model:delete'))
const canListProviders = computed(() => auth.permissions.includes('system:provider:list'))
const items = ref<AIModel[]>([])
const providers = ref<Provider[]>([])
const loading = ref(false)
const saving = ref(false)
const modelDialog = ref(false)
const mappingDialog = ref(false)
const editingModel = ref<AIModel | null>(null)
const editingMapping = ref<ModelMapping | null>(null)
const selectedModel = ref<AIModel | null>(null)
const modelFormRef = ref<FormInstance>()
const mappingFormRef = ref<FormInstance>()
const modelForm = reactive({ modelId: '', displayName: '', description: '', enabled: true })
const mappingForm = reactive({ providerId: '', providerModelId: '', enabled: true, priority: 100, weight: 1 })
const modelRules = computed<FormRules>(() => ({
  modelId: [{ required: true, message: t('model.validation.modelIdRequired'), trigger: 'blur' }]
}))
const mappingRules = computed<FormRules>(() => ({
  providerId: [{ required: true, message: t('model.validation.providerRequired'), trigger: 'change' }],
  providerModelId: [{ required: true, message: t('model.validation.providerModelIdRequired'), trigger: 'blur' }],
}))

async function load() {
  loading.value = true
  try {
    const modelRes = await getModels()
    items.value = modelRes.data.list || []
    if (canListProviders.value) {
      try { const providerRes = await getProviders(); providers.value = (providerRes.data.list || []).filter((p) => p.enabled) }
      catch { providers.value = [] }
    } else providers.value = []
  } catch { /* request interceptor reports the error */ }
  finally { loading.value = false }
}
function openModel(row?: AIModel) {
  editingModel.value = row || null
  Object.assign(modelForm, row ? { modelId: row.modelId, displayName: row.displayName, description: row.description, enabled: row.enabled } : { modelId: '', displayName: '', description: '', enabled: true })
  modelDialog.value = true
}
async function saveModel() {
  if (!await modelFormRef.value?.validate().catch(() => false)) return
  saving.value = true
  try {
    if (editingModel.value) await updateModel(editingModel.value.id, modelForm)
    else await createModel(modelForm)
    ElMessage.success(t('model.messages.saved')); modelDialog.value = false; await load()
  } catch { /* request interceptor reports the error */ }
  finally { saving.value = false }
}
function openMapping(model: AIModel, mapping?: ModelMapping) {
  selectedModel.value = model; editingMapping.value = mapping || null
  Object.assign(mappingForm, mapping ? { providerId: mapping.providerId, providerModelId: mapping.providerModelId, enabled: mapping.enabled, priority: mapping.priority, weight: mapping.weight || 1 } : { providerId: '', providerModelId: '', enabled: true, priority: 100, weight: 1 })
  mappingDialog.value = true
}
async function saveMapping() {
  if (!await mappingFormRef.value?.validate().catch(() => false) || !selectedModel.value) return
  saving.value = true
  try {
    if (editingMapping.value) await updateModelMapping(selectedModel.value.id, editingMapping.value.id, mappingForm)
    else await createModelMapping(selectedModel.value.id, mappingForm)
    ElMessage.success(t('model.messages.mappingSaved')); mappingDialog.value = false; await load()
  } catch { /* request interceptor reports the error */ }
  finally { saving.value = false }
}
async function toggleMapping(model: AIModel, mapping: ModelMapping) {
  try { await updateModelMapping(model.id, mapping.id, { enabled: !mapping.enabled }); await load() }
  catch { /* request interceptor reports the error */ }
}
async function removeMapping(model: AIModel, mapping: ModelMapping) {
  try { await ElMessageBox.confirm(t('model.messages.removeMappingConfirm', { provider: mapping.providerName }), t('model.messages.removeMappingTitle'), { type: 'warning', confirmButtonText: t('actions.confirm'), cancelButtonText: t('actions.cancel') }); await deleteModelMapping(model.id, mapping.id); ElMessage.success(t('model.messages.mappingRemoved')); await load() }
  catch { /* dismissed or request interceptor reported the error */ }
}
function handleMappingCommand(command: string, model: AIModel, mapping: ModelMapping) {
  if (command === 'edit') openMapping(model, mapping)
  else if (command === 'toggle') toggleMapping(model, mapping)
  else if (command === 'remove') removeMapping(model, mapping)
}
async function removeModel(model: AIModel) {
  try { await ElMessageBox.confirm(t('model.messages.deleteConfirm', { modelId: model.modelId }), t('model.messages.deleteTitle'), { type: 'warning', confirmButtonText: t('actions.confirmDelete'), cancelButtonText: t('actions.cancel') }); await deleteModel(model.id); ElMessage.success(t('model.messages.deleted')); await load() }
  catch { /* dismissed or request interceptor reported the error */ }
}
onMounted(load)
</script>

<style scoped>
.model-page {
  height: 100%;
  display: flex;
  flex-direction: column;
  gap: 6px;
  box-sizing: border-box;
}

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

/* 映射列表：网格对齐 */
.mapping-list {
  display: flex;
  flex-direction: column;
}

.mapping-row {
  display: grid;
  grid-template-columns: minmax(70px, auto) 1fr auto auto 40px auto;
  align-items: center;
  column-gap: 10px;
  height: 30px;
  border-bottom: 1px dashed var(--el-border-color-lighter);
}

.mapping-row:last-child {
  border-bottom: none;
}

.mapping-provider {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.mapping-id {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--el-color-primary);
  font-size: 12px;
}

.mapping-status {
  justify-self: start;
}

.mapping-priority {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  text-align: right;
}

.mapping-more {
  padding: 0 4px;
}

.muted {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.mapping-help {
  margin: -4px 0 8px 120px;
  line-height: 1.5;
}
</style>
