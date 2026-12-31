<script setup lang="ts">
// 第一版先用一个手写的 svg 折线占位,把布局和交互跑通。
// 接入真实数据时(day7)换成 vue-echarts,数据源建议是
// GET /admin/metrics/timeseries?window=1h(需要在 metrics_handler.go
// 里补一个新接口,summary 接口只给"当前值",不适合画趋势图)。
//
// 换成 echarts 时,组件对外的 props 接口不用变 —— 只是内部渲染方式变了,
// 这样其他调用这个组件的地方不用跟着改。

import { useI18n } from 'vue-i18n'
import { formatNumber } from '@/composables/utils/format'

defineProps<{
  requestsPerSec: number
}>()

const { t } = useI18n({ useScope: 'global' })
</script>

<template>
  <div class="panel chart-wrap">
    <h2>{{ t('dashboard.metrics.chart.title') }}</h2>
    <div class="chart-value">
      {{ formatNumber(requestsPerSec, { minimumFractionDigits: 1, maximumFractionDigits: 1 }) }}
      <span class="unit">{{ t('dashboard.metrics.chart.unit') }}</span>
    </div>
    <div class="chart-sub">{{ t('dashboard.metrics.chart.subtitle') }}</div>

    <!-- TODO(day7): 替换成 <v-chart :option="lineOption" /> -->
    <svg class="spark" viewBox="0 0 480 100" preserveAspectRatio="none">
      <polyline
        points="0,70 40,60 80,65 120,45 160,50 200,35 240,42 280,30 320,38 360,25 400,32 440,20 480,28"
        fill="none"
        stroke="var(--copper)"
        stroke-width="2"
      />
    </svg>
  </div>
</template>

<style scoped>
.panel {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  padding: 18px 20px;
}
h2 {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-secondary);
  margin-bottom: 14px;
}
.chart-value {
  font-family: var(--font-mono);
  font-size: 26px;
  font-weight: 500;
  color: var(--text-primary);
}
.unit {
  font-size: 13px;
  color: var(--text-muted);
  font-weight: 400;
}
.chart-sub {
  font-size: 12px;
  color: var(--text-muted);
  margin-bottom: 14px;
}
.spark {
  width: 100%;
  height: 110px;
  display: block;
}
</style>