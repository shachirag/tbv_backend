package subEntity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type VeryUserEntitySubEntity struct {
	Login                     Login                                `json:"login" bson:"login"`
	Status                    Status                               `json:"status" bson:"status"`
	Dealer                    *DealerRoleSubEntity                 `json:"dealer,omitempty" bson:"dealer,omitempty"`
	MasterAgent               *MasterAgentRoleSubEntity            `json:"masterAgent,omitempty" bson:"masterAgent,omitempty"`
	MasterAgentRepresentative *MasterAgentRepresentativeRoleEntity `json:"masterAgentRepresentative,omitempty" bson:"masterAgentRepresentative,omitempty"`
	StoreManager              *StoreManagerRoleSubEntity           `json:"storeManager,omitempty" bson:"storeManager,omitempty"`
	DistrictManager           *DistrictManagerRoleSubEntity        `json:"districtManager,omitempty" bson:"districtManager,omitempty"`
	StoreAssistantManager     *StoreAssistantManagerRoleSubEntity  `json:"storeAssistantManager,omitempty" bson:"storeAssistantManager,omitempty"`
	StoreAssociate            *StoreAssociateRoleSubEntity         `json:"storeAssociate,omitempty" bson:"storeAssociate,omitempty"`
	Operation                 *OperationRoleSubEntity              `json:"operation,omitempty" bson:"operation,omitempty"`
	Admin                     *AdminRoleSubEntity                  `json:"admin,omitempty" bson:"admin,omitempty"`
	UpdatedAt                 time.Time                            `json:"updatedAt" bson:"updatedAt"`
}

type MasterAgentRepresentativeRoleEntity struct {
	FirstName     string               `json:"firstName" bson:"firstName"`
	LastName      string               `json:"lastName" bson:"lastName"`
	Email         string               `json:"email" bson:"email"`
	MobileNumber  MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Position      string               `json:"position" bson:"position"`
	Stores        []primitive.ObjectID `json:"stores" bson:"stores"`
	Domain        string               `json:"domain" bson:"domain"`
	Image         string               `json:"image" bson:"image"`
	MasterAgentId *primitive.ObjectID  `json:"masterAgentId,omitempty" bson:"masterAgentId,omitempty"`
	// ContactEmails  *[]string            `json:"contactEmails,omitempty" bson:"contactEmails,omitempty"`
	// ContactNumbers *[]string            `json:"contactNumbers,omitempty" bson:"contactNumbers,omitempty"`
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
	FirstName      string               `json:"firstName" bson:"firstName"`
	LastName       string               `json:"lastName" bson:"lastName"`
	PinNumber      *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Address        Address              `json:"address" bson:"address"`
	Stores         []primitive.ObjectID `json:"stores" bson:"stores"`
	Distrcits      []primitive.ObjectID `json:"districts" bson:"districts"`
	ContactEmails  []string             `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string             `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreManagerRoleSubEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Address      Address              `json:"address" bson:"address"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	// ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreAssistantManagerRoleSubEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Address      Address              `json:"address" bson:"address"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	// ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreAssociateRoleSubEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	Address      Address              `json:"address" bson:"address"`
	// ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type OperationRoleSubEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Address      Address              `json:"address" bson:"address"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	// ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}

type DealerRoleSubEntity struct {
	FirstName      string               `json:"firstName" bson:"firstName"`
	LastName       string               `json:"lastName" bson:"lastName"`
	PinNumber      *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Address        Address              `json:"address" bson:"address"`
	Stores         []primitive.ObjectID `json:"stores" bson:"stores"`
	ContactEmails  []string             `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string             `json:"contactNumbers" bson:"contactNumbers"`
}

type AdminRoleSubEntity struct {
	FirstName    string       `json:"firstName" bson:"firstName"`
	LastName     string       `json:"lastName" bson:"lastName"`
	MobileNumber MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	ShortState        string `json:"shortState" bson:"shortState"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type MobileNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}

type MasterAgentRoleSubEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Landline     string               `json:"landline" bson:"landline"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	Address      Address              `json:"address" bson:"address"`
	// ContactEmails  []string     `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string     `json:"contactNumbers" bson:"contactNumbers"`
}
