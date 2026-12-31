import request from '@/composables/utils/request'
import type { DashboardSummary } from '@/composables/types/dashboard'

export function getDashboard(year?: number) {
  return request.get<DashboardSummary>('/dashboard', {
    params: year ? { year } : {},
  })
}