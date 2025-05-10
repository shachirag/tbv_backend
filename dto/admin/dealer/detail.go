package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type DealerDetailRes struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	FirstName    string             `json:"firstName" bson:"firstName"`
	LastName     string             `json:"lastName" bson:"lastName"`
	Email        string             `json:"email" bson:"email"`
	MobileNumber MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	PinNumber    *string            `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	Address      *Address           `json:"address,omitempty" bson:"address,omitempty"`
	IsRegistered bool               `json:"isRegistered" bson:"isRegistered"`
	Stores       []Stores           `json:"stores" bson:"stores"`
}

type MasterAgentRep struct {
	Id          string `json:"id" bson:"id"`
	RepName     string `json:"repName" bson:"repName"`
	RepMobile   string `json:"repMobile" bson:"repMobile"`
	RepPosition string `json:"repPosition" bson:"repPositions"`
}

type Stores struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	BusinessName string             `json:"businessName" bson:"businessName"`
	TspId        string             `json:"tspId" bson:"tspId"`
	Email        string             `json:"email" bson:"email"`
	Dealer       Dealer             `json:"dealer" bson:"dealer"`
	MasterAgent  MasterAgent        `json:"masterAgent" bson:"masterAgent"`
}

type Dealer struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	Din          *string            `json:"din,omitempty" bson:"din,omitempty"`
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
	ShortState        string `json:"shortState" bson:"shortState"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type DealerDetailResDto struct {
	Status          bool            `json:"status"`
	Message         string          `json:"message"`
	DealerDetailRes DealerDetailRes `json:"data"`
}
