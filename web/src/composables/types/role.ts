// src/types/role.ts

export interface RoleInfo {
  id: number
  name: string
  code: string
  description: string
  sort: number
  status: number
  createdAt?: string
  updatedAt?: string
}

/** 角色列表接口返回的 data 字段 */
export interface RoleListData {
  list: RoleInfo[]
  total: number
}

/** 新增 / 编辑角色时提交的字段 */
export interface RoleForm {
  name: string
  code: string
  description: string
  sort: number
  status: number
}

/** 角色分配用户时提交的字段 */
export interface RoleAssignForm {
  userIds: number[]
}

// types/menu.ts 定义类型
export interface Role {
  id: number
  name: string
  menuIds?: number[]
  permissions?: string[]
}