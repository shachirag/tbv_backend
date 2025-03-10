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
	Id                                         primitive.ObjectID `json:"id" bson:"id"`
	Role                                       string             `json:"role" bson:"role"`
	RoleShortName                              string             `json:"roleShortName" bson:"roleShortName"`
	FirstName                                  string             `json:"firstName" bson:"firstName"`
	IsApprovalReqIsMasterAgentAutoApprovaluest *bool              `json:"isApprovalReqIsMasterAgentAutoApprovaluest,omitempty" bson:"isApprovalReqIsMasterAgentAutoApprovaluest,omitempty"`
	IsAddSaleEntry                             bool               `json:"isAddSaleEntry" bson:"isAddSaleEntry"`
	IsAddIncident                              bool               `json:"isAddIncident" bson:"isAddIncident"`
	LastName                                   string             `json:"lastName" bson:"lastName"`
	Status                                     *string            `json:"status" bson:"status"`
	Position                                   *string            `json:"position" bson:"position"`
	Domain                                     *string            `json:"domain,omitempty" bson:"domain,omitempty"`
	Email                                      string             `json:"email" bson:"email"`
	Image                                      string             `json:"image" bson:"image"`
	MobileNumber                               MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	PinNumber                                  *string            `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	Landline                                   *string            `json:"landline,omitempty" bson:"landline,omitempty"`
	StoreAddress                               *StoreAddress      `json:"address,omitempty" bson:"address,omitempty"`
	MasterAgentRep                             *[]MasterAgentRep  `json:"masterAgentRep,omitempty" bson:"masterAgentRep,omitempty"`
	Listing                                    *[]Listing         `json:"listing" bson:"listing"`
	Stores                                     *[]Stores          `json:"stores,omitempty" bson:"stores,omitempty"`
	Permissions                                *[]Permissions     `json:"permissions,omitempty" bson:"permissions,omitempty"`
}

type MasterAgentRep struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	RepName      string             `json:"repName" bson:"repName"`
	RepMobile    string             `json:"repMobile" bson:"repMobile"`
	RepPosition  string             `json:"repPosition" bson:"repPositions"`
	Email        string             `json:"email" bson:"email"`
	IsRegistered bool               `json:"isRegistered" bson:"isRegistered"`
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
