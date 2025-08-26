package models

import (
	"time"

	"github.com/qiniu/qmgo/field"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Goods struct {
	field.DefaultField `bson:",inline"`
	// ID            primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Title         string             `bson:"title,omitempty" json:"title,omitempty"`
	OrderTitle    string             `bson:"order_title,omitempty" json:"order_title,omitempty"`
	Description   string             `bson:"description,omitempty" json:"description,omitempty"`
	Points        int32              `bson:"points" json:"points" validate:"gte=0"`
	GiftGroupId   int32              `bson:"gift_group_id" json:"gift_group_id" validate:"required"`
	GiftId        int32              `bson:"gift_id,omitempty" json:"gift_id"`
	PackageList   string             `bson:"package_list,omitempty" json:"package_list,omitempty"`
	Enable        bool               `bson:"enable" json:"enable"`
	Image         string             `bson:"image,omitempty" json:"image,omitempty"`
	OrderImage    string             `bson:"order_image,omitempty" json:"order_image,omitempty"`
	DailyLimit    int32              `bson:"daily_limit" json:"daily_limit"`
	AccountLimit  int32              `bson:"account_limit" json:"account_limit"`
	TotalQuantity int32              `bson:"total_quantity" json:"total_quantity"`
	Remain        int32              `bson:"remain" json:"remain"`
	BuyLimit      bool               `bson:"buy_limit" json:"buy_limit"`
	Sort          int32              `bson:"sort" json:"sort"`
	OnlineTime    time.Time          `bson:"online_time,omitempty" json:"online_time,omitempty"`
	OfflineTime   time.Time          `bson:"offline_time,omitempty" json:"offline_time,omitempty"`
	OutId         primitive.ObjectID `bson:"out_id" json:"out_id"`
	From          string             `bson:"from,omitempty" json:"from,omitempty"`
	// CreateTime    time.Time          `bson:"create_time"`
	// UpdateTime    time.Time          `bson:"update_time"`
}
