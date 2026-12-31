<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import { getOperationsDashboard } from '@/composables/api/operations'
import type { OperationsDashboard } from '@/composables/types/operations'
import { getUsageReport } from '@/composables/api/usage'
import StatCard from '@/components/dashboard/StatCard.vue'
import LineChart from '@/components/dashboard/LineChart.vue'
import ProviderHealthCard from './ProviderHealthCard.vue'
import RecentRequestsTable from './RecentRequestsTable.vue'
import type { RecentRequestRow } from './RecentRequestsTable.vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatCompactDate, formatCurrencyFromMicro, formatNumber, formatPercent, formatTime } from '@/composables/utils/format'

const { t } = useI18n({ useScope: 'global' })
const router = useRouter()

const data = ref<OperationsDashboard | null>(null)
const loading = ref(false)
const updatedAtDate = ref<Date | null>(null)

type ProviderTagType = 'success' | 'warning' | 'danger' | 'info'
const currency = (micro: number) => formatCurrencyFromMicro(micro, 2)

// ---- KPI 趋势 ----
const dailyRequests = computed(() => (data.value?.daily ?? []).map(d => d.requests))

/** 简单环比：末值与前一半均值对比，数据不足时返回 undefined 不显示趋势 */
function trendOf(series: number[]): number | undefined {
  if (series.length < 4) return undefined
  const mid = Math.floor(series.length / 2)
  const first = series.slice(0, mid)
  const second = series.slice(mid)
  const avg = (arr: number[]) => arr.reduce((a, b) => a + b, 0) / (arr.length || 1)
  const a = avg(first)
  const b = avg(second)
  if (a === 0) return undefined
  return ((b - a) / a) * 100
}

const requestsTrend = computed(() => trendOf(dailyRequests.value))

const successRateTone = computed(() => {
  const rate = data.value?.success_rate ?? 0
  if (rate >= 95) return 'success'
  if (rate >= 80) return 'warning'
  return 'danger'
})

// ---- 调用趋势图：维度切换（请求量 / Token 用量），均来自 daily 明细 ----
const metricOptions = computed(() => [
  { label: t('dashboard.chart.requests'), value: 'requests' },
  { label: t('dashboard.chart.tokenUsage'), value: 'tokens' },
])
const metric = ref<'requests' | 'tokens'>('requests')

const chartSeries = computed(() => {
  const rows = data.value?.daily ?? []
  if (metric.value === 'tokens') {
    return [{ name: t('dashboard.chart.tokenUsage'), data: rows.map(d => d.input_tokens + d.output_tokens) }]
  }
  return [{ name: t('dashboard.chart.requests'), data: rows.map(d => d.requests) }]
})

const chartUnitLabel = computed(() => (metric.value === 'tokens' ? t('units.tokens') : t('dashboard.chart.requestsUnit')))
const chartXData = computed(() => (data.value?.daily ?? []).map(d => formatCompactDate(d.day)))
const updatedAtLabel = computed(() => updatedAtDate.value ? t('dashboard.updatedAt', { time: formatTime(updatedAtDate.value) }) : '')

// ---- 最近调用（复用账单明细接口） ----
const recentRows = ref<RecentRequestRow[]>([])
const recentLoading = ref(false)

async function loadRecent() {
  recentLoading.value = true
  try {
    const res = await getUsageReport({
      page: 1,
      pageSize: 6,
      tenantId: '',
      apiKeyHash: '',
      model: '',
      startDate: '',
      endDate: '',
      status: ''
    })
    if (res.code === 200) {
      recentRows.value = res.data.list
    }
  } catch {
    // 最近调用加载失败不打断主仪表盘，静默处理
  } finally {
    recentLoading.value = false
  }
}

function goToUsagePage() {
  router.push('/usage')
}

