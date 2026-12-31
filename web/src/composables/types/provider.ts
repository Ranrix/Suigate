export interface Provider {
  id: string
  name: string
  protocol: 'openai-compatible' | 'ollama'
  endpoint: string
  enabled: boolean
  credentialConfigured: boolean
  createdAt: string
  updatedAt: string
}

export interface ProviderPayload {
  name: string
  protocol: Provider['protocol']
  endpoint: string
  enabled: boolean
  credential?: string
}

export interface ProviderTestResult {
  ok: boolean
  latencyMs: number
  discoveredModels: string[]
}

export interface ProviderResponse<T> {
  code: number
  msg: string
  data: T
}
