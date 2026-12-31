package repository

import (
	"sui-admin/models"
	"time"
)

func ListModelPrices(model string) ([]models.ModelPrice, error) {
	list := make([]models.ModelPrice, 0)
	query := db.Table("sui_model_prices").Order("model ASC, effective_from DESC")
	if model != "" {
		query = query.Where("model = ?", model)
	}
	err := query.Find(&list).Error
	return list, err
}

func CreateModelPrice(price models.ModelPrice) error {
	return db.Exec(`INSERT INTO sui_model_prices (model, input_price_micro, output_price_micro, effective_from) VALUES (?, ?, ?, ?)`,
		price.Model, price.InputPriceMicro, price.OutputPriceMicro, price.EffectiveFrom).Error
}

func DeleteFutureModelPrice(model string, effectiveFrom time.Time, now time.Time) (bool, error) {
	result := db.Exec(`DELETE FROM sui_model_prices WHERE model = ? AND effective_from = ? AND effective_from > ?`, model, effectiveFrom, now)
	return result.RowsAffected > 0, result.Error
}
