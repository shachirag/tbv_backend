package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type DistrictManagerRes struct {
	Id             primitive.ObjectID `json:"id" bson:"id"`
	FirstName      string             `json:"firstName" bson:"firstName"`
	LastName       string             `json:"lastName" bson:"lastName"`
	IsRegistered   bool               `json:"isRegistered" bson:"isRegistered"`
	Email          string             `json:"email" bson:"email"`
	MobileNumber   MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	FirstStoreName string             `json:"firstStoreName" bson:"firstStoreName"`
	NumbOfStores   int64              `json:"numbOfStores" bson:"numbOfStores"`
	Status         int64              `json:"status" bson:"status"`
}

type GetDistrictManagerRes struct {
	Status  bool                 `json:"status"`
	Message string               `json:"message"`
	DataRes []DistrictManagerRes `json:"data"`
}
