import request from '../utils/request'
import type {
  ApiResponse,
  ApiKeyListParams,
  ApiKeyListData,
  AddApiKeyParams,
  ApiKeyCreateResult
} from '@/composables/types/apiKey'

export function getApiKeyList(params: ApiKeyListParams): Promise<ApiResponse<ApiKeyListData>> {
  return request({ url: '/api-keys/list', method: 'get', params })
}

export function addApiKey(data: AddApiKeyParams): Promise<ApiResponse<ApiKeyCreateResult>> {
  return request({ url: '/api-keys/add', method: 'post', data })
}

export function revokeApiKey(keyHash: string): Promise<ApiResponse<null>> {
  return request({ url: `/api-keys/${keyHash}/revoke`, method: 'put' })
}

export function deleteApiKey(keyHash: string): Promise<ApiResponse<null>> {
  return request({ url: `/api-keys/${keyHash}`, method: 'delete' })
}