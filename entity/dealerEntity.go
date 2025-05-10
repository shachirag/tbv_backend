package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DealerEntity struct {
	Id           string  `json:"id" bson:"_id"`
	FirstName    string  `json:"firstName" bson:"firstName"`
	Din          *string `json:"din,omitempty" bson:"din,omitempty"`
	LastName     string  `json:"lastName" bson:"lastName"`
	Password     string  `json:"password" bson:"password"`
	PinNumber    *string `json:"pinNumber" bson:"pinNumber"`
	Email        string  `json:"email" bson:"email"`
	IsDeleted    bool    `json:"isDeleted" bson:"isDeleted"`
	Number       string  `json:"number" bson:"number"`
	NotesToAdmin *string `json:"notesToAdmin" bson:"notesToAdmin"`
	ZipCode      *string `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	Image        string  `json:"image" bson:"image"`
	IsRegistered bool    `json:"isRegistered" bson:"isRegistered"`
	// ComesUnder        ComesUnder     `json:"comesUnder,omitempty" bson:"comesUnder,omitempty"`
	PositionShortName *string        `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	Position          *string        `json:"position,omitempty" bson:"position,omitempty"`
	Store             *StoreDealer   `json:"store,omitempty" bson:"store,omitempty"`
	Status            string         `json:"status" bson:"status"`
	Permissions       *[]Permissions `json:"permissions,omitempty" bson:"permissions,omitempty"`
	Address           *Address       `json:"address,omitempty" bson:"address,omitempty"`
	AcceptedBy        *AcceptedBy    `json:"acceptedBy,omitempty" bson:"acceptedBy,omitempty"`
	RejectedBy        *RejectedBy    `json:"rejectedBy,omitempty" bson:"rejectedBy,omitempty"`
	CreatedAt         time.Time      `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time      `json:"updatedAt" bson:"updatedAt"`
}

type AcceptedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type RejectedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type StoreDealer struct {
	ManageMultipleStores bool                 `json:"manageMultipleStores" bson:"manageMultipleStores"`
	DistrictStores       *[]DistrictStores    `json:"districtStores" bson:"districtStores"`
	StoreIds             []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
}
