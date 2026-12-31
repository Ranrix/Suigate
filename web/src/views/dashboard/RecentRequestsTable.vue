<template>
  <el-card shadow="hover" class="recent-card" :body-style="{ padding: '18px 20px 6px' }">
    <div class="head">
      <div>
        <h2>{{ t('dashboard.recent.title') }}</h2>
        <p>{{ t('dashboard.recent.subtitle') }}</p>
      </div>
      <el-link type="primary" :underline="false" @click="$emit('view-all')">
        {{ t('dashboard.recent.viewAll') }} <el-icon class="arrow"><ArrowRight /></el-icon>
      </el-link>
    </div>

    <el-table :data="rows" size="default" class="recent-table">
      <el-table-column :label="t('usage.table.time')" min-width="110">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column :label="t('usage.table.tenant')" min-width="130">
        <template #default="{ row }">{{ row.tenant_name || row.tenant_id }}</template>
      </el-table-column>
      <el-table-column :label="t('usage.table.model')" min-width="130" show-overflow-tooltip>
        <template #default="{ row }">{{ row.model || t('dashboard.recent.unknownModel') }}</template>
      </el-table-column>
      <el-table-column label="Provider" min-width="130">
        <template #default="{ row }">{{ row.provider_name || '—' }}</template>
      </el-table-column>
      <el-table-column :label="t('usage.table.status')" width="90">
        <template #default="{ row }">
          <span class="status" :class="row.status < 400 ? 'ok' : 'fail'">
            <span class="dot" />
            {{ row.status < 400 ? t('status.success') : t('status.failed') }}
          </span>
        </template>
      </el-table-column>
      <el-table-column label="Token" width="90" align="right">
        <template #default="{ row }">{{ formatNumber(row.input_tokens + row.output_tokens) }}</template>
      </el-table-column>
      <el-table-column :label="t('usage.table.cost')" width="100" align="right">
        <template #default="{ row }">{{ row.status < 400 ? formatCost(row.cost_micro) : '—' }}</template>
      </el-table-column>
      <el-table-column :label="t('usage.table.latency')" width="90" align="right">
        <template #default="{ row }">{{ formatNumber(row.latency_ms) }} {{ t('units.ms') }}</template>
      </el-table-column>
      <template #empty>
        <el-empty :description="t('dashboard.recent.empty')" :image-size="56" />
      </template>
    </el-table>
  </el-card>
</template>

<script setup lang="ts">
import { ArrowRight } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { formatCurrencyFromMicro, formatNumber, formatTime } from '@/composables/utils/format'

export interface RecentRequestRow {
  created_at: string
  tenant_name?: string
  tenant_id?: string
  model?: string
  provider_name?: string
  status: number
  input_tokens: number
  output_tokens: number
  cost_micro: number
  latency_ms: number
}

const { t } = useI18n({ useScope: 'global' })

defineProps<{
  rows: RecentRequestRow[]
}>()

defineEmits<{ 'view-all': [] }>()

const formatCost = (micro: number) => formatCurrencyFromMicro(micro, 4)
</script>

<style scoped>
.recent-card {
  border-radius: var(--sui-radius-card);
}
.head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 14px;
}
h2 { margin: 0; font-size: 15px; font-weight: 600; }
.head p { margin: 5px 0 0; color: var(--sui-text-muted); font-size: 13px; }
.arrow { font-size: 12px; margin-left: 2px; vertical-align: -1px; }
.status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12.5px;
  font-weight: 500;
}
.status .dot { width: 6px; height: 6px; border-radius: 50%; }
.status.ok { color: #2e9e4e; }
.status.ok .dot { background: #2e9e4e; }
.status.fail { color: #e5484d; }
.status.fail .dot { background: #e5484d; }
.recent-table :deep(.el-table td.el-table__cell),
.recent-table :deep(.el-table th.el-table__cell) { padding: 10px 0; }
</style>
