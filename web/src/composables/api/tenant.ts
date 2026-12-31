import request from '../utils/request'
import type {
  ApiResponse,
  Tenant,
  TenantListParams,
  TenantListData,
  AddTenantParams,
  UpdateTenantParams
} from '@/composables/types/tenant'

// 租户列表（分页 + 筛选 + 排序）
export function getTenantList(params: TenantListParams): Promise<ApiResponse<TenantListData>> {
  return request({
    url: '/tenant/list',
    method: 'get',
    params
  })
}

// 租户详情
export function getTenantDetail(id: string): Promise<ApiResponse<Tenant>> {
  return request({
    url: `/tenant/detail/${id}`,
    method: 'get'
  })
}

// 新增租户
export function addTenant(data: AddTenantParams): Promise<ApiResponse<null>> {
  return request({
    url: '/tenant/add',
    method: 'post',
    data
  })
}

// 更新租户（局部字段）
export function updateTenant(id: string, data: UpdateTenantParams): Promise<ApiResponse<null>> {
  return request({
    url: `/tenant/${id}`,
    method: 'put',
    data
  })
}

// 挂起租户
export function suspendTenant(id: string): Promise<ApiResponse<null>> {
  return request({
    url: `/tenant/${id}/suspend`,
    method: 'put'
  })
}

// 启用租户
export function activateTenant(id: string): Promise<ApiResponse<null>> {
  return request({
    url: `/tenant/${id}/activate`,
    method: 'put'
  })
}

// 删除租户
export function deleteTenant(id: string): Promise<ApiResponse<null>> {
  return request({
    url: `/tenant/${id}`,
    method: 'delete'
  })
}