import request from '../utils/request'
import type { AIModel, ModelMapping, ModelMappingPayload, ModelPayload } from '@/composables/types/model'
import type { ProviderResponse } from '@/composables/types/provider'

export const getModels = (): Promise<ProviderResponse<{ list: AIModel[] }>> => request({ url: '/models', method: 'get' })
export const createModel = (data: ModelPayload): Promise<ProviderResponse<AIModel>> => request({ url: '/models', method: 'post', data })
export const updateModel = (id: string, data: Partial<ModelPayload>): Promise<ProviderResponse<AIModel>> => request({ url: `/models/${id}`, method: 'put', data })
export const deleteModel = (id: string): Promise<ProviderResponse<null>> => request({ url: `/models/${id}`, method: 'delete' })
export const createModelMapping = (id: string, data: ModelMappingPayload): Promise<ProviderResponse<ModelMapping>> => request({ url: `/models/${id}/mappings`, method: 'post', data })
export const updateModelMapping = (id: string, mappingId: string, data: Partial<ModelMappingPayload>): Promise<ProviderResponse<ModelMapping>> => request({ url: `/models/${id}/mappings/${mappingId}`, method: 'put', data })
export const deleteModelMapping = (id: string, mappingId: string): Promise<ProviderResponse<null>> => request({ url: `/models/${id}/mappings/${mappingId}`, method: 'delete' })
