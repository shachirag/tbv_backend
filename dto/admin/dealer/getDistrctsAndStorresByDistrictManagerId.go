package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type GetDistrictsAndStoresByDistrictManagerRes struct {
	Stores         []DistrictManagerSimpleStores   `json:"stores" bson:"stores"`
	DistrictStores []DistrictManagerDistrictStores `json:"districtStores" bson:"districtStores"`
}

type DistrictManagerDistrictStores struct {
	Id     primitive.ObjectID      `json:"id" bson:"id"`
	Name   string                  `json:"name" bson:"name"`
	Stores []DistrictManagerStores `json:"stores" bson:"stores"`
}

type DistrictManagerStores struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	BusinessName string             `json:"businessName" bson:"businessName"`
	TspId        string             `json:"tspId" bson:"tspId"`
}

type DistrictManagerSimpleStores struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	BusinessName string             `json:"businessName" bson:"businessName"`
}

type DistrictsAndStoresByDistrictManagerRes struct {
	Status  bool                                      `json:"status"`
	Message string                                    `json:"message"`
	Data    GetDistrictsAndStoresByDistrictManagerRes `json:"data"`
}
