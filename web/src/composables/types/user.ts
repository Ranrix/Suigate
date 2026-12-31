// src/types/user.ts
export interface LoginRequest {
  username: string
  password: string
  captchaId: string
  captchaCode: string
}

export interface LoginResponse {
  token: string
  id: number
  name: string
  avatar: string
  nickname: string
  menus: Menu[]
  permissions: string[]
  rolecode:string
  must_change_password: boolean
}

export interface ResetPasswordResult {
  temporary_password: string
}
export interface UserRole {
  id: number
  name: string 
}
export interface UserInfo {
  id: number
  username: string
  password: string
  avatar: string
  nickname: string
  email: string
  mobile: string
  status: number
  createdAt?: string
  updatedAt?: string

  // 新增
  role_ids?: number[]
  roles?: UserRole[]
}

//登录用
export interface Menu {
  id: number
  parentId: number
  title: string
  path: string
  component: string
  icon: string
  sort: number
  children?: Menu[]
}

export interface ViewUserInfo {
  id: number
  name: string
  nickname: string
  avatar: string
  rolecode:string
}
