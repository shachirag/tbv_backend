package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ExpiredlinksEntity struct {
	Id        primitive.ObjectID `json:"id" bson:"_id"`
	Email     string             `json:"email" bson:"email"`
	TokenId   string             `json:"tokenId" bson:"tokenId"`
	ExpiredAt time.Time          `json:"expiredAt" bson:"expiredAt"`
	IsUsed    bool               `json:"isUsed" bson:"isUsed"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt" bson:"updatedAt"`
}
