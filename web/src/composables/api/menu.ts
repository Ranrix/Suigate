import request from '../utils/request'
import type { MenuInfo, MenuItem, MenuForm } from '../types/menu'

/**
 * 获取菜单列表
 * GET /menus/list
 */
export function getMenuList() {
  return request.get<MenuInfo[]>('/menus/list')
}

export function getAllMenus() {
  return request.get<MenuInfo[]>('/menus/alllist')
}



export function getMenuTree() {
  return request.get<MenuItem[]>('/menus/tree')
}

export function createMenu(data: MenuForm) {
  return request.post('/menus/add', data)
}

export function updateMenu(id: number, data: MenuForm) {
  return request.put(`/menus/${id}`, data)
}

export function deleteMenu(id: number) {
  return request.delete(`/menus/${id}`)
}

export function updateMenuStatus(id: number, status: number) {
  return request.patch(`/menus/${id}/status`, { status })
}