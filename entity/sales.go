package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SalesEntity struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	Customer      Customer           `json:"customer" bson:"customer"`
	Line          int64              `json:"line" bson:"line"`
	SaleId        string             `json:"saleId" bson:"saleId"`
	VpOrderNumber int64              `json:"vpOrderNumber" bson:"vpOrderNumber"`
	User          User               `json:"user" bson:"user"`
	RepId         string             `json:"repId" bson:"repId"`
	Plan          Plan               `json:"plan" bson:"plan"`
	Protection    bool               `json:"protection" bson:"protection"`
	Rewards       bool               `json:"rewards" bson:"rewards"`
	GoogleReview  bool               `json:"googleReview" bson:"googleReview"`
	EmailVerify   bool               `json:"emailVerify" bson:"emailVerify"`
	TwAccount     bool               `json:"twAccount" bson:"twAccount"`
	RedHot        bool               `json:"redHot" bson:"redHot"`
	IldSetup      bool               `json:"ildSetup" bson:"ildSetup"`
	Number        string             `json:"number" bson:"number"`
	DisplayedDate time.Time          `json:"displayedDate" bson:"displayedDate"`
	ModelSku      ModelSku           `json:"modelSku" bson:"modelSku"`
	Imei          string             `json:"imei" bson:"imei"`
	Sim           string             `json:"sim" bson:"sim"`
	Career        Career             `json:"carrier" bson:"carrier"`
	Port          Port               `json:"port" bson:"port"`
	IdVerify      bool               `json:"idVerify" bson:"idVerify"`
	Autopay       bool               `json:"autopay" bson:"autopay"`
	Today         float64            `json:"today" bson:"today"`
	Monthly       float64            `json:"monthly" bson:"monthly"`
	Pins          *string            `json:"pins,omitempty" bson:"pins,omitempty"`
	Notes         *string            `json:"notes,omitempty" bson:"notes,omitempty"`
	Type          string             `json:"type" bson:"type"`
	IsDeleted     bool               `json:"isDeleted" bson:"isDeleted"`
	Store         Store              `json:"store" bson:"store"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type OldSalesEntity struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	Customer      Customer           `json:"customer" bson:"customer"`
	Line          int64              `json:"line" bson:"line"`
	SaleId        string             `json:"saleId" bson:"saleId"`
	VpOrderNumber int64              `json:"vpOrderNumber" bson:"vpOrderNumber"`
	User          UserOld            `json:"user" bson:"user"`
	Plan          Plan               `json:"plan" bson:"plan"`
	Number        string             `json:"number" bson:"number"`
	DisplayedDate time.Time          `json:"displayedDate" bson:"displayedDate"`
	ModelSku      ModelSku           `json:"modelSku" bson:"modelSku"`
	Imei          string             `json:"imei" bson:"imei"`
	Sim           string             `json:"sim" bson:"sim"`
	Career        Career             `json:"carrier" bson:"carrier"`
	Port          Port               `json:"port" bson:"port"`
	IdVerify      bool               `json:"idVerify" bson:"idVerify"`
	Autopay       bool               `json:"autopay" bson:"autopay"`
	Today         float64            `json:"today" bson:"today"`
	Monthly       float64            `json:"monthly" bson:"monthly"`
	Pins          *string            `json:"pins,omitempty" bson:"pins,omitempty"`
	Notes         *string            `json:"notes,omitempty" bson:"notes,omitempty"`
	Type          string             `json:"type" bson:"type"`
	IsDeleted     bool               `json:"isDeleted" bson:"isDeleted"`
	Store         Store              `json:"store" bson:"store"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type Customer struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Email     string             `json:"email" bson:"email"`
	Address   string             `json:"address" bson:"address"`
}

type UserOld struct {
	Id        string  `json:"id" bson:"id"`
	FirstName string  `json:"firstName" bson:"firstName"`
	LastName  string  `json:"lastName" bson:"lastName"`
	TspId     *string `json:"tspId" bson:"tspId"`
	// Role      string `json:"role" bson:"role"`
}

type User struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	TspId     *string            `json:"tspId" bson:"tspId"`
	// Role      string             `json:"role" bson:"role"`
}

type Plan struct {
	Id    primitive.ObjectID `json:"id" bson:"id"`
	Name  string             `json:"name" bson:"name"`
	Value float64            `json:"value" bson:"value"`
}

type ModelSku struct {
	Id         primitive.ObjectID `json:"id" bson:"id"`
	CommonName string             `json:"commonName" bson:"commonName"`
}

type Career struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type Port struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}
