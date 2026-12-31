import request from '../utils/request'
import type { ApiResponse } from '../utils/request'
import type { LoginRequest, LoginResponse, UserInfo, Menu } from '../types/user'
import { getTabStorageKey } from '../utils/menu'
import { useTabs } from '@/composables/utils/useTabs'
import router from '@/router'

export interface CaptchaResponse {
  captchaId: string
  captchaImg: string
}

export const login = (data: LoginRequest): Promise<ApiResponse<LoginResponse>> => {
  //return request.post<any, ApiResponse<LoginResponse>>('/auth', data)
  return request.post('/auth', data, {
    baseURL: import.meta.env.VITE_AUTH_BASE_URL
  })
}
export const getCaptcha : () => Promise<ApiResponse<CaptchaResponse>> = () => {
  return request.get('/auth/captcha', {
    baseURL: import.meta.env.VITE_AUTH_BASE_URL
  })
}
// 修改密码
export const changePassword = (data: { old_password: string,new_password: string}) => {
  return request.post('/auth/change-password', data)
}

const { closeAll } = useTabs()
export const logout = () => {
  const tabKey = getTabStorageKey()
  closeAll()
  localStorage.removeItem(tabKey)  //tab缓存 

  localStorage.removeItem('token')
  localStorage.removeItem('userInfo')
  localStorage.removeItem('menus')
  localStorage.removeItem('permissions')
  localStorage.removeItem('mustChangePassword')

  router.push('/account')
}

export const getToken = (): string | null => {
  return localStorage.getItem('token')
}

export const getMustChangePassword = (): boolean => {
  return localStorage.getItem('mustChangePassword') === 'true'
}

export const setMustChangePassword = (required: boolean) => {
  if (required) {
    localStorage.setItem('mustChangePassword', 'true')
  } else {
    localStorage.removeItem('mustChangePassword')
  }
}

export const getUserInfo = (): UserInfo | null => {
  const info = localStorage.getItem('userInfo')
  return info ? JSON.parse(info) : null
}


// 新增：menus 存取
export const setMenus = (menus: Menu[]) => {
  localStorage.setItem('menus', JSON.stringify(menus))
}

export const getMenus = (): Menu[] => {
  const menus = localStorage.getItem('menus')
  return menus ? JSON.parse(menus) : []
}

// 新增：permissions 存取
export const setPermissions = (permissions: string[]) => {
  localStorage.setItem('permissions', JSON.stringify(permissions))
}

export const getPermissions = (): string[] => {
  const permissions = localStorage.getItem('permissions')
  return permissions ? JSON.parse(permissions) : []
}

export const hasPermission = (code: string): boolean => {
  return getPermissions().includes(code)
}
