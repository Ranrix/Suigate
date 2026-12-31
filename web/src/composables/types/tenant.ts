// src/types/tenant.ts
// 租户状态
export type TenantStatus = 'active' | 'suspended'

// 租户实体（对应后端 SuiTenant）
export interface Tenant {
  id: string
  name: string
  rps: number
  burst: number
  dailyCap: number
  status: TenantStatus
  createdAt: string
  updatedAt: string
}

// 列表查询参数
export interface TenantListParams {
  page: number
  pageSize: number
  name?: string
  status?: TenantStatus | ''
  sortBy?: string
  sortDesc?: boolean
}

// 列表响应数据
export interface TenantListData {
  list: Tenant[]
  total: number
}

// 新增租户请求
export interface AddTenantParams {
  id: string
  name: string
  rps: number
  burst: number
  dailyCap: number
}

// 更新租户请求（全部可选，后端按传入字段更新）
export interface UpdateTenantParams {
  name?: string
  rps?: number
  burst?: number
  dailyCap?: number
}

// 统一响应结构（与项目 axios 拦截器配合，拦截器已解出 res.data）
export interface ApiResponse<T = unknown> {
  code: number
  msg: string
  data: T
}