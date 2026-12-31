<template>
  <div class="usage-page list-page">
    <div class="page-header">
      <!-- <div>
        <div class="title">账单明细</div>
        <div class="desc">按租户、API Key、模型和日期查看请求及计费明细</div> 
      </div> -->
      <el-button :icon="Refresh" @click="fetchReport">{{ t('actions.refresh') }}</el-button>
    </div>

    <div class="search-panel list-page-panel">
      <div class="search-left">
        <div class="query-item">
          <span class="query-label">{{ t('usage.search.dateRange') }}</span>
          <el-date-picker v-model="dateRange" type="daterange" value-format="YYYY-MM-DD"
            :start-placeholder="t('usage.search.startDate')" :end-placeholder="t('usage.search.endDate')" clearable />
        </div>
        <div class="query-item">
          <span class="query-label">{{ t('usage.search.tenant') }}</span>
          <el-input v-model="query.tenantId" :placeholder="t('usage.search.tenantPlaceholder')" clearable />
        </div>
        <div class="query-item">
          <span class="query-label">API Key</span>
          <el-input v-model="query.apiKeyHash" :placeholder="t('usage.search.apiKeyHash')" clearable />
        </div>
        <div class="query-item">
          <span class="query-label">{{ t('usage.search.model') }}</span>
          <el-input v-model="query.model" :placeholder="t('usage.search.modelPlaceholder')" clearable />
        </div>
        <div class="query-item">
          <span class="query-label">{{ t('usage.search.status') }}</span>
          <el-select v-model="query.status" clearable :placeholder="t('status.all')" style="width: 120px">
            <el-option :label="t('usage.search.statusSuccess')" value="success" />
            <el-option :label="t('usage.search.statusClientError')" value="client_error" />
            <el-option :label="t('usage.search.statusServerError')" value="server_error" />
          </el-select>
        </div>
      </div>
      <div class="search-right">
        <el-button type="primary" :icon="Search" :loading="loading" @click="search">{{ t('actions.query') }}</el-button>
        <el-button :icon="Refresh" @click="reset">{{ t('actions.reset') }}</el-button>
      </div>
    </div>

    <div class="summary-grid">
      <div class="summary-card list-page-panel"><div class="stat-label">{{ t('usage.summary.requests') }}</div><strong>{{ formatInteger(summary.requests) }}</strong></div>
      <div class="summary-card list-page-panel"><div class="stat-label">{{ t('usage.summary.billableRequests') }}</div><strong>{{ formatInteger(summary.billable_requests) }}</strong></div>
      <div class="summary-card list-page-panel"><div class="stat-label">{{ t('usage.summary.inputTokens') }}</div><strong>{{ formatInteger(summary.input_tokens) }}</strong></div>
      <div class="summary-card list-page-panel"><div class="stat-label">{{ t('usage.summary.outputTokens') }}</div><strong>{{ formatInteger(summary.output_tokens) }}</strong></div>
      <div class="summary-card list-page-panel"><div class="stat-label">{{ t('usage.summary.cost') }}</div><strong>{{ formatCost(summary.cost_micro) }}</strong></div>
    </div>

    <div class="table-wrapper list-page-panel">
      <div class="table-content">
      <el-table v-loading="loading" :data="report.list">
        <el-table-column prop="created_at" :label="t('usage.table.time')" min-width="190">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column prop="tenant_name" :label="t('usage.table.tenant')" min-width="150">
          <template #default="{ row }">{{ row.tenant_name || row.tenant_id }}</template>
        </el-table-column>
        <el-table-column :label="t('usage.table.apiKey')" min-width="175">
          <template #default="{ row }">
            <el-tooltip :content="row.api_key_hash || t('usage.table.historicalKey')">
              <span>{{ row.api_key_label || shortHash(row.api_key_hash) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column prop="model" :label="t('usage.table.model')" min-width="150"  show-overflow-tooltip>
          <template #default="{ row }">{{ row.model || t('usage.table.unknownModel') }}</template>
        </el-table-column>
        <el-table-column prop="provider_name" :label="t('usage.table.provider')" min-width="140">
          <template #default="{ row }">{{ row.provider_name || '—' }}</template>
        </el-table-column>
        <el-table-column :label="t('usage.table.status')" width="100">
          <template #default="{ row }"><el-tag :type="row.status < 400 ? 'success' : 'danger'">{{ row.status }}</el-tag></template>
        </el-table-column>
        <el-table-column :label="t('usage.table.billable')" width="95">
          <template #default="{ row }"><el-tag :type="row.billable ? 'success' : 'info'">{{ row.billable ? t('status.yes') : t('status.no') }}</el-tag></template>
        </el-table-column>
        <el-table-column prop="input_tokens" :label="t('usage.table.inputTokens')" width="125" align="right" />
        <el-table-column prop="output_tokens" :label="t('usage.table.outputTokens')" width="125" align="right" />
        <el-table-column :label="t('usage.table.cost')" width="145" align="right">
          <template #default="{ row }">{{ formatCost(row.cost_micro) }}</template>
        </el-table-column>
        <el-table-column :label="t('usage.table.latency')" width="100" align="right">
          <template #default="{ row }">{{ formatNumber(row.latency_ms) }} {{ t('units.ms') }}</template>
        </el-table-column>
        <el-table-column :label="t('usage.table.details')" width="90" fixed="right">
          <template #default="{ row }"><el-button size="small" @click="selected = row; detailVisible = true">{{ t('actions.view') }}</el-button></template>
        </el-table-column>
      </el-table>
      </div>
      <div class="pagination list-page-panel">
        <el-pagination v-model:current-page="query.page" v-model:page-size="query.pageSize"
          background layout="total, sizes, prev, pager, next"
          :page-sizes="[12, 20, 50]" :total="report.total"
          @current-change="fetchReport" @size-change="search" />
      </div>
    </div>
    <el-drawer v-model="detailVisible" :title="t('usage.detail.title')" size="520px">
      <el-descriptions v-if="selected" :column="1" border>
        <el-descriptions-item :label="t('usage.detail.requestId')"><code>{{ selected.request_id }}</code></el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.time')">{{ formatDate(selected.created_at) }}</el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.tenant')">{{ selected.tenant_name || selected.tenant_id }}</el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.apiKey')">{{ selected.api_key_label || shortHash(selected.api_key_hash) }}</el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.model')">{{ selected.model || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.provider')">{{ selected.provider_name || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.path')"><code>{{ selected.request_path || '—' }}</code></el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.status')">{{ selected.status }}</el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.latency')">{{ formatNumber(selected.latency_ms) }} {{ t('units.ms') }}</el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.tokens')">{{ t('usage.detail.tokensValue', { input: formatInteger(selected.input_tokens), output: formatInteger(selected.output_tokens) }) }}</el-descriptions-item>
        <el-descriptions-item :label="t('usage.detail.cost')">{{ formatCost(selected.cost_micro) }}</el-descriptions-item>
        <el-descriptions-item v-if="selected.error_message" :label="t('usage.detail.error')"><span class="error-text">{{ selected.error_message }}</span></el-descriptions-item>
      </el-descriptions>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Refresh, Search } from '@element-plus/icons-vue'
