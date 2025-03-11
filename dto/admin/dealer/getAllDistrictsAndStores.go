package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type DistrictsAndStoresRes struct {
	Districts []DistrictsData `json:"districts" bson:"districts"`
	Stores    []StoresData    `json:"stores" bson:"stores"`
}

type DistrictsData struct {
	Id     primitive.ObjectID `json:"id" bson:"id"`
	Name   string             `json:"name" bson:"name"`
	Stores []StoresData       `json:"stores" bson:"stores"`
}

type StoresData struct {
	Id    primitive.ObjectID `json:"id" bson:"id"`
	Name  string             `json:"name" bson:"name"`
	TspId string             `json:"tspId" bson:"tspId"`
}

type GetDistrictsAndStoresRes struct {
	Status                bool                  `json:"status"`
	Message               string                `json:"message"`
	DistrictsAndStoresRes DistrictsAndStoresRes `json:"data"`
}
