export interface ModelMapping {
  id: string
  modelId: string
  providerId: string
  providerName: string
  providerModelId: string
  enabled: boolean
  priority: number
  weight: number
  createdAt: string
  updatedAt: string
}
export interface AIModel {
  id: string
  modelId: string
  displayName: string
  description: string
  enabled: boolean
  createdAt: string
  updatedAt: string
  mappings: ModelMapping[]
}
export interface ModelPayload { modelId: string; displayName: string; description: string; enabled: boolean }
export interface ModelMappingPayload { providerId: string; providerModelId: string; enabled: boolean; priority: number; weight: number }
