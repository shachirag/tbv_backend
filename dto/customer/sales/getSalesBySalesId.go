package sales

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSalesBySaleIdRes struct {
	Status       bool                    `json:"status"`
	Message      string                  `json:"message"`
	CustomerData CustomerNewRes          `json:"customerData"`
	Data         []SalesBySaleIdResponse `json:"data"`
}

type SalesBySaleIdResponse struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	CustomerId    primitive.ObjectID `json:"customerId" bson:"customerId"`
	Carrier       Carrier            `json:"carrier" bson:"carrier"`
	DisplayDate   time.Time          `json:"displayedDate" bson:"displayedDate"`
	Line          int64              `json:"lineNumber" bson:"lineNumber"`
	VpOrderNumber int64              `json:"vpOrderNumber" bson:"vpOrderNumber"`
	Plan          PlanReq            `json:"plan" bson:"plan"`
	RepId         string             `json:"repId" bson:"repId"`
	Number        string             `json:"number" bson:"number"`
	Protection    bool               `json:"protection" bson:"protection"`
	Rewards       bool               `json:"rewards" bson:"rewards"`
	RedHot        bool               `json:"redHot" bson:"redHot"`
	GoogleReview  bool               `json:"googleReview" bson:"googleReview"`
	EmailVerify   bool               `json:"emailVerify" bson:"emailVerify"`
	TwAccount     bool               `json:"twAccount" bson:"twAccount"`
	IldSetup      bool               `json:"ildSetup" bson:"ildSetup"`
	ModelSku      ModelSkuReq        `json:"modelSku" bson:"modelSku"`
	Imei          string             `json:"imei" bson:"imei"`
	IsView        bool               `json:"isView" bson:"isView"`
	IsDelete      bool               `json:"isDelete" bson:"isDelete"`
	IsEdit        bool               `json:"isEdit" bson:"isEdit"`
	Sim           string             `json:"sim" bson:"sim"`
	Port          PortReq            `json:"port" bson:"port"`
	IdVerify      bool               `json:"idVerify" bson:"idVerify"`
	Autopay       bool               `json:"autopay" bson:"autopay"`
	Today         float64            `json:"today" bson:"today"`
	Monthly       float64            `json:"monthly" bson:"monthly"`
	Pins          *string            `json:"pins,omitempty" bson:"pins,omitempty"`
	Notes         *string            `json:"notes,omitempty" bson:"notes,omitempty"`
	Type          string             `json:"type" bson:"type"`
	// IsExport      bool               `json:"isExport" bson:"isExport"`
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

type Carrier struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type Port struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type CustomerNewRes struct {
	Id      primitive.ObjectID `json:"id" bson:"id"`
	Name    string             `json:"name" bson:"name"`
	Email   string             `json:"email" bson:"email"`
	Address string             `json:"address" bson:"address"`
}
