package repositories

import (
	"context"
	"errors"
	"scalper/models"
	"time"

	"github.com/qiniu/qmgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
)

type GoodsRepositories struct {
	collection *qmgo.Collection
	logger     *zap.Logger
}

func NewGoodsRepositories(collection *qmgo.Collection, logger *zap.Logger) *GoodsRepositories {
	return &GoodsRepositories{
		collection: collection,
		logger:     logger,
	}
}

func (repo *GoodsRepositories) InsertOne(ctx context.Context, goods *models.Goods) (*qmgo.InsertOneResult, error) {
	res, err := repo.collection.InsertOne(ctx, goods)
	if err != nil {
		return nil, errors.New(err.Error())
	}

	return res, nil
}

func (repo *GoodsRepositories) ListGoods(ctx context.Context) ([]models.Goods, error) {
	goods := []models.Goods{}
	currentTime := time.Now()
	err := repo.collection.Find(ctx, bson.M{
		"enable": true,
		"$and": []bson.M{
			{
				"$or": []bson.M{
					{"online_time": bson.M{"$exists": false}},
					{"online_time": bson.M{"$lte": currentTime}},
				},
			},
			{
				"$or": []bson.M{
					{"offline_time": bson.M{"$exists": false}},
					{"offline_time": bson.M{"$gte": currentTime}},
				},
			},
		},
	}).Sort("sort").All(&goods)

	repo.logger.Info("repo  ListGoods", zap.Any("goods", goods), zap.Error(err))
	if err != nil {
		return nil, errors.New(err.Error())
	}
	return goods, nil
}
