// utils/calcTax.ts
// export const calcTaxAmount = (amount: number | string, rate: number | string) => {
//     return (
//         Number(amount || 0) *
//         Number(rate || 0) /
//         100
//     ).toFixed(2)
// }
export const calcTaxAmount = (amount: number | string, rate: number | string) => {
    const total = Number(amount || 0)
    const taxRate = Number(rate || 0)
    return (
        total * taxRate / (100 + taxRate)
    ).toFixed(2)
}

// 价格+税额
// export const calcPriceTaxAmount = (amount: number | string, rate: number | string) => {
//     return (
//         Number(amount || 0) + (
//             Number(amount || 0) *
//             Number(rate || 0) /
//             100)
//     ).toFixed(2)
// }
export const calcPriceTaxAmount = (amount: number | string,rate: number | string): string => {
    const money = Number(amount || 0)
    const taxRate = Number(rate || 0) 
    return Number(money-(money * taxRate / (100 + taxRate))).toFixed(2) //(money * (1 + taxRate / 100)).toFixed(2)
}



// 未税金额（根据含税金额反算）
export const calcNoTaxAmount = (totalAmount: number | string, rate: number | string): string => {
    const total = Number(totalAmount || 0)
    const taxRate = Number(rate || 0)
    return (total / (1 + taxRate / 100)).toFixed(2)
}