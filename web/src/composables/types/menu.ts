// src/types/menu.ts

export interface MenuInfo {
  id: number
  parentId: number | null
  title: string
  path: string
  component: string
  icon: string
  permission: string // 权限标识
  type: number // 0: 目录, 1: 菜单, 2: 按钮
  sort: number
  status: number
  createdAt?: string
  updatedAt?: string
}


export interface MenuItem {
  id: number
  parent_id: number| null
  title: string
  path: string
  component: string
  icon: string
  permission: string
  type: number // 1目录 2菜单 3按钮
  status: number // 1显示 0隐藏
  sort: number
  created_at: string
  updated_at: string
  children?: MenuItem[]
}

export interface MenuForm {
  id?: number
  parent_id: number
  title: string
  path: string
  component: string
  icon: string
  permission: string
  type: number
  status: number
  sort: number
}
