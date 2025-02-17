package subEntity

import (
	"time"
)

type VeryUserEntitySubEntity struct {
	Login                 Login                               `json:"login" bson:"login"`
	Status                Status                              `json:"status" bson:"status"`
	Dealer                *DealerRoleSubEntity                `json:"dealer,omitempty" bson:"dealer,omitempty"`
	MasterAgent           *MasterAgentRoleSubEntity           `json:"masterAgent,omitempty" bson:"masterAgent,omitempty"`
	StoreManager          *StoreManagerRoleSubEntity          `json:"storeManager,omitempty" bson:"storeManager,omitempty"`
	DistrictManager       *DistrictManagerRoleSubEntity       `json:"districtManager,omitempty" bson:"districtManager,omitempty"`
	StoreAssistantManager *StoreAssistantManagerRoleSubEntity `json:"storeAssistantManager,omitempty" bson:"storeAssistantManager,omitempty"`
	StoreAssociate        *StoreAssociateRoleSubEntity        `json:"storeAssociate,omitempty" bson:"storeAssociate,omitempty"`
	Operation             *OperationRoleSubEntity             `json:"operation,omitempty" bson:"operation,omitempty"`
	Admin                 *AdminRoleSubEntity                 `json:"admin,omitempty" bson:"admin,omitempty"`
	UpdatedAt             time.Time                           `json:"updatedAt" bson:"updatedAt"`
}

type Login struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type Status struct {
	IsDeleted    bool         `json:"isDeleted" bson:"isDeleted"`
	IsBlocked    bool         `json:"isBlocked" bson:"isBlocked"`
	Registration Registration `json:"registration" bson:"registration"`
}

type Registration struct {
	IsRegistered              bool    `json:"isRegistered" bson:"isRegistered"`
	RegistrationRequestStatus *string `json:"registrationRequestStatus,omitempty" bson:"registrationRequestStatus,omitempty"`
}

type DistrictManagerRoleSubEntity struct {
	FirstName      string       `json:"firstName" bson:"firstName"`
	LastName       string       `json:"lastName" bson:"lastName"`
	PinNumber      *string      `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	Address        Address      `json:"address" bson:"address"`
	ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreManagerRoleSubEntity struct {
	FirstName      string       `json:"firstName" bson:"firstName"`
	LastName       string       `json:"lastName" bson:"lastName"`
	PinNumber      *string      `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	Address        Address      `json:"address" bson:"address"`
	ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreAssistantManagerRoleSubEntity struct {
	FirstName      string       `json:"firstName" bson:"firstName"`
	LastName       string       `json:"lastName" bson:"lastName"`
	PinNumber      *string      `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	Address        Address      `json:"address" bson:"address"`
	ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreAssociateRoleSubEntity struct {
	FirstName      string       `json:"firstName" bson:"firstName"`
	LastName       string       `json:"lastName" bson:"lastName"`
	PinNumber      *string      `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	Address        Address      `json:"address" bson:"address"`
	ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type OperationRoleSubEntity struct {
	FirstName      string       `json:"firstName" bson:"firstName"`
	LastName       string       `json:"lastName" bson:"lastName"`
	PinNumber      *string      `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	Address        Address      `json:"address" bson:"address"`
	ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type DealerRoleSubEntity struct {
	FirstName      string       `json:"firstName" bson:"firstName"`
	LastName       string       `json:"lastName" bson:"lastName"`
	PinNumber      *string      `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	Address        Address      `json:"address" bson:"address"`
	ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type AdminRoleSubEntity struct {
	FirstName    string       `json:"firstName" bson:"firstName"`
	LastName     string       `json:"lastName" bson:"lastName"`
	MobileNumber MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type MobileNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}

type MasterAgentRoleSubEntity struct {
	FirstName      string       `json:"firstName" bson:"firstName"`
	LastName       string       `json:"lastName" bson:"lastName"`
	PinNumber      *string      `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	Landline       string       `json:"landline" bson:"landline"`
	Address        Address      `json:"address" bson:"address"`
	ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type Permissions struct {
	IncidentReport []string              `json:"incidentReport" bson:"incidentReport"`
	Sales          []string              `json:"sales" bson:"sales"`
	Calculator     CalculatorPermissions `json:"calculator" bson:"calculator"`
	Other          Other                 `json:"other" bson:"other"`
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

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}
