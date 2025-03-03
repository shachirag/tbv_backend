package store

import "go.mongodb.org/mongo-driver/bson/primitive"

type DealersRes struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Email     string             `json:"email" bson:"email"`
}

type GetDealersRes struct {
	Status     bool         `json:"status"`
	Message    string       `json:"message"`
	DealersRes []DealersRes `json:"data"`
}
