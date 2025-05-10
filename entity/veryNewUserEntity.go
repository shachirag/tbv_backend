package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type VeryUserEntity struct {
	Id                        primitive.ObjectID                   `json:"id" bson:"_id"`
	Din                       *string                              `json:"din,omitempty" bson:"din,omitempty"`
	Login                     Login                                `json:"login" bson:"login"`
	Status                    Status                               `json:"status" bson:"status"`
	Role                      string                               `json:"role" bson:"role"`
	RoleShortName             string                               `json:"roleShortName" bson:"roleShortName"`
	Dealer                    *DealerRoleEntity                    `json:"dealer,omitempty" bson:"dealer,omitempty"`
	MasterAgent               *MasterAgentRoleEntity               `json:"masterAgent,omitempty" bson:"masterAgent,omitempty"`
	MasterAgentRepresentative *MasterAgentRepresentativeRoleEntity `json:"masterAgentRepresentative,omitempty" bson:"masterAgentRepresentative,omitempty"`
	StoreManager              *StoreManagerRoleEntity              `json:"storeManager,omitempty" bson:"storeManager,omitempty"`
	DistrictManager           *DistrictManagerRoleEntity           `json:"districtManager,omitempty" bson:"districtManager,omitempty"`
	StoreAssistantManager     *StoreAssistantManagerRoleEntity     `json:"storeAssistantManager,omitempty" bson:"storeAssistantManager,omitempty"`
	StoreAssociate            *StoreAssociateRoleEntity            `json:"storeAssociate,omitempty" bson:"storeAssociate,omitempty"`
	Operation                 *OperationRoleEntity                 `json:"operation,omitempty" bson:"operation,omitempty"`
	Admin                     *AdminRoleEntity                     `json:"admin,omitempty" bson:"admin,omitempty"`
	Permissions               *[]PermissionsData                   `json:"permissions,omitempty" bson:"permissions,omitempty"`
	// MasterAgentRep            *[]MasterAgentRep                    `json:"masterAgentRep,omitempty" bson:"masterAgentRep,omitempty"`
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
}

type PermissionsData struct {
	ToolName    string                  `json:"toolName" bson:"toolName"`
	Tool        string                  `json:"tool" bson:"tool"`
	Permissions []PermissionsEntityPart `json:"permissions" bson:"permissions"`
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
	IsRegistered              bool                    `json:"isRegistered" bson:"isRegistered"`
	RegistrationRequestStatus *string                 `json:"registrationRequestStatus,omitempty" bson:"registrationRequestStatus,omitempty"`
	RegistrationAcceptedBy    *RegistrationAcceptedBy `json:"registrationAcceptedBy,omitempty" bson:"registrationAcceptedBy,omitempty"`
}

type RegistrationAcceptedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type DistrictManagerRoleEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Image        string               `json:"image" bson:"image"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	Districts    []primitive.ObjectID `json:"districts" bson:"districts"`
	Address      Address              `json:"address" bson:"address"`
	Email        string               `json:"email" bson:"email"`
	// ContactEmails  []string             `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string             `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreManagerRoleEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Image        string               `json:"image" bson:"image"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	Email        string               `json:"email" bson:"email"`
	Address      Address              `json:"address" bson:"address"`
	// ContactEmails  []string             `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string             `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreAssistantManagerRoleEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Image        string               `json:"image" bson:"image"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	Email        string               `json:"email" bson:"email"`
	Address      Address              `json:"address" bson:"address"`
	// ContactEmails  []string             `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string             `json:"contactNumbers" bson:"contactNumbers"`
}

type StoreAssociateRoleEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Image        string               `json:"image" bson:"image"`
	Email        string               `json:"email" bson:"email"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	Address      Address              `json:"address" bson:"address"`
	// ContactEmails  []string             `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string             `json:"contactNumbers" bson:"contactNumbers"`
}

type OperationRoleEntity struct {
	FirstName    string               `json:"firstName" bson:"firstName"`
	LastName     string               `json:"lastName" bson:"lastName"`
	PinNumber    *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Image        string               `json:"image" bson:"image"`
	Stores       []primitive.ObjectID `json:"stores" bson:"stores"`
	Email        string               `json:"email" bson:"email"`
	Address      Address              `json:"address" bson:"address"`
	// ContactEmails  []string             `json:"contactEmails" bson:"contactEmails"`
	// ContactNumbers []string             `json:"contactNumbers" bson:"contactNumbers"`
}

type DealerRoleEntity struct {
	FirstName      string               `json:"firstName" bson:"firstName"`
	LastName       string               `json:"lastName" bson:"lastName"`
	PinNumber      *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber   MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Email          string               `json:"email" bson:"email"`
	Stores         []primitive.ObjectID `json:"stores" bson:"stores"`
	Image          string               `json:"image" bson:"image"`
	Address        Address              `json:"address" bson:"address"`
	ContactEmails  []string             `json:"contactEmails" bson:"contactEmails"`
	ContactNumbers []string             `json:"contactNumbers" bson:"contactNumbers"`
}

type AdminRoleEntity struct {
	FirstName    string       `json:"firstName" bson:"firstName"`
	LastName     string       `json:"lastName" bson:"lastName"`
	MobileNumber MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	Image        string       `json:"image" bson:"image"`
}

type MobileNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}

type MasterAgentRoleEntity struct {
	FirstName                                  string               `json:"firstName" bson:"firstName"`
	LastName                                   string               `json:"lastName" bson:"lastName"`
	PinNumber                                  *string              `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	MobileNumber                               MobileNumber         `json:"mobileNumber" bson:"mobileNumber"`
	Landline                                   string               `json:"landline" bson:"landline"`
	Stores                                     []primitive.ObjectID `json:"stores" bson:"stores"`
	Domain                                     string               `json:"domain" bson:"domain"`
	Email                                      string               `json:"email" bson:"email"`
	Image                                      string               `json:"image" bson:"image"`
	Address                                    Address              `json:"address" bson:"address"`
	IsApprovalReqIsMasterAgentAutoApprovaluest bool                 `json:"isMasterAgentAutoApprovalRequest" bson:"isMasterAgentAutoApprovalRequest"`
	// ContactEmails  *[]string            `json:"contactEmails,omitempty" bson:"contactEmails,omitempty"`
	// ContactNumbers *[]string            `json:"contactNumbers,omitempty" bson:"contactNumbers,omitempty"`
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
