package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NewUserEntity struct {
	Id                string            `json:"id" bson:"_id"`
	FirstName         string            `json:"firstName" bson:"firstName"`
	LastName          string            `json:"lastName" bson:"lastName"`
	Email             string            `json:"email" bson:"email"`
	Image             string            `json:"image" bson:"image"`
	Number            string            `json:"number" bson:"number"`
	Status            string            `json:"status" bson:"status"`
	IsDeleted         bool              `json:"isDeleted" bson:"isDeleted"`
	IsRegistered      bool              `json:"isRegistered" bson:"isRegistered"`
	AcceptedBy        *AcceptedBy       `json:"acceptedBy,omitempty" bson:"acceptedBy,omitempty"`
	RejectedBy        *RejectedBy       `json:"rejectedBy,omitempty" bson:"rejectedBy,omitempty"`
	Password          string            `json:"password" bson:"password"`
	Position          *string           `json:"position,omitempty" bson:"position,omitempty"`
	PositionShortName *string           `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	PinNumber         *string           `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	BusinessAddress   *Address          `json:"businessAddress,omitempty" bson:"businessAddress,omitempty"`
	NotesToAdmin      *string           `json:"notesToAdmin,omitempty" bson:"notesToAdmin,omitempty"`
	StoreInformation  *StoreInformation `json:"store,omitempty" bson:"store,omitempty"`
	CreatedAt         time.Time         `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time         `json:"updatedAt" bson:"updatedAt"`
	Permissions       *[]Permissions    `json:"permissions,omitempty" bson:"permissions,omitempty"`
	// ComesUnder        ComesUnder        `json:"comesUnder,omitempty" bson:"comesUnder,omitempty"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ShortState        string `json:"shortState" bson:"shortState"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type StoreInformation struct {
	ManageMultipleStores bool                 `json:"manageMultipleStores" bson:"manageMultipleStores"`
	StoreIds             []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
	DistrictStores       *[]DistrictStores    `json:"districtStores,omitempty" bson:"districtStores,omitempty"`
}

type DistrictStores struct {
	Id       primitive.ObjectID   `json:"id" bson:"id"`
	StoreIds []primitive.ObjectID `json:"storeIds" bson:"storeIds"`
}

type Permissions struct {
	IncidentReport []string                `json:"incidentReports" bson:"incidentReports"`
	Sales          []string                `json:"sales" bson:"sales"`
	Calculator     []CalculatorPermissions `json:"calculator" bson:"calculator"`
}

type CalculatorPermissions struct {
	CalculatorPerm string        `json:"calculatorPerm" bson:"calculatorPerm"`
	Sheets         *[]SheetsData `json:"sheets,omitempty" bson:"sheets,omitempty"`
}

type SheetsData struct {
	SheetNumber string `json:"sheetNumber" bson:"sheetNumber"`
	SheetId     string `json:"sheetId" bson:"sheetId"`
}
