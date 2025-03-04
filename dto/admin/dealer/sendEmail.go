package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendEmailDealerReqDto struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type SendEmailUserReqDto struct {
	Email         string                `json:"email" bson:"email"`
	FirstName     string                `json:"firstName" bson:"firstName"`
	LastName      string                `json:"lastName" bson:"lastName"`
	ContactNumber *string               `json:"contactNumber" bson:"contactNumber"`
	Role          string                `json:"role" bson:"role"`
	StoreIds      *[]primitive.ObjectID `json:"storeIds" bson:"storeIds"`
	DistrictId    *[]primitive.ObjectID `json:"districtId" bson:"districtId"`
	Perimssions   *[]Permissions    `json:"permissions" bson:"permissions"`
}

type PermissionsData struct {
	ToolName    string                  `json:"toolName" bson:"toolName"`
	Tool        string                  `json:"tool" bson:"tool"`
	Permissions []PermissionsEntityPart `json:"permissions" bson:"permissions"`
}

type Permissions struct {
	ToolName    string                  `json:"toolName" bson:"toolName"`
	Tool        string                  `json:"tool" bson:"tool"`
	Permissions []PermissionsEntityPart `json:"defaultPermissions" bson:"defaultPermissions"`
}

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}

type District struct {
	Id       primitive.ObjectID   `json:"id" bson:"id"`
	StoreIds []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
}

type SendEmailDealerResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Url     string `json:"url"`
}
