import { useAuthStore } from '@/stores/auth'

export function usePermission() {
  const auth = useAuthStore()

  // 有其中一个权限
  const hasPermission = (code: string): boolean => {
    //return auth.permissions.includes(code)
    return (auth.permissions ?? []).includes(code)
  }

  // 有任意一个
  const hasAnyPermission = (codes: string[]): boolean => {
    return codes.some((c) => auth.permissions.includes(c))
  }

  // 同时拥有所有
  const hasAllPermissions = (codes: string[]): boolean => {
    return codes.every((c) => auth.permissions.includes(c))
  }

  return { hasPermission, hasAnyPermission, hasAllPermissions }
}