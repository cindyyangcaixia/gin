package services

import (
	"context"
	"scalper/models"
	"scalper/repositories"

	"go.uber.org/zap"
)

type GoodsService struct {
	repo   *repositories.GoodsRepositories
	logger *zap.Logger
}

func NewGoodsService(repo *repositories.GoodsRepositories,
	logger *zap.Logger) *GoodsService {
	return &GoodsService{repo: repo, logger: logger}
}

func (service *GoodsService) ListGoods(ctx context.Context) ([]models.Goods, error) {
	goods, err := service.repo.ListGoods(ctx)
	return goods, err
}
