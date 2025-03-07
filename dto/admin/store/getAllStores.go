package store

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetStoresPaginationRes struct {
	Status  bool                     `json:"status"`
	Message string                   `json:"message"`
	Data    StoresPaginationResponse `json:"data"`
}

type StoresPaginationResponse struct {
	Total       int            `json:"total"`
	PerPage     int            `json:"perPage"`
	CurrentPage int            `json:"currentPage"`
	TotalPages  int            `json:"totalPages"`
	StoresRes   []GetStoresRes `json:"storesRes"`
}

type GetStoresRes struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	BusinessName string             `json:"businessName" bson:"businessName"`
	TspId        string             `json:"tspId" bson:"tspId"`
	Email        string             `json:"email" bson:"email"`
	Dealer       Dealer             `json:"dealer" bson:"dealer"`
	MasterAgent  MasterAgent        `json:"masterAgent" bson:"masterAgent"`
}

type Dealer struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	FirstName    string             `json:"firstName" bson:"firstName"`
	LastName     string             `json:"lastName" bson:"lastName"`
	IsRegistered bool               `json:"isRegistered" bson:"isRegistered"`
}

type MasterAgent struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	FirstName    string             `json:"firstName" bson:"firstName"`
	LastName     string             `json:"lastName" bson:"lastName"`
	IsRegistered bool               `json:"isRegistered" bson:"isRegistered"`
}
