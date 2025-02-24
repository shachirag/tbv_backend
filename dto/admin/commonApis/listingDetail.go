package commonApis

import "go.mongodb.org/mongo-driver/bson/primitive"

type TabDetailRes struct {
	Id            primitive.ObjectID `json:"id" bson:"id"`
	FirstName     string             `json:"firstName" bson:"firstName"`
	LastName      string             `json:"lastName" bson:"lastName"`
	Email         string             `json:"email" bson:"email"`
	PinNumber     *string            `json:"pinNumber" bson:"pinNumber"`
	MobileNumber  MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	Address       StoreAddress       `json:"address" bson:"address"`
	Role          string             `json:"role" bson:"role"`
	RoleShortName string             `json:"roleShortName" bson:"roleShortName"`
	Stores        []Stores           `json:"stores" bson:"stores"`
	Permissions   *[]Permissions     `json:"permissions" bson:"permissions"`
}

type Permissions struct {
	ToolName    string            `json:"toolName" bson:"toolName"`
	Tool        string            `json:"tool" bson:"tool"`
	Permissions []PermissionsData `json:"permissions" bson:"permissions"`
}

type PermissionsData struct {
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

type StoreAddress struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type Stores struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type GetTabDetailRes struct {
	Status  bool         `json:"status"`
	Message string       `json:"message"`
	DataRes TabDetailRes `json:"data"`
}

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}
