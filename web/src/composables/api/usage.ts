import request from '@/composables/utils/request'
import type { UsageQuery, UsageReport } from '@/composables/types/usage'
import type { ApiResponse } from '@/composables/utils/request'

export function getUsageReport(params: UsageQuery): Promise<ApiResponse<UsageReport>> {
  return request({ url: '/usage/report', method: 'get', params })
}
