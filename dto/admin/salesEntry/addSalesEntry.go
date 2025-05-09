package salesentry

type AddSalesEntryReqDto struct {
	Type     string          `json:"type" form:"type"`
	Plan     *PlanReqDto     `json:"plan,omitempty" bson:"plan,omitempty"`
	ModelSku *ModelSkuReqDto `json:"modelSku,omitempty" bson:"modelSku,omitempty"`
	Career   *CareerReqDto   `json:"carrier,omitempty" bson:"carrier,omitempty"`
	Port     *PortReqDto     `json:"port,omitempty" bson:"port,omitempty"`
}

type PlanReqDto struct {
	Name      string  `json:"name" bson:"name"`
	Code      string  `json:"code" bson:"code"`
	Value     float64 `json:"value" bson:"value"`
	Type      string  `json:"type" bson:"type"`
	StartDate string  `json:"startDate" bson:"startDate"`
	EndDate   string  `json:"endDate" bson:"endDate"`
}

type CareerReqDto struct {
	PlanDropDown string `json:"planDropDown" bson:"planDropDown"`
}

type PortReqDto struct {
	Name      string `json:"name" bson:"name"`
	Type      string `json:"type" bson:"type"`
	StartDate string `json:"startDate" bson:"startDate"`
	EndDate   string `json:"endDate" bson:"endDate"`
}

type ModelSkuReqDto struct {
	CommonName string  `json:"commonName" bson:"commonName"`
	Name       string  `json:"name" bson:"name"`
	Sku        string  `json:"sku" bson:"sku"`
	Upc        string  `json:"upc" bson:"upc"`
	ProductId  string  `json:"productId" bson:"productId"`
	Kitt       string  `json:"kitt" bson:"kitt"`
	Type       string  `json:"type" bson:"type"`
	SrpCost    float64 `json:"srpCost" bson:"srpCost"`
	StartDate  string  `json:"startDate" bson:"startDate"`
	EndDate    string  `json:"endDate" bson:"endDate"`
}

type AddSalesEntryResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type DeleteSalesEntryResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
