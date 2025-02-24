package inbox

import "go.mongodb.org/mongo-driver/bson/primitive"

type InboxDetailRes struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	UserId       primitive.ObjectID `json:"userId" bson:"userId"`
	FirstName    string             `json:"firstName" bson:"firstName"`
	LastName     string             `json:"lastName" bson:"lastName"`
	Email        string             `json:"email" bson:"email"`
	Domain       *string            `json:"domain" bson:"domain"`
	MobileNumber MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	PinNumber    *string            `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	Address      *Address           `json:"address,omitempty" bson:"address,omitempty"`
	Stores       []Stores           `json:"stores" bson:"stores"`
}

type Stores struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	BusinessName string             `json:"businessName" bson:"businessName"`
	TspId        int64              `json:"tspId" bson:"tspId"`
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

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type InboxDetailResDto struct {
	Status         bool           `json:"status"`
	Message        string         `json:"message"`
	InboxDetailRes InboxDetailRes `json:"data"`
}
