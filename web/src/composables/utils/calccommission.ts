//
// 提成计算
export const calcCommission = (commission_rate: number | string, profit_amount: number | string) => {
    const total_profit = Number(profit_amount || 0)
    const rate = Number(commission_rate || 0)
    return total_profit * rate / 100
}