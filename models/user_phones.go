package models

import (
	"scalper/utils"

	"github.com/qiniu/qmgo/field"
	qmgoOptions "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserPhone struct {
	field.DefaultField `bson:",inline"`
	Name               string             `bson:"name,omitempty" json:"name,omitempty"`
	SerialNumber       string             `bson:"serial_number" json:"serial_number" validate:"required"`
	Password           string             `bson:"password,omitempty" json:"-"`
	PhoneNumber        string             `bson:"phone_number" json:"phone_number" validate:"required"`
	ParentId           primitive.ObjectID `bson:"parent_id,omitempty" json:"parent_id,omitempty" validate:"omitempty"`
	// ParentLevel  int32              `bson:"parent_level,omitempty"`
	Level       int32              `bson:"level,omitempty" validate:"gte=0"`
	AccessToken string             `bson:"access_token,omitempty"`
	AmID        primitive.ObjectID `bson:"am_id" json:"am_id" validate:"required"`
}

var UserPhoneIndexes = []qmgoOptions.IndexModel{
	{
		Key: []string{"serial_number"},
		IndexOptions: &options.IndexOptions{
			Unique:     utils.B(true),
			Background: utils.B(true),
		},
	},
	{
		Key: []string{"phone_number"},
		IndexOptions: &options.IndexOptions{
			Unique:     utils.B(true),
			Background: utils.B(true),
		},
	},
}

// func EnsureIndexes(ctx context.Context, db *qmgo.Database) error {
// 	coll := db.Collection("userphones")

// 	err := coll.CreateIndexes(ctx, []qmgoOptions.IndexModel{
// 		{
// 			Key: []string{"serial_number"},
// 			IndexOptions: &options.IndexOptions{
// 				Background: utils.B(true),
// 			},
// 		},
// 		{
// 			Key: []string{"phone_number"},
// 			IndexOptions: &options.IndexOptions{
// 				Unique:     utils.B(true),
// 				Background: utils.B(true),
// 			},
// 		},
// 	})

// 	if err != nil {
// 		return fmt.Errorf("failed to create indexes %w", err)
// 	}
// 	return nil
// }
