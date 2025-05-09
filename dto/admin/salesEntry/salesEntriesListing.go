package salesentry

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSalesEntiresPaginationRes struct {
	Status  bool                           `json:"status"`
	Message string                         `json:"message"`
	Data    SalesEntiresPaginationResponse `json:"data"`
}

type SalesEntiresPaginationResponse struct {
	Total           int                  `json:"total"`
	PerPage         int                  `json:"perPage"`
	CurrentPage     int                  `json:"currentPage"`
	TotalPages      int                  `json:"totalPages"`
	SalesEntiresRes []GetSalesEntiresRes `json:"salesEntires"`
}

type GetSalesEntiresRes struct {
	Id       primitive.ObjectID `json:"id" bson:"id"`
	Type     string             `json:"type" bson:"type"`
	Plan     *PlanResDto        `json:"Plan,omitempty" bson:"Plan,omitempty"`
	ModelSku *ModelSkuResDto    `json:"Model/SKU,omitempty" bson:"Model/SKU,omitempty"`
	Career   *CareerResDto      `json:"Carrier,omitempty" bson:"Carrier,omitempty"`
	Port     *PortResDto        `json:"Port,omitempty" bson:"Port,omitempty"`
}

type PlanResDto struct {
	Name      string    `json:"name" bson:"name"`
	Code      string    `json:"code" bson:"code"`
	Value     float64   `json:"value" bson:"value"`
	Type      string    `json:"type" bson:"type"`
	StartDate time.Time `json:"startDate" bson:"startDate"`
	EndDate   time.Time `json:"endDate" bson:"endDate"`
}

type CareerResDto struct {
	PlanDropDown string `json:"planDropDown" bson:"planDropDown"`
}

type PortResDto struct {
	Name      string    `json:"name" bson:"name"`
	Type      string    `json:"type" bson:"type"`
	StartDate time.Time `json:"startDate" bson:"startDate"`
	EndDate   time.Time `json:"endDate" bson:"endDate"`
}

type ModelSkuResDto struct {
	CommonName string    `json:"commonName" bson:"commonName"`
	Name       string    `json:"name" bson:"name"`
	Sku        string    `json:"sku" bson:"sku"`
	Upc        string    `json:"upc" bson:"upc"`
	ProductId  string    `json:"productId" bson:"productId"`
	SrpCost    float64   `json:"srpCost" bson:"srpCost"`
	Kitt       string    `json:"kitt" bson:"kitt"`
	Type       string    `json:"type" bson:"type"`
	StartDate  time.Time `json:"startDate" bson:"startDate"`
	EndDate    time.Time `json:"endDate" bson:"endDate"`
}

type SwapSerialNumberRes struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
