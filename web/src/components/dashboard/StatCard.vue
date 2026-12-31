<template>
  <el-card shadow="hover" class="stat-card" :body-style="{ padding: '18px 20px' }">
    <div class="title">
      {{ title }}
    </div>
    <div class="value-row">
      <div class="value" :class="toneClass">
        {{ value }}
      </div>
    </div>
    <div class="meta">
      <span
        v-if="trendLabel"
        class="pill"
        :class="pillTone"
      >
        <svg v-if="trendDirection === 'up'" width="9" height="9" viewBox="0 0 10 10" fill="none">
          <path d="M5 1L9 7H1L5 1Z" fill="currentColor" />
        </svg>
        <svg v-else-if="trendDirection === 'down'" width="9" height="9" viewBox="0 0 10 10" fill="none">
          <path d="M5 9L1 3H9L5 9Z" fill="currentColor" />
        </svg>
        {{ trendLabel }}
      </span>
      <span v-if="sub" class="sub">{{ sub }}</span>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatPercent } from '@/composables/utils/format'

type Tone = 'default' | 'success' | 'warning' | 'danger'
type TrendDirection = 'up' | 'down' | 'flat'

const props = withDefaults(defineProps<{
  title: string
  value: string
  sub?: string
  /** 环比变化百分比，如 12.3 或 -4.5；传 undefined 则不显示趋势胶囊 */
  trend?: number
  /** 趋势是否“越大越好”。例如请求量越高越好=true，错误成本越低越好=false */
  trendPositiveIsGood?: boolean
  /** 数值颜色语义，用于如成功率过低时标红 */
  tone?: Tone
}>(), {
  sub: '',
  trend: undefined,
  trendPositiveIsGood: true,
  tone: 'default'
})

const toneClass = computed(() => `tone-${props.tone}`)

const trendDirection = computed<TrendDirection>(() => {
  if (props.trend === undefined || props.trend === null) return 'flat'
  if (Math.abs(props.trend) < 0.05) return 'flat'
  return props.trend > 0 ? 'up' : 'down'
})

/** 胶囊颜色语义：涨跌方向 + “涨是好是坏”共同决定颜色，而不是单纯涨绿跌红 */
const pillTone = computed(() => {
  if (trendDirection.value === 'flat') return 'neutral'
  const isRise = trendDirection.value === 'up'
  const isGood = props.trendPositiveIsGood ? isRise : !isRise
  return isGood ? 'good' : 'bad'
})

const trendLabel = computed(() => {
  if (props.trend === undefined || props.trend === null) return ''
  const sign = props.trend > 0 ? '+' : ''
  return `${sign}${formatPercent(props.trend, 1)}`
})
</script>

<style scoped>
.stat-card {
  border-radius: var(--sui-radius-card);
}
.title {
  color: var(--sui-text-muted, #999);
  font-size: 13px;
  margin-bottom: 10px;
}
.value-row {
  display: flex;
  align-items: baseline;
}
.value {
  font-size: 28px;
  font-weight: 650;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
  color: var(--sui-text-primary);
}
.value.tone-success { color: #2e9e4e; }
.value.tone-warning { color: #d88a0a; }
.value.tone-danger { color: #e5484d; }
.meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
  flex-wrap: wrap;
}
.pill {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1.6;
}
.pill.good { color: #2e9e4e; background: rgba(46, 158, 78, 0.12); }
.pill.bad { color: #e5484d; background: rgba(229, 72, 77, 0.12); }
.pill.neutral { color: var(--sui-text-muted); background: rgba(128, 128, 128, 0.12); }
.sub {
  color: var(--sui-text-muted);
  font-size: 12.5px;
}
</style>
