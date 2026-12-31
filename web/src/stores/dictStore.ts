import { defineStore } from 'pinia'
import { i18n } from '@/i18n'

const TTL = 10 * 60 * 1000 // 30分钟缓存

export function createDictStore(id: string, fetcher: () => Promise<any>) {
  return defineStore(id, {
    state: () => ({
      dict: {} as Record<string, string>,
      loadedAt: 0,
    }),

    actions: {
      async load(force = false) {
        if (!force && this.loadedAt && Date.now() - this.loadedAt < TTL) return
        const res = await fetcher()
        this.dict = res.data ?? {}
        this.loadedAt = Date.now()
      },

      getName(id: string | number): string {
        return this.dict[String(id)] ?? i18n.global.t('status.unknown')
      },
    },
  })
}