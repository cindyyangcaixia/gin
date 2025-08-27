package services

import (
	"scalper/repositories"

	"go.uber.org/zap"
)

type Factory struct {
	UserPhone *UserPhoneService
	Goods     *GoodsService
}

func NewFactory(models *repositories.Factory, logger *zap.Logger) *Factory {
	return &Factory{
		UserPhone: NewUserPhoneService(models.UserPhone, logger),
		Goods:     NewGoodsService(models.Goods, logger),
	}
}
