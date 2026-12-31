export interface OperationsDay {
  day: string
  requests: number
  input_tokens: number
  output_tokens: number
  cost_micro: number
  success_rate: number
}

export interface OperationsDashboard {
  requests: number
  input_tokens: number
  output_tokens: number
  cost_micro: number
  success_rate: number
  daily: OperationsDay[]
  providers: ProviderHealth[]
}

export interface ProviderHealth {
  provider_id: string
  provider_name: string
  status: 'healthy' | 'degraded' | 'unavailable' | 'unknown'
  requests_15m: number
  success_rate: number
  avg_latency_ms: number
  last_request: string | null
}
