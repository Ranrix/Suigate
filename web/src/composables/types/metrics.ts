// 这里的字段和字段名要跟 internal/handler/admin/types.go 里的
// MetricsSummary / Alert 保持一致,后端改了字段记得同步改这里。
// 不要在前端自己再造一套"人话化"逻辑 —— 转换应该只在网关那一层做一次。

export interface Alert {
  severity: 'warning' | 'critical'
  message: string
  time: string // ISO 时间字符串,后端 time.Time 序列化后的样子
}

export interface MetricsSummary {
  overall_health: 'healthy' | 'warning' | 'critical'
  requests_per_sec: number
  latency_status: '正常' | '偏慢' | '异常'
  error_rate_pct: number
  gpu_mem_usage_pct: number
  active_models: number
  alerts: Alert[]
}

// GET /admin/models 的响应类型
export interface ModelInfo {
  name: string
  backend: 'bf16' | 'awq'
  endpoint: string
  status: 'online' | 'offline' | 'error'
  gpu_mem_used_gb: number
  qps: number
}