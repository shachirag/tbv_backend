package inbox

import "go.mongodb.org/mongo-driver/bson/primitive"

type InboxDetailRes struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	UserId       primitive.ObjectID `json:"userId" bson:"userId"`
	FirstName    string             `json:"firstName" bson:"firstName"`
	Role         string             `json:"role" bson:"role"`
	LastName     string             `json:"lastName" bson:"lastName"`
	Email        string             `json:"email" bson:"email"`
	Position     *string            `json:"position" bson:"position"`
	Domain       *string            `json:"domain" bson:"domain"`
	MobileNumber MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	PinNumber    *string            `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	DealerId     primitive.ObjectID `json:"dealerId" bson:"dealerId"`
	Address      *Address           `json:"address,omitempty" bson:"address,omitempty"`
	Stores       []Stores           `json:"stores" bson:"stores"`
	Districts    *[]Districts       `json:"districts,omitempty" bson:"districts,omitempty"`
	Permissions  *[]Permissions     `json:"permissions,omitempty" bson:"permissions,omitempty"`
}

type Districts struct {
	Id     primitive.ObjectID `json:"id" bson:"id"`
	Name   string             `json:"name" bson:"name"`
	Stores []DistrictStores   `json:"stores" bson:"stores"`
}

type DistrictStores struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	BusinessName string             `json:"businessName" bson:"businessName"`
}

type Permissions struct {
	ToolName    string                  `json:"toolName" bson:"toolName"`
	Tool        string                  `json:"tool" bson:"tool"`
	Permissions []PermissionsEntityPart `json:"permissions" bson:"permissions"`
}

type PermissionsEntityPart struct {
	Title          string            `json:"title" bson:"title"`
	Tag            string            `json:"tag" bson:"tag"`
	SubPermissions *[]SubPermissions `json:"subPermissions,omitempty" bson:"subPermissions,omitempty"`
}

type SubPermissions struct {
	Title string `json:"title" bson:"title"`
	Tag   string `json:"tag" bson:"tag"`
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
	ShortState        string `json:"shortState" bson:"shortState"`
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
