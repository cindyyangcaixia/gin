package repositories

import (
	"github.com/qiniu/qmgo"
	"go.uber.org/zap"
)

type Factory struct {
	Goods     *GoodsRepositories
	UserPhone *UserPhoneRepository
}

func NewFactory(db *qmgo.Database, logger *zap.Logger) *Factory {
	return &Factory{
		Goods: NewGoodsRepositories(db.Collection("goods"), logger),
		// UserPhone: NewUserPhoneRepository(db.Collection("userphones"), logger),
	}
}
