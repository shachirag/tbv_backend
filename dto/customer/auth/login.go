package customerAuth

import "go.mongodb.org/mongo-driver/bson/primitive"

type LoginCustomerReqDto struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type LoginCustomerResDto struct {
	Status   bool           `json:"status"`
	Message  string         `json:"message"`
	Customer CustomerResDto `json:"data"`
	Token    string         `json:"token"`
}

type CustomerResDto struct {
	Id            primitive.ObjectID `json:"id" bson:"id"`
	Role          string             `json:"role" bson:"role"`
	RoleShortName string             `json:"roleShortName" bson:"roleShortName"`
	FirstName     string             `json:"firstName" bson:"firstName"`
	LastName      string             `json:"lastName" bson:"lastName"`
	Status        *string            `json:"status" bson:"status"`
	Email         string             `json:"email" bson:"email"`
	Image         string             `json:"image" bson:"image"`
	MobileNumber  MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	PinNumber     *string            `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	Landline      *string            `json:"landline,omitempty" bson:"landline,omitempty"`
	StoreAddress  *StoreAddress      `json:"storeAddress,omitempty" bson:"storeAddress,omitempty"`
	Listing       *[]Listing         `json:"listing" bson:"listing"`
	Permissions   *[]Permissions     `json:"permissions,omitempty" bson:"permissions,omitempty"`
}

type Listing struct {
	Name     string `json:"name" bson:"name"`
	IsEdit   bool   `json:"isEdit" bson:"isEdit "`
	IsDelete bool   `json:"isDelete" bson:"isDelete"`
	IsAdd    bool   `json:"isAdd" bson:"isAdd"`
}

type MobileNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}

type Permissions struct {
	ToolName    string   `json:"toolName" bson:"toolName"`
	Tool        string   `json:"tool" bson:"tool"`
	Permissions []string `json:"permissions" bson:"permissions"`
}

type Other struct {
	Store                 []string `json:"store" bson:"store"`
	MasterAgent           []string `json:"masterAgent" bson:"masterAgent"`
	Dealer                []string `json:"dealer" bson:"dealer"`
	District              []string `json:"district" bson:"district"`
	DistrictManager       []string `json:"districtManager" bson:"districtManager"`
	StoreManager          []string `json:"storeManager" bson:"storeManager"`
	StoreAssociateManager []string `json:"storeAssociateManager" bson:"storeAssociateManager"`
	StoreAssociate        []string `json:"storeAssociate" bson:"storeAssociate"`
	Operations            []string `json:"operations" bson:"operations"`
}

type CalculatorPermissions struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
}

type StoreAddress struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type Store struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
}

type Calculator struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
}

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}
