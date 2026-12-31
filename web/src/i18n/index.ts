import { createI18n, useI18n } from 'vue-i18n'
import zhCN from './locales/zh-CN'
import enUS from './locales/en-US'

export const SUPPORTED_LOCALES = ['zh-CN', 'en-US'] as const
export type AppLocale = (typeof SUPPORTED_LOCALES)[number]

export const LOCALE_STORAGE_KEY = 'sui-admin-locale'
const DEFAULT_LOCALE: AppLocale = 'zh-CN'

function isAppLocale(value: unknown): value is AppLocale {
  return value === 'zh-CN' || value === 'en-US'
}

function readStoredLocale(): AppLocale | null {
  if (typeof window === 'undefined') return null
  try {
    const stored = window.localStorage.getItem(LOCALE_STORAGE_KEY)
    return isAppLocale(stored) ? stored : null
  } catch {
    return null
  }
}

export function detectBrowserLocale(): AppLocale {
  if (typeof navigator === 'undefined') return DEFAULT_LOCALE
  const browserLocale = navigator.language || navigator.languages?.[0] || ''
  return /^en(?:-|$)/i.test(browserLocale) ? 'en-US' : DEFAULT_LOCALE
}

export function resolveStoredLocale(): AppLocale {
  return readStoredLocale() ?? detectBrowserLocale()
}

function persistLocale(locale: AppLocale) {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, locale)
  } catch {
    // Storage may be unavailable in privacy modes; the in-memory selection still works.
  }
}

function applyDocumentLocale(locale: AppLocale) {
  if (typeof document !== 'undefined') {
    document.documentElement.lang = locale
  }
}

const storedLocale = readStoredLocale()
const initialLocale = storedLocale ?? detectBrowserLocale()
if (!storedLocale) persistLocale(initialLocale)

export const i18n = createI18n({
  legacy: false,
  locale: initialLocale,
  fallbackLocale: DEFAULT_LOCALE,
  messages: {
    'zh-CN': zhCN,
    'en-US': enUS,
  },
  missingWarn: import.meta.env.DEV,
  fallbackWarn: import.meta.env.DEV,
})

applyDocumentLocale(initialLocale)

export function setLocale(locale: AppLocale) {
  if (!isAppLocale(locale)) return
  i18n.global.locale.value = locale
  applyDocumentLocale(locale)
  persistLocale(locale)
}

export function useAppLocale() {
  const { locale, t } = useI18n({ useScope: 'global' })
  return {
    locale,
    t,
    setLocale,
  }
}

export default i18n
