// src/stores/auth.ts
import { defineStore } from 'pinia'
import { getMenus, getMustChangePassword, getPermissions, getToken, setMustChangePassword } from '../composables/api/auth'  // 直接用你现有的函数
import { generateRoutes } from '../composables/utils/newmenu'
import router from '@/router'
import type { ViewUserInfo } from '@/composables/types/user'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: getToken() || '',
    menus: getMenus(),         // 从 localStorage 初始化，刷新不丢
    permissions: getPermissions(),
    routesLoaded: false,
    mustChangePassword: getMustChangePassword(),
    userInfo: JSON.parse(localStorage.getItem('userInfo') || 'null') as ViewUserInfo | null,
  }),

  getters: {
    hasPermission: (state) => (code: string) =>
      state.permissions.includes(code),
    hasAnyPermission: (state) => (codes: string[]) =>
      codes.some((c) => state.permissions.includes(c)),
  },

  actions: {
    // 登录成功后调用，同步状态
    setLoginData(token: string, menus: any[], permissions: string[], userInfo: ViewUserInfo | null, mustChangePassword: boolean) {
      this.token = token
      this.menus = menus
      this.permissions = permissions
      this.userInfo = userInfo
      this.mustChangePassword = mustChangePassword
      setMustChangePassword(mustChangePassword)
      this.loadDynamicRoutes()
    },

     loadDynamicRoutes() {
      if (this.routesLoaded) return
      const routes = generateRoutes(this.menus)
      routes.forEach((r) => router.addRoute('BaseLayout', r))
      this.routesLoaded = true
    },

    logout() {
      this.token = ''
      this.menus = []
      this.permissions = []
      this.userInfo = null
      this.routesLoaded = false
      this.mustChangePassword = false
      setMustChangePassword(false)
    },

    clearPasswordChangeRequired() {
      this.mustChangePassword = false
      setMustChangePassword(false)
    },
  },
})
