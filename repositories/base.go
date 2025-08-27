package repositories

import (
	"context"
	"os"

	"github.com/qiniu/qmgo"
	"github.com/qiniu/qmgo/options"
	"go.uber.org/zap"
)

type BaseRepository struct {
	coll   *qmgo.Collection
	logger *zap.Logger
}

func NewBaseRepository(ctx context.Context, collection *qmgo.Collection, indexes []options.IndexModel, logger *zap.Logger) *BaseRepository {
	if len(indexes) > 0 {
		if err := collection.CreateIndexes(ctx, indexes); err != nil {
			logger.Error("failed to create indexes", zap.String("collection", collection.GetCollectionName()), zap.Error(err))
			os.Exit(1)
		}
	}

	return &BaseRepository{coll: collection, logger: logger}
}

func (r *BaseRepository) Collection() *qmgo.Collection {
	return r.coll
}
