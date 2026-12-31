import request from '../utils/request'
import type { RoleInfo,RoleListData, RoleForm  } from '../types/role'


/**
 * 获取用户列表
 * GET /user/list
 */
export function getRoleList() {
  return request.get<RoleListData>('/roles/list')
}

/**
 * 新增角色
 * POST /roles/add
 */
export function addRole(form: RoleForm) {
  return request.post<RoleInfo>('/roles/add', form)
}

/**
 * 编辑角色
 * PUT /roles/:id
 */
export function updateRole(id: number, form: Partial<RoleForm>) {
  return request.put<RoleInfo>(`/roles/${id}`, form)
}

/**
 * 删除角色
 * DELETE /roles/:id
 */
export function deleteRole(id: number) {
  return request.delete(`/roles/${id}`)
}

/**
 * 角色分配用户
 * POST /roles/:id/assign
 */
export function assignRole(id: number, userIds: number[]) {
  return request.post(`/roles/${id}/assign`, { userIds })
}

// 保存角色菜单权限
export function saveRoleMenus(roleid:number,menuIds:number[]){
  return request.post(`/roles/${roleid}/menu`, { menuIds })
}


// 获取角色菜单权限
export function getRoleMenuIds(roleId: number) {
    return request.get<number[]>(`/roles/${roleId}/menus`)
}