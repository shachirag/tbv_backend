package salesentry

import "time"

type GetSalesEntryDetails struct {
	Status  bool                     `json:"status"`
	Message string                   `json:"message"`
	Data    SalesEntryDetailResponse `json:"data"`
}

type SalesEntryDetailResponse struct {
	Type     string                `json:"type"`
	Plan     *PlanDetailResDto     `json:"plan,omitempty" bson:"plan,omitempty"`
	ModelSku *ModelSkuDetailResDto `json:"modelSku,omitempty" bson:"modelSku,omitempty"`
	Career   *CareerDetailResDto   `json:"carrier,omitempty" bson:"carrier,omitempty"`
	Port     *PortDetailResDto     `json:"port,omitempty" bson:"port,omitempty"`
}

type PlanDetailResDto struct {
	Name      string    `json:"name" bson:"name"`
	Code      string    `json:"code" bson:"code"`
	Value     float64   `json:"value" bson:"value"`
	Type      string    `json:"type" bson:"type"`
	StartDate time.Time `json:"startDate" bson:"startDate"`
	EndDate   time.Time `json:"endDate" bson:"endDate"`
}

type CareerDetailResDto struct {
	PlanDropDown string `json:"planDropDown" bson:"planDropDown"`
}

type PortDetailResDto struct {
	Name      string    `json:"name" bson:"name"`
	Type      string    `json:"type" bson:"type"`
	StartDate time.Time `json:"startDate" bson:"startDate"`
	EndDate   time.Time `json:"endDate" bson:"endDate"`
}

type ModelSkuDetailResDto struct {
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
