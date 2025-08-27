package repositories

import (
	"context"

	"scalper/models"

	"github.com/pkg/errors"
	"github.com/qiniu/qmgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
)

type UserPhoneRepository struct {
	*BaseRepository
}

func NewUserPhoneRepository(ctx context.Context, coll *qmgo.Collection, logger *zap.Logger) *UserPhoneRepository {
	base := NewBaseRepository(ctx, coll, models.UserPhoneIndexes, logger)
	return &UserPhoneRepository{BaseRepository: base}
}

func (r *UserPhoneRepository) InsertOne(ctx context.Context, userPhone *models.UserPhone) (*qmgo.InsertOneResult,
	error) {
	data, err := r.coll.InsertOne(ctx, userPhone)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	return data, nil
}

func (r *UserPhoneRepository) FindOne(ctx context.Context, phoneNumber string) (*models.UserPhone, error) {
	var result models.UserPhone
	err := r.coll.Find(ctx, bson.M{"phone_number": phoneNumber}).One((&result))
	if err != nil {
		return nil, errors.New(err.Error())
	}
	return &result, nil
}

func (r *UserPhoneRepository) ListUserPhones(ctx context.Context, phoneNumber string, serialNumber *string, page,
	limit int64) ([]*models.UserPhone, int64, error) {
	filter := bson.M{}
	if phoneNumber != "" {
		filter["phone_number"] = phoneNumber
	}
	if serialNumber != nil && *serialNumber != "" {
		filter["serial_number"] = *serialNumber
	}

	skip := (page - 1) * limit
	var results []*models.UserPhone

	err := r.coll.Find(ctx, filter).Skip(skip).Limit(limit).All(&results)
	if err != nil {
		return nil, 0, errors.New(err.Error())
	}

	total, err := r.coll.Find(ctx, filter).Count()
	if err != nil {
		return nil, 0, errors.New(err.Error())
	}

	return results, total, nil
}
