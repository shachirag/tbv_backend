package sales

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSalesPaginationRes struct {
	Status  bool                    `json:"status"`
	Message string                  `json:"message"`
	Data    SalesPaginationResponse `json:"data"`
}

type SalesPaginationResponse struct {
	Total       int           `json:"total"`
	PerPage     int           `json:"perPage"`
	CurrentPage int           `json:"currentPage"`
	TotalPages  int           `json:"totalPages"`
	IsExport    bool          `json:"isExport" bson:"isExport"`
	SalesRes    []GetSalesRes `json:"sales"`
}

type GetSalesRes struct {
	Id            primitive.ObjectID `json:"id" bson:"id"`
	Type          string             `json:"type" bson:"type"`                   //done
	VpOrderNumber int64              `json:"vpOrderNumber" bson:"vpOrderNumber"` //done
	TspId         *string            `json:"tspId" bson:"tspId"`                 //done
	Store         *Store             `json:"store" bson:"store"`                 //done
	RepName       string             `json:"repName" bson:"repName"`             //done
	RepId         string             `json:"repId" bson:"repId"`
	DateTime      time.Time          `json:"dateTime" bson:"dateTime"` //done
	Number        string             `json:"number" bson:"number"`     //done
	ModelSku      string             `json:"modelSku" bson:"modelSku"` //done
	Imei          string             `json:"imei" bson:"imei"`
	Sim           string             `json:"sim" bson:"sim"`
	IdVerified    bool               `json:"idVerified" bson:"idVerified"`
	Protection    bool               `json:"protection" bson:"protection"`
	Rewards       bool               `json:"rewards" bson:"rewards"`
	GoogleReview  bool               `json:"googleReview" bson:"googleReview"`
	RedHot        bool               `json:"redHot" bson:"redHot"`
	EmailVerify   bool               `json:"emailVerify" bson:"emailVerify"`
	TwAccount     bool               `json:"twAccount" bson:"twAccount"`
	IldSetup      bool               `json:"ildSetup" bson:"ildSetup"`
	AutoPay       bool               `json:"autoPay" bson:"autoPay"`
	Carrier       string             `json:"carrier" bson:"carrier"`     //done
	Port          string             `json:"port" bson:"port"`           //done
	Line          int64              `json:"line" bson:"line"`           //done
	Plan          string             `json:"plan" bson:"plan"`           //done
	PlanValue     float64            `json:"planValue" bson:"planValue"` //done
	FirstPayment  float64            `json:"firstPayment" bson:"firstPayment"`
	SaleId        string             `json:"saleId" bson:"saleId"`
	IsAdd         bool               `json:"isAdd" bson:"isAdd"`
	// IsExport      bool               `json:"isExport" bson:"isExport"`
	IsView   bool `json:"isView" bson:"isView"`
	IsDelete bool `json:"isDelete" bson:"isDelete"`
	IsEdit   bool `json:"isEdit" bson:"isEdit"`
}

type Store struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
}
