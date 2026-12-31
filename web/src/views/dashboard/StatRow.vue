<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { MetricsSummary } from '@/composables/types/metrics'
import { formatPercent } from '@/composables/utils/format'

defineProps<{
  summary: MetricsSummary
}>()

const { t } = useI18n({ useScope: 'global' })
const latencyLabel = (status: string) => {
  if (status === '正常') return t('dashboard.metrics.latencyStatus.normal')
  if (status === '偏慢') return t('dashboard.metrics.latencyStatus.slow')
  if (status === '异常') return t('dashboard.metrics.latencyStatus.error')
  return status
}
</script>

<template>
  <div class="stat-row">
    <div class="stat">
      <div class="label">{{ t('dashboard.metrics.latency') }}</div>
      <div class="value" :class="{ ok: summary.latency_status === '正常' }">
        {{ latencyLabel(summary.latency_status) }}
      </div>
    </div>
    <div class="stat">
      <div class="label">{{ t('dashboard.metrics.errorRate') }}</div>
      <div class="value">{{ formatPercent(summary.error_rate_pct, 1) }}</div>
    </div>
    <div class="stat">
      <div class="label">{{ t('dashboard.metrics.gpuUsage') }}</div>
      <div class="value accent">{{ formatPercent(summary.gpu_mem_usage_pct, 0) }}</div>
    </div>
  </div>
</template>

<style scoped>
.stat-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1px;
  background: var(--border);
  border: 1px solid var(--border);
}
.stat {
  background: var(--bg-panel);
  padding: 14px 18px;
}
.label {
  font-size: 11.5px;
  color: var(--text-secondary);
  margin-bottom: 6px;
}
.value {
  font-family: var(--font-mono);
  font-size: 18px;
  color: var(--text-primary);
}
.value.ok {
  color: var(--status-ok);
}
.value.accent {
  color: var(--copper);
}
</style>