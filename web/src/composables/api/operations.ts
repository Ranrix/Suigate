import request from '@/composables/utils/request'
import type { ApiResponse } from '@/composables/utils/request'
import type { OperationsDashboard } from '@/composables/types/operations'

export function getOperationsDashboard(): Promise<ApiResponse<OperationsDashboard>> {
  return request({ url: '/dashboard/operations', method: 'get' })
}
