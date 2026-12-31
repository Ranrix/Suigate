<template>
  <div class="price-page list-page-bg">
    <!-- 顶部操作栏：去掉标题，只保留操作按钮，右对齐，位置固定 -->
    <div class="page-header">
      <div class="actions">
        <el-button :icon="Refresh" @click="load">
          {{ t('actions.refresh') }}
        </el-button>
        <el-button v-if="canAdd" type="primary" :icon="Plus" @click="openCreate">
          {{ t('modelPrice.add') }}
        </el-button>
      </div>
    </div>

    <!-- 搜索 -->
    <div class="search-panel list-page-panel">
      <div class="search-left">
        <div class="query-item">
          <span class="query-label">
            {{ t('modelPrice.search.modelId') }}
          </span>
          <el-input v-model="modelFilter" clearable :placeholder="t('modelPrice.search.modelIdPlaceholder')" style="width: 240px"
            @keyup.enter="load" />
        </div>
      </div>
      <div class="search-right">
        <el-button type="primary" :icon="Search" @click="load">
          {{ t('actions.query') }}
        </el-button>
        <el-button :icon="Refresh" @click="reset">
          {{ t('actions.reset') }}
        </el-button>
      </div>
    </div>

    <!-- 表格 -->
    <div class="table-wrapper list-page-panel">
      <div class="table-content">
        <el-table v-loading="loading" :data="prices" height="100%">
          <el-table-column prop="model" :label="t('modelPrice.table.modelId')" min-width="180">
            <template #default="{ row }"><code>{{ row.model }}</code></template>
          </el-table-column>
          <el-table-column :label="t('modelPrice.table.inputPrice')" min-width="220" align="right">
            <template #default="{ row }">
              {{ formatInteger(row.input_price_micro) }}
              <span class="usd">({{ usd(row.input_price_micro) }})</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('modelPrice.table.outputPrice')" min-width="220" align="right">
            <template #default="{ row }">
              {{ formatInteger(row.output_price_micro) }}
              <span class="usd">({{ usd(row.output_price_micro) }})</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('modelPrice.table.effectiveFrom')" min-width="190">
            <template #default="{ row }">
              {{ formatDate(row.effective_from) }}
            </template>
          </el-table-column>
          <el-table-column :label="t('modelPrice.table.status')" width="120">
            <template #default="{ row }">
              <el-tag size="small" :type="status(row).type">
                {{ status(row).label }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('modelPrice.table.actions')" width="170" fixed="right">
            <template #default="{ row }">
              <el-button v-if="canDelete && new Date(row.effective_from).getTime() > Date.now()" link type="danger"
                @click="remove(row)" size="small" :icon="Close">
                {{ t('modelPrice.table.cancelSchedule') }}
              </el-button>
            </template>
          </el-table-column>
          <template #empty>
            <el-empty :description="t('modelPrice.empty')" />
          </template>
        </el-table>
      </div>

      <!-- 说明文字，替代原分页区域位置 -->
      <div class="pagination list-page-panel">
        <span class="hint-text">{{ t('modelPrice.hint') }}</span>
      </div>
    </div>

    <!-- 新增价格版本 -->
    <el-dialog v-model="dialogVisible" :title="t('modelPrice.dialog.title')" width="600px" destroy-on-close :close-on-click-modal="false">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="180px">
        <el-form-item :label="t('modelPrice.dialog.modelId')" prop="model">
          <el-input v-model="form.model" :placeholder="t('modelPrice.dialog.modelPlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('modelPrice.dialog.inputPrice')" prop="inputPrice">
          <el-input-number v-model="form.inputPrice" :min="0" :precision="0" :step="1000" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="t('modelPrice.dialog.outputPrice')" prop="outputPrice">
          <el-input-number v-model="form.outputPrice" :min="0" :precision="0" :step="1000" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="t('modelPrice.dialog.effectiveFrom')" prop="effectiveFrom">
          <el-date-picker v-model="form.effectiveFrom" type="datetime" style="width: 100%" :placeholder="t('modelPrice.dialog.effectivePlaceholder')" />
        </el-form-item>
        <div class="form-note">
          {{ t('modelPrice.dialog.note') }}
        </div>
      </el-form>
      <template #footer>
        <el-button :icon="Close" @click="dialogVisible = false">
          {{ t('actions.cancel') }}
        </el-button>
        <el-button :icon="DocumentChecked" type="primary" :loading="saving" @click="save">
          {{ t('modelPrice.dialog.save') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Refresh, Search, Close, DocumentChecked ,Plus} from '@element-plus/icons-vue'
import { createModelPrice, deleteFutureModelPrice, getModelPrices } from '@/composables/api/modelPrice'
import type { ModelPrice } from '@/composables/types/modelPrice'
import { useAuthStore } from '@/stores/auth'
import { formatCurrencyFromMicro, formatDateTime, formatInteger } from '@/composables/utils/format'

const { t } = useI18n({ useScope: 'global' })

defineOptions({
  name: 'ModelPrices',
})

const auth = useAuthStore()
const canAdd = computed(() => auth.permissions.includes('system:model-price:add'))
const canDelete = computed(() => auth.permissions.includes('system:model-price:delete'))
const prices = ref<ModelPrice[]>([])
const modelFilter = ref('')
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const form = reactive({ model: '', inputPrice: 0, outputPrice: 0, effectiveFrom: new Date() })
const rules = computed<FormRules>(() => ({
  model: [{ required: true, message: t('modelPrice.validation.modelRequired'), trigger: 'blur' }],
  effectiveFrom: [{ required: true, message: t('modelPrice.validation.effectiveRequired'), trigger: 'change' }],
}))

async function load() {
  loading.value = true
  try { const res = await getModelPrices(modelFilter.value.trim()); prices.value = res.data.list || [] }
  catch { /* request interceptor reports the error */ }
  finally { loading.value = false }
}
function reset() { modelFilter.value = ''; void load() }
function openCreate() {
  Object.assign(form, { model: modelFilter.value.trim(), inputPrice: 0, outputPrice: 0, effectiveFrom: new Date() })
  dialogVisible.value = true
}
async function save() {
  if (!await formRef.value?.validate().catch(() => false)) return
  saving.value = true
  try {
    await createModelPrice({ model: form.model.trim(), input_price_micro: form.inputPrice, output_price_micro: form.outputPrice, effective_from: form.effectiveFrom.toISOString() })
    ElMessage.success(t('modelPrice.messages.added')); dialogVisible.value = false; await load()
  } catch { /* request interceptor reports the error */ }
  finally { saving.value = false }
}
function status(row: ModelPrice): { label: string; type: 'success' | 'info' | 'warning' } {
  const from = new Date(row.effective_from).getTime()
  if (from > Date.now()) return { label: t('modelPrice.status.pending'), type: 'warning' }
  const current = prices.value.filter((p) => p.model === row.model && new Date(p.effective_from).getTime() <= Date.now()).sort((a, b) => new Date(b.effective_from).getTime() - new Date(a.effective_from).getTime())[0]
  return current?.effective_from === row.effective_from ? { label: t('modelPrice.status.current'), type: 'success' } : { label: t('modelPrice.status.historical'), type: 'info' }
}
function formatDate(value: string) { return formatDateTime(value) }
function usd(micro: number) { return formatCurrencyFromMicro(micro, 6) }
async function remove(row: ModelPrice) {
  try {
    await ElMessageBox.confirm(t('modelPrice.messages.cancelConfirm', { model: row.model, time: formatDate(row.effective_from) }), t('modelPrice.messages.cancelTitle'), { type: 'warning', confirmButtonText: t('actions.confirm'), cancelButtonText: t('actions.cancel') })
    await deleteFutureModelPrice(row.model, row.effective_from); ElMessage.success(t('modelPrice.messages.cancelled')); await load()
  } catch { /* dismissed or request interceptor reported the error */ }
}
onMounted(load)
</script>

<style scoped>
.price-page {
  height: 100%;
  display: flex;
  flex-direction: column;
  gap: 6px;
  box-sizing: border-box;
}

/* 顶部操作栏：标题去掉后只剩按钮，整体降低高度，靠近标签页 */
.page-header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 2px 14px 0;
  min-height: 32px;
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

/* search panel */
.search-panel {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 16px;
  border-radius: 8px;
  box-sizing: border-box;
}

.search-left {
  display: flex;
  align-items: center;
  gap: 20px;
  flex-wrap: wrap;
  row-gap: 10px;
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
  flex-shrink: 0;
}

.usd {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.form-note {
  margin: -2px 0 8px 180px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.6;
}
</style>
