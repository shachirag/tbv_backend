package store

import "go.mongodb.org/mongo-driver/bson/primitive"

type StoreDetailRes struct {
	Id               primitive.ObjectID `json:"id" bson:"id"`
	BusinessName     string             `json:"businessName" bson:"businessName"`
	Dba              string             `json:"dba" bson:"dba"`
	StorePhoneNumber string             `json:"storePhoneNumber" bson:"storePhoneNumber"`
	Whatsapp         string             `json:"whatsapp" bson:"whatsapp"`
	Address          Address            `json:"address" bson:"address"`
	TspId            int64              `json:"tspId" bson:"tspId"`
	Email            string             `json:"email" bson:"email"`
	Dealer           Dealer             `json:"dealer" bson:"dealer"`
	MasterAgent      MasterAgent        `json:"masterAgent" bson:"masterAgent"`
	// Districts        Districts          `json:"districts" bson:"districts"`
	Listing          *[]Listing         `json:"listing" bson:"listing"`
}

type Districts struct {
	Id             primitive.ObjectID `json:"id" bson:"id"`
	FirstName      string             `json:"firstName" bson:"firstName"`
	LastName       string             `json:"lastName" bson:"lastName"`
	Email          string             `json:"email" bson:"email"`
	MobileNumber   MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	FirstStoreName string             `json:"firstStoreName" bson:"firstStoreName"`
	NumbOfStores   int64              `json:"numbOfStores" bson:"numbOfStores"`
}

type Listing struct {
	Name     string `json:"name" bson:"name"`
	IsEdit   bool   `json:"isEdit" bson:"isEdit "`
	IsDelete bool   `json:"isDelete" bson:"isDelete"`
	IsAdd    bool   `json:"isAdd" bson:"isAdd"`
}

type Managers struct {
	Id             primitive.ObjectID `json:"id" bson:"id"`
	FirstName      string             `json:"firstName" bson:"firstName"`
	LastName       string             `json:"lastName" bson:"lastName"`
	Email          string             `json:"email" bson:"email"`
	MobileNumber   MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	FirstStoreName string             `json:"firstStoreName" bson:"firstStoreName"`
	NumbOfStores   int64              `json:"numbOfStores" bson:"numbOfStores"`
}

type MobileNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type StoreDetailResDto struct {
	Status         bool           `json:"status"`
	Message        string         `json:"message"`
	StoreDetailRes StoreDetailRes `json:"data"`
}
