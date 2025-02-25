package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DistrictEntity struct {
	Id               primitive.ObjectID   `json:"id" bson:"_id"`
	Name             string               `json:"name" bson:"name"`
	DealerId         primitive.ObjectID   `json:"dealerId" bson:"dealerId"`
	Stores           []primitive.ObjectID `json:"stores" bson:"stores"`
	DistrictManagers []primitive.ObjectID `json:"districtManagers" bson:"districtManagers"`
	IsDeleted        bool                 `json:"isDeleted" bson:"isDeleted"`
	// CreatedBy        CreatedBy            `json:"createdBy" bson:"createdBy"`
	CreatedAt        time.Time            `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time            `json:"updatedAt" bson:"updatedAt"`
}

type CreatedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Type string             `json:"type" bson:"type"`
}
