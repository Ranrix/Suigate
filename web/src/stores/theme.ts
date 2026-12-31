// stores/theme.ts
import { defineStore } from 'pinia'
import { ref, watch } from 'vue'

export const useThemeStore = defineStore('theme', () => {
  const isDark = ref<boolean>(
    localStorage.getItem('sui-admin-theme') === 'dark'
  )

  function toggleDark() {
    isDark.value = !isDark.value
  }

  function applyTheme(dark: boolean) {
    const html = document.documentElement
    if (dark) {
      html.classList.add('dark')
    } else {
      html.classList.remove('dark')
    }
    localStorage.setItem('sui-admin-theme', dark ? 'dark' : 'light')
  }

  // 初始化时立即应用一次(避免刷新闪烁)
  applyTheme(isDark.value)

  watch(isDark, (val) => applyTheme(val))

  return { isDark, toggleDark }
})