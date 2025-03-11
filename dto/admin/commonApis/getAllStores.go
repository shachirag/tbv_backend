package commonApis

import "go.mongodb.org/mongo-driver/bson/primitive"

type StoresRes struct {
	Id                  primitive.ObjectID `json:"id" bson:"id"`
	Name                string             `json:"name" bson:"name"`
	TspId               string             `json:"tspId" bson:"tspId"`
	IsAlreadyInDistrict bool               `json:"isAlreadyInDistrict" bson:"isAlreadyInDistrict"`
}

type GetStoresRes struct {
	Status    bool        `json:"status"`
	Message   string      `json:"message"`
	StoresRes []StoresRes `json:"data"`
}
