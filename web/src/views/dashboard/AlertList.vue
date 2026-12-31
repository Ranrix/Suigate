<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Alert } from '@/composables/types/metrics'
import { formatTime as formatLocaleTime } from '@/composables/utils/format'

defineProps<{
  alerts: Alert[]
}>()

const { t } = useI18n({ useScope: 'global' })

function formatTime(iso: string): string {
  return formatLocaleTime(iso)
}
</script>

<template>
  <div class="panel">
    <h2>{{ t('dashboard.metrics.alerts.title') }}</h2>
    <div class="alert-list">
      <div
        v-for="(alert, idx) in alerts"
        :key="idx"
        class="alert-item"
        :class="alert.severity"
      >
        <div>
          <div class="msg">{{ alert.message }}</div>
          <div class="time">{{ formatTime(alert.time) }}</div>
        </div>
      </div>
      <div v-if="alerts.length === 0" class="alert-empty">{{ t('dashboard.metrics.alerts.empty') }}</div>
    </div>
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
.alert-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.alert-empty {
  font-size: 13px;
  color: var(--text-muted);
  padding: 20px 0;
  text-align: center;
  border: 1px dashed var(--border-strong);
}
.alert-item {
  display: flex;
  gap: 10px;
  padding: 10px 12px;
  border-left: 2px solid var(--status-warn);
  background: var(--status-warn-dim);
}
.alert-item.critical {
  border-left-color: var(--status-crit);
  background: var(--status-crit-dim);
}
.msg {
  font-size: 12.5px;
  color: var(--text-primary);
  line-height: 1.5;
}
.time {
  font-family: var(--font-mono);
  font-size: 10.5px;
  color: var(--text-muted);
  margin-top: 2px;
}
</style>