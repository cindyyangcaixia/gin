package repositories

import (
	"context"

	"github.com/qiniu/qmgo"
	"go.uber.org/zap"
)

type Factory struct {
	Goods     *GoodsRepositories
	UserPhone *UserPhoneRepository
}

func NewFactory(ctx context.Context, db *qmgo.Database, logger *zap.Logger) *Factory {
	return &Factory{
		Goods:     NewGoodsRepositories(ctx, db.Collection("goods"), logger),
		UserPhone: NewUserPhoneRepository(ctx, db.Collection("userphones"), logger),
	}
}
