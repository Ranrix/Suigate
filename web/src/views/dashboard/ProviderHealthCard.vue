<template>
  <el-card shadow="hover" class="provider-card" :body-style="{ padding: '18px 20px' }">
    <div class="head">
      <div>
        <h2>{{ t('dashboard.provider.title') }}</h2>
        <p>{{ t('dashboard.provider.subtitle') }}</p>
      </div>
      <span v-if="providers.length" class="summary-badge">
        <span class="dot healthy" />
        {{ t('dashboard.provider.healthyCount', { count: healthyCount }) }}
      </span>
    </div>

    <div v-if="!providers.length" class="empty">
      <el-empty :description="t('dashboard.provider.empty')" :image-size="56" />
    </div>

    <ul v-else class="provider-list">
      <li v-for="row in providers" :key="row.provider_name" class="provider-row">
        <span class="dot" :class="statusDotClass(row.status)" />
        <div class="identity">
          <strong>{{ row.provider_name }}</strong>
          <span class="models">{{ providerLabel(row.status) }}</span>
        </div>
        <div class="metric">
          <strong :class="statusTextClass(row.status)">
            {{ row.requests_15m ? formatPercent(row.success_rate, 1) : '—' }}
          </strong>
          <span>{{ row.requests_15m ? `${formatNumber(Math.round(row.avg_latency_ms))} ${t('units.ms')}` : t('dashboard.provider.noLatency') }}</span>
        </div>
      </li>
    </ul>
  </el-card>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatNumber, formatPercent } from '@/composables/utils/format'

export interface ProviderHealthRow {
  provider_name: string
  status: string
  requests_15m: number
  success_rate: number
  avg_latency_ms: number
  last_request?: string | null
}

const { t } = useI18n({ useScope: 'global' })
const props = defineProps<{
  providers: ProviderHealthRow[]
}>()

const providerLabel = (status: string) => {
  const keys: Record<string, string> = {
    healthy: 'dashboard.provider.status.healthy',
    degraded: 'dashboard.provider.status.degraded',
    unavailable: 'dashboard.provider.status.unavailable',
    unknown: 'dashboard.provider.status.unknown',
  }
  return keys[status] ? t(keys[status]) : status
}

const statusDotClass = (status: string) => {
  if (status === 'healthy') return 'healthy'
  if (status === 'degraded') return 'warning'
  if (status === 'unavailable') return 'danger'
  return 'muted'
}

const statusTextClass = (status: string) => {
  if (status === 'unavailable') return 'danger-text'
  if (status === 'degraded') return 'warning-text'
  return ''
}

const healthyCount = computed(() => props.providers.filter(p => p.status === 'healthy').length)
</script>

<style scoped>
.provider-card {
  border-radius: var(--sui-radius-card);
  height: 100%;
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
.summary-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  background: rgba(46, 158, 78, 0.12);
  color: #2e9e4e;
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}
.provider-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.provider-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
  border-top: 1px solid var(--sui-border);
}
.provider-row:first-child { border-top: none; }
.dot {
  flex: 0 0 8px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--sui-text-muted);
}
.dot.healthy { background: #2e9e4e; }
.dot.warning { background: #d88a0a; }
.dot.danger { background: #e5484d; }
.dot.muted { background: #9099a6; }
.identity {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.identity strong {
  max-width: 100%;
  overflow: hidden;
  color: var(--sui-text-primary);
  font-size: 13.5px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.models {
  color: var(--sui-text-muted);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.metric {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
}
.metric strong {
  color: var(--sui-text-primary);
  font-size: 13.5px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.metric strong.warning-text { color: #d88a0a; }
.metric strong.danger-text { color: #e5484d; }
.metric span {
  color: var(--sui-text-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.empty {
  padding: 20px 0;
}
</style>
