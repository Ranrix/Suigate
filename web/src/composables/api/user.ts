import request from '../utils/request'
import type { ResetPasswordResult, UserInfo } from '../types/user'


/** 用户列表单条数据 */
// export interface User {
//   id: number
//   username: string
//   email: string
//   role: string
//   status: '正常' | '禁用'
//   created_at: string
// }

/** GetUserList 接口返回的 data 字段 */
export interface UserListData {
  list: UserInfo[]
  total: number
}

/** 新增 / 编辑用户时提交的字段 */
export interface UserForm {
  username: string
  nickname: string
  mobile: string
  email: string
  //role: string
  //avatar:string
  status: number
  password?: string
  role_ids?:number[]
}

// ─── 用户列表 ────────────────────────────────────────────────

/**
 * 获取用户列表
 * GET /user/list
 */
export function getUserList() {
  return request.get<UserListData>('/users/list')
}

// ─── 新增 / 编辑 / 删除 ──────────────────────────────────────

/**
 * 新增用户
 * POST /user/add
 */
export function addUser(form: UserForm) {
  return request.post<UserInfo>('/users/add', form)
}

/**
 * 编辑用户
 * PUT /user/:id
 */
export function updateUser(id: number, form: Partial<UserForm>) {
  return request.put<UserInfo>(`/users/${id}`, form)
}

/**
 * 删除用户
 * DELETE /user/:id
 */
export function deleteUser(id: number) {
  return request.delete<null>(`/users/${id}`)
}

/**
 * 重置用户密码
 * PUT /user/:id
 */
export function updateUserResetpwd(id: number) {
  return request.put<ResetPasswordResult>(`/users/${id}/resetpwd`)
}


interface DictResponse {
  code: number
  msg: string
  data: Record<string, string>
}

/** 获取用户字典（id -> username）  
 * GET /users/dict
 * 这个接口可以让前端快速获取用户 ID 和用户名的映射，避免在订单列表等场景中频繁请求用户详情接口。
 */
export function getUserDict(): Promise<DictResponse> {
  return request.get('/users/dict')
}


export interface UserSearchItem {
  user_id: number
  username: string
}

export interface UserSearchNickItem {
  user_id: number
  nickname: string
}

export async function searchUserList(keyword: string): Promise<UserSearchItem[]> {
  const res = await getUserList()
  const list = res.data?.list ?? []
  return list
    .filter(u => u.username.includes(keyword))
    .map(u => ({
      user_id: u.id,
      username: u.username,
    }))
}

export async function searchUserNickList(keyword: string): Promise<UserSearchNickItem[]> {
  const res = await getUserList()
  const list = res.data?.list ?? []
  return list
    .filter(u => u.nickname.includes(keyword))
    .map(u => ({
      user_id: u.id,
      nickname: u.nickname,
    }))
}

// 验证用户名
export function checkUsername(username: string) {
    return request.get<{ available: boolean }>('/users/check-username', { params: { username } })
}

// 编辑头像
export function updateAvatar(id: number, avatar: string) {
  return request.put<UserInfo>(`/users/avatar`, { id, avatar })
}
