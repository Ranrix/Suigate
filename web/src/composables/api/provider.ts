import request from '../utils/request'
import type { Provider, ProviderPayload, ProviderResponse, ProviderTestResult } from '@/composables/types/provider'

export function getProviders(): Promise<ProviderResponse<{ list: Provider[] }>> {
  return request({ url: '/providers', method: 'get' })
}

export function createProvider(data: ProviderPayload): Promise<ProviderResponse<Provider>> {
  return request({ url: '/providers', method: 'post', data })
}

export function updateProvider(id: string, data: Partial<ProviderPayload>): Promise<ProviderResponse<Provider>> {
  return request({ url: `/providers/${id}`, method: 'put', data })
}

export function deleteProvider(id: string): Promise<ProviderResponse<null>> {
  return request({ url: `/providers/${id}`, method: 'delete' })
}

export function testProvider(id: string): Promise<ProviderResponse<ProviderTestResult>> {
  return request({ url: `/providers/${id}/test`, method: 'post' })
}
