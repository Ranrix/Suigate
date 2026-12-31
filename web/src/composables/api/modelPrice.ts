import request from '../utils/request'
import type { ApiResponse } from '../utils/request'
import type { ModelPrice, ModelPricePayload } from '@/composables/types/modelPrice'

export function getModelPrices(model?: string): Promise<ApiResponse<{ list: ModelPrice[] }>> {
  return request({ url: '/model-prices', method: 'get', params: model ? { model } : undefined })
}

export function createModelPrice(data: ModelPricePayload): Promise<ApiResponse<null>> {
  return request({ url: '/model-prices', method: 'post', data })
}

export function deleteFutureModelPrice(model: string, effectiveFrom: string): Promise<ApiResponse<null>> {
  return request({ url: '/model-prices', method: 'delete', params: { model, effective_from: effectiveFrom } })
}
