<script setup lang="ts">
// 这三项目前是写死的展示项(网关/推理服务/GPU),数据来源:
//   - 网关自身状态: 前端能拿到响应就说明网关是通的,不需要额外接口
//   - 推理服务: 从 summary.active_models 推断
//   - GPU: 从 summary.gpu_mem_usage_pct 换算成三档状态
//
// 后续如果要展示更细的模型级别状态,应该另起一个 ModelStatusList
// 组件配合 GET /admin/models,而不是在这个组件里塞进去 —— 这个组件
// 只负责"一眼看懂三个大类是否健康",细节留给模型管理页面。

import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatNumber } from '@/composables/utils/format'
import type { MetricsSummary } from '@/composables/types/metrics'

const { t } = useI18n({ useScope: 'global' })
const props = defineProps<{
  summary: MetricsSummary | null
}>()

type StatusLevel = 'ok' | 'warn' | 'crit'

function gpuStatus(pct: number): { level: StatusLevel; label: string } {
  if (pct >= 90) return { level: 'crit', label: t('dashboard.metrics.tooHigh') }
  if (pct >= 75) return { level: 'warn', label: t('dashboard.metrics.high') }
  return { level: 'ok', label: t('dashboard.metrics.normal') }
}

const items = computed(() => {
  const s = props.summary
  if (!s) return []

  const gpu = gpuStatus(s.gpu_mem_usage_pct)

  return [
    {
      name: t('dashboard.metrics.gateway'),
      level: 'ok' as StatusLevel,
      label: t('dashboard.metrics.normal'),
      detail: `${formatNumber(s.requests_per_sec, { minimumFractionDigits: 1, maximumFractionDigits: 1 })} req/s`,
    },
    {
      name: t('dashboard.metrics.inference'),
      level: s.active_models > 0 ? ('ok' as StatusLevel) : ('crit' as StatusLevel),
      label: s.active_models > 0 ? t('dashboard.metrics.normal') : t('dashboard.metrics.noModels'),
      detail: t('dashboard.metrics.modelsOnline', { count: formatNumber(s.active_models) }),
    },
    {
      name: t('dashboard.metrics.gpu'),
      level: gpu.level,
      label: gpu.label,
      detail: t('dashboard.metrics.gpuDetail', { value: formatNumber(s.gpu_mem_usage_pct, { maximumFractionDigits: 0 }) }),
    },
  ]
})
</script>

<template>
  <div class="health-row">
    <div v-for="item in items" :key="item.name" class="health-item">
      <div class="name">{{ item.name }}</div>
      <div class="status" :class="item.level">
        <span class="dot" :class="item.level" />
        {{ item.label }}
      </div>
      <div class="detail">{{ item.detail }}</div>
    </div>
  </div>
</template>

<style scoped>
.health-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1px;
  background: var(--border);
  border: 1px solid var(--border);
  margin-bottom: 24px;
}
.health-item {
  background: var(--bg-panel);
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.name {
  font-size: 12px;
  color: var(--text-secondary);
}
.status {
  display: flex;
  align-items: center;
  gap: 8px;
  font-family: var(--font-mono);
  font-size: 13px;
}
.status.ok { color: var(--status-ok); }
.status.warn { color: var(--status-warn); }
.status.crit { color: var(--status-crit); }
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
}
.dot.ok { background: var(--status-ok); }
.dot.warn { background: var(--status-warn); }
.dot.crit { background: var(--status-crit); }
.detail {
  font-size: 11px;
  color: var(--text-muted);
  font-family: var(--font-mono);
}
</style>