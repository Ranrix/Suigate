import { ref, onMounted, onUnmounted } from 'vue'
import axios from 'axios'
import type { MetricsSummary } from '@/composables/types/metrics'
import { i18n } from '@/i18n'

// 轮询间隔:计划里第 7 天写的 5-10s,这里取 8s。
// 太短会给 Prometheus 增加不必要的查询压力,太长首页看起来会"卡"。
const POLL_INTERVAL_MS = 8000

export function useMetricsSummary() {
  const summary = ref<MetricsSummary | null>(null)
  const loading = ref(true)
  const error = ref<string | null>(null)

  let timer: ReturnType<typeof setInterval> | null = null

  async function fetchSummary() {
    try {
      const res = await axios.get<{ summary: MetricsSummary }>('/admin/metrics/summary', {
        headers: { 'X-Admin-Token': import.meta.env.VITE_ADMIN_TOKEN },
      })
      summary.value = res.data.summary
      error.value = null
    } catch (e) {
      // 轮询请求失败不要让整个页面崩掉,只在角落标一个错误状态,
      // 保留上一次成功拿到的数据继续展示,比突然清空更符合
      // "非技术人员看得懂"的原则 —— 数据消失比数据滞后更吓人。
      error.value = e instanceof Error ? e.message : i18n.global.t('dashboard.metrics.loadFailed')
    } finally {
      loading.value = false
    }
  }

  onMounted(() => {
    fetchSummary()
    timer = setInterval(fetchSummary, POLL_INTERVAL_MS)
  })

  onUnmounted(() => {
    if (timer) clearInterval(timer)
  })

  return { summary, loading, error, refresh: fetchSummary }
}