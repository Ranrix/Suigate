import { createServer } from 'vite'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'

const storage = new Map()
const navigatorMock = { language: 'en-US', languages: ['en-US'] }
Object.defineProperty(globalThis, 'navigator', { value: navigatorMock, configurable: true })
globalThis.window = {
  localStorage: {
    getItem: key => storage.has(key) ? storage.get(key) : null,
    setItem: (key, value) => storage.set(key, String(value)),
    removeItem: key => storage.delete(key),
  },
}

const server = await createServer({
  server: { middlewareMode: true },
  appType: 'custom',
  logLevel: 'silent',
})

function flatten(value, prefix = '') {
  return Object.entries(value).flatMap(([key, child]) => {
    const path = prefix ? `${prefix}.${key}` : key
    return child && typeof child === 'object' && !Array.isArray(child)
      ? flatten(child, path)
      : [path]
  })
}

function listSourceFiles(dir) {
  const files = []
  for (const name of readdirSync(dir)) {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) files.push(...listSourceFiles(path))
    else if (/\.(vue|ts)$/.test(name)) files.push(path)
  }
  return files
}

try {
  const zh = (await server.ssrLoadModule('/src/i18n/locales/zh-CN/index.ts')).default
  const en = (await server.ssrLoadModule('/src/i18n/locales/en-US/index.ts')).default
  const zhKeys = new Set(flatten(zh))
  const enKeys = new Set(flatten(en))
  const hasMustachePlaceholder = value => Object.values(value).some(child => child && typeof child === 'object' ? hasMustachePlaceholder(child) : typeof child === 'string' && /\{\{|\}\}/.test(child))
  if (hasMustachePlaceholder(zh) || hasMustachePlaceholder(en)) {
    throw new Error('Locale messages must use vue-i18n single-brace placeholders')
  }
  const missingEn = [...zhKeys].filter(key => !enKeys.has(key))
  const missingZh = [...enKeys].filter(key => !zhKeys.has(key))
  if (missingEn.length || missingZh.length) {
    throw new Error(`Locale key mismatch: missingEn=${missingEn.join(',')} missingZh=${missingZh.join(',')}`)
  }

  const usedKeys = new Set()
  for (const file of listSourceFiles('src')) {
    const source = readFileSync(file, 'utf8')
    for (const match of source.matchAll(/\bt\(\s*['"]([^'"]+)['"]/g)) {
      usedKeys.add(match[1])
    }
  }
  const menuI18nSource = readFileSync('src/composables/utils/menuI18n.ts', 'utf8')
  const dynamicKeys = [...menuI18nSource.matchAll(/['"]((?:nav|menu\.permissionLabels)\.[A-Za-z0-9_.]+)['"]/g)].map(match => match[1])
  const missingUsed = [...new Set([...usedKeys, ...dynamicKeys])].filter(key => !zhKeys.has(key)).sort()
  if (missingUsed.length) {
    throw new Error(`Missing used translation keys: ${missingUsed.join(', ')}`)
  }

  const { default: i18n, setLocale, resolveStoredLocale, detectBrowserLocale, LOCALE_STORAGE_KEY } = await server.ssrLoadModule('/src/i18n/index.ts')
  globalThis.document = { documentElement: { lang: 'zh-CN' } }
  const placeholders = { appName: 'Suigate', count: 1, action: 'test', actionLower: 'test', name: 'test', field: 'test', model: 'test', time: 'test', provider: 'test', modelId: 'test', username: 'test', label: 'test', title: 'test', latency: 1, models: '', value: 1, input: '1', output: '1', metric: 'test', language: 'test', id: 1, role: 'test' }

  if (i18n.global.locale.value !== 'en-US') throw new Error('English browser language must select en-US on first visit')
  if (i18n.global.t('nav.dashboard') !== 'Dashboard') throw new Error('English message lookup failed')
  if (storage.get(LOCALE_STORAGE_KEY) !== 'en-US') throw new Error('Detected browser locale was not persisted on first visit')
  for (const key of enKeys) i18n.global.t(key, placeholders)

  setLocale('zh-CN')
  if (i18n.global.locale.value !== 'zh-CN') throw new Error('Locale did not switch to zh-CN')
  if (i18n.global.t('nav.dashboard') !== '仪表盘') throw new Error('Chinese message lookup failed')
  if (document.documentElement.lang !== 'zh-CN') throw new Error('Document lang did not update to zh-CN')
  if (storage.get(LOCALE_STORAGE_KEY) !== 'zh-CN') throw new Error('zh-CN selection was not persisted')
  if (resolveStoredLocale() !== 'zh-CN') throw new Error('Stored zh-CN locale was not restored')
  for (const key of zhKeys) i18n.global.t(key, placeholders)

  setLocale('en-US')
  if (i18n.global.locale.value !== 'en-US') throw new Error('Locale did not switch back to en-US')
  if (document.documentElement.lang !== 'en-US') throw new Error('Document lang did not update to en-US')
  if (storage.get(LOCALE_STORAGE_KEY) !== 'en-US') throw new Error('en-US selection was not persisted')
  if (resolveStoredLocale() !== 'en-US') throw new Error('Stored en-US locale was not restored')

  storage.delete(LOCALE_STORAGE_KEY)
  navigatorMock.language = 'zh-CN'
  navigatorMock.languages = ['zh-CN']
  if (detectBrowserLocale() !== 'zh-CN' || resolveStoredLocale() !== 'zh-CN') throw new Error('Chinese browser language must select zh-CN')
  navigatorMock.language = 'fr-FR'
  navigatorMock.languages = ['fr-FR']
  if (detectBrowserLocale() !== 'zh-CN') throw new Error('Unsupported browser language must fall back to zh-CN')
  navigatorMock.language = 'en-GB'
  navigatorMock.languages = ['en-GB']
  if (detectBrowserLocale() !== 'en-US') throw new Error('English browser language variant must select en-US')
  setLocale('zh-CN')

  const appSource = readFileSync('src/App.vue', 'utf8')
  if (!appSource.includes('el-config-provider') || !appSource.includes("en.mjs") || !appSource.includes("zh-cn.mjs")) {
    throw new Error('Element Plus locale is not synchronized through ElConfigProvider')
  }

  const { formatNumber, formatDateTime, formatCurrencyFromMicro } = await server.ssrLoadModule('/src/composables/utils/format.ts')
  setLocale('en-US')
  if (formatNumber(1234567.89) !== '1,234,567.89') throw new Error('English number formatting failed')
  if (formatCurrencyFromMicro(1_000_000, 2) !== '$1.00') throw new Error('English currency formatting failed')
  if (!formatDateTime(new Date(2026, 11, 30, 16, 54, 53)).includes('12/30/2026')) throw new Error('English date formatting failed')
  setLocale('zh-CN')
  if (!formatNumber(1234567.89).includes(',')) throw new Error('Chinese number formatting failed')
  if (!formatDateTime(new Date(2026, 11, 30, 16, 54, 53)).includes('2026/12/30')) throw new Error('Chinese date formatting failed')

  console.log(`i18n verification passed: ${zhKeys.size} keys per locale, ${usedKeys.size} static keys checked, browser language detection, persistence, live switching, locale formatting, and Element Plus locale sync verified.`)
} finally {
  await server.close()
}
