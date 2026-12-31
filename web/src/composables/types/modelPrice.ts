export interface ModelPrice {
  model: string
  input_price_micro: number
  output_price_micro: number
  effective_from: string
}

export interface ModelPricePayload {
  model: string
  input_price_micro: number
  output_price_micro: number
  effective_from: string
}
