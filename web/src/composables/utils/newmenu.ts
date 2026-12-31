// src/utils/newmenu.ts
import type { RouteRecordRaw } from 'vue-router'
import type { Menu } from '../types/user.ts'

const modules = import.meta.glob('@/views/**/*.vue')

export function generateRoutes(menus: Menu[]): RouteRecordRaw[] {
  const routes: RouteRecordRaw[] = []
  for (const menu of menus) {
    if (menu.children?.length) {
      routes.push(...generateRoutes(menu.children))
      continue
    }
    if (menu.component) {
      const filePath = `/src/views/${menu.component}.vue`
      routes.push({
        path: menu.path,
        name: menu.title,
        component: modules[filePath] ?? (() => import('../../components/layout/EmptyLayout.vue')),
        meta: { title: menu.title, icon: menu.icon, dynamic: true },
      })
    }
  }
  return routes
}