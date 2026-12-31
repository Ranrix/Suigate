<template>
  <div class="line-chart-wrap" :style="{ height: typeof height === 'number' ? `${height}px` : height }">
    <v-chart
      v-if="hasData"
      class="chart"
      :option="option"
      :autoresize="true"
    />
    <div v-else class="empty">
      {{ resolvedEmptyText }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatNumber } from '@/composables/utils/format'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { LineChart as EChartsLine } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  LegendComponent
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import { useThemeStore } from '@/stores/theme'

use([EChartsLine, GridComponent, TooltipComponent, LegendComponent, CanvasRenderer])

export interface LineChartSeries {
  name: string
  data: number[]
  color?: string
  /** 是否显示面积渐变填充，默认 true */
  area?: boolean
}

const props = withDefaults(defineProps<{
  xData: string[]
  series: LineChartSeries[]
  height?: number | string
  emptyText?: string
  /** 是否显示图例（多条线时建议开启） */
  showLegend?: boolean
  /** 单位后缀，拼在 tooltip 数值后面，比如 '次请求'、'%'、'ms' */
  unitLabel?: string
}>(), {
  height: 220,
  emptyText: '',
  showLegend: false,
  unitLabel: ''
})

const { t } = useI18n({ useScope: 'global' })
const themeStore = useThemeStore()
const resolvedEmptyText = computed(() => props.emptyText || t('empty.data'))
const resolvedUnitLabel = computed(() => props.unitLabel || t('units.requests'))
const isDark = computed(() => themeStore.isDark)

// 主色沿用参考设计的靛蓝色系
const palette = [
  '#6d5ef5',
  '#2e9e4e',
  '#d88a0a',
  '#e5484d',
  '#909399'
]
const fallbackColor = '#6d5ef5'

const hasData = computed(() =>
  props.xData?.length > 0 && props.series?.some(s => s.data?.length)
)

function escapeHtml(value: unknown): string {
  return String(value ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

// ECharts 在 canvas 上无法解析 CSS 变量，颜色必须是 hex
function withAlpha(hex: string, alphaHex: string): string {
  return hex + alphaHex
}

// 暗黑模式下用于坐标轴线、分割线、文字、tooltip 的配色
const theme = computed(() => isDark.value
  ? {
      axisLine: 'rgba(255,255,255,.18)',
      splitLine: 'rgba(255,255,255,.08)',
      axisLabel: 'rgba(255,255,255,.55)',
      tooltipBg: 'rgba(24,25,31,.96)',
      tooltipBorder: 'rgba(255,255,255,.1)',
      tooltipText: '#f2f3f5',
      tooltipSubText: 'rgba(255,255,255,.6)',
      legendText: 'rgba(255,255,255,.75)'
    }
  : {
      axisLine: 'rgba(0,0,0,.2)',
      splitLine: 'rgba(0,0,0,.07)',
      axisLabel: 'rgba(0,0,0,.5)',
      tooltipBg: 'rgba(28,28,32,.96)',
      tooltipBorder: 'rgba(255,255,255,.08)',
      tooltipText: '#ffffff',
      tooltipSubText: 'rgba(255,255,255,.7)',
      legendText: 'rgba(0,0,0,.65)'
    })

const option = computed(() => ({
  color: palette,
  grid: {
    left: 8,
    right: 12,
    top: props.showLegend ? 36 : 16,
    bottom: 28,
    containLabel: true
  },
  legend: props.showLegend
    ? { top: 0, left: 0, itemWidth: 14, itemHeight: 8, textStyle: { fontSize: 12, color: theme.value.legendText } }
    : undefined,
  tooltip: {
    trigger: 'axis',
    axisPointer: {
      type: 'line',
      lineStyle: { color: palette[0], type: 'dashed' }
    },
    confine: true,
    backgroundColor: theme.value.tooltipBg,
    borderColor: theme.value.tooltipBorder,
    borderWidth: 1,
    padding: [10, 14],
    textStyle: { color: theme.value.tooltipText, fontSize: 13, fontWeight: 600 },
    formatter: (params: any) => {
      const rows = (Array.isArray(params) ? params : [params]).filter(Boolean)
      if (!rows.length) return ''
      const title = escapeHtml(rows[0].axisValueLabel ?? rows[0].axisValue ?? '')
      const lines = rows.map((row: any) => {
        const marker = row.marker ?? ''
        const value = formatNumber(Array.isArray(row.value) ? row.value[1] : row.value)
        const unit = resolvedUnitLabel.value ? ` ${escapeHtml(resolvedUnitLabel.value)}` : ''
        return `${marker}${escapeHtml(row.seriesName)} <strong>${value}${unit}</strong>`
      }).join('<br/>')
      return `${title}<br/>${lines}`
    },
    extraCssText: 'border-radius:10px; box-shadow:0 8px 24px rgba(0,0,0,.18);'
  },
  xAxis: {
    type: 'category',
    boundaryGap: false,
    data: props.xData,
    axisLine: { lineStyle: { color: theme.value.axisLine } },
    axisLabel: { color: theme.value.axisLabel, fontSize: 11 },
    axisTick: { show: false }
  },
  yAxis: {
    type: 'value',
    splitLine: { lineStyle: { color: theme.value.splitLine } },
    axisLabel: { color: theme.value.axisLabel, fontSize: 11 }
  },
  series: props.series.map((s, i) => {
    const color: string = s.color ?? palette[i % palette.length] ?? fallbackColor
    return {
      name: s.name,
      type: 'line',
      smooth: true,
      symbol: 'circle',
      symbolSize: 7,
      showSymbol: false,
      data: s.data,
      lineStyle: { width: 2.5, color },
      itemStyle: { color, borderColor: '#fff', borderWidth: 2 },
      emphasis: {
        itemStyle: { color, borderColor: '#fff', borderWidth: 2 }
      },
      areaStyle: s.area === false
        ? undefined
        : {
            color: {
              type: 'linear',
              x: 0, y: 0, x2: 0, y2: 1,
              colorStops: [
                { offset: 0, color: withAlpha(color, '3d') },
                { offset: 1, color: withAlpha(color, '00') }
              ]
            }
          }
    }
  })
}))
</script>

<style scoped>
.line-chart-wrap {
  width: 100%;
}
.chart {
  width: 100%;
  height: 100%;
}
.empty {
  height: 100%;
  display: grid;
  place-items: center;
  color: var(--sui-text-muted);
  font-size: 13px;
}
</style>
