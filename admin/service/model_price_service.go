package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"sui-admin/models"
	"sui-admin/repository"
)

var ErrModelPriceNotFound = errors.New("future model price version not found")

func ListModelPrices(model string) ([]models.ModelPrice, error) {
	return repository.ListModelPrices(strings.TrimSpace(model))
}

func CreateModelPrice(price models.ModelPrice) error {
	price.Model = strings.TrimSpace(price.Model)
	if price.Model == "" || len(price.Model) > 160 {
		return errors.New("模型 ID 不能为空且不能超过 160 个字符")
	}
	if price.InputPriceMicro < 0 || price.OutputPriceMicro < 0 {
		return errors.New("输入和输出价格不能小于 0")
	}
	if price.EffectiveFrom.IsZero() {
		return errors.New("请设置价格生效时间")
	}
	return repository.CreateModelPrice(price)
}

func DeleteFutureModelPrice(model string, effectiveFrom time.Time) error {
	model = strings.TrimSpace(model)
	if model == "" || effectiveFrom.IsZero() {
		return errors.New("模型 ID 和生效时间不能为空")
	}
	deleted, err := repository.DeleteFutureModelPrice(model, effectiveFrom, time.Now())
	if err != nil {
		return err
	}
	if !deleted {
		return fmt.Errorf("%w：只能删除尚未生效的价格版本", ErrModelPriceNotFound)
	}
	return nil
}
