// composables/types/dashboard.ts

export interface DashboardKPI {
  total_amount: number       // 营业额
  total_cost: number         // 总成本
  total_profit: number       // 利润
  issued_amount: number      // 已核发金额
//   received_amount: number    // 已收款金额
//   unreceived_amount: number  // 待收款
  gross_margin: number       // 毛利率 0~1
  //collection_rate: number    // 收款率 0~1
  pending_issue_amount:number    //待核发金额
  total_count: number 
}

export interface DashboardMonthly {
  month: string              // "2024-01"
  total_amount: number
  total_cost: number
  total_profit: number
  issued_amount: number
//   received_amount: number
}

export interface DashboardSummary {
  year: number
  kpi: DashboardKPI
  monthly_trend: DashboardMonthly[]
  top_by_amount: CustomerRank[]
  top_by_profit: CustomerRank[]
}

//
export interface CustomerRank {
  customer_no: string
  customer_name: string
  total_amount: number
  total_profit: number
}