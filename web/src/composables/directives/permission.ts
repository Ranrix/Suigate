import type { App, DirectiveBinding } from 'vue'
import { useAuthStore } from '@/stores/auth'

export const vPermission = {
  mounted(el: HTMLElement, binding: DirectiveBinding<string | string[]>) {
    applyPermission(el, binding.value)
  },
  updated(el: HTMLElement, binding: DirectiveBinding<string | string[]>) {
    applyPermission(el, binding.value)
  }
}

function applyPermission(el: HTMLElement, value: string | string[]) {
    const auth = useAuthStore()
    const permissions = auth.permissions ?? []  
    const codes = Array.isArray(value) ? value : [value]
    const hasAuth = codes.some((code) => permissions.includes(code))
    if (!hasAuth) {
      el.remove()
    }
}

export function setupPermissionDirective(app: App) {
  app.directive('permission', vPermission)
}