import { getUsageReport } from '@/composables/api/usage'
import type { UsageLogItem, UsageQuery, UsageReport, UsageSummary } from '@/composables/types/usage'
import { formatCurrencyFromMicro, formatDateTime, formatInteger, formatNumber } from '@/composables/utils/format'
const { t } = useI18n({ useScope: 'global' })

defineOptions({
  name: 'Usage',
})
const emptySummary = (): UsageSummary => ({
  requests: 0, billable_requests: 0, input_tokens: 0, output_tokens: 0, cost_micro: 0,
})
const report = ref<UsageReport>({ summary: emptySummary(), list: [], total: 0 })
const summary = ref<UsageSummary>(emptySummary())
const dateRange = ref<string[] | null>(null)
const selected = ref<UsageLogItem | null>(null)
const detailVisible = ref(false)
const query = reactive<UsageQuery>({
  page: 1, pageSize: 20, tenantId: '', apiKeyHash: '', model: '', startDate: '', endDate: '', status: '',
})
const loading = ref(false)

const fetchReport = async () => {
  loading.value = true
  try {
    query.startDate = dateRange.value?.[0] ?? ''
    query.endDate = dateRange.value?.[1] ?? ''
    const res = await getUsageReport(query)
    if (res.code !== 200) {
      ElMessage.error(res.msg || t('usage.messages.failed'))
      return
    }
    report.value = res.data
    summary.value = res.data.summary
  } catch {
    ElMessage.error(t('usage.messages.failed'))
  } finally {
    loading.value = false
  }
}
const search = () => { query.page = 1; void fetchReport() }
const reset = () => {
  query.tenantId = ''
  query.apiKeyHash = ''
  query.model = ''
  query.status = ''
  dateRange.value = null
  search()
}
const formatCost = (micro: number) => formatCurrencyFromMicro(micro, 6)
const formatDate = (value: string) => formatDateTime(value)
const shortHash = (value: string) => value ? value.slice(0, 10) + '…' + value.slice(-6) : '—'

onMounted(fetchReport)
</script>

<style scoped>
.usage-page {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 100%;
  height: 100%;
}
.error-text { color: var(--el-color-danger); }
/* .page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 14px;
  min-height: 36px;
} */
.page-header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 2px 14px 0;
  min-height: 32px;
}
/* .title {
  font-size: 16px;
  font-weight: 700;
  color: var(--el-text-color-primary);
}
.desc {
  margin-top: 2px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
} */
.search-panel {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  border-radius: 8px;
}
.search-left, .search-right, .query-item {
  display: flex;
  align-items: center;
}
.search-left { gap: 16px; flex-wrap: wrap; }
.search-right { gap: 10px; flex-shrink: 0; }
.query-item { gap: 8px; }
.query-label {
  color: var(--el-text-color-regular);
  font-size: 13px;
  white-space: nowrap;
}
.query-item :deep(.el-input) { width: 160px; }
.query-item :deep(.el-date-editor) { width: 270px; }
.summary-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
  flex-shrink: 0;
}
.summary-card { min-width: 0; padding: 14px 16px; border-radius: var(--sui-radius-card); }
.stat-label {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  margin-bottom: 6px;
}
.summary-card strong {
  color: var(--el-text-color-primary);
  font-size: 19px;
  font-variant-numeric: tabular-nums;
}
.table-wrapper {
  min-height: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.table-content { min-height: 0; flex: 1; overflow: hidden; }
.table-content :deep(.el-table) { height: 100%; }
.pagination {
  height: 56px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 0 14px;
  border: 0;
  border-top: 1px solid var(--el-border-color-lighter);
  border-radius: 0 0 8px 8px;
}
:deep(.el-table th.el-table__cell) {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-weight: 600;
}
:deep(.el-table td.el-table__cell) { padding: 8px 0; }
:deep(.el-input__wrapper), :deep(.el-date-editor) { border-radius: 6px; }
@media (max-width: 1200px) {
  .search-panel { align-items: flex-start; flex-direction: column; }
  .summary-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@media (max-width: 700px) {
  .summary-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .query-item { width: 100%; justify-content: space-between; }
  .query-item :deep(.el-input), .query-item :deep(.el-date-editor) { width: 70%; }
  .search-left { width: 100%; }
  .search-right { width: 100%; justify-content: flex-end; }
}
</style>