async function refresh() {
  loading.value = true
  try {
    const res = await getOperationsDashboard()
    data.value = res.data
    updatedAtDate.value = new Date()
  } catch {
    ElMessage.error(t('dashboard.loadFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  refresh()
  loadRecent()
})
</script>

<template>
  <div class="dashboard">
    <header class="header">
      <div>
        <h1>{{ t('dashboard.title') }}</h1>
        <p>{{ t('dashboard.subtitle') }}</p>
      </div>
      <div class="actions">
        <span v-if="updatedAtDate" class="updated-at">{{ updatedAtLabel }}</span>
        <el-button type="primary" :icon="Refresh" :loading="loading" @click="refresh">
          {{ t('dashboard.refresh') }}
        </el-button>
      </div>
    </header>

    <div v-loading="loading" class="content">
      <section class="kpis">
        <StatCard
          :title="t('dashboard.kpi.requests')"
          :value="formatNumber(data?.requests ?? 0)"
          :sub="t('dashboard.kpi.previousPeriod')"
          :trend="requestsTrend"
        />
        <StatCard
          :title="t('dashboard.kpi.tokenUsage')"
          :value="formatNumber((data?.input_tokens ?? 0) + (data?.output_tokens ?? 0))"
          :sub="t('dashboard.kpi.inputOutput')"
        />
        <StatCard
          :title="t('dashboard.kpi.billingCost')"
          :value="currency(data?.cost_micro ?? 0)"
          :sub="t('dashboard.kpi.previousPeriod')"
          :trend-positive-is-good="false"
        />
        <StatCard
          :title="t('dashboard.kpi.successRate')"
          :value="formatPercent(data?.success_rate ?? 0, 2)"
          :sub="'HTTP 2xx / 3xx'"
          :tone="successRateTone"
        />
      </section>

      <div class="dashboard-grid">
        <section class="chart card">
          <div class="chart-head">
            <div>
              <h2>{{ t('dashboard.chart.title') }}</h2>
              <p>{{ t('dashboard.chart.subtitle', { metric: metric === 'tokens' ? t('dashboard.chart.tokenUsage') : t('dashboard.chart.requests') }) }}</p>
            </div>
            <el-select v-model="metric" class="metric-select" size="small">
              <el-option v-for="opt in metricOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
          </div>
          <LineChart
            :x-data="chartXData"
            :series="chartSeries"
            :unit-label="chartUnitLabel"
            :height="260"
            :empty-text="t('dashboard.chart.empty')"
          />
        </section>

        <ProviderHealthCard :providers="data?.providers ?? []" />
      </div>

      <RecentRequestsTable
        :rows="recentRows"
        class="recent"
        @view-all="goToUsagePage"
      />
    </div>
  </div>
</template>

<style scoped>
.dashboard { min-height: 100%; padding: 8px; color: var(--sui-text-primary); }
.header { display:flex; align-items:flex-start; justify-content:space-between; gap:20px; margin-bottom:22px; }
h1 { margin:0; font-size:23px; font-weight:650; letter-spacing:-.025em; }
.header p { margin:5px 0 0; color:var(--sui-text-muted); font-size:13px; }
.actions { display:flex; align-items:center; gap:12px; flex-shrink:0; }
.updated-at { color:var(--sui-text-muted); font-size:12px; white-space:nowrap; }
.content { min-height:260px; }
.kpis { display:grid; grid-template-columns:repeat(4,minmax(0,1fr)); gap:14px; margin-bottom:16px; }
.card { min-width:0; background:var(--sui-bg-surface); border:1px solid var(--sui-border); border-radius:var(--sui-radius-card); }
.dashboard-grid { display:grid; grid-template-columns:minmax(0, 1.45fr) minmax(370px, 1fr); align-items:stretch; gap:16px; margin-bottom:16px; }
.chart { min-height:320px; padding:18px 20px; }
.chart-head { display:flex; justify-content:space-between; align-items:center; gap:12px; margin-bottom:18px; }
.metric-select { width:120px; }
h2 { margin:0; font-size:15px; font-weight:600; }
.chart-head p { margin:5px 0 0; color:var(--sui-text-muted); font-size:13px; }
.recent { display:block; }
@media (max-width:1100px) { .dashboard-grid { grid-template-columns:minmax(0,1fr); } }
@media (max-width:900px) { .kpis { grid-template-columns:repeat(2,minmax(0,1fr)); } }
@media (max-width:540px) {
  .kpis { grid-template-columns:1fr; }
  .header { align-items:flex-start; gap:12px; flex-direction:column; }
  .actions { width:100%; }
  .dashboard { padding:0; }
}
</style>
