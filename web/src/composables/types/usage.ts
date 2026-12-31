export interface UsageSummary {
  requests: number
  billable_requests: number
  input_tokens: number
  output_tokens: number
  cost_micro: number
}

export interface UsageLogItem {
  request_id: string
  tenant_id: string
  tenant_name: string
  api_key_hash: string
  api_key_label: string
  model: string
  mapping_id: string
  provider_name: string
  request_path: string
  status: number
  error_message: string
  billable: boolean
  input_tokens: number
  output_tokens: number
  cost_micro: number
  latency_ms: number
  created_at: string
}

export interface UsageReport {
  summary: UsageSummary
  list: UsageLogItem[]
  total: number
}

export interface UsageQuery {
  page: number
  pageSize: number
  tenantId: string
  apiKeyHash: string
  model: string
  startDate: string
  endDate: string
  status: 'success' | 'client_error' | 'server_error' | ''
}
