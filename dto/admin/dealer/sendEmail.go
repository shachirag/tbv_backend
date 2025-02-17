package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendEmailDealerReqDto struct {
	Email            string `json:"email" bson:"email"`
	IsSendLoginCreds *bool  `json:"isSendLoginCreds" bson:"isSendLoginCreds"`
	Role             string `json:"role" bson:"role"`
}

type SendEmailUserReqDto struct {
	Email         string                `json:"email" bson:"email"`
	FirstName     string                `json:"firstName" bson:"firstName"`
	LastName      string                `json:"lastName" bson:"lastName"`
	ContactNumber *string               `json:"contactNumber" bson:"contactNumber"`
	Role          string                `json:"role" bson:"role"`
	StoreIds      *[]primitive.ObjectID `json:"storeIds" bson:"storeIds"`
	Districts     *[]District           `json:"districts" bson:"districts"`
	Perimssions   *Permissions          `json:"permissions" bson:"permissions"`
}

type Permissions struct {
	IncidentReport []string                `json:"incidentReport" bson:"incidentReport"`
	Sales          []string                `json:"sales" bson:"sales"`
	Calculator     []CalculatorPermissions `json:"calculator" bson:"calculator"`
}

type CalculatorPermissions struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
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
