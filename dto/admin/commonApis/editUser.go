package commonApis

import "go.mongodb.org/mongo-driver/bson/primitive"

type EditUserResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type EditUserReqDto struct {
	UserId       primitive.ObjectID    `json:"userId"`
	FirstName    string                `json:"firstName" bson:"firstName"`
	Domain       *string               `json:"domain" bson:"domain"`
	LastName     string                `json:"lastName" bson:"lastName"`
	PinNumber    *string               `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber          `json:"mobileNumber" bson:"mobileNumber"`
	Address      Address               `json:"address" bson:"address"`
	Stores       []primitive.ObjectID  `json:"stores"`
	Districts    *[]primitive.ObjectID `json:"districts"`
	Perimssions  *[]Permissions        `json:"permissions" bson:"permissions"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}
