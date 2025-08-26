package services

import (
	"scalper/config"
	"scalper/repositories"

	"go.uber.org/zap"
)

type Factory struct {
	UserPhone *UserPhoneService
	Goods     *GoodsService
}

func NewFactory(repos *config.Repositories, models *repositories.Factory, logger *zap.Logger) *Factory {
	return &Factory{
		UserPhone: NewUserPhoneService(repos.UserPhone, logger),
		Goods:     NewGoodsService(models.Goods, logger),
	}
}
