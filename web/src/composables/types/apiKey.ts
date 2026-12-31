//src/types/apiKey.ts
export type ApiKeyStatus = 'active' | 'revoked'

// 列表展示项（后端已联表租户名、派生不出status，前端根据 revokedAt 自行判断）
export interface ApiKeyListItem {
  keyHash: string
  tenantId: string
  tenantName: string
  label: string
  revokedAt: string | null
  createdAt: string
}

export interface ApiKeyListParams {
  page: number
  pageSize: number
  tenantId?: string
  label?: string
  status?: ApiKeyStatus | ''
  sortBy?: string
  sortDesc?: boolean
}

export interface ApiKeyListData {
  list: ApiKeyListItem[]
  total: number
}

export interface AddApiKeyParams {
  tenantId: string
  label?: string
}

// 创建响应：plainKey仅此一次返回
export interface ApiKeyCreateResult {
  plainKey: string
  record: {
    keyHash: string
    tenantId: string
    label: string
    createdAt: string
  }
}

export interface ApiResponse<T = unknown> {
  code: number
  msg: string
  data: T
}