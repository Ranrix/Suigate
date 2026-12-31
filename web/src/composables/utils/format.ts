import { i18n } from '@/i18n'

const currentLocale = () => String(i18n.global.locale.value || 'zh-CN')

function toDate(value: string | number | Date | null | undefined): Date | null {
  if (value === null || value === undefined || value === '') return null
  let date: Date
  if (value instanceof Date) {
    date = value
  } else if (typeof value === 'string') {
    const normalized = value.trim()
    const dateOnly = /^(\d{4})-(\d{2})-(\d{2})$/.exec(normalized)
    if (dateOnly) {
      date = new Date(Number(dateOnly[1]), Number(dateOnly[2]) - 1, Number(dateOnly[3]))
    } else {
      date = new Date(/^\d{4}-\d{2}-\d{2} /.test(normalized) ? normalized.replace(' ', 'T') : normalized)
    }
  } else {
    date = new Date(value)
  }
  return Number.isNaN(date.getTime()) ? null : date
}

function formatDateTimeParts(
  value: string | number | Date | null | undefined,
  options: Intl.DateTimeFormatOptions,
  fallback = '-'
): string {
  const date = toDate(value)
  if (!date) return fallback
  return new Intl.DateTimeFormat(currentLocale(), options).format(date)
}

export function formatDateTime(value: string | number | Date | null | undefined, fallback = '-'): string {
  return formatDateTimeParts(value, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hourCycle: 'h23',
  }, fallback)
}

export function formatDateTimeMinute(value: string | number | Date | null | undefined, fallback = '-'): string {
  return formatDateTimeParts(value, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }, fallback)
}

export function formatDate(value: string | number | Date | null | undefined, fallback = '-'): string {
  return formatDateTimeParts(value, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }, fallback)
}

export function formatTime(value: string | number | Date | null | undefined, fallback = '-'): string {
  return formatDateTimeParts(value, {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hourCycle: 'h23',
  }, fallback)
}

export function formatCompactDate(value: string | number | Date | null | undefined, fallback = '-'): string {
  return formatDateTimeParts(value, {
    month: 'short',
    day: 'numeric',
  }, fallback)
}

export function formatNumber(
  value: number | string | null | undefined,
  options?: Intl.NumberFormatOptions
): string {
  const numeric = Number(value ?? 0)
  return new Intl.NumberFormat(currentLocale(), options).format(Number.isFinite(numeric) ? numeric : 0)
}

export function formatInteger(value: number | string | null | undefined): string {
  return formatNumber(value, { maximumFractionDigits: 0 })
}

export function formatPercent(value: number | string | null | undefined, digits = 2): string {
  const numeric = Number(value ?? 0)
  return new Intl.NumberFormat(currentLocale(), {
    style: 'percent',
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format((Number.isFinite(numeric) ? numeric : 0) / 100)
}

export function formatCurrencyFromMicro(micro: number | null | undefined, digits = 2): string {
  const numeric = Number(micro ?? 0)
  return new Intl.NumberFormat(currentLocale(), {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format((Number.isFinite(numeric) ? numeric : 0) / 1_000_000)
}
